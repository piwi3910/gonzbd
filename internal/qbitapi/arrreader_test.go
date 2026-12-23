package qbitapi

import (
	"encoding/json"
	"math"
	"time"
)

// What follows is Sonarr's reading of a qBittorrent client, ported line by line from
// src/NzbDrone.Core/Download/Clients/QBittorrent/QBittorrent.cs (Sonarr v4.0.20.3014; Radarr v5.28.0.10274
// reads the same). The tests run the API's answers through it, so "completed", "can be removed" and the
// output path are what the application would compute, not what this package believes it sends.

// arrTorrent is QBittorrentTorrent.cs.
type arrTorrent struct {
	Hash                     string      `json:"hash"`
	Name                     string      `json:"name"`
	Size                     int64       `json:"size"`
	Progress                 float64     `json:"progress"`
	Eta                      json.Number `json:"eta"`
	State                    string      `json:"state"`
	Label                    string      `json:"label"`
	Category                 string      `json:"category"`
	SavePath                 string      `json:"save_path"`
	ContentPath              string      `json:"content_path"`
	Ratio                    float32     `json:"ratio"`
	RatioLimit               *float32    `json:"ratio_limit"`
	SeedingTime              *int64      `json:"seeding_time"`
	SeedingTimeLimit         *int64      `json:"seeding_time_limit"`
	InactiveSeedingTimeLimit *int64      `json:"inactive_seeding_time_limit"`
	LastActivity             int64       `json:"last_activity"`
}

// arrPreferences is QBittorrentPreferences.cs.
type arrPreferences struct {
	SavePath                      string  `json:"save_path"`
	MaxRatioEnabled               bool    `json:"max_ratio_enabled"`
	MaxRatio                      float32 `json:"max_ratio"`
	MaxSeedingTimeEnabled         bool    `json:"max_seeding_time_enabled"`
	MaxSeedingTime                int64   `json:"max_seeding_time"`
	MaxInactiveSeedingTimeEnabled bool    `json:"max_inactive_seeding_time_enabled"`
	MaxInactiveSeedingTime        int64   `json:"max_inactive_seeding_time"`
	MaxRatioAction                int     `json:"max_ratio_act"`
	QueueingEnabled               *bool   `json:"queueing_enabled"`
	DhtEnabled                    bool    `json:"dht"`
}

// arrItem is the DownloadClientItem Sonarr builds.
type arrItem struct {
	status    string
	remaining int64 // RemainingSize
	eta       int64 // seconds, 0 when unknown
	output    bool  // OutputPath is set
	removable bool  // CanBeRemoved with "remove completed downloads" on
}

func (t arrTorrent) ratioLimit() float32 {
	if t.RatioLimit == nil {
		return -2
	}
	return *t.RatioLimit
}

func (t arrTorrent) seedingTimeLimit() int64 {
	if t.SeedingTimeLimit == nil {
		return -2
	}
	return *t.SeedingTimeLimit
}

func (t arrTorrent) inactiveLimit() int64 {
	if t.InactiveSeedingTimeLimit == nil {
		return -2
	}
	return *t.InactiveSeedingTimeLimit
}

// arrRead is GetItems for one torrent.
func arrRead(t arrTorrent, cfg arrPreferences, now time.Time) arrItem {
	it := arrItem{remaining: int64(float64(t.Size) * (1.0 - t.Progress))}
	if eta, err := t.Eta.Int64(); err == nil && eta >= 0 && eta <= 365*24*3600 && eta != 8640000 {
		it.eta = eta
	}
	removableState := t.State == "pausedUP" || t.State == "stoppedUP"
	it.removable = removableState && arrReachedSeedLimit(t, cfg, now)
	switch t.State {
	case "error", "stalledDL", "missingFiles":
		it.status = "Warning"
	case "stoppedDL", "pausedDL":
		it.status = "Paused"
	case "queuedDL", "checkingDL", "checkingUP", "checkingResumeData":
		it.status = "Queued"
	case "pausedUP", "stoppedUP", "uploading", "stalledUP", "queuedUP", "forcedUP":
		it.status = "Completed"
		it.eta = 0
	case "metaDL", "forcedMetaDL":
		it.status = "Warning"
		if cfg.DhtEnabled {
			it.status = "Queued"
		}
	default: // forcedDL, moving, downloading, and states the API does not know
		it.status = "Downloading"
	}
	if it.status == "Completed" {
		if t.ContentPath != t.SavePath {
			it.output = true
		} else {
			it.status = "Warning" // DownloadClientQbittorrentTorrentStatePathError
		}
	}
	return it
}

func arrReachedSeedLimit(t arrTorrent, cfg arrPreferences, now time.Time) bool {
	if rl := t.ratioLimit(); rl >= 0 {
		if rl-t.Ratio <= 0.001 {
			return true
		}
	} else if rl == -2 && cfg.MaxRatioEnabled {
		if cfg.MaxRatio-t.Ratio <= 0.001 {
			return true
		}
	}
	// HasReachedSeedingTimeLimit
	var limit int64
	switch tl := t.seedingTimeLimit(); {
	case tl >= 0:
		limit = tl * 60
	case tl == -2 && cfg.MaxSeedingTimeEnabled:
		limit = cfg.MaxSeedingTime * 60
	default:
		limit = math.MinInt64
	}
	if limit != math.MinInt64 && t.SeedingTime != nil && *t.SeedingTime >= limit {
		return true
	}
	// HasReachedInactiveSeedingTimeLimit
	var inactive int64
	switch il := t.inactiveLimit(); {
	case il >= 0:
		inactive = il * 60
	case il == -2 && cfg.MaxInactiveSeedingTimeEnabled:
		inactive = cfg.MaxInactiveSeedingTime * 60
	default:
		return false
	}
	return now.Unix()-t.LastActivity > inactive
}
