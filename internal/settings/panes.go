package settings

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/piwi3910/gonzbd/internal/categories"
	"github.com/piwi3910/gonzbd/internal/unwanted"
)

// Keys of the Settings panes (GONZBD-137).
const (
	KeyHealthOnIntake     = "health_check_on_intake"
	KeySampleRate         = "health_sample_rate"
	KeyFailEarlyThreshold = "fail_early_threshold"
	KeyIncompleteAction   = "incomplete_action"
	KeyDirectUnpack       = "direct_unpack_default"
	// KeyDirectUnpackArchives switches direct unpack of 7z and ZIP sets, on
	// top of KeyDirectUnpack (which also governs RAR).
	KeyDirectUnpackArchives = "direct_unpack_archives"
	// KeyDeobfuscate switches the renaming of obfuscated files (GONZBD-175),
	// KeyDeobfuscateSkip lists the extensions it leaves alone and
	// KeyRemoveSamples switches the removal of sample files (GONZBD-177).
	KeyDeobfuscate     = "deobfuscate_default"
	KeyDeobfuscateSkip = "deobfuscate_skip_ext"
	KeyRemoveSamples   = "remove_samples_default"
	// KeyHardLink switches hard-linking verified files into the complete
	// folder while a job downloads (GONZBD-188).
	KeyHardLink = "hardlink_default"

	KeyWatchPath       = "watch_path"
	KeyWatchInterval   = "watch_interval_seconds"
	KeyWatchSubfolder  = "watch_category_from_subfolder"
	KeyBackupNightlyAt = "backup_nightly_at"
	KeyBackupKeepDays  = "backup_keep_days"
	KeyBackupLastNight = "backup_last_nightly"
	// KeyBackupDir is the folder backups are kept in ("" = <state dir>/backups).
	KeyBackupDir = "backup_dir"
	// KeyBackupSecrets is the removed Include secrets switch of GONZBD-156.
	// Since GONZBD-161 every backup holds the secrets; nothing reads or writes
	// the row, and one left in a database is harmless.
	KeyBackupSecrets    = "backup_include_secrets"
	defaultSampleRate   = 0.02
	defaultFailEarly    = 0.9
	defaultWatchSeconds = 10
	defaultKeepDays     = 14
)

// What to do with a job the intake health check finds incomplete.
const (
	ActionFail     = "fail"     // fail early, so the app that added it can pick another release
	ActionPause    = "pause"    // pause the job and leave the decision to the user
	ActionDownload = "download" // download anyway
)

// SampleMin is the fewest articles a health check samples per job.
const SampleMin = 50

