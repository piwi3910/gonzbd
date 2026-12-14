package sabapi

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"unicode"
)

// output=xml (GONZBD-185). Every mode builds its answer as JSON; when the
// request asks for XML the answer is rendered from that JSON, so the two
// carry the same data. The rendering follows SABnzbd 5.1's XmlOutputFactory
// (sabnzbd/api.py) and was checked against the answers of a SABnzbd 5.1.3
// container (testdata/sab5-xml):
//
//   - The document is the declaration <?xml version="1.0" encoding="UTF-8" ?>,
//     the root element and a blank line. An element's text is escaped for & < >
//     only (xml.sax.saxutils.escape). An object is the element with its
//     children inside, no line break after the opening tag and one after every
//     closing tag, so <queue><version>5.1.3</version>.
//   - The root is <result> unless the mode names its own: an answer whose
//     only key holds an object or list uses that key (<queue>, <history>,
//     <warnings>, <categories>, <config>, <status>), and version, auth and
//     change_cat name their plain value (<version>5.1.3</version>) through
//     xmlRoot.
//   - List items are named in the singular for categories (category), servers
//     (server), rss (feed), indexers (indexer), scripts (script), warnings
//     (warning), files (file) and jobs (job); any other list holds <slot> for
//     objects, <list> for lists and <item> for values (<nzo_ids><item>..).
//   - Booleans read True and False; null is empty.
//
// One deliberate difference: SABnzbd prints a key that is not an XML name (the
// dates in server_stats) as an element of that name, which no parser accepts;
// here it is <item name="2017-01-28">.

// xmlWriter holds the JSON a handler writes and renders it as XML.
type xmlWriter struct {
	http.ResponseWriter
	buf    bytes.Buffer
	status int
	root   string
}

// xmlRoot says the mode's XML root is the named key of its answer even when
// that holds a plain value, as SABnzbd's version, auth and change_cat do. It
// does nothing for JSON.
func xmlRoot(w http.ResponseWriter, key string) {
	if x, ok := w.(*xmlWriter); ok {
		x.root = key
	}
}

func (x *xmlWriter) WriteHeader(code int) { x.status = code }

func (x *xmlWriter) Write(b []byte) (int, error) { return x.buf.Write(b) }

const xmlDecl = `<?xml version="1.0" encoding="UTF-8" ?>` + "\n"

// finish writes the buffered answer as XML.
func (x *xmlWriter) finish() {
	x.Header().Set("Content-Type", "text/xml; charset=UTF-8")
	if x.status != 0 {
		x.ResponseWriter.WriteHeader(x.status)
	}
	if x.buf.Len() == 0 {
		return
	}
	out, err := jsonToXML(x.buf.Bytes(), x.root)
	if err != nil {
		out = []byte(xmlDecl + "<result><status>False</status>\n<error>internal error</error>\n</result>\n\n")
	}
	_, _ = x.ResponseWriter.Write(out)
}

type xnode struct {
	key      string
	scalar   string
	kids     []*xnode
	isObject bool
	isList   bool
}

func parseNode(dec *json.Decoder, key string) (*xnode, error) {
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	n := &xnode{key: key}
	switch v := tok.(type) {
	case json.Delim:
		if v == '{' {
			n.isObject = true
			for dec.More() {
				kt, err := dec.Token()
				if err != nil {
					return nil, err
				}
				k, _ := kt.(string)
				c, err := parseNode(dec, k)
				if err != nil {
					return nil, err
				}
				n.kids = append(n.kids, c)
			}
		} else {
			n.isList = true
			for dec.More() {
				c, err := parseNode(dec, "")
				if err != nil {
					return nil, err
				}
				n.kids = append(n.kids, c)
			}
		}
		if _, err := dec.Token(); err != nil { // the closing delimiter
			return nil, err
		}
	case string:
		n.scalar = v
	case json.Number:
		n.scalar = v.String()
	case bool:
		n.scalar = map[bool]string{true: "True", false: "False"}[v]
	}
	return n, nil
}

var singulars = map[string]string{
	"categories": "category", "servers": "server", "rss": "feed", "indexers": "indexer",
	"scripts": "script", "warnings": "warning", "files": "file", "jobs": "job",
}

// itemName names a list item: the singular of the list's name when SABnzbd
// has one, else slot, list or item by what the item is.
func itemName(list string, n *xnode) string {
	if s, ok := singulars[list]; ok {
		return s
	}
	switch {
	case n.isObject:
		return "slot"
	case n.isList:
		return "list"
	}
	return "item"
}

func validName(s string) bool {
	if s == "" || strings.HasPrefix(strings.ToLower(s), "xml") {
		return false
	}
	for i, r := range s {
		switch {
		case r == '_' || unicode.IsLetter(r):
		case i > 0 && (unicode.IsDigit(r) || r == '-' || r == '.'):
		default:
			return false
		}
	}
	return true
}

var xmlEscaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")

// render writes n as an element called name; keyed is the original JSON key
// when it was not a valid element name.
func render(b *bytes.Buffer, n *xnode, name, keyed string) {
	b.WriteByte('<')
	b.WriteString(name)
	if keyed != "" {
		b.WriteString(` name="`)
		b.WriteString(xmlEscaper.Replace(strings.ReplaceAll(keyed, `"`, "&quot;")))
		b.WriteByte('"')
	}
	b.WriteByte('>')
	switch {
	case n.isList:
		for _, c := range n.kids {
			render(b, c, itemName(name, c), "")
		}
	case n.isObject:
		for _, c := range n.kids {
			if validName(c.key) {
				render(b, c, c.key, "")
			} else {
				render(b, c, "item", c.key)
			}
		}
	default:
		b.WriteString(xmlEscaper.Replace(n.scalar))
	}
	b.WriteString("</" + name + ">\n")
}

// jsonToXML renders a JSON answer as the XML document described above. root,
// when set, names the key whose plain value is the document's root element.
func jsonToXML(js []byte, root string) ([]byte, error) {
	dec := json.NewDecoder(bytes.NewReader(js))
	dec.UseNumber()
	n, err := parseNode(dec, "")
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, err
	}
	if n == nil {
		return nil, errors.New("empty answer")
	}
	name := "result"
	if n.isObject && len(n.kids) == 1 && validName(n.kids[0].key) {
		if k := n.kids[0]; k.isObject || k.isList || k.key == root {
			name, n = k.key, k
		}
	}
	var b bytes.Buffer
	b.WriteString(xmlDecl)
	render(&b, n, name, "")
	b.WriteByte('\n')
	return b.Bytes(), nil
}
