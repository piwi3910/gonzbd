package backup

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"

	"golang.org/x/crypto/argon2"

	"github.com/piwi3910/gonzo/internal/store"
)

// Secrets in a backup (GONZBD-156, GONZBD-161).
//
// The database snapshot never holds a secret. The values of the columns in
// secretSpecs are blanked in the snapshot; when the backup includes secrets
// they are written, encrypted, as the separate entry secrets.enc. The key is
// derived from a passphrase with argon2id (random salt, parameters stored in
// the manifest) and the entry is sealed with AES-256-GCM. The passphrase is
// used for that one call and is never stored or logged.
//
// Since GONZBD-161 every backup holds secrets.enc. By default it is sealed
// with the instance backup key (key.go) directly, with no derivation, and
// the manifest names the key id. A backup on request may be sealed with a
// passphrase instead.

const (
	secretsName = "secrets.enc"

	// SecretsFormat versions the encrypted payload and its key derivation.
	SecretsFormat = 1

	kdfName    = "argon2id"
	cipherName = "aes-256-gcm"

	// SealKey and SealPassphrase say what a secrets entry is sealed with. An
	// entry whose manifest names neither (format 2 archives) is a passphrase.
	SealKey        = "key"
	SealPassphrase = "passphrase"

	// MinPassphrase is the shortest passphrase accepted for a new backup.
	MinPassphrase = 8

	maxSecretsBytes = 16 << 20
)

// Argon2id parameters for new backups; restore honours the stored ones
// within the bounds in deriveKey.
const (
	kdfTime    = 3
	kdfMemory  = 64 * 1024 // KiB
	kdfThreads = 4
)

// ErrWrongPassphrase means the passphrase does not open the secrets entry
// (or the entry was altered: authenticated encryption cannot tell them apart).
var ErrWrongPassphrase = errors.New("the passphrase does not decrypt the secrets in this backup (wrong passphrase, or the secrets entry was damaged)")

// ErrPassphraseRequired means secrets were asked for without a usable passphrase.
var ErrPassphraseRequired = fmt.Errorf("a passphrase of at least %d characters is needed to include secrets", MinPassphrase)

// SecretsInfo describes the encrypted secrets entry; it is stored in the
// manifest and holds nothing secret.
type SecretsInfo struct {
	Format int `json:"format"`
	// Sealing is "key" (the instance backup key, named by KeyID) or
	// "passphrase" (the KDF fields apply). Empty means a passphrase.
	Sealing    string `json:"sealing,omitempty"`
	KeyID      string `json:"key_id,omitempty"`
	KDF        string `json:"kdf,omitempty"`
	Time       uint32 `json:"time,omitempty"`
	MemoryKiB  uint32 `json:"memory_kib,omitempty"`
	Threads    uint8  `json:"threads,omitempty"`
	Salt       string `json:"salt,omitempty"`
	Cipher     string `json:"cipher"`
	Nonce      string `json:"nonce"`
	EntryBytes int64  `json:"entry_bytes"`
}

// ByKey reports whether the entry is sealed with the instance backup key.
func (i SecretsInfo) ByKey() bool { return i.Sealing == SealKey }

// sealing names what the entry is sealed with; entries from before the field
// existed are passphrases.
func (i SecretsInfo) sealing() string {
	if i.ByKey() {
		return SealKey
	}
	return SealPassphrase
}

// opens reports whether u holds anything to try on the entry.
func (i SecretsInfo) opens(u Unlock) bool {
	if i.ByKey() {
		return len(u.Key) > 0 || u.Passphrase != "" || (len(u.Instance) > 0 && KeyID(u.Instance) == i.KeyID)
	}
	return u.Passphrase != "" || len(u.Key) > 0
}

// secretSpec names one column that holds a secret. Rows are found by pk
// (and where, when set); blank is what the snapshot holds instead.
type secretSpec struct {
	table, pk, col, blank, where string
}

