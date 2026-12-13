package notify

import (
	"encoding/json"
	"net/url"
	"strconv"
)

// withQuery appends the fields of payload to the query of rawURL for a
// webhook that uses GET, keeping the parameters the URL already has. A JSON
// object is flattened to dotted names (event, job.name, job.bytes); empty
// values and nulls are left out, and a payload that is not a JSON object
// (a custom template) travels whole as "payload".
func withQuery(rawURL string, payload []byte) (string, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return "", err
	}
	q := u.Query()
	var v any
	if json.Unmarshal(payload, &v) != nil {
		v = nil
	}
	if obj, ok := v.(map[string]any); ok {
		flatten(q, "", obj)
	} else if len(payload) > 0 {
		q.Set("payload", string(payload))
	}
	u.RawQuery = q.Encode()
	return u.String(), nil
}

func flatten(q url.Values, prefix string, obj map[string]any) {
	for k, v := range obj {
		name := prefix + k
		switch x := v.(type) {
		case nil:
		case map[string]any:
			flatten(q, name+".", x)
		case string:
			if x != "" {
				q.Set(name, x)
			}
		case float64:
			q.Set(name, strconv.FormatFloat(x, 'f', -1, 64))
		case bool:
			q.Set(name, strconv.FormatBool(x))
		default: // an array
			b, _ := json.Marshal(x)
			q.Set(name, string(b))
		}
	}
}
