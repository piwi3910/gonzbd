package main

// Wiring of the Settings panes (GONZBD-137): per-category engine policies,
// the stored backups with live restore, the watched folder that can be
// changed at run time and the clients seen on the SABnzbd API.

import (
	"context"
	"log/slog"
	"sync"

	"github.com/piwi3910/gonzbd/internal/api"
	"github.com/piwi3910/gonzbd/internal/backup"
	"github.com/piwi3910/gonzbd/internal/categories"
	"github.com/piwi3910/gonzbd/internal/engine"
	"github.com/piwi3910/gonzbd/internal/intake"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/settings"
	"github.com/piwi3910/gonzbd/internal/stages"
)

// categoryPolicies gives the engine the speed cap, start order flag and
// position of every category. A failed read keeps the last good answer: a
// busy database must not lift every cap.
func categoryPolicies(repo *categories.Repo) func(context.Context) map[string]engine.CategoryPolicy {
	var mu sync.Mutex
	var last map[string]engine.CategoryPolicy
	return func(ctx context.Context) map[string]engine.CategoryPolicy {
		list, err := repo.List(ctx)
		mu.Lock()
		defer mu.Unlock()
		if err != nil {
			return last
		}
		m := make(map[string]engine.CategoryPolicy, len(list))
		for _, c := range list {
			m[engine.PolicyKey(c.Name)] = engine.CategoryPolicy{SpeedCap: c.SpeedCap, StartBeforeLower: c.StartBeforeLower, Order: c.Order}
		}
		last = m
		return m
	}
}

// directUnpackFor says whether a job starts direct unpack: the job's own
// setting (GONZBD-158), else the category's, else the post-processing default
// (the configuration's value until one is stored in the settings).
func directUnpackFor(ctx context.Context, repo *categories.Repo, sets *settings.Store, configDefault bool, j job.Job) bool {
	if j.DirectUnpack != nil {
		return *j.DirectUnpack
	}
	if c, err := repo.Get(ctx, j.Category); err == nil && c.DirectUnpack != nil {
		return *c.DirectUnpack
	}
	p, err := sets.PostProcess(ctx, configDefault)
	if err != nil {
		return configDefault
	}
	return p.DirectUnpack
}

// directUnpackArchivesOn says whether 7z and ZIP sets unpack early, where direct
// unpack is on at all: the post-processing setting, on until one is stored. A
// failure to read it leaves them on.
func directUnpackArchivesOn(ctx context.Context, sets *settings.Store) bool {
	on, err := sets.DirectUnpackArchives(ctx)
	return err != nil || on
}

// hardLinkFor says whether a job links its verified files into the output
// folder while it downloads: the category's switch, else the post-processing
// default (GONZBD-188). A failure to read the settings means no.
func hardLinkFor(ctx context.Context, repo *categories.Repo, sets *settings.Store, j job.Job) bool {
	if c, err := repo.Get(ctx, j.Category); err == nil && c.HardLink != nil {
		return *c.HardLink
	}
	on, err := sets.HardLinkDefault(ctx)
	return err == nil && on
}

// cleanPrefs says which optional clean-up steps run for a job's output: the
// category's switch, else the post-processing default (GONZBD-175, GONZBD-177).
// A failure to read the settings switches renaming and removal off: both are
// conveniences that never decide whether a job completes.
func cleanPrefs(ctx context.Context, repo *categories.Repo, sets *settings.Store, configDefault bool, j job.Job) stages.Prefs {
	p, err := sets.PostProcess(ctx, configDefault)
	if err != nil {
		return stages.Prefs{}
	}
	out := stages.Prefs{Deobfuscate: p.Deobfuscate, SkipExt: settings.ParseExtList(p.DeobfuscateSkipExt), RemoveSamples: p.RemoveSamples}
	if c, err := repo.Get(ctx, j.Category); err == nil {
		if c.Deobfuscate != nil {
			out.Deobfuscate = *c.Deobfuscate
		}
		if c.RemoveSamples != nil {
			out.RemoveSamples = *c.RemoveSamples
		}
	}
	return out
}

