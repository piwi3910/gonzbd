package job

import "strings"

// SplitNamePassword applies the SABnzbd convention for passwords in names: a
// name ending in "{{password}}" carries the archive password. It returns the
// name without the braces and the password; a name without the convention is
// returned unchanged with an empty password.
func SplitNamePassword(name string) (clean, password string) {
	t := strings.TrimRight(name, " \t")
	if !strings.HasSuffix(t, "}}") {
		return name, ""
	}
	i := strings.LastIndex(t, "{{")
	if i < 0 {
		return name, ""
	}
	pw := t[i+2 : len(t)-2]
	if pw == "" {
		return name, ""
	}
	return strings.TrimRight(t[:i], " \t"), pw
}