// secretSpecs is the complete list of what Gonzo treats as a secret. A
// column is a secret when its value lets someone act as Gonzo or as the
// user: Usenet passwords, API keys, signing keys, notification channel
// configuration, an archive password, a proxy URL with credentials.
// Password hashes are one-way and stay in the database.
var secretSpecs = []secretSpec{
	{table: "servers", pk: "id", col: "password"},
	{table: "servers", pk: "id", col: "proxy"}, // GONZBD-183: a SOCKS5 address with credentials
	{table: "settings", pk: "key", col: "value", where: "key = 'news_proxy'"},
	{table: "jobs", pk: "id", col: "password"},
	{table: "api_keys", pk: "scope", col: "key"},
	{table: "webhooks", pk: "id", col: "signing_secret"},           // before GONZBD-211; an older backup restores into that schema first
	{table: "integrations", pk: "id", col: "secrets", blank: "{}"}, // GONZBD-211: tokens, API keys and signing secrets of the integrations
	{table: "webhook_secrets", pk: "name", col: "value"},
	{table: "users", pk: "id", col: "totp_secret"},
	{table: "rss_feeds", pk: "id", col: "url"},                     // GONZBD-190: a feed address carries the indexer key
	{table: "indexers", pk: "id", col: "api_key"},                  // GONZBD-201: the key of a Newznab indexer
	{table: "plugin_keys", pk: "plugin_id", col: "signing_secret"}, // GONZBD-199: the secret a remote plugin's events are signed with
	{table: "plugin_installs", pk: "plugin_id", col: "source_url"}, // GONZBD-199: a catalogue or manifest address can carry a token
	{table: "plugin_secrets", pk: "ref", col: "value"},             // GONZBD-198: the secret fields of a plugin's settings form
	{table: "push_settings", pk: "id", col: "vapid_private"},
	{table: "settings", pk: "key", col: "value", where: "key = 'auth.push_action_secret'"}, // GONZBD-239: signs the buttons of push notifications
	{table: "notification_channels", pk: "id", col: "config", blank: "{}"},
	{table: "backup_destinations", pk: "id", col: "secret"}, // GONZBD-213: SFTP/FTP/SMB/WebDAV passwords, SSH key, S3 secret key
	{table: "settings", pk: "key", col: "value", where: "key = 'outbound_proxy'"},
	{table: "settings", pk: "key", col: "value", where: "key = 'acme_dns_secret'"},       // GONZBD-351: the DNS provider token or TSIG secret of the HTTPS certificate
	{table: "settings", pk: "key", col: "value", where: "key = 'postprocess_passwords'"}, // the password list (GONZBD-174)
	// The password list sources (GONZBD-235): the address (its query string often carries a token), the
	// header value and the last good copy of the list; and the passwords that opened an archive.
	{table: "password_sources", pk: "id", col: "url"},
	{table: "password_sources", pk: "id", col: "header_secret"},
	{table: "password_sources", pk: "id", col: "passwords"},
	{table: "password_successes", pk: "id", col: "password"},
	// Web file downloads (GONZBD-224): the address of a download carries a login or a token, and a site
	// holds the headers and the cookie sent to it.
	{table: "job_http", pk: "job_id", col: "url"},
	{table: "job_http", pk: "job_id", col: "metalink"}, // the mirrors of a Metalink file (GONZBD-225)
	{table: "remote_sources", pk: "id", col: "secret"}, // GONZBD-226: the password, SSH key or S3 secret key of a remote file source
	{table: "http_sites", pk: "host", col: "headers", blank: "{}"},
	{table: "http_sites", pk: "host", col: "cookie"},
	// Debrid services (GONZBD-227): the API token of an account, and what a job sends to a service (a
	// magnet link and a hoster link can carry a tracker passkey or a token).
	{table: "debrid_accounts", pk: "id", col: "token"},
	{table: "job_debrid", pk: "job_id", col: "source"},
	{table: "job_debrid", pk: "job_id", col: "torrent"},
	// GONZBD-230: the SOCKS5 address of the torrent client, with its login.
	{table: "settings", pk: "key", col: "value", where: "key = 'torrent_net_proxy'"},
	// Torrents (GONZBD-228): a magnet link and a .torrent file can carry a tracker passkey.
	{table: "job_torrent", pk: "job_id", col: "source"},
	{table: "job_torrent", pk: "job_id", col: "torrent"},
	// GONZBD-249: the tracker list a user made of a torrent; the URL of a private tracker holds the passkey.
	{table: "job_torrent", pk: "job_id", col: "trackers"},
}

