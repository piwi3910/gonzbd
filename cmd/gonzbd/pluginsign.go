package main

import (
	"archive/zip"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/piwi3910/gonzbd/internal/plugins"
)

const pluginUsage = `usage: gonzbd plugin <command>

commands:
  keygen -out <file>                         make a signing key; prints the public key to trust
  pack   -o <package.zip> <plugin folder>    pack a plugin folder into a .zip package
  sign   -key <file> <package> [-o <sig>]    sign a package: writes <package>.sig (ed25519 over its SHA-256)
  verify -pub <public key> <package> [-sig <file>]
                                             check a package against a signature file

The signing key is read from -key, or from GONZBD_PLUGIN_SIGNING_KEY (the
file's content), so a CI job can keep it in a secret.
`

// pluginCmd is the "gonzbd plugin" tool for plugin authors: it makes keys, packs a
// plugin folder and signs and verifies packages. It does not touch a running gonzbd.
func pluginCmd(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, pluginUsage)
		return 2
	}
	cmd, rest := args[0], args[1:]
	var err error
	switch cmd {
	case "keygen":
		err = pluginKeygen(rest, stdout)
	case "pack":
		err = pluginPack(rest, stdout)
	case "sign":
		err = pluginSign(rest, stdout)
	case "verify":
		err = pluginVerify(rest, stdout)
	default:
		fmt.Fprintf(stderr, "gonzbd plugin: unknown command %q\n\n%s", cmd, pluginUsage)
		return 2
	}
	if err != nil {
		fmt.Fprintf(stderr, "gonzbd plugin %s: %v\n", cmd, err)
		return 1
	}
	return 0
}

func pluginKeygen(args []string, stdout io.Writer) error {
	flags := flag.NewFlagSet("keygen", flag.ContinueOnError)
	out := flags.String("out", "", "file to write the private key to (mode 0600; must not exist)")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *out == "" {
		return errors.New("-out is required")
	}
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(*out, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600) //nolint:gosec // the author's chosen path
	if err != nil {
		return err
	}
	_, err = f.WriteString(base64.StdEncoding.EncodeToString(priv) + "\n")
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	fmt.Fprintf(stdout, "private key: %s (keep it secret)\npublic key:  %s\nkey id:      %s\n", *out, base64.StdEncoding.EncodeToString(pub), plugins.KeyID(pub))
	return nil
}

func loadSigningKey(path string) (ed25519.PrivateKey, error) {
	var raw string
	switch {
	case path != "":
		b, err := os.ReadFile(path) //nolint:gosec // the author's chosen path
		if err != nil {
			return nil, err
		}
		raw = string(b)
	case os.Getenv("GONZBD_PLUGIN_SIGNING_KEY") != "":
		raw = os.Getenv("GONZBD_PLUGIN_SIGNING_KEY")
	default:
		return nil, errors.New("give -key <file> or set GONZBD_PLUGIN_SIGNING_KEY")
	}
	b, err := base64.StdEncoding.DecodeString(strings.TrimSpace(raw))
	if err != nil || len(b) != ed25519.PrivateKeySize {
		return nil, errors.New("the signing key is not a key made by `gonzbd plugin keygen`")
	}
	return ed25519.PrivateKey(b), nil
}

func fileDigest(path string) (string, error) {
	f, err := os.Open(path) //nolint:gosec // the author's package
	if err != nil {
		return "", err
	}
	defer func() { _ = f.Close() }()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func pluginSign(args []string, stdout io.Writer) error {
	flags := flag.NewFlagSet("sign", flag.ContinueOnError)
	keyFile := flags.String("key", "", "the private key file")
	out := flags.String("o", "", "signature file (default <package>.sig)")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 1 {
		return errors.New("give the package to sign")
	}
	pkg := flags.Arg(0)
	priv, err := loadSigningKey(*keyFile)
	if err != nil {
		return err
	}
	sum, err := fileDigest(pkg)
	if err != nil {
		return err
	}
	doc := plugins.Sign(priv, sum)
	b, _ := json.MarshalIndent(doc, "", "  ")
	dest := *out
	if dest == "" {
		dest = pkg + ".sig"
	}
	if err := os.WriteFile(dest, append(b, '\n'), 0o644); err != nil { //nolint:gosec // a signature is public
		return err
	}
	fmt.Fprintf(stdout, "sha256:    %s\nkey id:    %s\nsignature: %s\nwrote %s\n", sum, doc.KeyID, doc.Signature, dest)
	return nil
}

func pluginVerify(args []string, stdout io.Writer) error {
	flags := flag.NewFlagSet("verify", flag.ContinueOnError)
	pubS := flags.String("pub", "", "the public key (base64)")
	sigFile := flags.String("sig", "", "signature file (default <package>.sig)")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 1 || *pubS == "" {
		return errors.New("give -pub <public key> and the package")
	}
	pub, err := plugins.ParsePublicKey(*pubS)
	if err != nil {
		return err
	}
	pkg := flags.Arg(0)
	sf := *sigFile
	if sf == "" {
		sf = pkg + ".sig"
	}
	sb, err := os.ReadFile(sf) //nolint:gosec // the author's file
	if err != nil {
		return err
	}
	doc, err := plugins.ParseSignature(sb)
	if err != nil {
		return err
	}
	sum, err := fileDigest(pkg)
	if err != nil {
		return err
	}
	raw, err := base64.StdEncoding.DecodeString(doc.Signature)
	if err != nil || len(raw) != ed25519.SignatureSize || !strings.EqualFold(doc.SHA256, sum) || !ed25519.Verify(pub, plugins.SignedMessage(sum), raw) {
		return errors.New("the signature does not match the package and key")
	}
	fmt.Fprintf(stdout, "ok: %s is signed by key %s\n", filepath.Base(pkg), plugins.KeyID(pub))
	return nil
}

func pluginPack(args []string, stdout io.Writer) error {
	flags := flag.NewFlagSet("pack", flag.ContinueOnError)
	out := flags.String("o", "", "the package to write (.zip)")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 1 || *out == "" {
		return errors.New("give -o <package.zip> and the plugin folder")
	}
	root := flags.Arg(0)
	mb, err := os.ReadFile(filepath.Join(root, plugins.ManifestFile)) //nolint:gosec // the author's plugin folder
	if err != nil {
		return err
	}
	if _, err := plugins.ParseManifest(mb); err != nil {
		return err
	}
	f, err := os.OpenFile(*out, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644) //nolint:gosec // the author's chosen path
	if err != nil {
		return err
	}
	zw := zip.NewWriter(f)
	n := 0
	err = filepath.WalkDir(root, func(p string, d fs.DirEntry, werr error) error {
		if werr != nil {
			return werr
		}
		if d.IsDir() {
			return nil
		}
		if !d.Type().IsRegular() {
			return fmt.Errorf("%s is a link or special file: a package holds plain files", p)
		}
		rel, rerr := filepath.Rel(root, p)
		if rerr != nil {
			return rerr
		}
		w, cerr := zw.Create(filepath.ToSlash(rel))
		if cerr != nil {
			return cerr
		}
		in, oerr := os.Open(p) //nolint:gosec // the author's plugin folder
		if oerr != nil {
			return oerr
		}
		_, cerr = io.Copy(w, in)
		_ = in.Close()
		n++
		return cerr
	})
	if err == nil {
		err = zw.Close()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		_ = os.Remove(*out)
		return err
	}
	sum, _ := fileDigest(*out)
	fmt.Fprintf(stdout, "packed %d files into %s\nsha256: %s\n", n, *out, sum)
	return nil
}
