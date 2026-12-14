package main

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"

	"github.com/piwi3910/gonzbd/internal/categories"
	"github.com/piwi3910/gonzbd/internal/intake"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/plugins"
	"github.com/piwi3910/gonzbd/internal/postproc"
)

// pluginHooks connects the plugin manager (GONZBD-197) to the paths a plugin
// may change. The manager is made after the engine and the pipeline, so it is
// set later; until then, and without plugins, every hook does nothing.
type pluginHooks struct {
	m atomic.Pointer[plugins.Manager]
}

func pluginJobInfo(j job.Job) plugins.JobInfo {
	return plugins.JobInfo{ID: j.ID, Name: j.Name, Category: j.Category, State: string(j.State), Priority: j.Priority, Bytes: j.Bytes}
}

// beforeStart is engine.Options.BeforeStart: the job.added hook runs on the
// job's own goroutine, so a slow plugin never holds up another job. It returns
// the job as it is after the plugins, and false when it left the downloading
// state (a plugin paused or failed it) and must not start now.
func (p *pluginHooks) beforeStart(ctx context.Context, jobs *job.Repo, j job.Job) (job.Job, bool) {
	m := p.m.Load()
	if m == nil {
		return j, true
	}
	m.JobAdded(ctx, pluginJobInfo(j))
	cur, err := jobs.Get(ctx, j.ID)
	if err != nil {
		return j, true
	}
	return cur, cur.State == job.Downloading
}

// finalize wraps the pipeline's finalize step with the postprocess.before_publish
// hook: the plugins run first, and the output is published from the job as
// they left it. A plugin that fails the job ends the stage with a permanent
// error carrying its reason.
func (p *pluginHooks) finalize(next func(context.Context, job.Job) error, jobs *job.Repo) func(context.Context, job.Job) error {
	return func(ctx context.Context, j job.Job) error {
		m := p.m.Load()
		if m == nil {
			return next(ctx, j)
		}
		if why := m.RunSync(ctx, plugins.HookBeforePublish, pluginJobInfo(j)); why != "" {
			return postproc.Permanent(errors.New("a plugin failed the job before it was published: " + why))
		}
		if cur, err := jobs.Get(ctx, j.ID); err == nil {
			j = cur
		}
		return next(ctx, j)
	}
}

// pluginJobs is plugins.Jobs over the job repository and the categories.
type pluginJobs struct {
	jobs   *job.Repo
	intake *intake.Service
}

func (p pluginJobs) Get(ctx context.Context, id string) (plugins.JobInfo, error) {
	j, err := p.jobs.Get(ctx, id)
	if err != nil {
		return plugins.JobInfo{}, err
	}
	return pluginJobInfo(j), nil
}

// Apply changes the job like the API's PATCH does: a category brings its
// destination, and a failure ends the job with its explanation.
func (p pluginJobs) Apply(ctx context.Context, id string, c plugins.JobChange) error {
	j, err := p.jobs.Get(ctx, id)
	if err != nil {
		return err
	}
	var u job.Update
	if c.Name != nil {
		u.Name = c.Name
	}
	if c.Category != nil {
		label, dir, err := p.category(ctx, *c.Category)
		if err != nil {
			return err
		}
		u.Category, u.OutputDir = &label, &dir
	}
	if !u.Empty() {
		if err := p.jobs.Update(ctx, id, u); err != nil {
			return err
		}
	}
	if c.Priority != nil {
		if err := p.jobs.SetPriority(ctx, id, *c.Priority); err != nil {
			return err
		}
	}
	if c.Pause != nil && *c.Pause && j.State != job.Paused {
		if err := p.jobs.Pause(ctx, id); err != nil {
			return err
		}
	}
	if c.Fail != nil {
		return p.jobs.Fail(ctx, id, job.CodeFailed, "a plugin failed the job: "+*c.Fail)
	}
	return nil
}

func (p pluginJobs) category(ctx context.Context, name string) (label, dir string, err error) {
	cats := p.intake.Categories()
	if cats == nil {
		return "", "", errors.New("this server has no categories")
	}
	c, err := cats.Get(ctx, name)
	if errors.Is(err, categories.ErrNotFound) {
		return "", "", fmt.Errorf("%q is not a category", name)
	}
	if err != nil {
		return "", "", err
	}
	if dir, err = p.intake.CategoryDir(c.Dir); err != nil {
		return "", "", err
	}
	label = c.Name
	if label == categories.Default {
		label = ""
	}
	return label, dir, nil
}