type secretItem struct {
	Table  string `json:"t"`
	Key    string `json:"k"`
	Column string `json:"c"`
	Value  string `json:"v"`
}

type secretPayload struct {
	Version int          `json:"version"`
	Items   []secretItem `json:"items"`
}

func openFile(path string, rw bool) (*sql.DB, error) {
	q := url.Values{"_busy_timeout": {"5000"}}
	if rw {
		q.Set("_journal_mode", "DELETE")
	} else {
		q.Set("mode", "ro")
	}
	u := url.URL{Scheme: "file", Path: path, RawQuery: q.Encode()}
	db, err := sql.Open(store.DriverName, u.String())
	if err != nil {
		return nil, fmt.Errorf("backup: %w", err)
	}
	db.SetMaxOpenConns(1)
	return db, nil
}

type queryer interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// present reports whether the table and column exist (an older schema may lack them).
func (s secretSpec) present(ctx context.Context, q queryer) (bool, error) {
	var n int
	err := q.QueryRowContext(ctx, `SELECT COUNT(*) FROM pragma_table_info(?) WHERE name IN (?, ?)`, s.table, s.pk, s.col).Scan(&n)
	return n == 2, err
}

func (s secretSpec) whereClause() string {
	if s.where == "" {
		return ""
	}
	return " AND " + s.where
}

// readSecrets lists every non-blank secret in the database.
func readSecrets(ctx context.Context, q queryer) ([]secretItem, error) {
	var out []secretItem
	for _, s := range secretSpecs {
		ok, err := s.present(ctx, q)
		if err != nil {
			return nil, fmt.Errorf("backup: reading secrets: %w", err)
		}
		if !ok {
			continue
		}
		//nolint:gosec // identifiers come from the static secretSpecs list
		rows, err := q.QueryContext(ctx, `SELECT CAST(`+s.pk+` AS TEXT), `+s.col+` FROM `+s.table+` WHERE `+s.col+` <> ? `+s.whereClause(), s.blank)
		if err != nil {
			return nil, fmt.Errorf("backup: reading secrets of %s: %w", s.table, err)
		}
		for rows.Next() {
			var k, v string
			if err := rows.Scan(&k, &v); err != nil {
				_ = rows.Close()
				return nil, err
			}
			out = append(out, secretItem{Table: s.table, Key: k, Column: s.col, Value: v})
		}
		if err := rows.Err(); err != nil {
			_ = rows.Close()
			return nil, err
		}
		_ = rows.Close()
	}
	return out, nil
}

// scrubFile blanks every secret in the database file at path and compacts
// it, so the old values are not left in free pages. It returns what it removed.
func scrubFile(ctx context.Context, path string) ([]secretItem, error) {
	db, err := openFile(path, true)
	if err != nil {
		return nil, err
	}
	defer func() { _ = db.Close() }()
	items, err := readSecrets(ctx, db)
	if err != nil {
		return nil, err
	}
	if _, err := db.ExecContext(ctx, `PRAGMA secure_delete = ON`); err != nil {
		return nil, fmt.Errorf("backup: %w", err)
	}
	for _, s := range secretSpecs {
		ok, err := s.present(ctx, db)
		if err != nil {
			return nil, err
		}
		if !ok {
			continue
		}
		//nolint:gosec // identifiers come from the static secretSpecs list
		if _, err := db.ExecContext(ctx, `UPDATE `+s.table+` SET `+s.col+` = ? WHERE `+s.col+` <> ? `+s.whereClause(), s.blank, s.blank); err != nil {
			return nil, fmt.Errorf("backup: removing secrets of %s: %w", s.table, err)
		}
	}
	if _, err := db.ExecContext(ctx, `VACUUM`); err != nil {
		return nil, fmt.Errorf("backup: compacting the snapshot: %w", err)
	}
	return items, nil
}

