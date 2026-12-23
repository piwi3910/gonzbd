package api

import (
	"encoding/json"
	"net/http"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/torrentdl"
	"github.com/piwi3910/gonzbd/internal/torrentmeta"
)

// The trackers of a torrent job (GONZBD-249). The list is the job's own: it is recorded with the job and
// applied to the torrent while it runs. A tracker URL can carry the passkey of a private tracker, so a URL
// is only ever written to this API: the listing has the redacted address and an id, and an edit or a
// removal names the tracker by its id. Whoever can see the job can change its trackers, which is the job's
// owner and an admin (the routes of a job are behind the ownership check).

func (a *API) torrentTrackerRoutes(h func(string, http.HandlerFunc)) {
	h("GET /api/v1/jobs/{id}/torrent/trackers", a.listTrackers)
	h("POST /api/v1/jobs/{id}/torrent/trackers", a.addTracker)
	h("PATCH /api/v1/jobs/{id}/torrent/trackers/{tracker}", a.editTracker)
	h("DELETE /api/v1/jobs/{id}/torrent/trackers/{tracker}", a.removeTracker)
	h("POST /api/v1/jobs/{id}/torrent/reannounce", a.reannounce)
}

type trackerDTO struct {
	// ID names the tracker in an edit or a removal.
	ID string `json:"id"`
	// URL is the address without the passkey or login.
	URL  string `json:"url"`
	Tier int    `json:"tier"`
	// Status is working, updating, not_contacted or error.
	Status string `json:"status"`
	// Message is why the last announce failed, redacted.
	Message string `json:"message,omitempty"`
	// Peers is how many peers the last announce that worked returned; null before one did. Seeds and Leeches
	// are what the tracker said in the same answer (0 when it does not say).
	Peers   *int `json:"peers"`
	Seeds   *int `json:"seeds"`
	Leeches *int `json:"leeches"`
}

type trackersDTO struct {
	Trackers []trackerDTO `json:"trackers"`
	// Running is true while the torrent is in the client: the states are live and a re-announce is possible.
	Running bool `json:"running"`
}

func (a *API) trackerList(r *http.Request, id string) (trackersDTO, error) {
	list, err := a.torrent.Trackers(r.Context(), id)
	if err != nil {
		return trackersDTO{}, err
	}
	out := trackersDTO{Trackers: make([]trackerDTO, 0, len(list)), Running: a.torrent.Live(id)}
	for _, t := range list {
		d := trackerDTO{ID: t.ID, URL: t.URL, Tier: t.Tier, Status: string(t.Status), Message: t.Message}
		if t.Peers >= 0 {
			n := t.Peers
			d.Peers = &n
		}
		if t.Seeds >= 0 {
			n := t.Seeds
			d.Seeds = &n
		}
		if t.Leeches >= 0 {
			n := t.Leeches
			d.Leeches = &n
		}
		out.Trackers = append(out.Trackers, d)
	}
	return out, nil
}

// trackerRoute does what every tracker route starts with: the torrent job, the downloader and the state.
func (a *API) trackerRoute(w http.ResponseWriter, r *http.Request, write bool) (string, bool) {
	id := r.PathValue("id")
	j, ok := a.torrentJob(w, r, id)
	if !ok {
		return "", false
	}
	if a.torrent == nil {
		writeErr(w, http.StatusConflict, "torrents are off", "this build does not download torrents")
		return "", false
	}
	if write && j.State == job.Cancelled {
		writeErr(w, http.StatusConflict, "job is cancelled", "the trackers of a cancelled job cannot change")
		return "", false
	}
	return id, true
}

func (a *API) listTrackers(w http.ResponseWriter, r *http.Request) {
	id, ok := a.trackerRoute(w, r, false)
	if !ok {
		return
	}
	a.writeTrackers(w, r, id, http.StatusOK)
}

func (a *API) writeTrackers(w http.ResponseWriter, r *http.Request, id string, code int) {
	out, err := a.trackerList(r, id)
	if err != nil {
		a.torrentFail(w, err)
		return
	}
	writeJSON(w, code, out)
}

type trackerBody struct {
	URL  string `json:"url"`
	Tier *int   `json:"tier"`
}

func readTrackerBody(w http.ResponseWriter, r *http.Request) (trackerBody, bool) {
	var b trackerBody
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<13))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&b); err != nil || b.URL == "" {
		fieldErr(w, "url", "invalid tracker", `send the tracker's address as "url"`)
		return b, false
	}
	return b, true
}

func (a *API) addTracker(w http.ResponseWriter, r *http.Request) {
	id, ok := a.trackerRoute(w, r, true)
	if !ok {
		return
	}
	b, ok := readTrackerBody(w, r)
	if !ok {
		return
	}
	tier := -1 // a tracker without a tier makes a tier of its own
	if b.Tier != nil {
		tier = *b.Tier
	}
	if err := a.torrent.EditTrackers(r.Context(), id, func(t torrentmeta.Tiers) (torrentmeta.Tiers, error) { return t.Add(b.URL, tier) }); err != nil {
		a.torrentFail(w, err)
		return
	}
	a.writeTrackers(w, r, id, http.StatusCreated)
}

// byID returns the address of the tracker with the id in the list.
func byID(t torrentmeta.Tiers, tid string) (string, bool) {
	for _, tier := range t {
		for _, u := range tier {
			if torrentdl.TrackerID(u) == tid {
				return u, true
			}
		}
	}
	return "", false
}

func (a *API) editTracker(w http.ResponseWriter, r *http.Request) {
	id, ok := a.trackerRoute(w, r, true)
	if !ok {
		return
	}
	b, ok := readTrackerBody(w, r)
	if !ok {
		return
	}
	tid := r.PathValue("tracker")
	if err := a.torrent.EditTrackers(r.Context(), id, func(t torrentmeta.Tiers) (torrentmeta.Tiers, error) {
		u, found := byID(t, tid)
		if !found {
			return nil, torrentmeta.ErrTrackerNotFound
		}
		return t.Edit(u, b.URL)
	}); err != nil {
		a.torrentFail(w, err)
		return
	}
	a.writeTrackers(w, r, id, http.StatusOK)
}

func (a *API) removeTracker(w http.ResponseWriter, r *http.Request) {
	id, ok := a.trackerRoute(w, r, true)
	if !ok {
		return
	}
	tid := r.PathValue("tracker")
	if err := a.torrent.EditTrackers(r.Context(), id, func(t torrentmeta.Tiers) (torrentmeta.Tiers, error) {
		u, found := byID(t, tid)
		if !found {
			return nil, torrentmeta.ErrTrackerNotFound
		}
		return t.Remove(u)
	}); err != nil {
		a.torrentFail(w, err)
		return
	}
	a.writeTrackers(w, r, id, http.StatusOK)
}

func (a *API) reannounce(w http.ResponseWriter, r *http.Request) {
	id, ok := a.trackerRoute(w, r, true)
	if !ok {
		return
	}
	if !a.torrent.Reannounce(id) {
		writeErr(w, http.StatusConflict, "torrent not running", "a torrent that is not downloading or seeding has no tracker to ask")
		return
	}
	a.writeTrackers(w, r, id, http.StatusAccepted)
}
