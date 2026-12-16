// Command docmap checks that a change to behaviour comes with a change to the docs that
// describe it. docs/doc-map.yml maps code paths to doc pages; for every rule a change
// touches, one of its pages must be part of the same change, unless the pull request body
// carries a line `Docs: none — <reason>`.
//
//	go run ./scripts/docmap --base origin/main                  changes since the merge base
//	go run ./scripts/docmap --base v0.10.0                      the release check: since the last tag
//	go run ./scripts/docmap --base origin/main --body-file f    with the pull request body
//
// The body is also read from the PR_BODY environment variable. Exit status 1 means a page is missing.
package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func main() {
	base := flag.String("base", "origin/main", "git ref to compare with (merge base)")
	head := flag.String("head", "HEAD", "git ref of the change")
	mapFile := flag.String("map", "docs/doc-map.yml", "the doc map")
	bodyFile := flag.String("body-file", "", "file with the pull request body (default: $PR_BODY)")
	flag.Parse()
	if err := run(*base, *head, *mapFile, *bodyFile); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(base, head, mapFile, bodyFile string) error {
	data, err := os.ReadFile(mapFile) //nolint:gosec // repository file
	if err != nil {
		return err
	}
	m, err := Load(data)
	if err != nil {
		return err
	}
	body := os.Getenv("PR_BODY")
	if bodyFile != "" {
		b, err := os.ReadFile(bodyFile) //nolint:gosec // given on the command line
		if err != nil {
			return err
		}
		body = string(b)
	}
	out, err := exec.Command("git", "diff", "--name-only", base+"..."+head).Output() //nolint:gosec // refs from the command line
	if err != nil {
		return fmt.Errorf("git diff %s...%s: %w", base, head, err)
	}
	changed := strings.Fields(string(out))
	needs := m.Check(changed)
	missing := 0
	for _, n := range needs {
		if n.Satisfied {
			fmt.Printf("ok       %s: %s changed\n", n.Rule, n.ChangedDoc)
			continue
		}
		missing++
		fmt.Printf("MISSING  %s: %d changed file(s), e.g. %s\n", n.Rule, len(n.Files), n.Files[0])
		fmt.Printf("         update one of: %s\n", strings.Join(n.Docs, ", "))
	}
	if len(needs) == 0 {
		fmt.Println("no changed file is described by a doc page (tests and the changelog are exempt)")
	}
	if missing == 0 {
		return nil
	}
	if reason, ok := Waiver(body); ok {
		fmt.Printf("waived: Docs: none — %s\n", reason)
		return nil
	}
	return fmt.Errorf("%d area(s) changed without their docs: update a page listed above in the same change, "+
		"or add a line `Docs: none — <reason>` to the pull request body", missing)
}
