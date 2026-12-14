package sabapi

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/piwi3910/gonzbd/internal/apikeys"
	"github.com/piwi3910/gonzbd/internal/job"
)

func uniqueNZB(tag string) string {
	return strings.ReplaceAll(testNZB, "part1@news.example", tag+"@news.example")
}

// TestPerClientKeyScopes: GONZBD-138. Fails if a scope does more or less than
// its definition, an own_jobs_only key sees or changes another key's jobs,
// key material is stored in the clear, or a disabled, rotated or revoked key
// still works.
func TestPerClientKeyScopes(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()
	repo := apikeys.NewRepo(h.st)
	mk := func(name string, sc apikeys.Scope) (apikeys.ClientKey, string) {
		t.Helper()
		k, secret, err := repo.CreateClient(ctx, name, sc)
		if err != nil {
			t.Fatal(err)
		}
		return k, secret
	}
	_, full := mk("Sonarr", apikeys.ScopeFull)
	_, addOnly := mk("Browser", apikeys.ScopeAddOnly)
	_, readOnly := mk("Home Assistant", apikeys.ScopeReadOnly)
	ownA, a := mk("Lidarr", apikeys.ScopeOwnJobs)
	_, b := mk("Readarr", apikeys.ScopeOwnJobs)

	type reply struct {
		Status bool     `json:"status"`
		Error  string   `json:"error"`
		IDs    []string `json:"nzo_ids"`
		Queue  struct {
			Slots []struct {
				NzoID string `json:"nzo_id"`
			} `json:"slots"`
		} `json:"queue"`
		History struct {
			Slots []struct {
				NzoID string `json:"nzo_id"`
			} `json:"slots"`
		} `json:"history"`
	}
	call := func(key string, kv ...string) reply {
		t.Helper()
		q := vals(kv...)
		q.Set("apikey", key)
		var r reply
		if err := json.Unmarshal(h.call(q), &r); err != nil {
			t.Fatal(err)
		}
		return r
	}
	add := func(key, tag string) reply {
		t.Helper()
		q := vals("apikey", key, "cat", "tv")
		var r reply
		if err := json.Unmarshal(h.upload("name", tag+".nzb", uniqueNZB(tag), q), &r); err != nil {
			t.Fatal(err)
		}
		return r
	}
	refused := func(what string, r reply) {
		t.Helper()
		if r.Error != msgKeyIncorrect {
			t.Errorf("%s: want %q, got %+v", what, msgKeyIncorrect, r)
		}
	}
	ids := func(r reply) map[string]bool {
		out := map[string]bool{}
		for _, s := range r.Queue.Slots {
			out[s.NzoID] = true
		}
		return out
	}

	// Adding: every scope but read_only may.
	ra, rb, rf, rn := add(a, "a1"), add(b, "b1"), add(full, "f1"), add(addOnly, "n1")
	for what, r := range map[string]reply{"own a": ra, "own b": rb, "full": rf, "add_only": rn} {
		if !r.Status || len(r.IDs) != 1 {
			t.Fatalf("%s add: %+v", what, r)
		}
	}
	refused("read_only add", add(readOnly, "r1"))
	idA, idB, idF, idN := ra.IDs[0], rb.IDs[0], rf.IDs[0], rn.IDs[0]

	// Reading: everyone sees the queue, except own_jobs_only keys see only theirs.
	for what, key := range map[string]string{"full": full, "add_only": addOnly, "read_only": readOnly} {
		if got := ids(call(key, "mode", "queue")); len(got) != 4 {
			t.Errorf("%s sees %d jobs, want 4", what, len(got))
		}
	}
	if got := ids(call(a, "mode", "queue")); len(got) != 1 || !got[idA] {
		t.Errorf("own key A sees %v, want only %s", got, idA)
	}
	if got := ids(call(b, "mode", "queue")); len(got) != 1 || !got[idB] {
		t.Errorf("own key B sees %v, want only %s", got, idB)
	}
	// The default status and config reads are open to all scopes.
	if r := call(readOnly, "mode", "get_cats"); r.Error != "" {
		t.Errorf("read_only get_cats: %+v", r)
	}

	// Changing: only full, and own_jobs_only on its own jobs.
	for what, key := range map[string]string{"add_only": addOnly, "read_only": readOnly} {
		refused(what+" delete", call(key, "mode", "queue", "name", "delete", "value", idN))
		refused(what+" pause", call(key, "mode", "pause"))
		refused(what+" history delete", call(key, "mode", "history", "name", "delete", "archive", "0", "value", "all"))
	}
	refused("own global pause", call(a, "mode", "pause"))
	refused("own unknown mode", call(a, "mode", "config"))
	// A cannot remove B's job, nor the full key's, even by naming it or with "all".
	if r := call(a, "mode", "queue", "name", "delete", "value", idB+","+idF); len(r.IDs) != 0 {
		t.Errorf("own A removed %v", r.IDs)
	}
	if r := call(a, "mode", "queue", "name", "priority", "value", idB, "value2", "1"); r.Error != "Unknown nzo_id" {
		t.Errorf("own A priority on B's job: %+v", r)
	}
	if r := call(a, "mode", "queue", "name", "purge"); len(r.IDs) != 1 || r.IDs[0] != idA {
		t.Errorf("own A purge removed %v, want only %s", r.IDs, idA)
	}
	if got := ids(call(full, "mode", "queue")); len(got) != 3 || got[idA] || !got[idB] || !got[idF] || !got[idN] {
		t.Errorf("after A's purge the queue is %v", got)
	}
	// History is limited the same way: A's failed job shows for A and not for B.
	ha, hb := add(a, "a2"), add(b, "b2")
	for _, id := range []string{ha.IDs[0], hb.IDs[0]} {
		if err := h.jobs.Transition(ctx, jobID(id), job.Failed, "test"); err != nil {
			t.Fatal(err)
		}
	}
	histIDs := func(key string) int { return len(call(key, "mode", "history").History.Slots) }
	for what, c := range map[string]struct {
		key  string
		want int
	}{"A": {a, 1}, "B": {b, 1}, "full": {full, 2}, "read_only": {readOnly, 2}} {
		if got := histIDs(c.key); got != c.want {
			t.Errorf("history for %s has %d jobs, want %d", what, got, c.want)
		}
	}
	// B cannot delete A's history entry, not even with "failed"; A can delete its own.
	call(b, "mode", "history", "name", "delete", "archive", "0", "value", ha.IDs[0])
	call(b, "mode", "history", "name", "delete", "archive", "0", "value", "failed")
	if got := histIDs(full); got != 1 {
		t.Errorf("B's deletes left %d history jobs, want 1 (only B's own gone)", got)
	}
	call(a, "mode", "history", "name", "delete", "archive", "0", "value", "all")
	if got := histIDs(full); got != 0 {
		t.Errorf("A could not delete its own history: %d left", got)
	}
	// The full key does everything.
	if r := call(full, "mode", "queue", "name", "delete", "value", idB+","+idN); len(r.IDs) != 2 {
		t.Errorf("full delete: %+v", r)
	}
	if r := call(full, "mode", "pause"); !r.Status {
		t.Errorf("full pause: %+v", r)
	}
	call(full, "mode", "resume")

	// The SABnzbd keys keep their meaning: main is full, nzb adds only.
	if r := call(h.main, "mode", "queue"); r.Error != "" {
		t.Errorf("main queue: %+v", r)
	}
	if r := add(h.nzb, "n2"); !r.Status {
		t.Errorf("nzb add: %+v", r)
	}
	refused("nzb queue", call(h.nzb, "mode", "queue"))

	// Key material: only the hash is stored, and a key is not a prefix of it.
	var dump string
	rows, err := h.st.Read().Query(`SELECT id || name || scope || key_hash || prefix || last_client FROM client_keys`)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var s string
		_ = rows.Scan(&s)
		dump += s
	}
	_ = rows.Close()
	for _, k := range []string{full, addOnly, readOnly, a, b} {
		if strings.Contains(dump, k) || strings.Contains(dump, k[strings.LastIndex(k, "-")+1:]) {
			t.Fatal("a client key is stored in the clear")
		}
	}
	// Last use is recorded with the client's name.
	if got, err := repo.GetClient(ctx, ownA.ID); err != nil || got.LastUsedAt == nil {
		t.Errorf("last used not recorded: %+v %v", got, err)
	}

	// Disabled, rotated and revoked keys stop working at once.
	k, key := mk("Prowlarr", apikeys.ScopeFull)
	if r := call(key, "mode", "queue"); r.Error != "" {
		t.Fatalf("fresh key: %+v", r)
	}
	off := false
	if _, err := repo.UpdateClient(ctx, k.ID, nil, &off); err != nil {
		t.Fatal(err)
	}
	refused("disabled key", call(key, "mode", "queue"))
	on := true
	if _, err := repo.UpdateClient(ctx, k.ID, nil, &on); err != nil {
		t.Fatal(err)
	}
	_, newKey, err := repo.RotateClient(ctx, k.ID)
	if err != nil {
		t.Fatal(err)
	}
	refused("rotated-out key", call(key, "mode", "queue"))
	if r := call(newKey, "mode", "queue"); r.Error != "" {
		t.Fatalf("rotated key: %+v", r)
	}
	if err := repo.RevokeClient(ctx, k.ID); err != nil {
		t.Fatal(err)
	}
	refused("revoked key", call(newKey, "mode", "queue"))
	// A revoked name can be used again.
	if _, _, err := repo.CreateClient(ctx, "Prowlarr", apikeys.ScopeReadOnly); err != nil {
		t.Errorf("name of a revoked key: %v", err)
	}
	if _, _, err := repo.CreateClient(ctx, "sonarr", apikeys.ScopeReadOnly); err == nil {
		t.Error("duplicate name accepted")
	}
	if _, _, err := repo.CreateClient(ctx, "x", "root"); err == nil {
		t.Error("bad scope accepted")
	}
}

