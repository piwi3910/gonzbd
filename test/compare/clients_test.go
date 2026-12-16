package compare

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/piwi3910/gonzbd/test/compare/results"
)

// Pinned client images (version tag and the digest of the multi-arch index).
const (
	sabImageDefault = "lscr.io/linuxserver/sabnzbd:5.1.3-ls285@sha256:b41d0e9402e150fe9f913cb5a69888655df6722444a4dd9fbfe44f60c24db077"
	nzbImageDefault = "lscr.io/linuxserver/nzbget:v26.3-ls275@sha256:4257ff027ce8974cca69a5d8dc7fb562a54c041953b133537569b025b83fd250"
)

const uidgid = "1000"

// Credentials of the throwaway containers, random per harness process.
var (
	benchAPIKey = randomHex(16)
	benchNZBKey = randomHex(16)
	benchPass   = randomHex(12)
)

func randomHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// jobState is what a client reports about a submitted job.
type jobState struct {
	Done   bool
	Failed bool
	Detail string
}

// driver is how the harness talks to one client: how its container is
// configured and how jobs are submitted and observed through its own API.
type driver interface {
	name() string
	image() string
	// port is the container port of the API.
	port() string
	// configure returns the files for /config, the environment and the extra
	// docker run arguments of the container, and the settings it records.
	configure(ps []results.Provider) (files map[string][]byte, env, args []string, settings map[string]string)
	// attach is called once the container is reachable at base.
	attach(base string, lat *latencies)
	ready(ctx context.Context) error
	// setup finishes configuration through the API (gonzbd only).
	setup(ctx context.Context, ps []results.Provider) error
	version(ctx context.Context) string
	submit(ctx context.Context, name string, nzb []byte) (id string, err error)
	// states returns the state of the finished jobs by id. Every call reads
	// the history; with full set it reads the queue as well, so the queue
	// endpoint's response time under load is measured without every fast poll
	// costing the client two requests.
	states(ctx context.Context, full bool) (map[string]jobState, error)
}

// ---- SABnzbd-compatible API (SABnzbd and gonzbd) ----

type sabAPI struct {
	c   *httpC
	key string
}

func (s *sabAPI) attach(base string, lat *latencies) {
	s.c = &httpC{base: base, lat: lat}
}

func (s *sabAPI) get(ctx context.Context, q url.Values, out any) error {
	q.Set("apikey", s.key)
	q.Set("output", "json")
	return s.c.do(ctx, http.MethodGet, "/api?"+q.Encode(), nil, "", out)
}

func (s *sabAPI) ready(ctx context.Context) error {
	var v struct {
		Version string `json:"version"`
	}
	if err := s.get(ctx, url.Values{"mode": {"version"}}, &v); err != nil {
		return err
	}
	if v.Version == "" {
		return fmt.Errorf("empty version")
	}
	return nil
}

func (s *sabAPI) version(ctx context.Context) string {
	var v struct {
		Version string `json:"version"`
	}
	_ = s.get(ctx, url.Values{"mode": {"version"}}, &v)
	return v.Version
}

func (s *sabAPI) submit(ctx context.Context, name string, nzb []byte) (string, error) {
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	fw, err := mw.CreateFormFile("name", name+".nzb")
	if err != nil {
		return "", err
	}
	_, _ = fw.Write(nzb)
	_ = mw.Close()
	q := url.Values{"mode": {"addfile"}, "nzbname": {name}, "apikey": {s.key}, "output": {"json"}}
	var r struct {
		Status bool     `json:"status"`
		IDs    []string `json:"nzo_ids"`
		Error  string   `json:"error"`
	}
	if err := s.c.do(ctx, http.MethodPost, "/api?"+q.Encode(), &body, mw.FormDataContentType(), &r); err != nil {
		return "", err
	}
	if !r.Status || len(r.IDs) != 1 {
		return "", fmt.Errorf("addfile: status=%v ids=%v error=%q", r.Status, r.IDs, r.Error)
	}
	return r.IDs[0], nil
}

