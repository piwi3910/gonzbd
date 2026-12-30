package main

import (
	"bytes"
	"context"
	"mime/multipart"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/nntptest"
)

// submitQueued adds a job that is allowed to start (submitAs adds paused ones).
func submitQueued(t *testing.T, c *client, name string, seed int64) string {
	t.Helper()
	rel := nntptest.GenerateRelease(seed, nntptest.ReleaseSpec{Name: name, Files: []nntptest.FileSpec{{Name: "a.bin", Size: 50_000}}, ArticleSize: 50_000})
	var mp bytes.Buffer
	w := multipart.NewWriter(&mp)
	fw, _ := w.CreateFormFile("nzb", name+".nzb")
	_, _ = fw.Write(rel.NZB)
	_ = w.Close()
	var sub struct {
		IDs []string `json:"ids"`
	}
	if code := c.do("POST", "/api/v1/jobs", w.FormDataContentType(), &mp, &sub); code != http.StatusCreated || len(sub.IDs) != 1 {
		t.Fatalf("submit %s = %d", name, code)
	}
	return sub.IDs[0]
}

type heldJob struct {
	ID    string `json:"id"`
	State string `json:"state"`
	Held  *struct {
		Kind    string     `json:"kind"`
		Message string     `json:"message"`
		Until   *time.Time `json:"until"`
		Quota   *struct {
			Period string `json:"period"`
			Bytes  int64  `json:"bytes"`
			Used   int64  `json:"used"`
		} `json:"quota"`
	} `json:"held_by"`
	Order *struct {
		Rank int    `json:"rank"`
		Why  string `json:"why"`
	} `json:"order"`
}

func queueOf(t *testing.T, c *client) map[string]heldJob {
	t.Helper()
	var q struct {
		Jobs []heldJob `json:"jobs"`
	}
	if code := c.do("GET", "/api/v1/queue", "", nil, &q); code != http.StatusOK {
		t.Fatalf("queue = %d", code)
	}
	out := map[string]heldJob{}
	for _, j := range q.Jobs {
		out[j.ID] = j
	}
	return out
}

