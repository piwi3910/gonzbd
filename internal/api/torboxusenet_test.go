package api

import (
	"net/http"
	"testing"
)

// TestCategoryTorboxUsenet (GONZBD-296): a category carries the TorBox Usenet route and account; an
// unknown mode, an unknown account and an account of another service are refused; the account of a
// category is kept when a later PUT leaves it out.
// Fails if: a bad mode or account is stored, or a partial update forgets the route.
func TestCategoryTorboxUsenet(t *testing.T) {
	e, _ := debridEnv(t)
	rd := e.createAccount(t, "rd") // a Real-Debrid account: it has no Usenet downloader
	var tb struct{ ID string }
	e.json(t, http.MethodPost, "/api/v1/settings/debrid-accounts", `{"name":"tb","service":"torbox","token":"tb-token"}`, http.StatusCreated, &tb)

	e.json(t, http.MethodPut, "/api/v1/categories/tv", `{"dir":"","torbox_usenet":"sometimes"}`, http.StatusBadRequest, nil)
	e.json(t, http.MethodPut, "/api/v1/categories/tv", `{"dir":"","torbox_usenet":"fallback","torbox_account":"deb_nope"}`, http.StatusBadRequest, nil)
	e.json(t, http.MethodPut, "/api/v1/categories/tv", `{"dir":"","torbox_usenet":"fallback","torbox_account":"`+rd+`"}`, http.StatusBadRequest, nil)

	var got struct {
		Usenet  string `json:"torbox_usenet"`
		Account string `json:"torbox_account"`
	}
	e.json(t, http.MethodPut, "/api/v1/categories/tv", `{"dir":"","torbox_usenet":"fallback","torbox_account":"`+tb.ID+`"}`, http.StatusOK, &got)
	if got.Usenet != "fallback" || got.Account != tb.ID {
		t.Fatalf("stored %+v", got)
	}
	e.json(t, http.MethodPut, "/api/v1/categories/tv", `{"dir":"tv"}`, http.StatusOK, &got)
	if got.Usenet != "fallback" || got.Account != tb.ID {
		t.Errorf("a PUT without the fields forgot them: %+v", got)
	}
	e.json(t, http.MethodPut, "/api/v1/categories/tv", `{"dir":"tv","torbox_usenet":"","torbox_account":""}`, http.StatusOK, &got)
	if got.Usenet != "" || got.Account != "" {
		t.Errorf("not cleared: %+v", got)
	}
}