// TestOwnKeyPausesByPrefixedID: an own_jobs_only key may pause and resume its
// own job by the SABnzbd-prefixed id the API handed out, and still not another
// key's. Fails if ownership is checked before the id is normalised.
func TestOwnKeyPausesByPrefixedID(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()
	repo := apikeys.NewRepo(h.st)
	_, a, err := repo.CreateClient(ctx, "Lidarr", apikeys.ScopeOwnJobs)
	if err != nil {
		t.Fatal(err)
	}
	keyB, b, err := repo.CreateClient(ctx, "Readarr", apikeys.ScopeOwnJobs)
	if err != nil {
		t.Fatal(err)
	}
	add := func(key, tag string) string {
		t.Helper()
		var r struct {
			IDs []string `json:"nzo_ids"`
		}
		if err := json.Unmarshal(h.upload("name", tag+".nzb", uniqueNZB(tag), vals("apikey", key, "cat", "tv")), &r); err != nil || len(r.IDs) != 1 {
			t.Fatalf("add %s: %v %+v", tag, err, r)
		}
		return r.IDs[0]
	}
	idA, idB := add(a, "pa1"), add(b, "pb1")
	if !strings.HasPrefix(idA, nzoPrefix) {
		t.Fatalf("api id %q is not prefixed", idA)
	}
	state := func(id string) job.State {
		t.Helper()
		j, err := h.jobs.Get(ctx, jobID(id))
		if err != nil {
			t.Fatal(err)
		}
		return j.State
	}
	// Recording a job for another key must not take it over (RecordJobs keeps the first owner).
	if err := repo.RecordJobs(ctx, keyB.ID, []string{jobID(idA)}); err != nil {
		t.Fatal(err)
	}
	if own, _ := repo.Owned(ctx, keyB.ID); own[jobID(idA)] {
		t.Fatal("RecordJobs let key B take over key A's job")
	}
	h.call(vals("apikey", a, "mode", "queue", "name", "pause", "value", idB))
	if state(idB) == job.Paused {
		t.Fatal("key A paused key B's job")
	}
	h.call(vals("apikey", a, "mode", "queue", "name", "pause", "value", idA))
	if state(idA) != job.Paused {
		t.Fatalf("key A could not pause its own job by its prefixed id: %s", state(idA))
	}
	h.call(vals("apikey", a, "mode", "queue", "name", "resume", "value", idA))
	if state(idA) == job.Paused {
		t.Fatal("key A could not resume its own job by its prefixed id")
	}
}
