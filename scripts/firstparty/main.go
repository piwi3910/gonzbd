// Command firstparty builds gonzbd's first-party plugins into packages and keeps their
// catalogue (plugins/catalogue.json) in step. It is run by `make plugins` and by
// scripts/sign-first-party.sh:
//
//	go run ./scripts/firstparty build                      packs plugins/<id>/ into plugins/dist/<id>-<version>.zip
//	go run ./scripts/firstparty sigs                       copies plugins/dist/*.sig into the catalogue
//
// A package is reproducible: the files are the manifest, the entry, the interface folder
// and the SDK's page-side script, packed in sorted order with no timestamps by
// plugins.Pack (the code of `gonzbd plugin pack`), and a WebAssembly entry is built with -trimpath, no VCS stamp and no build id, so its bytes do not depend on the commit.
// The same sources and the same Go version give the same bytes, so the SHA-256 in the
// catalogue, and the signature over it, stay valid.
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/piwi3910/gonzbd/internal/plugins"
)

const (
	pluginsDir    = "plugins"
	distDir       = "plugins/dist"
	catalogueFile = "plugins/catalogue.json"
	pageScript    = "sdk/examples/js-hello/ui/gonzbd-ui.js"
	homepage      = "https://piwi3910.github.io/gonzbd/plugins/"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: firstparty build | sigs")
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "build":
		err = build()
	case "sigs":
		err = sigs()
	default:
		err = fmt.Errorf("unknown command %q", os.Args[1])
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "firstparty:", err)
		os.Exit(1)
	}
}

// sources lists the plugin folders: the ones under plugins/ that have a manifest.
func sources() ([]string, error) {
	entries, err := os.ReadDir(pluginsDir)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range entries {
		if e.IsDir() && e.Name() != "dist" {
			if _, err := os.Stat(filepath.Join(pluginsDir, e.Name(), plugins.ManifestFile)); err == nil {
				out = append(out, filepath.Join(pluginsDir, e.Name()))
			}
		}
	}
	slices.Sort(out)
	return out, nil
}

func readCatalogue() plugins.Catalogue {
	c := plugins.Catalogue{Format: plugins.CatalogueFormat, Version: 1, Name: "gonzbd first-party plugins"}
	if b, err := os.ReadFile(catalogueFile); err == nil {
		_ = json.Unmarshal(b, &c)
	}
	return c
}

func writeCatalogue(c plugins.Catalogue) error {
	slices.SortFunc(c.Plugins, func(a, b plugins.CatalogueEntry) int { return strings.Compare(a.ID, b.ID) })
	for i := range c.Plugins {
		slices.SortFunc(c.Plugins[i].Versions, func(a, b plugins.CatalogueVersion) int { return strings.Compare(a.Version, b.Version) })
	}
	b, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(catalogueFile, append(collapseArrays(b), '\n'), 0o644) //nolint:gosec // a public file
}

var stringArray = regexp.MustCompile(`\[\n\s*("[^"\n]*"(?:,\n\s*"[^"\n]*")*)\n\s*\]`)

// collapseArrays puts an array of short strings on the line of its key, as prettier formats it, so
// that the catalogue is the same bytes whether it was written by this tool or formatted.
func collapseArrays(b []byte) []byte {
	return []byte(stringArray.ReplaceAllStringFunc(string(b), func(m string) string {
		inner := stringArray.FindStringSubmatch(m)[1]
		return "[" + strings.Join(strings.Fields(strings.ReplaceAll(inner, ",\n", ", ")), " ") + "]"
	}))
}

func digest(path string) (string, int64, error) {
	f, err := os.Open(path) //nolint:gosec // a package this tool made
	if err != nil {
		return "", 0, err
	}
	defer func() { _ = f.Close() }()
	h := sha256.New()
	n, err := io.Copy(h, f)
	return hex.EncodeToString(h.Sum(nil)), n, err
}

func build() error {
	srcs, err := sources()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(distDir, 0o755); err != nil { //nolint:gosec // a public folder
		return err
	}
	cat := readCatalogue()
	for _, dir := range srcs {
		m, err := plugins.LoadManifest(dir)
		if err != nil {
			return fmt.Errorf("%s: %w", dir, err)
		}
		pkg := filepath.Join(distDir, m.ID+"-"+m.Version+".zip")
		if err := pack(dir, m, pkg); err != nil {
			return fmt.Errorf("%s: %w", dir, err)
		}
		sum, size, err := digest(pkg)
		if err != nil {
			return err
		}
		fmt.Printf("%s  %d bytes  %s\n", sum, size, pkg)
		v := plugins.CatalogueVersion{
			Version: m.Version, URL: "dist/" + filepath.Base(pkg), SHA256: sum, Size: size, MinGonzbd: m.MinGonzbd,
			Capabilities: m.Capabilities, Hosts: m.Hosts,
		}
		cat = upsert(cat, m, v)
	}
	return writeCatalogue(cat)
}