// applySecrets writes items into the database file at path. An item whose
// table is not in this schema is skipped.
func applySecrets(ctx context.Context, path string, items []secretItem) error {
	db, err := openFile(path, true)
	if err != nil {
		return err
	}
	defer func() { _ = db.Close() }()
	// Several specs can share a table and column (the settings rows): an item may land on any of them.
	specs := map[string][]secretSpec{}
	for _, s := range secretSpecs {
		specs[s.table+"."+s.col] = append(specs[s.table+"."+s.col], s)
	}
	for _, it := range items {
		group, ok := specs[it.Table+"."+it.Column]
		if !ok {
			return fmt.Errorf("backup: the secrets entry names an unknown column %s.%s", it.Table, it.Column)
		}
		s := group[0]
		if present, err := s.present(ctx, db); err != nil {
			return err
		} else if !present {
			continue
		}
		where := ""
		for _, g := range group {
			if g.where == "" {
				where = ""
				break
			}
			if where != "" {
				where += " OR "
			}
			where += "(" + g.where + ")"
		}
		if where != "" {
			where = " AND (" + where + ")"
		}
		//nolint:gosec // identifiers come from the static secretSpecs list
		if _, err := db.ExecContext(ctx, `UPDATE `+s.table+` SET `+s.col+` = ? WHERE CAST(`+s.pk+` AS TEXT) = ? `+where, it.Value, it.Key); err != nil {
			return fmt.Errorf("backup: restoring secrets of %s: %w", s.table, err)
		}
	}
	return nil
}

// dropBlankKeys removes API key rows left blank: the key is generated again
// when it is next read, instead of an empty key being kept.
func dropBlankKeys(ctx context.Context, path string) error {
	db, err := openFile(path, true)
	if err != nil {
		return err
	}
	defer func() { _ = db.Close() }()
	ok, err := secretSpec{table: "api_keys", pk: "scope", col: "key"}.present(ctx, db)
	if err != nil || !ok {
		return err
	}
	_, err = db.ExecContext(ctx, `DELETE FROM api_keys WHERE key = ''`)
	return err
}

func deriveKey(passphrase string, info SecretsInfo) ([]byte, error) {
	salt, err := base64.StdEncoding.DecodeString(info.Salt)
	if err != nil || len(salt) < 16 {
		return nil, errors.New("backup: the secrets entry has a malformed salt")
	}
	if info.KDF != kdfName || info.Cipher != cipherName || info.Format != SecretsFormat {
		return nil, fmt.Errorf("backup: the secrets entry uses %s/%s format %d, which this binary does not read", info.KDF, info.Cipher, info.Format)
	}
	// Bounds keep a hostile manifest from asking for unbounded memory or time.
	if info.Time < 1 || info.Time > 10 || info.MemoryKiB < 8 || info.MemoryKiB > 1<<20 || info.Threads < 1 || info.Threads > 32 {
		return nil, errors.New("backup: the secrets entry has key derivation parameters out of range")
	}
	return argon2.IDKey([]byte(passphrase), salt, info.Time, info.MemoryKiB, info.Threads, 32), nil
}

func newGCM(key []byte) (cipher.AEAD, error) {
	b, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(b)
}

// secretsAAD binds the secrets entry to the database it belongs to.
func secretsAAD(dbSHA string) []byte { return []byte("gonzo-backup-secrets/1/" + dbSHA) }

// Unlock is what a restore may use to open a backup's secrets. Both are used
// for that one call only. Instance is the backup key of the running instance,
// tried when the backup names its id and no Key was given.
type Unlock struct {
	Passphrase string
	Key        []byte
	Instance   []byte
}

