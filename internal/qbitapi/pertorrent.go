package qbitapi

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/torrentdl"
	"github.com/piwi3910/gonzbd/internal/torrentmeta"
)

// The per-torrent calls (GONZBD-249). Sonarr, Radarr and Prowlarr call none of them; they are here because
// tools that manage a qBittorrent client by hand or by script (the clients of the Web API, the mobile
// apps) use them, and they follow the Web API 2 documentation of qBittorrent
// (https://github.com/qbittorrent/qBittorrent/wiki/WebUI-API-(qBittorrent-5.0)): torrents/trackers,
// torrents/editTracker, torrents/setDownloadLimit, torrents/setUploadLimit, torrents/downloadLimit,
// torrents/uploadLimit and torrents/filePrio.
//
// A tracker URL can carry a passkey, so torrents/trackers lists the redacted address, and a client that
// sends it back as origUrl names the tracker as well as the full address does (an address two trackers
// share once redacted is a 409). newUrl is the full address.

// qbitTrackerStatus are the values of "status" in torrents/trackers.
const (
	trackerNotContacted = 1
	trackerWorking      = 2
	trackerUpdating     = 3
	trackerNotWorking   = 4
)

type trackerInfo struct {
	URL           string `json:"url"`
	Status        int    `json:"status"`
	Tier          int    `json:"tier"`
	NumPeers      int    `json:"num_peers"`
	NumSeeds      int    `json:"num_seeds"`
	NumLeeches    int    `json:"num_leeches"`
	NumDownloaded int    `json:"num_downloaded"`
	Msg           string `json:"msg"`
}

// trackers serves torrents/trackers. qBittorrent lists three entries for DHT, PeX and local discovery
// before the trackers; gonzbd lists the trackers only. num_peers, num_seeds and num_leeches are what the
// tracker answered to the last announce that worked (0 for the seeds and leechers a tracker does not say),
// and -1 before one did, as qBittorrent sends an unknown number. num_downloaded is always -1: an announce
// does not carry it.
func (a *API) trackers(w http.ResponseWriter, r *http.Request, c credential) {
	_, e, ok := a.one(w, r, c)
	if !ok {
		return
	}
	if a.o.Torrents == nil {
		writeJSON(w, []trackerInfo{})
		return
	}
	list, err := a.o.Torrents.Trackers(r.Context(), e.j.ID)
	if err != nil {
		a.internal(w, err)
		return
	}
	out := make([]trackerInfo, 0, len(list))
	for _, t := range list {
		ti := trackerInfo{URL: t.URL, Tier: t.Tier, Msg: t.Message, NumPeers: t.Peers, NumSeeds: t.Seeds, NumLeeches: t.Leeches, NumDownloaded: -1}
		switch t.Status {
		case torrentdl.TrackerWorking:
			ti.Status = trackerWorking
		case torrentdl.TrackerUpdating:
			ti.Status = trackerUpdating
		case torrentdl.TrackerError:
			ti.Status = trackerNotWorking
		default:
			ti.Status = trackerNotContacted
		}
		out = append(out, ti)
	}
	writeJSON(w, out)
}

// editTracker serves torrents/editTracker: hash, origUrl, newUrl. 400 for a newUrl that is not a tracker
// address, 404 for a hash that is not there, 409 for an origUrl the torrent does not have or a newUrl it
// has already.
func (a *API) editTracker(w http.ResponseWriter, r *http.Request, c credential) {
	_, e, ok := a.one(w, r, c)
	if !ok {
		return
	}
	orig, next := strings.TrimSpace(r.FormValue("origUrl")), strings.TrimSpace(r.FormValue("newUrl"))
	if _, err := torrentmeta.ParseTracker(next); err != nil || orig == "" {
		text(w, http.StatusBadRequest, "Bad Request")
		return
	}
	if a.o.Torrents == nil {
		text(w, http.StatusConflict, "Conflict")
		return
	}
	err := a.o.Torrents.EditTrackers(r.Context(), e.j.ID, func(t torrentmeta.Tiers) (torrentmeta.Tiers, error) { return t.Edit(orig, next) })
	switch {
	case err == nil:
		text(w, http.StatusOK, "")
	case errors.Is(err, torrentmeta.ErrTrackerInvalid):
		text(w, http.StatusBadRequest, "Bad Request")
	case errors.Is(err, torrentmeta.ErrTrackerNotFound), errors.Is(err, torrentmeta.ErrTrackerDuplicate), errors.Is(err, torrentmeta.ErrTrackerAmbiguous):
		text(w, http.StatusConflict, "Conflict")
	default:
		a.internal(w, err)
	}
}

