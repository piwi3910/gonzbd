package backup

import (
	"context"
	"fmt"
	"time"
)

// Schedule is the automatic backup setting a Service reads.
type Schedule func(ctx context.Context) (nightlyAt string, keepDays int, err error)

// ParseClock parses "HH:MM" (24 hour) into minutes after midnight.
func ParseClock(s string) (int, error) {
	t, err := time.Parse("15:04", s)
	if err != nil {
		return 0, fmt.Errorf("use a time like 02:30: %w", err)
	}
	return t.Hour()*60 + t.Minute(), nil
}

// RunNightly makes one backup a day at the scheduled local time and prunes
// the old nightly ones, until ctx ends. A day whose time passed while gonzbd
// was not running is made up at the next check. The schedule is read again
// every minute, so a change applies at once.
func (s *Service) RunNightly(ctx context.Context, sched Schedule) {
	t := time.NewTicker(time.Minute)
	defer t.Stop()
	for {
		s.NightlyOnce(ctx, sched)
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// NightlyOnce makes today's nightly backup if the time has come and it is
// not there yet, then prunes. RunNightly calls it every minute.
func (s *Service) NightlyOnce(ctx context.Context, sched Schedule) {
	at, keep, err := sched(ctx)
	if err != nil || at == "" {
		return
	}
	mins, err := ParseClock(at)
	if err != nil {
		return
	}
	now := s.o.Now()
	if now.Hour()*60+now.Minute() < mins {
		return
	}
	items, err := s.List()
	if err != nil {
		s.o.Logger.Warn("backup: listing for the nightly backup", "err", err)
		return
	}
	y, m, d := now.Date()
	for _, it := range items {
		if it.Kind != KindNightly {
			continue
		}
		if iy, im, id := it.CreatedAt.In(now.Location()).Date(); iy == y && im == m && id == d {
			return // today's is there
		}
	}
	if _, err := s.Create(ctx, KindNightly); err != nil {
		s.o.Logger.Error("backup: the nightly backup failed", "err", err)
		return
	}
	if n, err := s.Prune(keep); err != nil {
		s.o.Logger.Warn("backup: pruning nightly backups", "err", err)
	} else if n > 0 {
		s.o.Logger.Info("backup: old nightly backups removed", "count", n)
	}
}
