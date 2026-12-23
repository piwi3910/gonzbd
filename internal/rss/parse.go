package rss

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/piwi3910/gonzbd/internal/torrentmeta"
)

// Limits of the parser.
const (
	// MaxFeedBytes caps one feed document.
	MaxFeedBytes = 8 << 20
	// MaxItems caps the items read from one feed; later ones are dropped.
	MaxItems = 2000
	// maxDepth caps element nesting.
	maxDepth = 24
	// maxField clips one text field.
	maxField = 2048
)

// Item is one entry of a feed.
type Item struct {
	GUID       string    `json:"guid,omitempty"`
	Title      string    `json:"title"`
	Link       string    `json:"link"`           // the NZB address: the enclosure, else the link
	Size       int64     `json:"size,omitempty"` // bytes, 0 when the feed does not say
	Categories []string  `json:"categories,omitempty"`
	Published  time.Time `json:"published,omitzero"`

	// Magnet and InfoHash are what a torrent item says besides its link: a magnet link (torznab:attr magneturl,
	// torrent:magnetURI) and the info hash (torznab:attr infohash, nyaa:infoHash, tv:info_hash), lower case hex. They
	// are never shown or stored: a magnet link may carry a tracker passkey.
	Magnet   string `json:"-"`
	InfoHash string `json:"-"`
	// torrentEnc says the enclosure is typed as a BitTorrent file.
	torrentEnc bool
}

// IsTorrent says whether the item is a torrent: it has a magnet link or an info hash, its link or enclosure is a
// magnet link or a .torrent file (an enclosure typed application/x-bittorrent, or a path ending in .torrent).
func (it Item) IsTorrent() bool {
	if it.Magnet != "" || it.InfoHash != "" || it.torrentEnc || torrentmeta.LooksLikeMagnet(it.Link) {
		return true
	}
	u, err := url.Parse(it.Link)
	return err == nil && strings.HasSuffix(strings.ToLower(u.Path), ".torrent")
}

// TorrentLink returns what a torrent item is added by: its magnet link when it has one (which asks the indexer for
// nothing), else the address of its .torrent file, else a magnet link made of its info hash. It is "" for an item
// that is not a torrent.
func (it Item) TorrentLink() string {
	switch {
	case !it.IsTorrent():
		return ""
	case it.Magnet != "":
		return it.Magnet
	case torrentmeta.LooksLikeMagnet(it.Link):
		return it.Link
	case it.torrentEnc || it.InfoHash == "" || strings.HasSuffix(strings.ToLower(it.Link), ".torrent"):
		return it.Link
	}
	return "magnet:?xt=urn:btih:" + it.InfoHash + "&dn=" + url.QueryEscape(it.Title)
}

// Key identifies the item across fetches: a hash of its guid, or of its link
// when it has none. The link of an indexer carries the API key, so it is
// never stored itself.
func (it Item) Key() string {
	if it.InfoHash != "" {
		// One torrent is one item whatever a feed or two feeds call it (the guid and the title of a repack differ).
		sum := sha256.Sum256([]byte("btih:" + it.InfoHash))
		return hex.EncodeToString(sum[:16])
	}
	id := it.GUID
	if id == "" {
		id = it.Link
	}
	if id == "" {
		id = it.Title
	}
	sum := sha256.Sum256([]byte(id))
	return hex.EncodeToString(sum[:16])
}

// ErrNotAFeed means the document is neither RSS nor Atom.
var ErrNotAFeed = errors.New("the address does not return an RSS or Atom feed")

var dateLayouts = []string{
	time.RFC1123Z, time.RFC1123, time.RFC822Z, time.RFC822, time.RFC3339, time.RFC3339Nano,
	"Mon, 2 Jan 2006 15:04:05 -0700", "Mon, 2 Jan 2006 15:04:05 MST", "2006-01-02 15:04:05", "2006-01-02T15:04:05",
}

func parseDate(s string) time.Time {
	s = strings.TrimSpace(s)
	for _, l := range dateLayouts {
		if t, err := time.Parse(l, s); err == nil {
			return t.UTC()
		}
	}
	return time.Time{}
}

func clip(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > maxField {
		s = s[:maxField]
	}
	return s
}

