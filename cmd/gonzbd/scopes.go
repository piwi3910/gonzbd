package main

import (
	"github.com/piwi3910/gonzbd/internal/engine"
	"github.com/piwi3910/gonzbd/internal/postproc"
	"github.com/piwi3910/gonzbd/internal/schedule"
)

// scopeAdapter hands the category rules in force (GONZBD-144) to the engine,
// which holds back and caps downloads per category, and to the pipeline,
// which holds back post-processing per category.
type scopeAdapter struct {
	eng  *engine.Engine
	pipe *postproc.Pipeline
}

func (a scopeAdapter) SetScopes(sc schedule.Scopes) {
	out := engine.CategoryScopes{
		Holds:  make(map[string]engine.CategoryHold, len(sc.Holds)),
		Limits: make(map[string]engine.CategoryLimit, len(sc.Limits)),
	}
	for k, h := range sc.Holds {
		out.Holds[k] = engine.CategoryHold{RuleID: h.RuleID, RuleName: h.RuleName, IgnoreForce: h.IgnoreForce}
	}
	for k, l := range sc.Limits {
		out.Limits[k] = engine.CategoryLimit{RuleID: l.RuleID, BytesPerSec: l.BytesPerSec}
	}
	a.eng.SetCategoryScopes(out)
	pp := make(map[string]bool, len(sc.PostProcessing))
	for k := range sc.PostProcessing {
		pp[k] = true
	}
	a.pipe.SetCategoriesPaused(pp)
}