func (s *sabAPI) states(ctx context.Context, full bool) (map[string]jobState, error) {
	var h struct {
		History struct {
			Slots []struct {
				ID      string `json:"nzo_id"`
				Status  string `json:"status"`
				Fail    string `json:"fail_message"`
				Storage string `json:"storage"`
			} `json:"slots"`
		} `json:"history"`
	}
	var q struct {
		Queue struct {
			Slots []struct {
				ID string `json:"nzo_id"`
			} `json:"slots"`
		} `json:"queue"`
	}
	if full {
		if err := s.get(ctx, url.Values{"mode": {"queue"}}, &q); err != nil {
			return nil, err
		}
	}
	if err := s.get(ctx, url.Values{"mode": {"history"}, "limit": {"100000"}}, &h); err != nil {
		return nil, err
	}
	out := map[string]jobState{}
	for _, sl := range q.Queue.Slots {
		out[sl.ID] = jobState{}
	}
	for _, sl := range h.History.Slots {
		switch sl.Status {
		case "Completed":
			out[sl.ID] = jobState{Done: true}
		case "Failed":
			out[sl.ID] = jobState{Done: true, Failed: true, Detail: sl.Fail}
		default:
			out[sl.ID] = jobState{Detail: sl.Status}
		}
	}
	return out, nil
}

// ---- gonzbd ----

type gonzbdDriver struct {
	sabAPI
	img string
	ui  *httpC
}

func newGonzbd(img string) *gonzbdDriver {
	return &gonzbdDriver{sabAPI: sabAPI{key: benchAPIKey}, img: img}
}

func (g *gonzbdDriver) name() string  { return "gonzbd" }
func (g *gonzbdDriver) image() string { return g.img }
func (g *gonzbdDriver) port() string  { return "8080" }

func (g *gonzbdDriver) configure(ps []results.Provider) (map[string][]byte, []string, []string, map[string]string) {
	env := []string{
		"GONZBD_API_KEY=" + benchAPIKey, "GONZBD_NZB_KEY=" + benchNZBKey,
		"GONZBD_STATE_DIR=/config", "GONZBD_TEMP_DIR=/data/tmp",
		"GONZBD_INCOMPLETE_DIR=/data/incomplete", "GONZBD_COMPLETE_DIR=/data/complete",
		"GONZBD_DIRECT_UNPACK=true", "GONZBD_CLEANUP_ARCHIVES=true",
	}
	if os.Getenv("GONZBD_COMPARE_PPROF") != "" {
		env = append(env, "GONZBD_PROFILING=true")
	}
	depth := "the product default for a new server (the benchmark leaves it unset)"
	if d := os.Getenv("GONZBD_COMPARE_PIPELINE_DEPTH"); d != "" {
		depth = d + " (GONZBD_COMPARE_PIPELINE_DEPTH)"
	}
	set := map[string]string{
		"connections":     connString(ps),
		"pipeline_depth":  depth,
		"par2_repair":     "on (built in, worker process)",
		"unpack":          "on",
		"direct_unpack":   "on",
		"cleanup":         "on (archives and PAR2 removed after a successful extraction)",
		"adaptive_tuning": "default (on)",
		"memory_budget":   "default",
		"repair_workers":  "default (1)",
		"extract_workers": "default (2)",
		"other":           "product defaults",
		"tls":             "off",
		"server_priority": priorityString(ps),
		"user":            uidgid + ":" + uidgid,
	}
	return nil, env, []string{"--user", uidgid + ":" + uidgid}, set
}

