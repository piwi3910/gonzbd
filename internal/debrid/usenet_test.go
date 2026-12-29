package debrid_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/piwi3910/gonzo/internal/debrid"
	"github.com/piwi3910/gonzo/internal/debrid/debridtest"
)

// TestTorboxUsenetClient: the NZB goes to TorBox's Usenet endpoint with its name and no post-processing,
// the item is polled through its states, a file gets an address that serves its bytes, the item is
// deleted, a refusal carries TorBox's code and text without the token, and only TorBox has the downloader.
func TestTorboxUsenetClient(t *testing.T) {
	acc, _ := openAccounts(t)
	fake := debridtest.New(t, debrid.TorBox)
	fake.Files["a.bin"] = []byte("0123456789")
	m := managerFor(t, acc, fake)
	ctx := context.Background()
	a, err := acc.Create(ctx, debrid.Account{Name: "tb", Service: debrid.TorBox, Token: debridtest.Token})
	if err != nil {
		t.Fatal(err)
	}
	cl, err := m.Usenet(ctx, a.ID)
	if err != nil {
		t.Fatal(err)
	}
	id, err := cl.UsenetAdd(ctx, []byte("<nzb/>"), "My Release")
	if err != nil || id == "" {
		t.Fatalf("add: %q %v", id, err)
	}
	added := fake.UsenetAdded()
	if len(added) != 1 || added[0].Name != "My Release" || string(added[0].NZB) != "<nzb/>" || added[0].Fields["post_processing"] != "0" {
		t.Fatalf("TorBox received %+v", added)
	}
	var seen []debrid.State
	var st debrid.Status
	for i := 0; i < 8 && st.State != debrid.StateReady; i++ {
		if st, err = cl.UsenetStatus(ctx, id); err != nil {
			t.Fatal(err)
		}
		seen = append(seen, st.State)
	}
	if st.State != debrid.StateReady || len(st.Files) != 1 || seen[0] != debrid.StateQueued {
		t.Fatalf("states %v, status %+v", seen, st)
	}
	addr, err := cl.UsenetResolve(ctx, id, st.Files[0])
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.Get(addr) //nolint:gosec,noctx // the fake's own address
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if string(body) != "0123456789" {
		t.Errorf("served %q", body)
	}
	if err := cl.UsenetDelete(ctx, id); err != nil {
		t.Fatal(err)
	}
	if _, deleted := fake.Snapshot(); len(deleted) != 1 || deleted[0] != id {
		t.Errorf("deleted %v, want [%s]", deleted, id)
	}

	fake.FailUsenet(&debridtest.UsenetFailure{Status: 403, Code: "PLAN_RESTRICTED_FEATURE", Detail: "User is not allowed to use usenet downloads. Please upgrade your plan."})
	_, err = cl.UsenetAdd(ctx, []byte("<nzb/>"), "x")
	var ae *debrid.APIError
	if !errors.As(err, &ae) || ae.Code != "PLAN_RESTRICTED_FEATURE" || !strings.Contains(err.Error(), "upgrade your plan") || strings.Contains(err.Error(), debridtest.Token) {
		t.Errorf("error %v", err)
	}
	if errors.Is(err, debrid.ErrAuth) {
		t.Error("a plan restriction is not a refused token")
	}

	rd, err := acc.Create(ctx, debrid.Account{Name: "rd", Service: debrid.RealDebrid, Token: debridtest.Token})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := m.Usenet(ctx, rd.ID); !errors.Is(err, debrid.ErrNoUsenet) {
		t.Errorf("a Real-Debrid account has no Usenet downloader: %v", err)
	}
}
