package arr

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/test/arr/results"
)

// Images are pinned by tag and digest. Sonarr v4 and Radarr v5 are the
// supported majors (GONZBD-64); Radarr 5.28 is the last v5 build. Bump them
// deliberately and rerun the suite.
const (
	defaultSonarrImage = "lscr.io/linuxserver/sonarr:version-4.0.20.3014@sha256:8f4571cb63ab8f187723a0aa23c9346f5d12b85352e864267e1885ccbafca535"
	defaultRadarrImage = "lscr.io/linuxserver/radarr:version-5.28.0.10274@sha256:c984533510abe0219a70e80d15bd0d212b7df21baa0913759c4ce6cc9092240b"
)

// Titles of the releases the fixtures serve (test/arr/newsd).
const (
	sonarrGood      = "Breaking.Bad.S01E01.720p.WEB-DL.DD5.1.H.264-GONZ"
	sonarrBroken    = "Breaking.Bad.S01E02.720p.WEB-DL.DD5.1.H.264-GONZ"
	sonarrEncrypted = "Breaking.Bad.S01E03.720p.WEB-DL.DD5.1.H.264-GONZ"
	sonarrUnwanted  = "Breaking.Bad.S01E04.720p.WEB-DL.DD5.1.H.264-GONZ"
	radarrGood      = "Big.Buck.Bunny.2008.1080p.BluRay.x264-GONZ"
	radarrBroken    = "Sintel.2010.1080p.BluRay.x264-GONZ"
	radarrEncrypted = "The.Matrix.1999.1080p.BluRay.x264-GONZ"
	radarrUnwanted  = "Fight.Club.1999.1080p.BluRay.x264-GONZ"
)

// Reason codes gonzbd records and puts in brackets at the end of the SABnzbd
// fail_message (GONZBD-206, docs/troubleshooting.md).
const (
	reasonMissing   = "download.articles_missing"
	reasonPassword  = "unpack.password_missing"
	reasonUnwanted  = "unpack.unwanted_extension"
	unwantedPutBody = `{"unwanted_mode":"block","unwanted_extensions":["exe"],"unwanted_action":"fail"}`
)

// failing is a release that must fail with a given reason: the application has
// to mark the download failed, carry the reason in its history, and search
// again for the same episode or movie.
type failing struct {
	title string
	code  string // the reason code at the end of fail_message
	// item is the episode number (Sonarr) or the TMDB id (Radarr) the release is for.
	item int
}

// env is the shared topology of one run: a network and the fixtures.
type env struct {
	id      string
	network string
	root    string
	out     string
	uid     string
	gid     string

	gonzbdImage string
	fixturesURL string // fixtures HTTP API on the host
}

func TestArrIntegration(t *testing.T) {
	if os.Getenv("GONZBD_ARR_IT") != "1" {
		t.Skip("GONZBD_ARR_IT=1 not set: the Sonarr/Radarr integration suite needs Docker and internet access")
	}
	if _, err := exec.LookPath("docker"); err != nil {
		t.Fatalf("docker not found: %v", err)
	}
	mustDocker(t, "info", "--format", "{{.ServerVersion}}")

	e := newEnv(t)
	run := results.Run{
		Date:           time.Now().UTC().Format(time.RFC3339),
		GonzbdVersion:  e.gitDescribe(t),
		GonzbdRevision: e.gitRev(t),
	}
	e.buildImages(t)
	e.startFixtures(t)

	var mu sync.Mutex
	// The apps run in parallel, each against its own gonzbd so that the
	// request log tells which application used which SABnzbd mode. The group
	// returns once both are done.
	t.Run("apps", func(t *testing.T) {
		for _, spec := range e.specs() {
			t.Run(spec.name, func(t *testing.T) {
				t.Parallel()
				// Registered before the flow runs so a failed flow still reports.
				app := &results.App{Name: spec.title, Image: spec.image, Modes: map[string]results.ModeStat{}}
				mu.Lock()
				if spec.name == "sonarr" {
					run.Sonarr = app
				} else {
					run.Radarr = app
				}
				mu.Unlock()
				e.runApp(t, spec, app)
			})
		}
	})

	if err := os.MkdirAll(e.out, 0o755); err != nil { //nolint:gosec // CI artifact directory
		t.Fatal(err)
	}
	if err := run.Save(filepath.Join(e.out, "results.json")); err != nil {
		t.Fatal(err)
	}
	t.Logf("results written to %s; render with: go run ./test/arr/cmd/matrix", filepath.Join(e.out, "results.json"))
}