func (g *gonzbdDriver) setup(ctx context.Context, ps []results.Provider) error {
	jar, _ := cookiejar.New(nil)
	g.ui = &httpC{base: g.c.base, headers: map[string]string{"Origin": g.c.base},
		hc: &http.Client{Jar: jar, Timeout: 30 * time.Second}}
	var sess struct {
		CSRFToken string `json:"csrfToken"`
	}
	if err := g.ui.json(ctx, http.MethodPost, "/api/v1/auth/setup", map[string]string{"username": "admin", "password": benchPass}, &sess); err != nil {
		return fmt.Errorf("gonzbd setup: %w", err)
	}
	g.ui.headers["X-CSRF-Token"] = sess.CSRFToken
	for _, p := range ps {
		role := "primary"
		if p.Level > 0 {
			role = "fallback"
		}
		var created struct {
			ID string `json:"id"`
		}
		body := map[string]any{
			"name": p.Name, "host": "fixtures", "port": p.Port, "tls": false,
			"max_conns": p.MaxConns, "priority": p.Level, "role": role, "enabled": true,
		}
		// pipeline_depth stays out of the request: the server takes the
		// product's default, as for any user who adds a server and does not
		// touch that field.
		if d, err := strconv.Atoi(os.Getenv("GONZBD_COMPARE_PIPELINE_DEPTH")); err == nil {
			body["pipeline_depth"] = d
		}
		if err := g.ui.json(ctx, http.MethodPost, "/api/v1/servers", body, &created); err != nil {
			return fmt.Errorf("gonzbd add server %s: %w", p.Name, err)
		}
		if err := g.ui.json(ctx, http.MethodPost, "/api/v1/servers/"+created.ID+"/test", nil, nil); err != nil {
			return fmt.Errorf("gonzbd test server %s: %w", p.Name, err)
		}
	}
	return nil
}

// ---- SABnzbd ----

type sabDriver struct {
	sabAPI
	img string
}

func newSAB(img string) *sabDriver { return &sabDriver{sabAPI: sabAPI{key: benchAPIKey}, img: img} }

func (s *sabDriver) name() string  { return "sabnzbd" }
func (s *sabDriver) image() string { return s.img }
func (s *sabDriver) port() string  { return "8080" }

func (s *sabDriver) setup(context.Context, []results.Provider) error { return nil }

func (s *sabDriver) configure(ps []results.Provider) (map[string][]byte, []string, []string, map[string]string) {
	var b strings.Builder
	b.WriteString("__version__ = 19\n__encoding__ = utf-8\n[misc]\n")
	for _, kv := range [][2]string{
		{"api_key", benchAPIKey}, {"nzb_key", benchNZBKey},
		{"host", "0.0.0.0"}, {"port", "8080"}, {"inet_exposure", "4"},
		{"download_dir", "/data/incomplete"}, {"complete_dir", "/data/complete"},
		{"download_free", "100M"}, {"complete_free", ""},
		{"direct_unpack", "1"}, {"enable_unrar", "1"}, {"enable_7zip", "1"},
		{"enable_par_cleanup", "1"}, {"par_option", ""}, {"safe_postproc", "1"},
		{"host_whitelist", ""}, {"check_new_rel", "0"}, {"auto_browser", "0"},
		{"helpful_warnings", "0"}, {"start_paused", "0"}, {"pause_on_post_processing", "0"},
	} {
		fmt.Fprintf(&b, "%s = %q\n", kv[0], kv[1])
	}
	b.WriteString("[servers]\n")
	for _, p := range ps {
		fmt.Fprintf(&b, "[[%s]]\nname = %s\ndisplayname = %s\nhost = fixtures\nport = %d\ntimeout = 60\nusername = \"\"\npassword = \"\"\nconnections = %d\nssl = 0\nenable = 1\nrequired = 0\noptional = 0\nretention = 0\npriority = %d\nnotes = \"\"\n",
			p.Name, p.Name, p.Name, p.Port, p.MaxConns, p.Level)
	}
	files := map[string][]byte{"sabnzbd.ini": []byte(b.String())}
	env := []string{"PUID=" + uidgid, "PGID=" + uidgid, "TZ=UTC"}
	set := map[string]string{
		"connections":     connString(ps),
		"par2_repair":     "on (par2cmdline-turbo; par_option empty, quick check)",
		"unpack":          "on (unrar, 7zip)",
		"direct_unpack":   "on (direct_unpack = 1)",
		"cleanup":         "on (enable_par_cleanup = 1; archives deleted after unpack)",
		"article_cache":   "default (cache_limit 1G)",
		"deobfuscate":     "on (deobfuscate_final_filenames = 1, default)",
		"fail_hopeless":   "on (default)",
		"other":           "product defaults",
		"tls":             "off",
		"server_priority": priorityString(ps),
		"user":            uidgid + ":" + uidgid,
	}
	return files, env, nil, set
}