// upsert puts version v of plugin m in the catalogue. A signature is kept only for the same package.
func upsert(c plugins.Catalogue, m plugins.Manifest, v plugins.CatalogueVersion) plugins.Catalogue {
	for i := range c.Plugins {
		e := &c.Plugins[i]
		if e.ID != m.ID {
			continue
		}
		e.Name, e.Description, e.Kind, e.Homepage = m.Name, m.Description, m.Kind, homepage+m.ID+"/"
		for j := range e.Versions {
			if e.Versions[j].Version == v.Version {
				if e.Versions[j].SHA256 == v.SHA256 {
					v.Signature, v.KeyID = e.Versions[j].Signature, e.Versions[j].KeyID
				}
				e.Versions[j] = v
				return c
			}
		}
		e.Versions = append(e.Versions, v)
		return c
	}
	c.Plugins = append(c.Plugins, plugins.CatalogueEntry{
		ID: m.ID, Name: m.Name, Description: m.Description, Kind: m.Kind, Homepage: homepage + m.ID + "/",
		Versions: []plugins.CatalogueVersion{v},
	})
	return c
}

// pack stages the plugin's files and packs them.
func pack(dir string, m plugins.Manifest, out string) error {
	stage, err := os.MkdirTemp("", "firstparty-"+m.ID+"-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(stage) }()
	if err := copyFile(filepath.Join(dir, plugins.ManifestFile), filepath.Join(stage, plugins.ManifestFile)); err != nil {
		return err
	}
	switch m.Kind {
	case plugins.KindJS:
		if err := copyFile(filepath.Join(dir, m.Entry), filepath.Join(stage, m.Entry)); err != nil {
			return err
		}
	case plugins.KindWasm:
		cmd := exec.Command("go", "build", "-trimpath", "-buildvcs=false", "-ldflags", "-s -w -buildid=", "-o", filepath.Join(stage, m.Entry), "./"+filepath.ToSlash(dir)) //nolint:gosec // the plugin folders of this repository
		cmd.Env = append(os.Environ(), "GOOS=wasip1", "GOARCH=wasm", "CGO_ENABLED=0")
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("building %s: %w", m.Entry, err)
		}
	}
	if m.UI != nil {
		ui := m.UI.Dir
		if ui == "" {
			ui = "ui"
		}
		if err := copyTree(filepath.Join(dir, ui), filepath.Join(stage, ui)); err != nil {
			return err
		}
		script := filepath.Join(stage, ui, "gonzbd-ui.js")
		if _, err := os.Stat(script); errors.Is(err, os.ErrNotExist) {
			if err := copyFile(pageScript, script); err != nil {
				return err
			}
		}
	}
	_ = os.Remove(out)
	_, err = plugins.Pack(stage, out)
	return err
}

func copyTree(from, to string) error {
	return filepath.WalkDir(from, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(from, p)
		if err != nil {
			return err
		}
		return copyFile(p, filepath.Join(to, rel))
	})
}

func copyFile(from, to string) error {
	b, err := os.ReadFile(from) //nolint:gosec // a file of this repository
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(to), 0o750); err != nil {
		return err
	}
	return os.WriteFile(to, b, 0o600) //nolint:gosec // a path inside this tool's own staging folder
}

// sigs reads plugins/dist/<id>-<version>.sig for each catalogue version and puts the
// signature in the catalogue. A signature for another package is an error.
func sigs() error {
	cat := readCatalogue()
	n := 0
	for i := range cat.Plugins {
		for j := range cat.Plugins[i].Versions {
			v := &cat.Plugins[i].Versions[j]
			sf := filepath.Join(distDir, cat.Plugins[i].ID+"-"+v.Version+".sig")
			b, err := os.ReadFile(sf) //nolint:gosec // a file of this repository
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			if err != nil {
				return err
			}
			doc, err := plugins.ParseSignature(b)
			if err != nil {
				return fmt.Errorf("%s: %w", sf, err)
			}
			if !strings.EqualFold(doc.SHA256, v.SHA256) {
				return fmt.Errorf("%s signs a different package than the catalogue lists (%s, not %s): sign again", sf, doc.SHA256, v.SHA256)
			}
			v.Signature, v.KeyID = doc.Signature, doc.KeyID
			n++
		}
	}
	fmt.Printf("%d signatures in %s\n", n, catalogueFile)
	return writeCatalogue(cat)
}