// setLimit serves torrents/setDownloadLimit and torrents/setUploadLimit: hashes and limit in bytes per
// second; 0 or less is no limit. The download limit is the job's speed limit and the upload limit the
// torrent's own (Settings of the torrent); both sit under the limits of the protocol and the category, and
// the lowest holds.
func (a *API) setLimit(upload bool) handler {
	return func(w http.ResponseWriter, r *http.Request, c credential) {
		list, ok := a.ids(w, r, c)
		if !ok {
			return
		}
		limit, err := strconv.ParseInt(strings.TrimSpace(r.FormValue("limit")), 10, 64)
		if err != nil || limit > 1<<40 {
			text(w, http.StatusBadRequest, "Bad Request")
			return
		}
		limit = max(limit, 0)
		for _, e := range list {
			if upload {
				err = a.setUpload(r, e.j.ID, limit)
			} else {
				err = a.o.Jobs.Update(r.Context(), e.j.ID, job.Update{SpeedLimit: &limit})
			}
			if err != nil {
				a.internal(w, err)
				return
			}
		}
		text(w, http.StatusOK, "")
	}
}

func (a *API) setUpload(r *http.Request, id string, limit int64) error {
	if a.o.Torrents == nil {
		return errors.New("no torrent downloader")
	}
	cfg, err := a.o.Store.Settings(r.Context(), id)
	if err != nil {
		return err
	}
	return a.o.Torrents.SetJobLimits(r.Context(), id, limit, cfg.MaxPeers)
}

// limitsOf serves torrents/downloadLimit and torrents/uploadLimit: a map from hash to the limit in bytes
// per second, 0 for none. These are the torrent's own limits, not the effective ones.
func (a *API) limitsOf(upload bool) handler {
	return func(w http.ResponseWriter, r *http.Request, c credential) {
		list, ok := a.ids(w, r, c)
		if !ok {
			return
		}
		out := map[string]int64{}
		for _, e := range list {
			if !upload {
				out[e.row.InfoHash] = e.j.SpeedLimit
				continue
			}
			cfg, err := a.o.Store.Settings(r.Context(), e.j.ID)
			if err != nil {
				a.internal(w, err)
				return
			}
			out[e.row.InfoHash] = cfg.UpLimit
		}
		writeJSON(w, out)
	}
}

// qbitPriority is the priority of a file as qBittorrent numbers it: 0 not downloaded, 1 normal, 6 high,
// 7 maximal. It has no step below normal, so a low file is 1.
func qbitPriority(p torrentdl.FilePriority) int {
	switch p {
	case torrentdl.PrioSkip:
		return 0
	case torrentdl.PrioHigh:
		return 6
	}
	return 1
}

// filePrio serves torrents/filePrio: hash, id (file indexes separated by "|") and priority. 0 skips the
// files, 1 is normal, 6 high and 7 maximal, which is high here. 400 for a priority or id that is not a
// number or a priority gonzbd has no step for, 404 for a hash that is not there, 409 when the files are
// not known yet (a magnet link before its metadata), a file does not exist, the choice would leave nothing
// to download, or the download is over.
func (a *API) filePrio(w http.ResponseWriter, r *http.Request, c credential) {
	_, e, ok := a.one(w, r, c)
	if !ok {
		return
	}
	var prio torrentdl.FilePriority
	switch strings.TrimSpace(r.FormValue("priority")) {
	case "0":
		prio = torrentdl.PrioSkip
	case "1":
		prio = torrentdl.PrioNormal
	case "6", "7":
		prio = torrentdl.PrioHigh
	default:
		text(w, http.StatusBadRequest, "Priority is invalid")
		return
	}
	changes := map[int]torrentdl.FilePriority{}
	for _, f := range strings.Split(r.FormValue("id"), "|") {
		i, err := strconv.Atoi(strings.TrimSpace(f))
		if err != nil || i < 0 {
			text(w, http.StatusBadRequest, "File IDs must be integers")
			return
		}
		changes[i] = prio
	}
	if a.o.Torrents == nil || terminal(e.j.State) {
		text(w, http.StatusConflict, "Conflict")
		return
	}
	switch err := a.o.Torrents.SetFilePriorities(r.Context(), e.j.ID, changes); {
	case err == nil:
		text(w, http.StatusOK, "")
	case errors.Is(err, torrentdl.ErrFilesUnknown):
		text(w, http.StatusConflict, "Torrent metadata hasn't downloaded yet")
	case errors.Is(err, torrentdl.ErrNoSuchFile):
		text(w, http.StatusConflict, "At least one file id was not found")
	case errors.Is(err, torrentdl.ErrAllSkipped), errors.Is(err, torrentdl.ErrTooLate):
		text(w, http.StatusConflict, "Conflict")
	default:
		a.internal(w, err)
	}
}
