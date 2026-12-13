package api

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/schedule"
	"github.com/piwi3910/gonzbd/internal/storage"
)

// spaceControl is a controller that also holds intake for lack of space and
// lets the user resume anyway, like the engine does.
type spaceControl struct {
	*fakeControl
	held   string
	waived bool
}

func (c *spaceControl) StartHold() (string, bool) { return c.held, c.held != "" }
func (c *spaceControl) ResumeAnyway()             { c.waived = true }
func (c *spaceControl) IntakeWaived() bool        { return c.waived }

type settingsEnv struct {
	*storageEnv
	folders *storage.Folders
	svc     *storage.Service
	sched   *schedule.Scheduler
	ctl     *spaceControl
	other   string // a second writable folder to move to
}

type settingsBody struct {
	Settings           storage.Settings `json:"settings"`
	Defaults           storage.Settings `json:"defaults"`
	PreviousIncomplete []string         `json:"previous_incomplete"`
	Ownership          ownershipDTO     `json:"ownership"`
	Orphans            orphanScanDTO    `json:"orphans"`
	Warnings           []string         `json:"warnings"`
}

// newSettingsEnv builds an API whose folders come from the "environment" and
// can be changed through PUT /api/v1/storage/settings.
func newSettingsEnv(t *testing.T) *settingsEnv {
	t.Helper()
	se := newStorageEnv(t, 0)
	other := filepath.Join(filepath.Dir(se.inc), "other")
	if err := os.MkdirAll(other, 0o750); err != nil {
		t.Fatal(err)
	}
	folders := storage.NewFolders(storage.Settings{IncompleteDir: se.inc, CompleteDir: se.comp, MinFreeBytes: 1 << 30})
	svc := storage.NewService(se.st, folders)
	sched := schedule.New(schedule.Options{Repo: schedule.NewRepo(se.st), Apply: se.ctl, Settings: se.set, Floor: svc})
	ctl := &spaceControl{fakeControl: se.ctl}
	se.mux = http.NewServeMux()
	se.api = New(Options{
		Jobs: se.jobs, Control: ctl, Settings: se.set, Schedule: sched,
		Folders: folders, Storage: svc, Store: se.st,
		StorageDirs: []StorageDir{
			{Role: "temp", Path: se.tmp},
			{Role: "incomplete", Path: se.inc},
			{Role: "complete", Path: se.comp},
		},
		StorageProgress: func(string) (int64, int64, bool) { return 0, 0, false },
	})
	se.api.chownCheck = func() bool { return false }
	se.api.Routes(se.mux)
	return &settingsEnv{storageEnv: se, folders: folders, svc: svc, sched: sched, ctl: ctl, other: other}
}

func (se *settingsEnv) put(t *testing.T, body string, want int) settingsBody {
	t.Helper()
	var out settingsBody
	se.json(t, "PUT", "/api/v1/storage/settings", body, want, &out)
	return out
}

func (se *settingsEnv) get(t *testing.T) settingsBody {
	t.Helper()
	var out settingsBody
	se.json(t, "GET", "/api/v1/storage/settings", "", 200, &out)
	return out
}

