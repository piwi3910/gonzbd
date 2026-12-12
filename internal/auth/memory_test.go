package auth

import (
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"fmt"
	"runtime"
	"testing"

	"golang.org/x/crypto/argon2"
)

// legacyHash builds a hash with the pre-GONZBD-117 parameters (m=19456,t=2).
func legacyHash(t *testing.T, pw string) string {
	t.Helper()
	salt := make([]byte, argonSaltLen)
	if _, err := rand.Read(salt); err != nil {
		t.Fatal(err)
	}
	key := argon2.IDKey([]byte(pw), salt, 2, 19456, 1, argonKeyLen)
	return fmt.Sprintf("$argon2id$v=%d$m=19456,t=2,p=1$%s$%s", argon2.Version,
		base64.RawStdEncoding.EncodeToString(salt), base64.RawStdEncoding.EncodeToString(key))
}

func TestNoHashAtStart(t *testing.T) {
	before := argonRuns.Load()
	e := newEnv(t, Options{})
	if got := argonRuns.Load() - before; got != 0 {
		t.Fatalf("%d argon2 computations at start, want 0", got)
	}
	// The timing-equalisation hash is made on first use only, and once.
	h := e.svc.dummyHash()
	if got := argonRuns.Load() - before; got != 1 {
		t.Fatalf("%d argon2 computations after first dummyHash, want 1", got)
	}
	if e.svc.dummyHash() != h || argonRuns.Load()-before != 1 {
		t.Fatal("dummy hash must be computed once")
	}
	if ok, err := verifyPassword(dummyHashPW, h); err != nil || !ok {
		t.Fatalf("dummy hash does not verify: %v %v", ok, err)
	}
}

func TestLegacyHashStillVerifies(t *testing.T) {
	old := legacyHash(t, testPW)
	if ok, err := verifyPassword(testPW, old); err != nil || !ok {
		t.Fatalf("legacy hash verify = %v, %v", ok, err)
	}
	if !needsRehash(old) {
		t.Fatal("legacy hash should need a rehash")
	}
	cur, err := hashPassword(testPW)
	if err != nil {
		t.Fatal(err)
	}
	if needsRehash(cur) {
		t.Fatal("current hash should not need a rehash")
	}

	e := newEnv(t, Options{})
	e.setup()
	setHash := func(h string) {
		t.Helper()
		err := e.st.Tx(t.Context(), func(tx *sql.Tx) error {
			_, err := tx.Exec(`UPDATE auth_users SET password_hash = ?`, h)
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	stored := func() string {
		t.Helper()
		var h string
		if err := e.st.Read().QueryRow(`SELECT password_hash FROM auth_users`).Scan(&h); err != nil {
			t.Fatal(err)
		}
		return h
	}
	login := `{"username":"admin","password":"` + testPW + `"}`

	setHash(old)
	want(t, e.do("POST", "/api/v1/auth/login", `{"username":"admin","password":"wrong-fake-pw-1"}`, withOrigin(sameOrigin)), 401)
	if stored() != old {
		t.Fatal("failed login must not change the hash")
	}
	want(t, e.do("POST", "/api/v1/auth/login", login, withOrigin(sameOrigin)), 200)
	if h := stored(); h == old || needsRehash(h) {
		t.Fatalf("hash not upgraded after login: %.40s", h)
	}
	want(t, e.do("POST", "/api/v1/auth/login", login, withOrigin(sameOrigin)), 200)
}

func TestIdleHeapSmall(t *testing.T) {
	var a, b runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&a)
	e := newEnv(t, Options{})
	runtime.GC()
	runtime.ReadMemStats(&b)
	runtime.KeepAlive(e)
	const limit = 4 << 20
	if b.HeapInuse > a.HeapInuse+limit {
		t.Fatalf("HeapInuse grew %d bytes building the auth service, limit %d", b.HeapInuse-a.HeapInuse, limit)
	}
	if b.HeapAlloc > a.HeapAlloc+limit {
		t.Fatalf("HeapAlloc grew %d bytes, limit %d", b.HeapAlloc-a.HeapAlloc, limit)
	}
}
