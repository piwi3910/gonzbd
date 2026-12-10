package bench

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/piwi3910/gonzbd/internal/nntptest"
)

// The child server protocol, on the child's stdio:
//
//	parent -> child stdin:  one line of JSON, the Config
//	child  -> parent stdout: "READY host:port,host:port" once listening
//	parent closes stdin when the download is done
//	child  -> parent stdout: "STATS {json}" and exit
//
// Running the servers in a separate process keeps their CPU time and memory
// out of the numbers measured for gonzbd.

type childStats struct {
	BytesSent  int64   `json:"bytes_sent"`
	MaxConns   int     `json:"max_conns"`
	CPUSeconds float64 `json:"cpu_seconds"`
	PeakRSS    int64   `json:"peak_rss"`
}

// ServeChild is the child side of the protocol: it serves the release of the
// Config read from in and reports statistics to out when in reaches EOF.
func ServeChild(in io.Reader, out io.Writer) error {
	br := bufio.NewReader(in)
	line, err := br.ReadBytes('\n')
	if err != nil {
		return fmt.Errorf("bench child: reading config: %w", err)
	}
	var cfg Config
	if err := json.Unmarshal(line, &cfg); err != nil {
		return fmt.Errorf("bench child: config: %w", err)
	}
	cfg.Defaults()
	var servers []*nntptest.Server
	var addrs []string
	defer func() {
		for _, s := range servers {
			s.Close()
		}
	}()
	if isDirect(cfg.Scenario) {
		if servers, err = serveDirectChild(cfg); err != nil {
			return err
		}
		addrs = []string{servers[0].Addr()}
		cfg.Servers = 0
	}
	var rel *nntptest.StreamedRelease
	if cfg.Servers > 0 {
		rel = nntptest.NewStreamedRelease(cfg.Seed, spec(cfg), cfg.Templates)
	}
	for i := range cfg.Servers {
		s, err := nntptest.Listen(serverOptions(rel, cfg, i, nil))
		if err != nil {
			return err
		}
		servers = append(servers, s)
		addrs = append(addrs, s.Addr())
	}
	if _, err := fmt.Fprintf(out, "READY %s\n", strings.Join(addrs, ",")); err != nil {
		return err
	}
	_, _ = io.Copy(io.Discard, br) // returns at EOF: the parent is done
	var cs childStats
	for _, s := range servers {
		st := s.Stats()
		cs.BytesSent += st.BytesSent
		cs.MaxConns += st.MaxConcurrentConns
	}
	u := rusage()
	cs.CPUSeconds, cs.PeakRSS = (u.user + u.sys).Seconds(), u.maxRSS
	b, _ := json.Marshal(cs)
	_, err = fmt.Fprintf(out, "STATS %s\n", b)
	return err
}

type child struct {
	cmd   *exec.Cmd
	stdin io.WriteCloser
	lines chan string
	once  sync.Once
	done  chan struct{}
}

func startChild(ctx context.Context, cfg Config) (*child, []string, error) {
	if len(cfg.ChildCmd) == 0 {
		return nil, nil, errors.New("bench: no child server command configured (use InProcess or set ChildCmd)")
	}
	cmd := exec.Command(cfg.ChildCmd[0], cfg.ChildCmd[1:]...) //nolint:gosec // nosemgrep -- the harness re-executes its own binary, set by the caller, never user input
	cmd.Stderr = os.Stderr
	// The server must not inherit a GOMAXPROCS meant to limit gonzbd.
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "GOMAXPROCS=") {
			cmd.Env = append(cmd.Env, kv)
		}
	}
	in, err := cmd.StdinPipe()
	if err != nil {
		return nil, nil, err
	}
	outPipe, err := cmd.StdoutPipe()
	if err != nil {
		return nil, nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, nil, fmt.Errorf("bench: starting child server: %w", err)
	}
	c := &child{cmd: cmd, stdin: in, lines: make(chan string, 8), done: make(chan struct{})}
	go func() {
		defer close(c.lines)
		sc := bufio.NewScanner(outPipe)
		for sc.Scan() {
			c.lines <- sc.Text()
		}
	}()
	cfg.ChildCmd = nil
	b, _ := json.Marshal(cfg)
	if _, err := in.Write(append(b, 0x0a)); err != nil { // nosemgrep -- the child's own JSON config, not a command
		c.stop()
		return nil, nil, err
	}
	select {
	case l, ok := <-c.lines:
		if !ok || !strings.HasPrefix(l, "READY ") {
			c.stop()
			return nil, nil, fmt.Errorf("bench: child server did not start (got %q)", l)
		}
		return c, strings.Split(strings.TrimPrefix(l, "READY "), ","), nil
	case <-time.After(5 * time.Minute):
		c.stop()
		return nil, nil, errors.New("bench: child server did not become ready in 5m")
	case <-ctx.Done():
		c.stop()
		return nil, nil, ctx.Err()
	}
}

// finish tells the child the run is over and returns its statistics.
func (c *child) finish() (childStats, error) {
	var cs childStats
	_ = c.stdin.Close()
	for {
		select {
		case l, ok := <-c.lines:
			if !ok {
				return cs, errors.New("bench: child server exited without statistics")
			}
			if rest, found := strings.CutPrefix(l, "STATS "); found {
				if err := json.Unmarshal([]byte(rest), &cs); err != nil {
					return cs, err
				}
				c.stop()
				return cs, nil
			}
		case <-time.After(30 * time.Second):
			return cs, errors.New("bench: child server gave no statistics in 30s")
		}
	}
}

// stop ends the child, killing it when it has not exited by itself.
func (c *child) stop() {
	c.once.Do(func() {
		_ = c.stdin.Close()
		go func() { _ = c.cmd.Wait(); close(c.done) }()
		select {
		case <-c.done:
		case <-time.After(3 * time.Second):
			_ = c.cmd.Process.Kill()
			<-c.done
		}
	})
}

func splitAddr(a string) (string, int, error) {
	host, port, err := net.SplitHostPort(a)
	if err != nil {
		return "", 0, err
	}
	p, err := strconv.Atoi(port)
	return host, p, err
}

func hashFile(path string) ([32]byte, error) {
	var out [32]byte
	f, err := os.Open(path) //nolint:gosec // path is built from the harness's own directory
	if err != nil {
		return out, err
	}
	defer func() { _ = f.Close() }()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return out, err
	}
	copy(out[:], h.Sum(nil))
	return out, nil
}
