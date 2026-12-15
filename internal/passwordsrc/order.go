package passwordsrc

import "sort"

// Order returns the passwords to try on an encrypted archive, in the order
// they are tried: the job's own (its submission, name and NZB meta), then the
// hand-kept list, then each subscribed list in the order of the sources.
// Within the hand-kept list and within each subscribed list a password that
// opened an archive before comes first, the one that opened most archives
// before the others; the rest keep the order of their list. A password
// already placed is not tried again.
func Order(opened map[string]int, own, hand []string, lists ...[]string) []string {
	out := make([]string, 0, len(own)+len(hand))
	seen := map[string]bool{}
	add := func(list []string, byOpened bool) {
		if byOpened && len(opened) > 0 {
			list = successFirst(opened, list)
		}
		for _, p := range list {
			if p == "" || seen[p] {
				continue
			}
			seen[p] = true
			out = append(out, p)
		}
	}
	add(own, false)
	add(hand, true)
	for _, l := range lists {
		add(l, true)
	}
	return out
}

// successFirst returns list with the passwords that opened an archive before
// moved to the front, most openings first; a stable sort keeps the rest in
// the order of the list.
func successFirst(opened map[string]int, list []string) []string {
	out := append([]string(nil), list...)
	sort.SliceStable(out, func(i, j int) bool { return opened[out[i]] > opened[out[j]] })
	return out
}