// Parse reads an RSS 2.0 or Atom document, with newznab attributes. The
// decoder is the standard library's: it reads no external entities and no
// DTD, and the document is read through a size cap, as for NZB files. At most
// MaxItems items are returned.
func Parse(r io.Reader) ([]Item, error) {
	dec := xml.NewDecoder(io.LimitReader(r, MaxFeedBytes+1))
	dec.Strict = true
	dec.CharsetReader = func(_ string, in io.Reader) (io.Reader, error) { return in, nil }

	var (
		items     []Item
		cur       *Item
		curKind   string // "item" or "entry"
		itemDepth int
		depth     int
		text      strings.Builder
		sawFeed   bool
		enclosed  string
	)
	for {
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if dec.InputOffset() > MaxFeedBytes {
			return nil, fmt.Errorf("the feed is larger than %d bytes", MaxFeedBytes)
		}
		if err != nil {
			return nil, fmt.Errorf("the feed is not valid XML: %w", err)
		}
		switch t := tok.(type) {
		case xml.StartElement:
			depth++
			if depth > maxDepth {
				return nil, errors.New("the feed is nested too deeply")
			}
			name := t.Name.Local
			text.Reset()
			switch {
			case depth == 1:
				sawFeed = name == "rss" || name == "feed" || name == "RDF"
			case cur == nil && (name == "item" || name == "entry"):
				cur, curKind, itemDepth, enclosed = &Item{}, name, depth, ""
			case cur != nil && depth == itemDepth+1:
				startField(cur, t, &enclosed)
			}
		case xml.CharData:
			if cur != nil && text.Len() < 2*maxField {
				text.Write(t)
			}
		case xml.EndElement:
			if cur != nil {
				switch {
				case depth == itemDepth && t.Name.Local == curKind:
					if enclosed != "" {
						cur.Link = enclosed
					}
					finishTorrent(cur)
					if (cur.Title != "" || cur.Link != "") && len(items) < MaxItems {
						items = append(items, *cur)
					}
					cur = nil
				case depth == itemDepth+1:
					endField(cur, t.Name.Local, clip(text.String()))
				}
			}
			depth--
			text.Reset()
		}
	}
	if !sawFeed {
		return nil, ErrNotAFeed
	}
	return items, nil
}

func attrOf(e xml.StartElement, key string) string {
	for _, a := range e.Attr {
		if a.Name.Local == key {
			return a.Value
		}
	}
	return ""
}

// startField reads what a start tag inside an item carries as attributes.
func startField(it *Item, e xml.StartElement, enclosed *string) {
	switch e.Name.Local {
	case "enclosure":
		if u := attrOf(e, "url"); u != "" && *enclosed == "" {
			*enclosed = clip(u)
		}
		if n, err := strconv.ParseInt(attrOf(e, "length"), 10, 64); err == nil && n > 0 && it.Size == 0 {
			it.Size = n
		}
		if strings.Contains(strings.ToLower(attrOf(e, "type")), "bittorrent") {
			it.torrentEnc = true
		}
	case "link": // Atom
		href := attrOf(e, "href")
		switch attrOf(e, "rel") {
		case "enclosure":
			if href != "" {
				*enclosed = clip(href)
			}
		case "", "alternate":
			if href != "" && it.Link == "" {
				it.Link = clip(href)
			}
		}
	case "attr": // newznab:attr, torznab:attr
		name, val := attrOf(e, "name"), strings.TrimSpace(attrOf(e, "value"))
		switch name {
		case "size":
			if n, err := strconv.ParseInt(val, 10, 64); err == nil && n > 0 {
				it.Size = n
			}
		case "category":
			if val != "" {
				it.Categories = append(it.Categories, clip(val))
			}
		case "guid":
			if it.GUID == "" {
				it.GUID = clip(val)
			}
		case "magneturl": // torznab:attr: the magnet link of a torrent
			setMagnet(it, val)
		case "infohash": // torznab:attr
			setHash(it, val)
		case "usenetdate":
			if it.Published.IsZero() {
				it.Published = parseDate(val)
			}
		}
	case "category": // Atom term
		if term := attrOf(e, "term"); term != "" {
			it.Categories = append(it.Categories, term)
		}
	}
}

// endField reads the text of an element directly inside an item.
func endField(it *Item, name, text string) {
	if text == "" {
		return
	}
	switch name {
	case "title":
		if it.Title == "" {
			it.Title = text
		}
	case "link": // RSS
		if it.Link == "" {
			it.Link = text
		}
	case "guid", "id":
		if it.GUID == "" {
			it.GUID = text
		}
	case "pubDate", "published", "updated", "date":
		if it.Published.IsZero() {
			it.Published = parseDate(text)
		}
	case "category":
		it.Categories = append(it.Categories, text)
	case "magnetURI", "magneturi": // torrent:magnetURI
		setMagnet(it, text)
	case "infoHash", "infohash", "info_hash": // nyaa:infoHash, tv:info_hash (ShowRSS)
		setHash(it, text)
	case "size", "length":
		if n, err := strconv.ParseInt(text, 10, 64); err == nil && n > 0 && it.Size == 0 {
			it.Size = n
		}
	}
}

func setMagnet(it *Item, v string) {
	if it.Magnet == "" && torrentmeta.LooksLikeMagnet(v) {
		it.Magnet = clip(v)
	}
}

func setHash(it *Item, v string) {
	v = strings.ToLower(strings.TrimSpace(v))
	if len(v) != 40 || strings.Trim(v, "0123456789abcdef") != "" {
		return
	}
	if it.InfoHash == "" {
		it.InfoHash = v
	}
}

// finishTorrent settles what an item says of its torrent once all its elements are read: a magnet link that is
// the item's link or enclosure gives the info hash when no element did.
func finishTorrent(it *Item) {
	if it.Magnet == "" && torrentmeta.LooksLikeMagnet(it.Link) {
		it.Magnet = it.Link
	}
	if it.InfoHash == "" && it.Magnet != "" {
		if m, err := torrentmeta.ParseMagnet(it.Magnet); err == nil {
			it.InfoHash = m.InfoHash
		}
	}
}