// TestUserQuotaHeldInQueueAndSAB: GONZBD-242. When a user's allowance is used up the job stays
// queued, held, with the reason and the renewal time, in the native queue; the SABnzbd API shows
// it as a paused job (to a key the user owns); an admin's lift frees it; the user sees its own
// use and nobody else's; a user cannot set an allowance.
// Fails if: the job starts anyway, the hold is invisible or looks like a normal queued job to the
// SABnzbd API, or a user can read or change another user's allowance.
func TestUserQuotaHeldInQueueAndSAB(t *testing.T) {
	t.Parallel() // its own server, state and ports; the hooks it relies on are the same for every test (hooks_test.go)
	f := newOwnFixture(t)
	aliceID := strconv.FormatInt(f.aliceID, 10)
	if code := f.admin.json("PUT", "/api/v1/quotas/"+aliceID, map[string]any{"period": "week", "bytes": 1000, "max_jobs": 2, "weight": 3}, nil); code != http.StatusOK {
		t.Fatalf("setting alice's allowance = %d", code)
	}
	if code := f.alice.json("PUT", "/api/v1/quotas/"+aliceID, map[string]any{"bytes": 0}, nil); code != http.StatusForbidden {
		t.Errorf("alice setting her own allowance = %d, want 403", code)
	}
	if code := f.alice.do("GET", "/api/v1/quotas", "", nil, nil); code != http.StatusForbidden {
		t.Errorf("alice listing the allowances = %d, want 403", code)
	}
	if code := f.admin.json("PUT", "/api/v1/quotas/"+aliceID, map[string]any{"weight": 500}, nil); code != http.StatusBadRequest {
		t.Errorf("a weight of 500 = %d, want 400", code)
	}
	var readKey struct {
		Key string `json:"key"`
	}
	if code := f.admin.json("POST", "/api/v1/apikeys", map[string]any{"name": "alice-read", "scope": "read_only", "ownerId": f.aliceID}, &readKey); code != http.StatusCreated {
		t.Fatalf("create alice's read key = %d", code)
	}

	// The allowance is used up before the job is added: the engine starts a queued job within
	// milliseconds, and a job that was started before the hold took effect is announced as added
	// (job.added), which is another event for the job and not a failure of the hold.
	f.app.quota.tracker.Count(f.aliceID, 5000) // what her downloads used: past the 1000 bytes
	id := submitQueued(t, f.alice, "AliceHeld", 51)
	var got heldJob
	waitFor(t, "the job is held by the allowance", 10*time.Second, func() bool {
		got = queueOf(t, f.alice)[id]
		return got.Held != nil
	})
	if got.State != "queued" || got.Held.Kind != "quota" || got.Held.Message == "" || got.Held.Until == nil || !got.Held.Until.After(time.Now()) ||
		got.Held.Quota == nil || got.Held.Quota.Period != "week" || got.Held.Quota.Bytes != 1000 || got.Held.Quota.Used != 5000 {
		t.Fatalf("alice's held job: %+v %+v", got, got.Held)
	}
	// Still queued a moment later: nothing started it.
	time.Sleep(700 * time.Millisecond)
	if again := queueOf(t, f.alice)[id]; again.State != "queued" {
		t.Fatalf("a held job started: %s", again.State)
	}
	// What bob sees of it: nothing.
	if _, ok := queueOf(t, f.bob)[id]; ok {
		t.Error("bob sees alice's held job")
	}
	// The SABnzbd API, with a key she owns, shows it as a paused job.
	m := sabGet(t, f.r.addr, url.Values{"apikey": {readKey.Key}, "output": {"json"}, "mode": {"queue"}})
	box, _ := m["queue"].(map[string]any)
	slots, _ := box["slots"].([]any)
	status := ""
	for _, s := range slots {
		if sl := s.(map[string]any); sl["nzo_id"] == "SABnzbd_"+id {
			status, _ = sl["status"].(string)
		}
	}
	if status != "Paused" {
		t.Errorf("the SABnzbd API shows the held job as %q, want Paused", status)
	}

	// Her own use, and only hers.
	var mine struct {
		UserID  int64 `json:"user_id"`
		Used    int64 `json:"used"`
		Bytes   int64 `json:"bytes"`
		Weight  int   `json:"weight"`
		MaxJobs int   `json:"max_jobs"`
		Held    bool  `json:"held"`
	}
	if code := f.alice.do("GET", "/api/v1/me/quota", "", nil, &mine); code != http.StatusOK || mine.UserID != f.aliceID || mine.Used != 5000 || mine.Bytes != 1000 || !mine.Held || mine.Weight != 3 || mine.MaxJobs != 2 {
		t.Errorf("alice's quota = %d %+v", code, mine)
	}
	var mineStats, adminStats struct {
		Users []struct {
			UserID int64 `json:"user_id"`
			Bytes  int64 `json:"bytes"`
		} `json:"users"`
	}
	f.app.quota.tracker.Count(f.bobID, 7000)
	if code := f.alice.do("GET", "/api/v1/stats/users", "", nil, &mineStats); code != http.StatusOK || len(mineStats.Users) != 1 || mineStats.Users[0].UserID != f.aliceID || mineStats.Users[0].Bytes != 5000 {
		t.Errorf("alice's use per user = %d %+v, want her row only", code, mineStats)
	}
	if code := f.admin.do("GET", "/api/v1/stats/users", "", nil, &adminStats); code != http.StatusOK {
		t.Fatalf("the admin's use per user = %d", code)
	}
	seen := map[int64]int64{}
	for _, u := range adminStats.Users {
		seen[u.UserID] = u.Bytes
	}
	if seen[f.aliceID] != 5000 || seen[f.bobID] != 7000 {
		t.Errorf("the admin's use per user: %v, want alice 5000 and bob 7000", seen)
	}

	// The user is told, once for the period, through the job.held notification (GONZBD-256), the
	// one path every hold takes: one event for the job, and no second one of another kind.
	told := func() (held, other int) {
		var feed struct {
			Events []struct {
				Type     string `json:"type"`
				TargetID string `json:"target_id"`
			} `json:"events"`
		}
		f.admin.do("GET", "/api/v1/notifications/log?limit=200", "", nil, &feed)
		for _, e := range feed.Events {
			switch {
			case e.TargetID != id:
			case e.Type == "job.held":
				held++
			default:
				other++
			}
		}
		return held, other
	}
	waitFor(t, "the notification log records the hold", 40*time.Second, func() bool { h, _ := told(); return h > 0 })
	time.Sleep(6 * time.Second) // the tracker checks every 5 s: it must not tell again
	if h, o := told(); h != 1 || o != 0 {
		t.Errorf("the user was told %d times (and %d other events) for one hold, want one job.held", h, o)
	}

	// The admin lifts the hold: the job is free to start.
	if code := f.admin.json("POST", "/api/v1/quotas/"+aliceID+"/lift", nil, nil); code != http.StatusOK {
		t.Fatalf("lifting = %d", code)
	}
	waitFor(t, "the lift frees the job", 10*time.Second, func() bool {
		j := queueOf(t, f.alice)[id]
		return j.Held == nil
	})
	if code := f.admin.json("DELETE", "/api/v1/quotas/"+aliceID+"/lift", nil, nil); code != http.StatusOK {
		t.Fatalf("taking the lift back = %d", code)
	}
}

