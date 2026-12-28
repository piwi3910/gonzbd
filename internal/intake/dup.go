package intake

import (
	"context"
	"errors"

	"github.com/piwi3910/gonzo/internal/categories"
	"github.com/piwi3910/gonzo/internal/job"
)

// Duplicate handling (GONZBD-181). A submission is a duplicate when it is the
// same NZB content or the same name and size (see FindDuplicate), or, with
// smart matching, the same movie (title and year) or episode (series, season
// and episode, or air date) as a job that is not failed or cancelled. What
// happens is the action of the job's category, or the global default:
//
//	refuse  an exact copy is refused with ErrDuplicate; a similar release is added (the default)
//	allow   add it, with a note on the job naming the original
//	pause   add it paused, until the user decides
//	fail    add it as failed, so it shows in the history and the client is told
//	backup  add it paused; it returns to the queue when the original fails
//
// Every action but refuse applies to exact copies and similar releases alike.
// A PROPER or REPACK of a release passes once: it is a duplicate only of
// another PROPER or REPACK.

// duplicateAction is the action for a job of the category: the category's own
// or the global default.
func (s *Service) duplicateAction(ctx context.Context, category string) string {
	if s.o.Categories != nil {
		c, err := s.o.Categories.Get(ctx, category)
		if errors.Is(err, categories.ErrNotFound) {
			c, err = s.o.Categories.Get(ctx, "")
		}
		if err == nil && categories.ValidDuplicateAction(c.DuplicateAction) {
			return c.DuplicateAction
		}
	}
	if s.o.DuplicateAction != nil {
		if a := s.o.DuplicateAction(ctx); categories.ValidDuplicateAction(a) {
			return a
		}
	}
	return "refuse"
}

// findDuplicate looks for the job a download duplicates: an exact copy first
// (same NZB, or same name and size), then, when smart is set, the most
// recently updated job that is the same release. selfID, when set, is left
// out. It returns nil when there is none.
func (s *Service) findDuplicate(ctx context.Context, hash, name string, bytes int64, selfID string, smart bool) (*job.Dup, error) {
	ex, ok, err := s.o.Jobs.FindDuplicate(ctx, hash, name, bytes, selfID)
	if err != nil {
		return nil, err
	}
	if ok {
		by := job.DupByName
		if hash != "" && ex.NZBHash == hash {
			by = job.DupReasonFor(hash)
		}
		return &job.Dup{OriginalID: ex.ID, OriginalName: ex.Name, Reason: by}, nil
	}
	if !smart {
		return nil, nil
	}
	if ParseRelease(name).Key == "" {
		return nil, nil
	}
	cands, err := s.o.Jobs.DuplicateCandidates(ctx)
	if err != nil {
		return nil, err
	}
	if c, detail, ok := SmartMatch(cands, name, selfID); ok {
		return &job.Dup{OriginalID: c.ID, OriginalName: c.Name, Reason: job.DupBySmart, Detail: detail}, nil
	}
	return nil, nil
}

// SmartMatch returns the most recently updated candidate that is the same
// release as name (the same movie, episode or air date; see ParseRelease) and
// what matched ("Some Show S02E05"). selfID is left out. The first PROPER or
// REPACK of a release passes: it only matches another PROPER or REPACK.
func SmartMatch(cands []job.Candidate, name, selfID string) (c job.Candidate, detail string, ok bool) {
	rel := ParseRelease(name)
	if rel.Key == "" {
		return c, "", false
	}
	for _, c := range cands { // most recently updated first
		if c.ID == selfID {
			continue
		}
		other := ParseRelease(c.Name)
		if other.Key != rel.Key {
			continue
		}
		if rel.Proper && !other.Proper {
			continue
		}
		return c, rel.Detail, true
	}
	return c, "", false
}

// DuplicateActions returns the duplicate action that applies to a job of each
// category (see duplicateAction), keyed by category name; the key "" is the
// global default, which a job without a category of its own gets.
func (s *Service) DuplicateActions(ctx context.Context) map[string]string {
	out := map[string]string{"": s.duplicateAction(ctx, "")}
	if s.o.Categories == nil {
		return out
	}
	list, err := s.o.Categories.List(ctx)
	if err != nil {
		return out
	}
	for _, c := range list {
		if c.Name != categories.Default {
			out[c.Name] = s.duplicateAction(ctx, c.Name)
		}
	}
	return out
}

// decideDuplicate looks for the original of a download and applies the
// category's action: it returns the duplicate to record with the new job (nil
// when it is not one) or an *ErrDuplicate when the action is refuse and the
// download is an exact copy.
func (s *Service) decideDuplicate(ctx context.Context, category, hash, name string, bytes int64, selfID string) (*job.Dup, error) {
	act := s.duplicateAction(ctx, category)
	dup, err := s.findDuplicate(ctx, hash, name, bytes, selfID, act != "refuse")
	if err != nil || dup == nil {
		return nil, err
	}
	if act == "refuse" {
		return nil, &ErrDuplicate{ExistingID: dup.OriginalID, ExistingName: dup.OriginalName, By: dup.Reason}
	}
	dup.Action = act
	return dup, nil
}
