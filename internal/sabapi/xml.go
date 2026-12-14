package sabapi

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"errors"
	"io"
	"net/http"
	"strings"
	"unicode"
)

// output=xml (GONZBD-185). Every mode builds its answer as JSON; when the
// request asks for XML the answer is rendered from that JSON, so the two
// carry the same data. The rules, which follow SABnzbd's XML output:
//
//   - The document starts with an XML declaration. Its root is the answer's
//     only key when that holds an object or a list (<queue>, <history>,
//     <warnings>, ...), and <result> otherwise.
//   - An object is a list of elements named by its keys, in the JSON order.
//   - A list is repeated child elements named in the singular
//     (<slots><slot>..</slot></slots>, <nzo_ids><nzo_id>..</nzo_id></nzo_ids>).
//   - Booleans read True and False, as SABnzbd prints them; null is empty.
//   - A key that is not an XML name (a date such as 2017-01-28) becomes
//     <item name="2017-01-28">.

// xmlWriter holds the JSON a handler writes and renders it as XML.
type xmlWriter struct {
	http.ResponseWriter
	buf    bytes.Buffer
	status int
}

func (x *xmlWriter) WriteHeader(code int) { x.status = code }

func (x *xmlWriter) Write(b []byte) (int, error) { return x.buf.Write(b) }

// finish writes the buffered answer as XML.
func (x *xmlWriter) finish() {
	x.Header().Set("Content-Type", "text/xml; charset=UTF-8")
	if x.status != 0 {
		x.ResponseWriter.WriteHeader(x.status)
	}
	if x.buf.Len() == 0 {
		return
	}
	out, err := jsonToXML(x.buf.Bytes())
	if err != nil {
		out = []byte(xml.Header + "<result><status>False</status><error>internal error</error></result>\n")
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

var singulars = map[string]string{"categories": "category", "warnings": "warning", "servers": "server", "sorters": "sorter"}

func singular(name string) string {
	if s, ok := singulars[name]; ok {
		return s
	}
	switch {
	case strings.HasSuffix(name, "ies") && len(name) > 3:
		return name[:len(name)-3] + "y"
	case strings.HasSuffix(name, "s") && len(name) > 1:
		return name[:len(name)-1]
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

func writeText(b *bytes.Buffer, s string) { _ = xml.EscapeText(b, []byte(s)) }

// render writes n as an element called name. keyed is the original JSON key
// when it was not a valid element name.
func render(b *bytes.Buffer, n *xnode, name, keyed string) {
	b.WriteByte('<')
	b.WriteString(name)
	if keyed != "" {
		b.WriteString(` name="`)
		writeText(b, keyed)
		b.WriteByte('"')
	}
	b.WriteByte('>')
	renderBody(b, n, name)
	b.WriteString("</" + name + ">\n")
}

func renderBody(b *bytes.Buffer, n *xnode, name string) {
	switch {
	case n.isList:
		b.WriteByte('\n')
		item := singular(name)
		for _, c := range n.kids {
			render(b, c, item, "")
		}
	case n.isObject:
		b.WriteByte('\n')
		for _, c := range n.kids {
			if validName(c.key) {
				render(b, c, c.key, "")
			} else {
				render(b, c, "item", c.key)
			}
		}
	default:
		writeText(b, n.scalar)
	}
}

// jsonToXML renders a JSON answer as the XML document described above.
func jsonToXML(js []byte) ([]byte, error) {
	dec := json.NewDecoder(bytes.NewReader(js))
	dec.UseNumber()
	root, err := parseNode(dec, "")
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, err
	}
	if root == nil {
		return nil, errors.New("empty answer")
	}
	var b bytes.Buffer
	b.WriteString(xml.Header)
	name := "result"
	if root.isObject && len(root.kids) == 1 && (root.kids[0].isObject || root.kids[0].isList) && validName(root.kids[0].key) {
		name, root = root.kids[0].key, root.kids[0]
	}
	render(&b, root, name, "")
	return b.Bytes(), nil
}