// stagePolicy gives the extract stage the password list, the encrypted
// archive action of the job's category (else the global one) and the unwanted
// extension rules, read when each job is processed (GONZBD-174, GONZBD-176).
// A failed read of the list or the rules means none for this job, a failed
// read of the action means the default, "fail": the job never skips a check
// the user asked for by acting on a guess in the permissive direction.
func stagePolicy(repo *categories.Repo, sets *settings.Store, logger *slog.Logger) func(context.Context, job.Job) stages.Policy {
	return func(ctx context.Context, j job.Job) stages.Policy {
		p := stages.Policy{EncryptedAction: settings.EncryptedFail}
		var err error
		if p.Passwords, err = sets.Passwords(ctx); err != nil {
			logger.Warn("reading the password list", "err", err)
		}
		if p.PasswordAttempts, err = sets.PasswordAttempts(ctx); err != nil {
			logger.Warn("reading the password attempts", "err", err)
		}
		if p.Unwanted, err = sets.Unwanted(ctx); err != nil {
			logger.Warn("reading the unwanted extensions", "err", err)
		}
		if a, err := sets.EncryptedAction(ctx); err == nil {
			p.EncryptedAction = a
		}
		if c, err := repo.Get(ctx, j.Category); err == nil && settings.ValidEncryptedAction(c.EncryptedAction) {
			p.EncryptedAction = c.EncryptedAction
		}
		return p
	}
}

// restoreHook returns backup.ServiceOptions.BeforeRestore. It pauses
// downloads and post-processing and stops running work, and the function it
// returns, called after the database was replaced, re-reads what the app
// keeps of the database, re-checks the queue as at start-up (reconciliation)
// and brings downloads back to what they were before.
func (a *app) restoreHook(ctl *controller, sets *settings.Store, watch *intake.WatchController, configWatchDir string, logger *slog.Logger) func(context.Context) (func(context.Context) (backup.RestoreOutcome, error), error) {
	return func(ctx context.Context) (func(context.Context) (backup.RestoreOutcome, error), error) {
		wasDL, err := sets.DownloadsPaused(ctx)
		if err != nil {
			return nil, err
		}
		wasPP, err := sets.PostProcessingPaused(ctx)
		if err != nil {
			return nil, err
		}
		ctl.PauseDownloads(true)
		ctl.PausePostProcessing(true)
		if a.plugins != nil {
			a.plugins.StopAll() // the restore replaces their files and data (GONZBD-199)
		}
		if err := a.engine.Quiesce(ctx); err != nil {
			a.engine.Unquiesce()
			ctl.PauseDownloads(wasDL)
			ctl.PausePostProcessing(wasPP)
			if a.plugins != nil {
				_ = a.plugins.Reload(ctx)
			}
			return nil, err
		}
		// Work in the post-processing stages reads and writes job rows too.
		if busy, lerr := a.jobs.List(ctx, job.ListFilter{States: []job.State{job.Verifying, job.Repairing, job.Extracting, job.Finalizing}}); lerr == nil {
			for _, j := range busy {
				a.pipe.Cancel(j.ID)
			}
		}
		return func(ctx context.Context) (backup.RestoreOutcome, error) {
			out := backup.RestoreOutcome{WasPaused: wasDL}
			// The pause flags are the operator's, not the backup's: they go
			// back to what they were. The limit comes from the backup.
			var first error
			keep := func(err error) {
				if err != nil && first == nil {
					first = err
				}
			}
			keep(sets.SetPostProcessingPaused(ctx, wasPP))
			keep(sets.SetDownloadsPaused(ctx, wasDL))
			if a.plugins != nil {
				keep(a.plugins.Reload(ctx))
			}
			keep(a.servers.Reload(ctx))
			keep(a.tuner.Load(ctx))
			if limit, err := sets.BandwidthLimit(ctx); err == nil {
				ctl.SetBandwidthLimit(limit)
			} else {
				keep(err)
			}
			if ws, _, err := api.EffectiveWatch(ctx, sets, configWatchDir); err == nil {
				watch.Apply(ws)
			} else {
				keep(err)
			}
			rep, err := a.engine.Reconcile(ctx)
			keep(err)
			out.Requeued = len(rep.Requeued)
			if _, err := a.pipe.Reconcile(ctx); err != nil {
				keep(err)
			}
			logger.Info("restore: queue re-checked", "requeued", len(rep.Requeued), "failed", len(rep.Failed), "recovered", len(rep.Recovered))
			ctl.PausePostProcessing(wasPP)
			ctl.PauseDownloads(wasDL)
			a.engine.Unquiesce()
			out.Resumed = !wasDL
			return out, first
		}, nil
	}
}