// ---- NZBGet ----

type nzbgetDriver struct {
	img string
	c   *httpC
}

func newNZBGet(img string) *nzbgetDriver { return &nzbgetDriver{img: img} }

func (n *nzbgetDriver) name() string  { return "nzbget" }
func (n *nzbgetDriver) image() string { return n.img }
func (n *nzbgetDriver) port() string  { return "6789" }

func (n *nzbgetDriver) attach(base string, lat *latencies) {
	n.c = &httpC{base: base, lat: lat, headers: map[string]string{
		"Authorization": "Basic " + base64.StdEncoding.EncodeToString([]byte("nzbget:"+benchPass)),
	}}
}

func (n *nzbgetDriver) setup(context.Context, []results.Provider) error { return nil }

func (n *nzbgetDriver) configure(ps []results.Provider) (map[string][]byte, []string, []string, map[string]string) {
	var b strings.Builder
	for _, kv := range [][2]string{
		{"MainDir", "/data"}, {"DestDir", "/data/complete"}, {"InterDir", "/data/incomplete"},
		{"NzbDir", "/config/nzb"}, {"QueueDir", "/config/queue"}, {"TempDir", "/data/tmp"},
		{"WebDir", "${AppDir}/webui"}, {"ScriptDir", "/config/scripts"},
		{"LockFile", "/config/nzbget.lock"}, {"LogFile", "/config/nzbget.log"},
		{"ConfigTemplate", "${AppDir}/webui/nzbget.conf.template"}, {"CertStore", "${AppDir}/cacert.pem"},
		{"ControlIP", "0.0.0.0"}, {"ControlPort", "6789"}, {"ControlUsername", "nzbget"}, {"ControlPassword", benchPass},
		{"AuthorizedIP", ""}, {"AppendCategoryDir", "yes"}, {"DiskSpace", "100"},
		{"ParCheck", "auto"}, {"ParRepair", "yes"}, {"ParScan", "extended"}, {"ParQuick", "yes"},
		{"ParRename", "yes"}, {"RarRename", "yes"}, {"Unpack", "yes"}, {"DirectUnpack", "yes"},
		{"UnpackCleanupDisk", "yes"}, {"ExtCleanupDisk", ".par2, .sfv"}, {"UpdateCheck", "none"},
	} {
		fmt.Fprintf(&b, "%s=%s\n", kv[0], kv[1])
	}
	for i, p := range ps {
		fmt.Fprintf(&b, "Server%[1]d.Active=yes\nServer%[1]d.Name=%[2]s\nServer%[1]d.Level=%[3]d\nServer%[1]d.Group=0\nServer%[1]d.Host=fixtures\nServer%[1]d.Port=%[4]d\nServer%[1]d.Username=\nServer%[1]d.Password=\nServer%[1]d.Encryption=no\nServer%[1]d.Connections=%[5]d\nServer%[1]d.Retention=0\n",
			i+1, p.Name, p.Level, p.Port, p.MaxConns)
	}
	files := map[string][]byte{"nzbget.conf": []byte(b.String())}
	env := []string{"PUID=" + uidgid, "PGID=" + uidgid, "TZ=UTC"}
	set := map[string]string{
		"connections":     connString(ps),
		"par2_repair":     "on (ParCheck=auto, ParRepair=yes, ParScan=extended)",
		"unpack":          "on (Unpack=yes)",
		"direct_unpack":   "on (DirectUnpack=yes)",
		"cleanup":         "on (UnpackCleanupDisk=yes, ExtCleanupDisk=.par2, .sfv)",
		"article_cache":   "default (ArticleCache=0, DirectWrite=yes)",
		"deobfuscate":     "on (ParRename=yes, RarRename=yes)",
		"other":           "product defaults",
		"tls":             "off",
		"server_priority": priorityString(ps),
		"user":            uidgid + ":" + uidgid,
	}
	return files, env, nil, set
}

