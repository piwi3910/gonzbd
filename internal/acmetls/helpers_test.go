package acmetls_test

import (
	"errors"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/piwi3910/gonzo/internal/redact"
)

func discardLogger() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

// logger logs through the same redaction the application uses, into r.logs.
func (r *rig) logger() *slog.Logger {
	return slog.New(redact.NewHandler(&r.logs, "json", slog.LevelDebug))
}

func errorsAs[T any](err error, target *T) bool { return errors.As(err, target) }

// readTree is the text of every file under dir, for a search for what must not be written.
func readTree(t *testing.T, dir string) string {
	t.Helper()
	var b strings.Builder
	_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, _ error) error {
		if d.IsDir() {
			return nil
		}
		c, _ := os.ReadFile(p) //nolint:gosec // test files in a temp dir
		b.Write(c)
		return nil
	})
	return b.String()
}