// Fails if the incomplete or complete folder stops being a stored setting that
// the environment only seeds, if a folder that is missing, not a folder, not
// writable, relative or nested is accepted, if a running job's files stop
// being found where they are after the folder changed (or a new job stops
// using the new folder), or if the change is lost on restart.
func TestStorageFoldersRuntime(t *testing.T) {
	se := newSettingsEnv(t)

	// The environment gives the initial values.
	got := se.get(t)
	if got.Settings.IncompleteDir != se.inc || got.Settings.CompleteDir != se.comp || got.Defaults.IncompleteDir != se.inc {
		t.Fatalf("initial settings %+v", got)
	}

	// A running job has files in the old incomplete folder.
	running := se.queued(t, "running", 1000)
	real := func(p string) string { // t.TempDir may sit behind a symlink (macOS /var)
		r, err := filepath.EvalSymlinks(p)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	oldDir := filepath.Join(real(se.inc), running.ID)
	if err := os.MkdirAll(oldDir, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(oldDir, "a.bin"), []byte("partial"), 0o600); err != nil {
		t.Fatal(err)
	}

	// What must be refused, with the field at fault.
	file := filepath.Join(se.other, "a-file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for name, c := range map[string]struct{ body, field string }{
		"missing":  {`{"incomplete_dir":"` + filepath.Join(se.other, "nope") + `"}`, "incomplete_dir"},
		"a file":   {`{"complete_dir":"` + file + `"}`, "complete_dir"},
		"relative": {`{"incomplete_dir":"downloads/incomplete"}`, "incomplete_dir"},
		"dotdot":   {`{"complete_dir":"` + se.other + `/../x"}`, "complete_dir"},
		"nested":   {`{"complete_dir":"` + se.inc + `"}`, "complete_dir"},
	} {
		var eb errorBody
		se.json(t, "PUT", "/api/v1/storage/settings", c.body, http.StatusBadRequest, &eb)
		if eb.Field != c.field {
			t.Errorf("%s: field %q, want %q (%s)", name, eb.Field, c.field, eb.Error)
		}
	}
	if os.Geteuid() != 0 { // root can write anywhere
		ro := filepath.Join(se.other, "readonly")
		if err := os.Mkdir(ro, 0o500); err != nil {
			t.Fatal(err)
		}
		var eb errorBody
		se.json(t, "PUT", "/api/v1/storage/settings", `{"incomplete_dir":"`+ro+`"}`, http.StatusBadRequest, &eb)
		if eb.Field != "incomplete_dir" || !strings.Contains(eb.Error, "not writable") {
			t.Errorf("read-only folder: %+v", eb)
		}
	}
	if se.get(t).Settings.IncompleteDir != se.inc {
		t.Fatal("a refused save changed the folder")
	}

	// A good change applies at once.
	out := se.put(t, `{"incomplete_dir":"`+se.other+`"}`, 200)
	if out.Settings.IncompleteDir != se.other || len(out.PreviousIncomplete) != 1 || out.PreviousIncomplete[0] != se.inc {
		t.Fatalf("after the change %+v", out)
	}
	if got := se.folders.Incomplete(); got != se.other {
		t.Fatalf("live incomplete folder %q", got)
	}
	// The running job keeps its files where they are; a new job uses the new folder.
	if p, err := se.folders.JobDir(running.ID); err != nil || p != oldDir {
		t.Fatalf("running job dir %q (%v), want %q", p, err, oldDir)
	}
	if p, err := se.folders.JobDir("nzo_new"); err != nil || p != filepath.Join(real(se.other), "nzo_new") {
		t.Fatalf("new job dir %q (%v)", p, err)
	}
	// The dashboard and the job page show where the files are.
	var detail struct {
		Detail struct {
			IncompleteDir string `json:"incomplete_dir"`
		} `json:"detail"`
	}
	se.json(t, "GET", "/api/v1/jobs/"+running.ID, "", 200, &detail)
	if real(detail.Detail.IncompleteDir) != oldDir {
		t.Fatalf("job detail shows %q, want %q", detail.Detail.IncompleteDir, oldDir)
	}
	// The earlier folder is still scanned for orphans, and the running job's
	// directory there is not one.
	found, err := se.api.stor.find(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for _, o := range found {
		if strings.HasPrefix(o.Path, oldDir) {
			t.Fatalf("a running job's files were listed as an orphan: %+v", o)
		}
	}
	var dirs struct {
		Dirs []storageDirDTO `json:"dirs"`
	}
	se.json(t, "GET", "/api/v1/storage", "", 200, &dirs)
	for _, d := range dirs.Dirs {
		if d.Role == "incomplete" && d.Path != se.other {
			t.Fatalf("GET /storage shows incomplete %q", d.Path)
		}
	}

	// It survives a restart: a new process starts from the environment again,
	// and what was stored wins over it.
	again := storage.NewFolders(storage.Settings{IncompleteDir: se.inc, CompleteDir: se.comp})
	if err := storage.NewService(se.st, again).Load(context.Background(), 0); err != nil {
		t.Fatal(err)
	}
	if again.Incomplete() != se.other || len(again.IncompleteRoots()) != 2 {
		t.Fatalf("after a restart: %v", again.IncompleteRoots())
	}
	if p, _ := again.JobDir(running.ID); real(p) != oldDir {
		t.Fatalf("after a restart the running job's dir is %q", p)
	}
}

// Fails if "Pause intake below" and the scheduler's "pause when disk below"
// stop being one setting (a change in either pane must show in the other),
// if a percentage stops being a share of the volume, or if the engine's floor
// stops following a change without a restart.
func TestMinFreeRuntime(t *testing.T) {
	se := newSettingsEnv(t)

	// From the Storage pane to the scheduler.
	se.put(t, `{"min_free_bytes":5368709120}`, 200)
	var ov schedule.Overrides
	se.json(t, "GET", "/api/v1/schedule/overrides", "", 200, &ov)
	if ov.LowDisk.MinFreeBytes != 5368709120 || se.sched.DiskFloor() != 5368709120 {
		t.Fatalf("the scheduler sees %d / %d", ov.LowDisk.MinFreeBytes, se.sched.DiskFloor())
	}
	if got := se.folders.Floor(nil); got != 5368709120 {
		t.Fatalf("floor %d", got)
	}

	// From the scheduler to the Storage pane.
	ov.LowDisk.MinFreeBytes = 2 << 30
	body, err := json.Marshal(ov)
	if err != nil {
		t.Fatal(err)
	}
	var back schedule.Overrides
	se.json(t, "PUT", "/api/v1/schedule/overrides", string(body), 200, &back)
	if got := se.get(t).Settings.MinFreeBytes; got != 2<<30 {
		t.Fatalf("the Storage pane shows %d after the scheduler changed it", got)
	}
	if se.folders.Get().MinFreePercent != 0 {
		t.Fatal("a byte threshold from the scheduler left a percentage behind")
	}

	// A share of the volume: the larger of the two applies.
	se.put(t, `{"min_free_bytes":1073741824,"min_free_percent":8}`, 200)
	total := func(string) (uint64, error) { return 100 << 30, nil }
	if got, want := se.folders.Floor(total), int64(8<<30); got != want {
		t.Fatalf("8%% of 100 GiB = %d, want %d", got, want)
	}
	if got := se.folders.Floor(func(string) (uint64, error) { return 4 << 30, nil }); got != 1<<30 {
		t.Fatalf("on a small volume the byte threshold wins, got %d", got)
	}

	// Typos are refused.
	for _, body := range []string{`{"min_free_percent":80}`, `{"min_free_bytes":-1}`, `{"reserve_factor":0.5}`, `{"file_mode":"0000"}`, `{"file_owner":"bob"}`} {
		se.put(t, body, http.StatusBadRequest)
	}

	// Stored: a restart reads it back instead of the environment's value.
	again := storage.NewFolders(storage.Settings{IncompleteDir: se.inc, CompleteDir: se.comp, MinFreeBytes: 1 << 20})
	if err := storage.NewService(se.st, again).Load(context.Background(), 0); err != nil {
		t.Fatal(err)
	}
	if g := again.Get(); g.MinFreeBytes != 1<<30 || g.MinFreePercent != 8 {
		t.Fatalf("after a restart %+v", g)
	}
}

// Fails if the reserve factor stops being stored, or stops reaching the
// space the job page and the forecast reserve for extraction.
func TestExtractionReserve(t *testing.T) {
	se := newSettingsEnv(t)
	pp := 2
	j, err := se.jobs.Create(context.Background(), job.NewJob{Name: "x", Bytes: 1000, NZB: []byte(sampleNZB), PostProcess: &pp})
	if err != nil {
		t.Fatal(err)
	}
	need := func() int64 {
		var d struct {
			Detail struct {
				SpaceNeededBytes int64 `json:"space_needed_bytes"`
			} `json:"detail"`
		}
		se.json(t, "GET", "/api/v1/jobs/"+j.ID, "", 200, &d)
		return d.Detail.SpaceNeededBytes
	}
	if got := need(); got != 1000+1100 {
		t.Fatalf("default reserve: need %d, want 2100", got)
	}
	out := se.put(t, `{"reserve_factor":2}`, 200)
	if out.Settings.ReserveFactor != 2 {
		t.Fatalf("stored factor %v", out.Settings.ReserveFactor)
	}
	if got := need(); got != 1000+2000 {
		t.Fatalf("2x reserve: need %d, want 3000", got)
	}
}

// Fails if the weekly scan stops running only when due, stops recording what
// it found, removes files without the cleanup option, or removes anything a
// job owns.
func TestWeeklyOrphanScan(t *testing.T) {
	se := newSettingsEnv(t)
	owned := se.queued(t, "owned", 1000)
	ownedDir := filepath.Join(se.inc, owned.ID)
	stray := filepath.Join(se.inc, "stray-leftover")
	for _, d := range []string{ownedDir, stray} {
		if err := os.MkdirAll(d, 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(d, "f.bin"), make([]byte, 4096), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	now := time.Date(2026, 5, 1, 3, 0, 0, 0, time.UTC)
	se.api.stor.now = func() time.Time { return now }
	ctx := context.Background()

	if se.api.stor.weeklyScan(ctx) {
		t.Fatal("scanned with the setting off")
	}
	se.put(t, `{"orphan_scan":true}`, 200)
	if !se.api.stor.weeklyScan(ctx) {
		t.Fatal("did not scan with the setting on")
	}
	out := se.get(t)
	if out.Orphans.Found != 1 || out.Orphans.Bytes != 4096 || out.Orphans.LastScanAt == nil {
		t.Fatalf("recorded %+v", out.Orphans)
	}
	if out.Orphans.NextScanAt == nil || !out.Orphans.NextScanAt.Equal(now.Add(7*24*time.Hour)) {
		t.Fatalf("next scan %v", out.Orphans.NextScanAt)
	}
	for _, p := range []string{stray, ownedDir} {
		if _, err := os.Stat(p); err != nil {
			t.Fatalf("a scan without cleanup removed %s", p)
		}
	}

	// Not due again until a week has passed.
	now = now.Add(6 * 24 * time.Hour)
	if se.api.stor.weeklyScan(ctx) {
		t.Fatal("scanned again after six days")
	}

	// A week later, with cleanup on, the orphan goes and the job's files stay.
	se.put(t, `{"orphan_cleanup":true}`, 200)
	now = now.Add(2 * 24 * time.Hour)
	if !se.api.stor.weeklyScan(ctx) {
		t.Fatal("did not scan after a week")
	}
	if _, err := os.Stat(stray); !os.IsNotExist(err) {
		t.Fatalf("the orphan was not removed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(ownedDir, "f.bin")); err != nil {
		t.Fatalf("a job's file was removed: %v", err)
	}
	if got := se.get(t).Orphans; got.Found != 0 || got.Bytes != 0 {
		t.Fatalf("recorded after cleanup %+v", got)
	}
}

// Fails if the owner and mode stop being stored and reported, or if the API
// stops saying clearly that an owner cannot be applied without the privilege.
func TestOwnershipSettings(t *testing.T) {
	se := newSettingsEnv(t)
	out := se.put(t, `{"file_owner":"1000:1000","file_mode":"0664"}`, 200)
	if out.Settings.FileOwner != "1000:1000" || out.Settings.FileMode != "0664" {
		t.Fatalf("stored %+v", out.Settings)
	}
	if out.Ownership.CanChangeOwner || out.Ownership.Note == "" || len(out.Warnings) != 1 {
		t.Fatalf("without the privilege the owner is not applied and the reply says so: %+v", out)
	}
	se.api.chownCheck = func() bool { return true }
	out = se.put(t, `{"file_mode":"0640"}`, 200)
	if !out.Ownership.CanChangeOwner || len(out.Warnings) != 0 {
		t.Fatalf("with the privilege: %+v", out)
	}
}

// Fails if the queue cannot tell that intake is held for lack of space (with
// the folder, its fill, what jobs need and what could be cleaned), if "Resume
// anyway" does not release the hold, or if the cleanup list stops being only
// what no job owns.
func TestIntakePausedForSpace(t *testing.T) {
	se := newSettingsEnv(t)
	owned := se.queued(t, "owned", 1000)
	if err := os.MkdirAll(filepath.Join(se.inc, owned.ID), 0o750); err != nil {
		t.Fatal(err)
	}
	stray := filepath.Join(se.inc, "stray-leftover")
	if err := os.MkdirAll(stray, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stray, "f.bin"), make([]byte, 8192), 0o600); err != nil {
		t.Fatal(err)
	}
	se.put(t, `{"min_free_bytes":20000}`, 200)

	free := uint64(100000)
	se.api.stor.free = func(string) (uint64, error) { return free, nil }
	se.api.stor.total = func(string) (uint64, error) { return 1000000, nil }

	var st struct {
		Intake intakeDTO `json:"intake"`
	}
	se.json(t, "GET", "/api/v1/storage", "", 200, &st)
	if st.Intake.Paused || st.Intake.OrphanBytes != 0 {
		t.Fatalf("paused with plenty of space: %+v", st.Intake)
	}

	free = 15000 // below the 20000 threshold
	se.json(t, "GET", "/api/v1/storage", "", 200, &st)
	in := st.Intake
	if !in.Paused || in.Waived || in.Role != "incomplete" || in.Path != se.inc {
		t.Fatalf("intake %+v", in)
	}
	if in.FreeBytes != 15000 || in.TotalBytes != 1000000 || in.UsedPercent != 99 || in.ThresholdBytes != 20000 || in.NeededBytes <= 0 {
		t.Fatalf("the numbers of the panel: %+v", in)
	}
	if in.OrphanCount != 1 || in.OrphanBytes != 8192 {
		t.Fatalf("what could be cleaned: %+v (the job's own directory must not be listed)", in)
	}

	// "Clean N GB of orphans": the dry run lists it, applying removes only it.
	var cl cleanupResponse
	se.json(t, "POST", "/api/v1/storage/cleanup", `{}`, 200, &cl)
	if len(cl.Orphans) != 1 || cl.TotalBytes != 8192 {
		t.Fatalf("dry run %+v", cl)
	}
	se.json(t, "POST", "/api/v1/storage/cleanup", `{"dry_run":false,"paths":["`+stray+`"]}`, 200, &cl)
	if cl.FreedBytes != 8192 {
		t.Fatalf("freed %+v", cl)
	}
	if _, err := os.Stat(filepath.Join(se.inc, owned.ID)); err != nil {
		t.Fatalf("the job's directory was removed: %v", err)
	}

	// "Resume anyway" releases the hold until space is back.
	var after intakeDTO
	se.json(t, "POST", "/api/v1/storage/intake/resume", `{}`, 200, &after)
	if !se.ctl.waived || after.Paused || !after.Waived {
		t.Fatalf("after resume anyway: %+v waived=%v", after, se.ctl.waived)
	}

	// The engine's own hold (free space on the complete folder) shows too.
	se2 := newSettingsEnv(t)
	se2.ctl.held = "only 3.0 GiB free on /downloads/complete, below the 5.0 GiB threshold; no new job starts until space returns"
	var st2 struct {
		Intake intakeDTO `json:"intake"`
	}
	se2.json(t, "GET", "/api/v1/storage", "", 200, &st2)
	if !st2.Intake.Paused || !strings.Contains(st2.Intake.Reason, "no new job starts") {
		t.Fatalf("engine hold: %+v", st2.Intake)
	}
}
