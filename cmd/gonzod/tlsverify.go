package main

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/url"
	"strings"

	"github.com/piwi3910/gonzo/internal/indexers"
	"github.com/piwi3910/gonzo/internal/settings"
	"github.com/piwi3910/gonzo/internal/store"
	"github.com/piwi3910/gonzo/internal/tlsverify"
)

// loadTLSPolicy reads the stored certificate verification switch (GONZBD-345). A missing or unreadable
// value verifies everything: the safe state is the fallback.
func loadTLSPolicy(ctx context.Context, sets *settings.Store, logger *slog.Logger) *tlsverify.Policy {
	p := &tlsverify.Policy{}
	raw, err := sets.String(ctx, settings.KeyVerifyTLS, "")
	if err != nil {
		logger.Warn("reading the certificate verification setting", "err", err)
		return p
	}
	if raw == "" {
		return p
	}
	var s tlsverify.Setting
	if err := json.Unmarshal([]byte(raw), &s); err != nil {
		logger.Warn("the certificate verification setting is not readable; everything is verified", "err", err)
		return p
	}
	p.Set(s)
	if off := s.Normalize().Off(); len(off) > 0 {
		logger.Warn("certificate verification is switched off", "classes", off)
	}
	return p
}

// indexerHostOf says whether a host is the host of a saved indexer: the NZB an indexer result points at
// is fetched from there, and only there is it covered by the indexers class.
func indexerHostOf(st *store.Store) func(ctx context.Context, host string) bool {
	repo := indexers.NewRepo(st)
	return func(ctx context.Context, host string) bool {
		list, err := repo.List(ctx)
		if err != nil {
			return false
		}
		for _, ix := range list {
			if u, err := url.Parse(strings.TrimSpace(ix.URL)); err == nil && strings.EqualFold(u.Hostname(), host) {
				return true
			}
		}
		return false
	}
}

// storedUnverifiedTLS lists the classes the stored switch has off, for the diagnostics warning.
func storedUnverifiedTLS(ctx context.Context, sets *settings.Store) []string {
	raw, err := sets.String(ctx, settings.KeyVerifyTLS, "")
	if err != nil || raw == "" {
		return nil
	}
	var s tlsverify.Setting
	if json.Unmarshal([]byte(raw), &s) != nil {
		return nil
	}
	var off []string
	for _, c := range s.Normalize().Off() {
		off = append(off, string(c))
	}
	return off
}