func (n *nzbgetDriver) rpc(ctx context.Context, method string, params []any, out any) error {
	var r struct {
		Result json.RawMessage `json:"result"`
		Error  json.RawMessage `json:"error"`
	}
	req := map[string]any{"method": method, "params": params, "id": 1}
	if err := n.c.json(ctx, http.MethodPost, "/jsonrpc", req, &r); err != nil {
		return err
	}
	if len(r.Error) > 0 && string(r.Error) != "null" {
		return fmt.Errorf("%s: %s", method, r.Error)
	}
	if out != nil {
		return json.Unmarshal(r.Result, out)
	}
	return nil
}

func (n *nzbgetDriver) ready(ctx context.Context) error {
	var v string
	return n.rpc(ctx, "version", nil, &v)
}

func (n *nzbgetDriver) version(ctx context.Context) string {
	var v string
	_ = n.rpc(ctx, "version", nil, &v)
	return v
}

func (n *nzbgetDriver) submit(ctx context.Context, name string, nzb []byte) (string, error) {
	var id int
	err := n.rpc(ctx, "append", []any{name + ".nzb", base64.StdEncoding.EncodeToString(nzb), "", 0, false, false, "", 0, "SCORE", []any{}}, &id)
	if err != nil {
		return "", err
	}
	if id <= 0 {
		return "", fmt.Errorf("append: NZBGet refused the NZB (id %d)", id)
	}
	return strconv.Itoa(id), nil
}

func (n *nzbgetDriver) states(ctx context.Context, full bool) (map[string]jobState, error) {
	var groups []struct {
		NZBID int `json:"NZBID"`
	}
	if full {
		if err := n.rpc(ctx, "listgroups", []any{0}, &groups); err != nil {
			return nil, err
		}
	}
	var hist []struct {
		NZBID  int    `json:"NZBID"`
		Status string `json:"Status"`
	}
	if err := n.rpc(ctx, "history", []any{false}, &hist); err != nil {
		return nil, err
	}
	out := map[string]jobState{}
	for _, g := range groups {
		out[strconv.Itoa(g.NZBID)] = jobState{}
	}
	for _, h := range hist {
		id := strconv.Itoa(h.NZBID)
		switch {
		case strings.HasPrefix(h.Status, "SUCCESS/"):
			out[id] = jobState{Done: true}
		case strings.HasPrefix(h.Status, "WARNING/") || strings.HasPrefix(h.Status, "FAILURE/") || strings.HasPrefix(h.Status, "DELETED/"):
			out[id] = jobState{Done: true, Failed: true, Detail: h.Status}
		default:
			out[id] = jobState{Detail: h.Status}
		}
	}
	return out, nil
}

func connString(ps []results.Provider) string {
	var parts []string
	for _, p := range ps {
		parts = append(parts, fmt.Sprintf("%s=%d", p.Name, p.MaxConns))
	}
	return strings.Join(parts, ", ")
}

func priorityString(ps []results.Provider) string {
	var parts []string
	for _, p := range ps {
		parts = append(parts, fmt.Sprintf("%s=%d", p.Name, p.Level))
	}
	return strings.Join(parts, ", ")
}
