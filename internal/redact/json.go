package redact

import (
	"slices"
	"strings"
)

// SensitiveField reports whether a JSON field name holds a secret. It is SensitiveKey without
// the bare names ("key", "session", "auth", ...): a structure the program builds itself uses
// "key" for a harmless identifier, and the value scan of JSON catches a secret by what it is,
// not by what its field is called.
func SensitiveField(name string) bool {
	k := strings.ToLower(strings.TrimSpace(name))
	if k == "" {
		return false
	}
	for _, w := range secretWords {
		if strings.Contains(k, w) {
			return true
		}
	}
	return false
}

// MinSecretLen is the shortest literal secret JSON replaces. A shorter value would corrupt
// unrelated text and is no secret worth the name.
const MinSecretLen = 4

// JSON returns a copy of v, a value decoded from JSON (maps, slices, strings, numbers,
// booleans, nil), with credentials removed:
//
//   - a string under a field whose name holds a secret ("password", "api_key", ...) is masked,
//     and so is a whole object or array under such a field; numbers and booleans stay;
//   - every other string goes through String (URL user info, secret query parameters,
//     "key=value" secrets, bearer tokens), and URLs through URL;
//   - every occurrence of a literal in secrets (a server password, a key, an NZB password) is
//     replaced, wherever it appears in a string or a field name.
func JSON(v any, secrets []string) any {
	return scrub(v, newLiterals(secrets))
}

type literals struct{ r *strings.Replacer }

func newLiterals(secrets []string) literals {
	var list []string
	for _, s := range secrets {
		if len(s) >= MinSecretLen {
			list = append(list, s)
		}
	}
	if len(list) == 0 {
		return literals{}
	}
	// Longest first: strings.Replacer tries its pairs in argument order, so a secret that is
	// part of a longer one cannot leave the rest of the longer one behind.
	slices.SortFunc(list, func(a, b string) int { return len(b) - len(a) })
	list = slices.Compact(list)
	pairs := make([]string, 0, 2*len(list))
	for _, s := range list {
		pairs = append(pairs, s, Mask)
	}
	return literals{r: strings.NewReplacer(pairs...)}
}

func (l literals) apply(s string) string {
	if l.r == nil || s == "" {
		return s
	}
	return l.r.Replace(s)
}

func scrub(v any, lit literals) any {
	switch x := v.(type) {
	case string:
		return scrubString(x, lit)
	case []any:
		out := make([]any, len(x))
		for i, e := range x {
			out[i] = scrub(e, lit)
		}
		return out
	case map[string]any:
		out := make(map[string]any, len(x))
		for k, e := range x {
			name := lit.apply(String(k))
			if SensitiveField(k) && secretShaped(e) {
				out[name] = Mask
				continue
			}
			out[name] = scrub(e, lit)
		}
		return out
	}
	return v
}

// secretShaped reports whether a value under a secret field has something to hide: a
// non-empty string, or any object or array.
func secretShaped(v any) bool {
	switch x := v.(type) {
	case string:
		return x != ""
	case []any, map[string]any:
		return true
	}
	return false
}

func scrubString(s string, lit literals) string {
	if s == "" {
		return s
	}
	if strings.Contains(s, "://") && !strings.ContainsAny(s, " \t\r\n") {
		s = URL(s)
	}
	return lit.apply(String(s))
}