// TestQueueOrderByUserSetting: GONZBD-253. The Queue order setting takes "users" or "position",
// refuses anything else, and with "users" the queue says where each queued job stands and why.
// Fails if: the setting is not stored, a bad value is accepted, or the queue does not show the
// effective order.
func TestQueueOrderByUserSetting(t *testing.T) {
	t.Parallel() // its own server, state and ports; the hooks it relies on are the same for every test (hooks_test.go)
	f := newOwnFixture(t)
	var pol struct {
		OwnerOrder string `json:"owner_order"`
	}
	if code := f.admin.do("GET", "/api/v1/queue/order", "", nil, &pol); code != http.StatusOK || pol.OwnerOrder != "position" {
		t.Fatalf("the default queue order = %d %+v, want position", code, pol)
	}
	if code := f.admin.json("PUT", "/api/v1/queue/order", map[string]any{"owner_order": "random"}, nil); code != http.StatusBadRequest {
		t.Errorf("a bad owner order = %d, want 400", code)
	}
	if code := f.alice.json("PUT", "/api/v1/queue/order", map[string]any{"owner_order": "users"}, nil); code != http.StatusForbidden {
		t.Errorf("alice changing the queue order = %d, want 403", code)
	}
	if code := f.admin.json("PUT", "/api/v1/queue/order", map[string]any{"owner_order": "users"}, &pol); code != http.StatusOK || pol.OwnerOrder != "users" {
		t.Fatalf("setting users = %d %+v", code, pol)
	}
	// A queued job of each user, behind a held one: the order is shown, with the reason. The
	// engine starts no job meanwhile: it starts a queued job the moment it is queued, and the
	// order is shown for queued jobs only.
	if err := f.app.engine.Quiesce(context.Background()); err != nil {
		t.Fatal(err)
	}
	a, b := submitQueued(t, f.alice, "AliceTurn", 52), submitQueued(t, f.bob, "BobTurn", 53)
	f.admin.json("PUT", "/api/v1/quotas/"+strconv.FormatInt(f.aliceID, 10), map[string]any{"bytes": 1000}, nil)
	f.app.quota.tracker.Count(f.aliceID, 5000)
	var oa, ob heldJob
	waitFor(t, "the queue shows the order", 10*time.Second, func() bool {
		oa, ob = queueOf(t, f.admin)[a], queueOf(t, f.admin)[b]
		return oa.Order != nil && ob.Order != nil
	})
	if oa.Order.Rank < 1 || ob.Order.Rank < 1 || oa.Order.Rank == ob.Order.Rank || !strings.Contains("queue turn force", oa.Order.Why) {
		t.Errorf("the order: alice %+v, bob %+v", oa.Order, ob.Order)
	}
	if got := queueOf(t, f.alice)[a]; got.Order == nil {
		t.Error("alice's queue does not show the order of her job")
	}
	if code := f.admin.json("PUT", "/api/v1/queue/order", map[string]any{"owner_order": "position"}, nil); code != http.StatusOK {
		t.Fatalf("setting position = %d", code)
	}
	if got := queueOf(t, f.admin)[a]; got.Order != nil {
		t.Errorf("with the order by position the queue still shows turns: %+v", got.Order)
	}
}
