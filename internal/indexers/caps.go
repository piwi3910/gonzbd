package indexers

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/piwi3910/gonzo/internal/tlsverify"
)

// SearchType is one of the search functions an indexer's caps list.
type SearchType struct {
	Available bool     `json:"available"`
	Params    []string `json:"params"`
}

// Supports reports whether the function is available and takes the parameter.
func (s SearchType) Supports(p string) bool {
	if !s.Available {
		return false
	}
	for _, x := range s.Params {
		if x == p {
			return true
		}
	}
	return false
}

// Category is a category an indexer offers; a sub-category carries its parent.
type Category struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	Parent int    `json:"parent,omitempty"`
}

// Caps is what t=caps says about an indexer.
type Caps struct {
	Title string `json:"title,omitempty"`
	// LimitMax and LimitDefault are the <limits> of the caps: how many items
	// one request may ask for and gets by default. 0 when not given.
	LimitMax      int        `json:"limit_max"`
	LimitDefault  int        `json:"limit_default"`
	RetentionDays int        `json:"retention_days,omitempty"`
	Search        SearchType `json:"search"`
	TV            SearchType `json:"tv"`
	Movie         SearchType `json:"movie"`
	Categories    []Category `json:"categories"`
	ReadAt        time.Time  `json:"read_at,omitzero"`
}

type searchingXML struct {
	Available string `xml:"available,attr"`
	Params    string `xml:"supportedParams,attr"`
}

// capsXML is the <caps> document.
type capsXML struct {
	Server struct {
		Title string `xml:"title,attr"`
	} `xml:"server"`
	Limits struct {
		Max     string `xml:"max,attr"`
		Default string `xml:"default,attr"`
	} `xml:"limits"`
	Retention struct {
		Days string `xml:"days,attr"`
	} `xml:"retention"`
	Searching struct {
		Search searchingXML `xml:"search"`
		TV     searchingXML `xml:"tv-search"`
		Movie  searchingXML `xml:"movie-search"`
	} `xml:"searching"`
	Categories struct {
		Category []struct {
			ID     string `xml:"id,attr"`
			Name   string `xml:"name,attr"`
			Subcat []struct {
				ID   string `xml:"id,attr"`
				Name string `xml:"name,attr"`
			} `xml:"subcat"`
		} `xml:"category"`
	} `xml:"categories"`
}

// Error is a Newznab error answer (or an HTTP failure) from an indexer.
type Error struct {
	Code    int    // the Newznab code; 0 for another failure
	Message string // free of credentials
	// Limit says the indexer refused because a request or grab limit is used up.
	Limit bool
	// Timeout says the indexer did not answer in Seconds; Status is the HTTP status it answered, when it
	// answered one. They let the API name the failure with a code.
	Timeout bool
	Seconds int
	Status  int
	// TLS is set when the indexer's certificate could not be verified (GONZBD-345): its code and the
	// certificate's fingerprint.
	TLS *tlsverify.Error
}

func (e *Error) Error() string {
	if e.Code != 0 {
		return fmt.Sprintf("the indexer answered error %d: %s", e.Code, e.Message)
	}
	return e.Message
}

// isLimitText reports an error description that says a request limit is used
// up. The Newznab specification lists no code for it, and implementations
// differ: nZEDb answers code 429 "Request limit reached (n/max)"
// (nZEDb/nZEDb www/pages/api.php, showApiError(429, ...)) and NNTmux
// (newznab-tmux) answers code 500 with the same text
// (app/Http/Controllers/Api/ApiController.php, showApiError(500, ...)).
// So the text decides, with code 429 also taken as a limit.
func isLimitText(s string) bool {
	s = strings.ToLower(s)
	for _, w := range []string{"limit", "too many requests", "quota"} {
		if strings.Contains(s, w) {
			return true
		}
	}
	return false
}

func decoder(body []byte) *xml.Decoder {
	d := xml.NewDecoder(bytes.NewReader(body))
	// An indexer may declare another charset than UTF-8; its text is read as it is.
	d.CharsetReader = func(_ string, in io.Reader) (io.Reader, error) { return in, nil }
	d.Strict = false
	return d
}

// rootOf returns the name of the document's root element.
func rootOf(body []byte) (string, error) {
	d := decoder(body)
	for {
		t, err := d.Token()
		if err != nil {
			return "", errors.New("the indexer did not answer with XML")
		}
		if se, ok := t.(xml.StartElement); ok {
			return se.Name.Local, nil
		}
	}
}

// errorOf returns the error an <error> document carries, or nil when the root is another element.
func errorOf(body []byte, root string) error {
	if root != "error" {
		return nil
	}
	var e struct {
		Code        string `xml:"code,attr"`
		Description string `xml:"description,attr"`
	}
	if err := decoder(body).Decode(&e); err != nil {
		return &Error{Message: "the indexer answered with an error"}
	}
	code, _ := strconv.Atoi(e.Code)
	msg := clip(e.Description, 200)
	if msg == "" {
		msg = "no description"
	}
	return &Error{Code: code, Message: msg, Limit: code == 429 || isLimitText(msg)}
}

func clip(s string, n int) string {
	s = strings.TrimSpace(s)
	if len(s) > n {
		return s[:n]
	}
	return s
}

func atoi(s string) int {
	n, _ := strconv.Atoi(strings.TrimSpace(s))
	return max(n, 0)
}

// ParseCaps reads a t=caps answer.
func ParseCaps(body []byte) (Caps, error) {
	root, err := rootOf(body)
	if err != nil {
		return Caps{}, err
	}
	if err := errorOf(body, root); err != nil {
		return Caps{}, err
	}
	if root != "caps" {
		return Caps{}, errors.New("the address did not answer t=caps with capabilities; is it a Newznab API address?")
	}
	var x capsXML
	if err := decoder(body).Decode(&x); err != nil {
		return Caps{}, errors.New("the capabilities cannot be read")
	}
	st := func(s searchingXML) SearchType {
		out := SearchType{Available: strings.EqualFold(strings.TrimSpace(s.Available), "yes"), Params: []string{}}
		for _, p := range strings.Split(s.Params, ",") {
			if p = strings.ToLower(strings.TrimSpace(p)); p != "" {
				out.Params = append(out.Params, p)
			}
		}
		return out
	}
	c := Caps{
		Title: clip(x.Server.Title, 100), LimitMax: atoi(x.Limits.Max), LimitDefault: atoi(x.Limits.Default),
		RetentionDays: atoi(x.Retention.Days), Categories: []Category{},
		Search: st(x.Searching.Search), TV: st(x.Searching.TV), Movie: st(x.Searching.Movie),
	}
	for _, cat := range x.Categories.Category {
		id := atoi(cat.ID)
		if id == 0 {
			continue
		}
		c.Categories = append(c.Categories, Category{ID: id, Name: clip(cat.Name, 100)})
		for _, s := range cat.Subcat {
			if sid := atoi(s.ID); sid != 0 {
				c.Categories = append(c.Categories, Category{ID: sid, Name: clip(cat.Name+" > "+s.Name, 150), Parent: id})
			}
		}
	}
	return c, nil
}

// CategoryName returns the name caps give a category id, or its number.
func (c Caps) CategoryName(id int) string {
	for _, cat := range c.Categories {
		if cat.ID == id {
			return cat.Name
		}
	}
	return strconv.Itoa(id)
}