func newEnv(t *testing.T) *env {
	t.Helper()
	var b [4]byte
	_, _ = rand.Read(b[:])
	e := &env{id: "gonzbd-arr-" + hex.EncodeToString(b[:]), root: repoRoot(t)}
	e.network = e.id
	e.out = os.Getenv("GONZBD_ARR_OUT")
	if e.out == "" {
		e.out = filepath.Join(e.root, "test", "arr", "out")
	}
	if err := os.MkdirAll(e.out, 0o755); err != nil { //nolint:gosec // CI artifact directory
		t.Fatal(err)
	}
	e.uid, e.gid = strconv.Itoa(os.Getuid()), strconv.Itoa(os.Getgid())
	mustDocker(t, "network", "create", "--label", "gonzbd-arr=1", e.network)
	t.Cleanup(func() {
		if os.Getenv("GONZBD_ARR_KEEP") == "1" {
			t.Logf("GONZBD_ARR_KEEP=1: leaving network and containers %s-*", e.id)
			return
		}
		_, _ = docker(context.Background(), "network", "rm", e.network)
	})
	return e
}

func (e *env) git(t *testing.T, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...) //nolint:gosec // fixed binary, arguments built by the test
	cmd.Dir = e.root
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func (e *env) gitDescribe(t *testing.T) string {
	if v := os.Getenv("GONZBD_ARR_VERSION"); v != "" {
		return v
	}
	if v := e.git(t, "describe", "--tags", "--always", "--dirty"); v != "" {
		return v
	}
	return "dev"
}

func (e *env) gitRev(t *testing.T) string { return e.git(t, "rev-parse", "--short", "HEAD") }

// buildImages builds the gonzbd and fixtures images unless prebuilt ones are given.
func (e *env) buildImages(t *testing.T) {
	t.Helper()
	e.gonzbdImage = os.Getenv("GONZBD_ARR_GONZBD_IMAGE")
	if e.gonzbdImage == "" {
		e.gonzbdImage = e.id + "-gonzbd"
		mustDocker(t, "build", "-q", "--build-arg", "VERSION="+e.gitDescribe(t), "-t", e.gonzbdImage, e.root)
		t.Cleanup(func() { _, _ = docker(context.Background(), "rmi", "-f", e.gonzbdImage) })
	}
}

func (e *env) startFixtures(t *testing.T) {
	t.Helper()
	img := os.Getenv("GONZBD_ARR_FIXTURES_IMAGE")
	if img == "" {
		img = e.id + "-fixtures"
		mustDocker(t, "build", "-q", "-f", filepath.Join(e.root, "test", "arr", "Dockerfile.fixtures"), "-t", img, e.root)
		t.Cleanup(func() { _, _ = docker(context.Background(), "rmi", "-f", img) })
	}
	c := e.run(t, "fixtures", "fixtures", []string{"8081"}, img)
	e.fixturesURL = "http://" + c.ports["8081"]
	h := &httpJSON{base: e.fixturesURL}
	// ffmpeg renders the clip before the servers listen.
	if err := poll(2*time.Minute, time.Second, "fixtures to start", func() (bool, error) {
		if !c.running() {
			t.Fatalf("fixtures exited:\n%s", c.logs())
		}
		return h.do("GET", "/healthz", nil, nil) == nil, nil
	}); err != nil {
		t.Fatalf("%v\n%s", err, c.logs())
	}
}

// appSpec is what differs between Sonarr and Radarr.
type appSpec struct {
	name     string // "sonarr" or "radarr"
	title    string // "Sonarr" or "Radarr"
	image    string
	port     string
	category string // SABnzbd category the application is told to use
	media    string // root folder inside the container
	good     string
	failing  []failing // the first is the release that is missing an article
}

func (e *env) specs() []appSpec {
	img := func(key, def string) string {
		if v := os.Getenv(key); v != "" {
			return v
		}
		return def
	}
	all := []appSpec{
		{name: "sonarr", title: "Sonarr", image: img("GONZBD_ARR_SONARR_IMAGE", defaultSonarrImage), port: "8989",
			category: "tv", media: "/media/tv", good: sonarrGood,
			failing: []failing{
				{sonarrBroken, reasonMissing, 2},
				{sonarrEncrypted, reasonPassword, 3},
				{sonarrUnwanted, reasonUnwanted, 4},
			}},
		{name: "radarr", title: "Radarr", image: img("GONZBD_ARR_RADARR_IMAGE", defaultRadarrImage), port: "7878",
			category: "movies", media: "/media/movies", good: radarrGood,
			failing: []failing{
				{radarrBroken, reasonMissing, 45745},
				{radarrEncrypted, reasonPassword, 603},
				{radarrUnwanted, reasonUnwanted, 550},
			}},
	}
	want := os.Getenv("GONZBD_ARR_APPS")
	if want == "" {
		return all
	}
	var out []appSpec
	for _, s := range all {
		if strings.Contains(want, s.name) {
			out = append(out, s)
		}
	}
	return out
}
