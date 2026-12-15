// Package lazyre holds regular expressions that are compiled on first use.
//
// A package-level regexp.MustCompile runs when the program starts, whether or not the feature
// ever runs: about ninety of them across the server cost a few megabytes of compiler garbage
// and well over a megabyte of compiled programs that stay resident in every idle process.
// Declaring them with New moves that cost to the first call. The patterns are constants, so a
// bad one used to panic at start; it now panics at first use, and TestAllCompile in cmd/gonzbd
// compiles every registered one, so the failure is still found by the test suite.
package lazyre

import (
	"regexp"
	"sync"
)

// Regexp is a regexp.Regexp that compiles on first use. Its methods are those of the same name
// on *regexp.Regexp that the server calls; add one here when another is needed.
type Regexp struct {
	src  string
	once sync.Once
	re   *regexp.Regexp
}

var (
	mu  sync.Mutex
	all []*Regexp
)

// New declares a lazily compiled pattern. Like regexp.MustCompile it panics, when the pattern
// is first used, if it does not compile.
func New(pattern string) *Regexp {
	r := &Regexp{src: pattern}
	mu.Lock()
	all = append(all, r)
	mu.Unlock()
	return r
}

// CompileAll compiles every pattern declared so far and returns their number. A test calls it
// so that a pattern that does not compile fails there, not when its feature first runs.
func CompileAll() int {
	mu.Lock()
	list := append([]*Regexp(nil), all...)
	mu.Unlock()
	for _, r := range list {
		r.get()
	}
	return len(list)
}

func (r *Regexp) get() *regexp.Regexp {
	r.once.Do(func() { r.re = regexp.MustCompile(r.src) })
	return r.re
}

// Regexp returns the compiled expression.
func (r *Regexp) Regexp() *regexp.Regexp { return r.get() }

func (r *Regexp) String() string { return r.src }

func (r *Regexp) MatchString(s string) bool { return r.get().MatchString(s) }

func (r *Regexp) Match(b []byte) bool { return r.get().Match(b) }

func (r *Regexp) FindString(s string) string { return r.get().FindString(s) }

func (r *Regexp) FindStringIndex(s string) []int { return r.get().FindStringIndex(s) }

func (r *Regexp) FindStringSubmatch(s string) []string { return r.get().FindStringSubmatch(s) }

func (r *Regexp) FindStringSubmatchIndex(s string) []int {
	return r.get().FindStringSubmatchIndex(s)
}

func (r *Regexp) FindAllString(s string, n int) []string { return r.get().FindAllString(s, n) }

func (r *Regexp) FindAllStringSubmatch(s string, n int) [][]string {
	return r.get().FindAllStringSubmatch(s, n)
}

func (r *Regexp) FindAllStringIndex(s string, n int) [][]int {
	return r.get().FindAllStringIndex(s, n)
}

func (r *Regexp) FindAllStringSubmatchIndex(s string, n int) [][]int {
	return r.get().FindAllStringSubmatchIndex(s, n)
}

func (r *Regexp) ReplaceAllString(src, repl string) string {
	return r.get().ReplaceAllString(src, repl)
}

func (r *Regexp) ReplaceAllLiteralString(src, repl string) string {
	return r.get().ReplaceAllLiteralString(src, repl)
}

func (r *Regexp) ReplaceAllStringFunc(src string, repl func(string) string) string {
	return r.get().ReplaceAllStringFunc(src, repl)
}

func (r *Regexp) Split(s string, n int) []string { return r.get().Split(s, n) }

func (r *Regexp) SubexpNames() []string { return r.get().SubexpNames() }

func (r *Regexp) SubexpIndex(name string) int { return r.get().SubexpIndex(name) }

func (r *Regexp) NumSubexp() int { return r.get().NumSubexp() }
