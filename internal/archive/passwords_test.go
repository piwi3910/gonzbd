package archive

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"
)

// TestPasswords covers the right, wrong and missing password for data- and
// header-encrypted RAR. A wrong or missing password must produce its typed
// error, leave no files behind (the sink writes to temp names and rolls back)
// and never put the password in the error text. It fails if the error mapping
// confuses the three cases, if partial output is left in Dest, or if an error
// echoes the password.
func TestPasswords(t *testing.T) {
	const wrong = "not-the-password-0xBEEF"
	want := expectedTree(t)

	for _, name := range []string{"rar5-enc-data", "rar5-enc-headers", "rar4-enc-data", "rar4-enc-headers"} {
		path := filepath.Join(fixtureDir, name+".rar")
		t.Run(name+"/right", func(t *testing.T) {
			dest := t.TempDir()
			if _, err := Extract(context.Background(), path, Options{Dest: dest, Password: fixturePassword}); err != nil {
				t.Fatal(err)
			}
			assertTree(t, dest, want)
		})
		t.Run(name+"/wrong", func(t *testing.T) {
			dest := t.TempDir()
			res, err := Extract(context.Background(), path, Options{Dest: dest, Password: wrong})
			if !errors.Is(err, ErrWrongPassword) {
				t.Fatalf("error = %v, want ErrWrongPassword", err)
			}
			if errors.Is(err, ErrPasswordRequired) {
				t.Errorf("a wrong password was reported as missing: %v", err)
			}
			if strings.Contains(err.Error(), wrong) || strings.Contains(err.Error(), fixturePassword) {
				t.Errorf("error contains a password: %v", err)
			}
			if len(res.Files) != 0 {
				t.Errorf("Result.Files = %v after a wrong password", res.Files)
			}
			assertEmptyDir(t, dest)
		})
		t.Run(name+"/missing", func(t *testing.T) {
			dest := t.TempDir()
			_, err := Extract(context.Background(), path, Options{Dest: dest})
			if !errors.Is(err, ErrPasswordRequired) {
				t.Fatalf("error = %v, want ErrPasswordRequired", err)
			}
			if errors.Is(err, ErrWrongPassword) {
				t.Errorf("a missing password was reported as wrong: %v", err)
			}
			assertEmptyDir(t, dest)
		})
	}

	// A password given for an archive that is not encrypted is ignored.
	t.Run("unneeded-password", func(t *testing.T) {
		dest := t.TempDir()
		if _, err := Extract(context.Background(), filepath.Join(fixtureDir, "rar5-single.rar"), Options{Dest: dest, Password: wrong}); err != nil {
			t.Fatal(err)
		}
		assertTree(t, dest, want)
	})
}