// PostProcess are the post-processing switches of the Settings page.
type PostProcess struct {
	// HealthCheckOnIntake checks every new job against the servers before
	// it downloads.
	HealthCheckOnIntake bool `json:"health_check_on_intake"`
	// SampleRate is the share of a job's articles the check samples (at
	// least SampleMin), 0.001 to 1.
	SampleRate float64 `json:"sample_rate"`
	// SampleMin is SampleMin, reported for display.
	SampleMin int `json:"sample_min"`
	// FailEarlyThreshold is the predicted completeness, 0 to 1, below which
	// a job counts as incomplete even with its PAR2 blocks.
	FailEarlyThreshold float64 `json:"fail_early_threshold"`
	// IncompleteAction is ActionFail, ActionPause or ActionDownload.
	IncompleteAction string `json:"incomplete_action"`
	// DirectUnpack is the default for categories that do not say.
	DirectUnpack bool `json:"direct_unpack"`
	// DirectUnpackArchives is whether direct unpack also covers 7z and ZIP
	// sets (single, multi-volume 7z, spanned and byte-split ZIP). It applies
	// where direct unpack is on at all; off, those archives are extracted
	// after the download and RAR sets keep unpacking early.
	DirectUnpackArchives bool `json:"direct_unpack_archives"`
	// Deobfuscate renames files with obfuscated names (from RAR headers, the
	// NZB subject and file signatures) and names the largest media file
	// after the job. It is the default for categories that do not say.
	Deobfuscate bool `json:"deobfuscate"`
	// DeobfuscateSkipExt are extensions the rename to the job name skips,
	// separated by spaces or commas (".nfo .txt").
	DeobfuscateSkipExt string `json:"deobfuscate_skip_ext"`
	// RemoveSamples deletes sample and proof files after post-processing. It
	// is the default for categories that do not say.
	RemoveSamples bool `json:"remove_samples"`
	// HardLink links files that are complete and verified (PAR2, or CRC and
	// size without PAR2) and are not archives into the job's output folder
	// while the rest downloads. It needs the incomplete and the complete
	// folder on one filesystem. It is the default for categories that do not
	// say (GONZBD-188).
	HardLink bool `json:"hardlink"`
	// PasswordCount is how many passwords the list holds (the list itself is
	// a secret and is not part of this object), PasswordAttempts how many of
	// them are tried per archive (GONZBD-174).
	PasswordCount    int `json:"password_count"`
	PasswordAttempts int `json:"password_attempts"`
	// UnwantedMode is "off", "block" or "allow", UnwantedExtensions the list
	// (wildcards allowed) and UnwantedAction "pause" or "fail" (GONZBD-176).
	UnwantedMode       string   `json:"unwanted_mode"`
	UnwantedExtensions []string `json:"unwanted_extensions"`
	UnwantedAction     string   `json:"unwanted_action"`
	// EncryptedAction is "continue", "pause" or "fail": what happens to a job
	// whose archive is encrypted and no password opens. Categories override it.
	EncryptedAction string `json:"encrypted_action"`
	// DuplicateAction is what happens to a job that duplicates another one:
	// "refuse" (the default: an exact copy is refused, a similar release is
	// added), "allow", "pause", "fail" or "backup". Categories override it
	// (GONZBD-181).
	DuplicateAction string `json:"duplicate_action"`
}

// ParseExtList splits a list of extensions separated by spaces, commas or
// semicolons into lower-case extensions with a dot, without duplicates.
func ParseExtList(s string) []string {
	var out []string
	seen := map[string]bool{}
	for _, f := range strings.FieldsFunc(s, func(r rune) bool { return r == ' ' || r == ',' || r == ';' || r == '\n' || r == '\t' }) {
		e := strings.ToLower(strings.TrimPrefix(f, "."))
		if e == "" || seen[e] {
			continue
		}
		seen[e] = true
		out = append(out, "."+e)
	}
	return out
}

func validExtList(s string) bool {
	if len(s) > 500 {
		return false
	}
	for _, f := range strings.FieldsFunc(s, func(r rune) bool { return r == ' ' || r == ',' || r == ';' || r == '\n' || r == '\t' }) {
		e := strings.TrimPrefix(f, ".")
		if e == "" || len(e) > 10 {
			return false
		}
		for _, r := range e {
			if (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') && (r < '0' || r > '9') {
				return false
			}
		}
	}
	return true
}

// Validate reports why p cannot be stored, naming the JSON field.
func (p PostProcess) Validate() (field, msg string) {
	switch {
	case p.SampleRate < 0.001 || p.SampleRate > 1:
		return "sample_rate", "use a share between 0.001 and 1 (0.02 samples 2% of the articles)"
	case p.FailEarlyThreshold < 0 || p.FailEarlyThreshold > 1:
		return "fail_early_threshold", "use a share between 0 and 1 (0.9 is 90%)"
	case !validExtList(p.DeobfuscateSkipExt):
		return "deobfuscate_skip_ext", "list extensions such as .nfo or txt, separated by spaces or commas"
	case p.IncompleteAction != ActionFail && p.IncompleteAction != ActionPause && p.IncompleteAction != ActionDownload:
		return "incomplete_action", `use "fail", "pause" or "download"`
	case p.PasswordAttempts < 1 || p.PasswordAttempts > MaxPasswordTries:
		return "password_attempts", fmt.Sprintf("use a number from 1 to %d", MaxPasswordTries)
	case !ValidEncryptedAction(p.EncryptedAction):
		return "encrypted_action", `use "continue", "pause" or "fail"`
	case !categories.ValidDuplicateAction(p.DuplicateAction):
		return "duplicate_action", `use "refuse", "allow", "pause", "fail" or "backup"`
	}
	return p.Rules().Validate()
}

