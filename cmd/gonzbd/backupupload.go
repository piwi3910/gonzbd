package main

import (
	"context"
	"fmt"

	"github.com/piwi3910/gonzbd/internal/activity"
	"github.com/piwi3910/gonzbd/internal/backup"
)

// noteBackupUpload records the outcome of a backup upload in the activity
// log (GONZBD-213). A failure is the event "Backup upload failed", which
// notification channels can subscribe to; the text carries no credentials
// (the uploader scrubs it).
func noteBackupUpload(ctx context.Context, svc *activity.Service, r backup.Report) {
	e := activity.Event{Source: activity.SourceBackup, TargetType: "backup_destination", TargetID: r.Destination.ID}
	if r.Err != nil {
		e.Type, e.Level = "backup.upload_failed", activity.LevelError
		e.Title = "Backup upload failed: " + r.Destination.Name
		e.Detail = fmt.Sprintf("%s: %v", r.File, r.Err)
	} else {
		e.Type, e.Level = "backup.uploaded", activity.LevelSuccess
		e.Title = "Backup uploaded to " + r.Destination.Name
		e.Detail = fmt.Sprintf("%s (%s)", r.File, activity.FormatBytes(r.Bytes))
		if r.Removed > 0 {
			e.Detail += fmt.Sprintf("; retention deleted %d old backup(s) there", r.Removed)
		}
	}
	svc.Note(ctx, e)
}