// cipherKey picks the AES key for an entry from u. ok is false when u holds
// nothing that applies, so the entry cannot be opened without asking; an error
// means something was given and it does not fit this entry.
func (u Unlock) cipherKey(info SecretsInfo) (key []byte, ok bool, err error) {
	if info.ByKey() {
		if info.Cipher != cipherName || info.Format != SecretsFormat {
			return nil, false, fmt.Errorf("backup: the secrets entry uses %s format %d, which this binary does not read", info.Cipher, info.Format)
		}
		switch {
		case len(u.Key) > 0:
			if KeyID(u.Key) != info.KeyID {
				return nil, false, ErrWrongKey
			}
			return u.Key, true, nil
		case len(u.Instance) > 0 && KeyID(u.Instance) == info.KeyID:
			return u.Instance, true, nil
		case u.Passphrase != "":
			return nil, false, ErrWrongKey
		}
		return nil, false, nil
	}
	switch {
	case u.Passphrase != "":
		k, err := deriveKey(u.Passphrase, info)
		return k, err == nil, err
	case len(u.Key) > 0:
		return nil, false, ErrWrongPassphrase
	}
	return nil, false, nil
}

// sealSecrets encrypts items under passphrase when one is given, else under
// key (the instance backup key).
func sealSecrets(items []secretItem, passphrase string, key []byte, dbSHA string) ([]byte, SecretsInfo, error) {
	info := SecretsInfo{Format: SecretsFormat, Cipher: cipherName}
	var aesKey []byte
	if passphrase != "" {
		if len(passphrase) < MinPassphrase {
			return nil, SecretsInfo{}, ErrPassphraseRequired
		}
		salt := make([]byte, 16)
		if _, err := rand.Read(salt); err != nil {
			return nil, SecretsInfo{}, err
		}
		info.Sealing, info.KDF, info.Time, info.MemoryKiB, info.Threads = SealPassphrase, kdfName, kdfTime, kdfMemory, kdfThreads
		info.Salt = base64.StdEncoding.EncodeToString(salt)
		var err error
		if aesKey, err = deriveKey(passphrase, info); err != nil {
			return nil, SecretsInfo{}, err
		}
	} else {
		if len(key) != KeyBytes {
			return nil, SecretsInfo{}, errors.New("backup: there is no backup key to seal the secrets with")
		}
		info.Sealing, info.KeyID = SealKey, KeyID(key)
		aesKey = key
	}
	gcm, err := newGCM(aesKey)
	if err != nil {
		return nil, SecretsInfo{}, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, SecretsInfo{}, err
	}
	info.Nonce = base64.StdEncoding.EncodeToString(nonce)
	plain, err := json.Marshal(secretPayload{Version: 1, Items: items})
	if err != nil {
		return nil, SecretsInfo{}, err
	}
	ct := gcm.Seal(nil, nonce, plain, secretsAAD(dbSHA))
	info.EntryBytes = int64(len(ct))
	return ct, info, nil
}

// openSecrets decrypts the secrets entry with u: ErrWrongPassphrase or
// ErrWrongKey when it does not open.
func openSecrets(ct []byte, info SecretsInfo, u Unlock, dbSHA string) ([]secretItem, error) {
	key, ok, err := u.cipherKey(info)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, ErrWrongPassphrase
	}
	gcm, err := newGCM(key)
	if err != nil {
		return nil, err
	}
	nonce, err := base64.StdEncoding.DecodeString(info.Nonce)
	if err != nil || len(nonce) != gcm.NonceSize() {
		return nil, errors.New("backup: the secrets entry has a malformed nonce")
	}
	plain, err := gcm.Open(nil, nonce, ct, secretsAAD(dbSHA))
	if err != nil {
		if info.ByKey() {
			return nil, ErrWrongKey
		}
		return nil, ErrWrongPassphrase
	}
	var p secretPayload
	if err := json.Unmarshal(plain, &p); err != nil || p.Version != 1 {
		return nil, errors.New("backup: the decrypted secrets are not in a format this binary reads")
	}
	return p.Items, nil
}

// SecretsState says what a backup holds in the way of secrets.
type SecretsState string

// The secrets states of a backup.
const (
	SecretsNone      SecretsState = "none"      // the archive holds no secrets
	SecretsEncrypted SecretsState = "encrypted" // sealed with the backup key or a passphrase
	SecretsPlain     SecretsState = "plain"     // a format 1 archive: in the clear
)
