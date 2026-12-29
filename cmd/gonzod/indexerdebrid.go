package main

import (
	"context"
	"errors"
	"strings"

	"github.com/piwi3910/gonzo/internal/debrid"
	"github.com/piwi3910/gonzo/internal/indexers"
	"github.com/piwi3910/gonzo/internal/intake"
)

// indexerDebrid lets the release search mark cached torrents (GONZBD-317): the account is the one
// asked for or the one the category sends torrents to, and the service is asked through the debrid
// manager. The token stays in the debrid package.
type indexerDebrid struct {
	mgr    *debrid.Manager
	intake *intake.Service
}

func (d indexerDebrid) Account(ctx context.Context, id, category string) (indexers.DebridAccount, bool, error) {
	id = strings.TrimSpace(id)
	explicit := id != ""
	if !explicit {
		if id = d.intake.CategoryDebridAccount(ctx, category); id == "" {
			return indexers.DebridAccount{}, false, nil
		}
	}
	a, err := d.mgr.Accounts().Get(ctx, id)
	if err != nil {
		if errors.Is(err, debrid.ErrAccountNotFound) {
			if explicit {
				return indexers.DebridAccount{}, false, indexers.ErrNoDebridAccount
			}
			return indexers.DebridAccount{}, false, nil
		}
		return indexers.DebridAccount{}, false, err
	}
	return indexers.DebridAccount{ID: a.ID, Name: a.Name, Service: string(a.Service), CacheCheck: a.Service.CacheCheck()}, true, nil
}

func (d indexerDebrid) Cached(ctx context.Context, accountID string, hashes []string) (map[string]debrid.CacheState, error) {
	return d.mgr.Cached(ctx, accountID, hashes)
}