func (st *Store) getFloat(ctx context.Context, key string, def float64) (float64, error) {
	v, ok, err := st.Get(ctx, key)
	if err != nil || !ok {
		return def, err
	}
	f, perr := strconv.ParseFloat(v, 64)
	if perr != nil {
		return def, nil // a damaged value falls back to the default
	}
	return f, nil
}

func (st *Store) getInt(ctx context.Context, key string, def int) (int, error) {
	v, ok, err := st.Get(ctx, key)
	if err != nil || !ok {
		return def, err
	}
	n, perr := strconv.Atoi(v)
	if perr != nil {
		return def, nil
	}
	return n, nil
}

// PostProcess reads the switches; directDefault is the direct unpack
// default of the configuration, used until the setting is stored.
func (st *Store) PostProcess(ctx context.Context, directDefault bool) (PostProcess, error) {
	p := PostProcess{SampleMin: SampleMin, IncompleteAction: ActionFail, DirectUnpack: directDefault, DirectUnpackArchives: true, Deobfuscate: true,
		PasswordAttempts: DefaultPasswordTries, UnwantedMode: unwanted.ModeOff, UnwantedExtensions: []string{},
		UnwantedAction: unwanted.ActionPause, EncryptedAction: EncryptedFail, DuplicateAction: DefaultDuplicateAction}
	// One query for the pane's rows instead of one per key: this runs for every job.
	st, err := st.snapshot(ctx, KeyHealthOnIntake, KeySampleRate, KeyFailEarlyThreshold, KeyIncompleteAction, KeyDirectUnpack, KeyDirectUnpackArchives,
		KeyDeobfuscate, KeyDeobfuscateSkip, KeyRemoveSamples, KeyHardLink, KeyPasswordList, KeyPasswordAttempts,
		KeyUnwantedMode, KeyUnwantedAction, KeyUnwantedExts, KeyEncryptedAction, KeyDuplicateAction)
	if err != nil {
		return p, err
	}
	if p.HealthCheckOnIntake, err = st.getBool(ctx, KeyHealthOnIntake); err != nil {
		return p, err
	}
	if p.SampleRate, err = st.getFloat(ctx, KeySampleRate, defaultSampleRate); err != nil {
		return p, err
	}
	if p.FailEarlyThreshold, err = st.getFloat(ctx, KeyFailEarlyThreshold, defaultFailEarly); err != nil {
		return p, err
	}
	if v, ok, gerr := st.Get(ctx, KeyIncompleteAction); gerr != nil {
		return p, gerr
	} else if ok && (v == ActionFail || v == ActionPause || v == ActionDownload) {
		p.IncompleteAction = v
	}
	if v, ok, gerr := st.Get(ctx, KeyDirectUnpack); gerr != nil {
		return p, gerr
	} else if ok {
		p.DirectUnpack = v == "true"
	}
	if v, ok, gerr := st.Get(ctx, KeyDirectUnpackArchives); gerr != nil {
		return p, gerr
	} else if ok {
		p.DirectUnpackArchives = v == "true"
	}
	if v, ok, gerr := st.Get(ctx, KeyDeobfuscate); gerr != nil {
		return p, gerr
	} else if ok {
		p.Deobfuscate = v == "true"
	}
	if v, ok, gerr := st.Get(ctx, KeyDeobfuscateSkip); gerr != nil {
		return p, gerr
	} else if ok {
		p.DeobfuscateSkipExt = v
	}
	if p.RemoveSamples, err = st.getBool(ctx, KeyRemoveSamples); err != nil {
		return p, err
	}
	if p.HardLink, err = st.getBool(ctx, KeyHardLink); err != nil {
		return p, err
	}
	return p, st.readUnpack(ctx, &p)
}

// DirectUnpackArchives reads whether 7z and ZIP sets unpack early (on until
// the setting is stored), not the whole pane.
func (st *Store) DirectUnpackArchives(ctx context.Context) (bool, error) {
	v, ok, err := st.Get(ctx, KeyDirectUnpackArchives)
	if err != nil || !ok {
		return true, err
	}
	return v == "true", nil
}

// HardLinkDefault reads the one switch hard-linking needs, not the whole pane: the default for
// jobs whose category does not say.
func (st *Store) HardLinkDefault(ctx context.Context) (bool, error) {
	return st.getBool(ctx, KeyHardLink)
}

// SetPostProcess stores the switches; p must pass Validate.
func (st *Store) SetPostProcess(ctx context.Context, p PostProcess) error {
	if f, msg := p.Validate(); f != "" {
		return fmt.Errorf("settings: %s: %s", f, msg)
	}
	vals := map[string]string{
		KeyHealthOnIntake:       strconv.FormatBool(p.HealthCheckOnIntake),
		KeySampleRate:           strconv.FormatFloat(p.SampleRate, 'f', -1, 64),
		KeyFailEarlyThreshold:   strconv.FormatFloat(p.FailEarlyThreshold, 'f', -1, 64),
		KeyIncompleteAction:     p.IncompleteAction,
		KeyDirectUnpack:         strconv.FormatBool(p.DirectUnpack),
		KeyDirectUnpackArchives: strconv.FormatBool(p.DirectUnpackArchives),
		KeyDeobfuscate:          strconv.FormatBool(p.Deobfuscate),
		KeyDeobfuscateSkip:      strings.TrimSpace(p.DeobfuscateSkipExt),
		KeyRemoveSamples:        strconv.FormatBool(p.RemoveSamples),
		KeyHardLink:             strconv.FormatBool(p.HardLink),
	}
	for k, v := range p.unpackValues() {
		vals[k] = v
	}
	return st.setTx(ctx, vals)
}

// Watch are the stored settings of the watched folder.
type Watch struct {
	// Set is true when a path was stored (an empty Path then disables
	// watching, whatever the configuration says).
	Set                   bool
	Path                  string
	IntervalSeconds       int
	CategoryFromSubfolder bool
}

// Watch reads the stored watch settings.
func (st *Store) Watch(ctx context.Context) (Watch, error) {
	w := Watch{IntervalSeconds: defaultWatchSeconds, CategoryFromSubfolder: true}
	v, ok, err := st.Get(ctx, KeyWatchPath)
	if err != nil {
		return w, err
	}
	w.Set, w.Path = ok, v
	if w.IntervalSeconds, err = st.getInt(ctx, KeyWatchInterval, defaultWatchSeconds); err != nil {
		return w, err
	}
	if v, ok, err := st.Get(ctx, KeyWatchSubfolder); err != nil {
		return w, err
	} else if ok {
		w.CategoryFromSubfolder = v == "true"
	}
	return w, nil
}

// SetWatch stores the watch settings.
func (st *Store) SetWatch(ctx context.Context, w Watch) error {
	return st.setTx(ctx, map[string]string{
		KeyWatchPath:      strings.TrimSpace(w.Path),
		KeyWatchInterval:  strconv.Itoa(w.IntervalSeconds),
		KeyWatchSubfolder: strconv.FormatBool(w.CategoryFromSubfolder),
	})
}

// BackupSchedule is the automatic backup setting.
type BackupSchedule struct {
	// NightlyAt is "HH:MM" local time, "" for no automatic backups.
	NightlyAt string `json:"nightly_at"`
	// KeepDays is how long automatic backups are kept.
	KeepDays int `json:"keep_days"`
	// Folder is where backups are kept; "" means <state dir>/backups.
	Folder string `json:"folder"`
}

// BackupSchedule reads the automatic backup setting.
func (st *Store) BackupSchedule(ctx context.Context) (BackupSchedule, error) {
	b := BackupSchedule{KeepDays: defaultKeepDays}
	v, _, err := st.Get(ctx, KeyBackupNightlyAt)
	if err != nil {
		return b, err
	}
	b.NightlyAt = v
	if b.Folder, _, err = st.Get(ctx, KeyBackupDir); err != nil {
		return b, err
	}
	if b.KeepDays, err = st.getInt(ctx, KeyBackupKeepDays, defaultKeepDays); err != nil {
		return b, err
	}
	return b, nil
}

// SetBackupSchedule stores the automatic backup setting.
func (st *Store) SetBackupSchedule(ctx context.Context, b BackupSchedule) error {
	return st.setTx(ctx, map[string]string{
		KeyBackupNightlyAt: b.NightlyAt,
		KeyBackupKeepDays:  strconv.Itoa(b.KeepDays),
		KeyBackupDir:       b.Folder,
	})
}
