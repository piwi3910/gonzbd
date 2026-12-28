package torrentdl

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/piwi3910/gonzo/internal/torrentnet"
)

// The test from the internet (GONZBD-287). It is the one place Gonzo asks an outside service anything
// about the listening port, and only when the user presses the button. The request leaves the way peer
// traffic does (bound to the interface in interface mode, by the default route otherwise, under the
// same address policy), so the service sees, and tests, the address peers see.

// Results of ExternalCheck.
const (
	PortOpen      = "open"
	PortClosed    = "closed"
	PortNotTested = "not_tested"
)

// Reasons an ExternalCheck did not test (ExternalPortCheck.Reason).
const (
	ReasonSOCKS5     = "socks5"      // the SOCKS5 route has no listener
	ReasonPathDown   = "path_down"   // the kill switch holds the torrents back
	ReasonNotRunning = "not_running" // no torrent client holds the port now
	ReasonBadURL     = "bad_url"     // the service address is not usable
	ReasonUnreached  = "unreached"   // the service could not be reached in time
	ReasonBadAnswer  = "bad_answer"  // the service answered something that is not the expected form
)

// ExternalPortCheck is the outcome of the test from the internet.
type ExternalPortCheck struct {
	Port int
	// Result is PortOpen, PortClosed or PortNotTested.
	Result string
	// Reason says why Result is PortNotTested (one of the Reason constants); Detail is a short text for it.
	Reason string
	Detail string
	// Address is the public address the service tested, as it reported it.
	Address string
	// Host is the service that was asked.
	Host string
}

const (
	portCheckTimeout = 15 * time.Second
	portCheckMaxBody = 4 << 10
)

// PortCheckHost returns the host of a service address template, or "" when the template is not usable:
// an http or https address with a host and the {port} placeholder.
func PortCheckHost(tmpl string) string {
	u, err := url.Parse(strings.ReplaceAll(tmpl, "{port}", "1"))
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Hostname() == "" || u.User != nil || !strings.Contains(tmpl, "{port}") {
		return ""
	}
	return u.Host
}

// ExternalCheck asks the service at tmpl (an address with {port} in it) to connect back to the port the
// client listens on. It sends nothing unless the client holds the port now on a route that has a listener
// and a path that is up. The service answers JSON {"ip": ..., "port": ..., "reachable": ...}; anything
// else, and any failure to ask, is "not tested" with the reason.
func (d *Downloader) ExternalCheck(ctx context.Context, tmpl string) ExternalPortCheck {
	res := ExternalPortCheck{Result: PortNotTested, Host: PortCheckHost(tmpl)}
	rt, err := d.resolve(ctx)
	d.mu.Lock()
	s := d.sess
	d.mu.Unlock()
	switch {
	case err != nil:
		res.Reason, res.Detail = ReasonPathDown, reasonOf(err)
		return res
	case rt.Mode == torrentnet.SOCKS5:
		res.Reason, res.Detail = ReasonSOCKS5, "nothing listens through a SOCKS5 proxy"
		return res
	case s == nil || s.cl.LocalPort() == 0:
		res.Reason, res.Detail = ReasonNotRunning, "no torrent is running, so nothing holds the port"
		return res
	case res.Host == "":
		res.Reason, res.Detail = ReasonBadURL, "the service address needs http or https, a host and {port}"
		return res
	}
	res.Port = s.cl.LocalPort()

	var local *torrentnet.Route
	if rt.Mode == torrentnet.Interface {
		local = &rt
	}
	tr := &http.Transport{DialContext: d.dialer(local), Proxy: d.o.Network.HTTPProxy, DisableKeepAlives: true}
	defer tr.CloseIdleConnections()
	client := &http.Client{
		Transport:     tr,
		Timeout:       portCheckTimeout,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	ctx, cancel := context.WithTimeout(ctx, portCheckTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.ReplaceAll(tmpl, "{port}", strconv.Itoa(res.Port)), nil)
	if err != nil {
		res.Reason, res.Detail = ReasonBadURL, "the service address is not valid"
		return res
	}
	req.Header.Set("Accept", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		res.Reason, res.Detail = ReasonUnreached, "the service could not be reached"
		d.log.Info("torrentdl: port test not done", "host", res.Host, "reason", ReasonUnreached)
		return res
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		res.Reason, res.Detail = ReasonBadAnswer, fmt.Sprintf("the service answered HTTP %d", resp.StatusCode)
		return res
	}
	addr, open, err := parsePortAnswer(io.LimitReader(resp.Body, portCheckMaxBody), res.Port)
	if err != nil {
		res.Reason, res.Detail = ReasonBadAnswer, err.Error()
		return res
	}
	res.Address = addr
	res.Result = PortClosed
	if open {
		res.Result = PortOpen
	}
	d.log.Info("torrentdl: port test", "address", addr, "port", res.Port, "result", res.Result)
	return res
}

// parsePortAnswer reads the service's answer strictly: one JSON object with "ip" (an address), "port"
// (the port that was asked) and "reachable" (true or false). Anything else is an error.
func parsePortAnswer(r io.Reader, port int) (addr string, open bool, err error) {
	var a struct {
		IP        string `json:"ip"`
		Port      *int   `json:"port"`
		Reachable *bool  `json:"reachable"`
	}
	dec := json.NewDecoder(r)
	if err := dec.Decode(&a); err != nil {
		return "", false, errors.New("the service did not answer with the expected JSON")
	}
	if dec.More() {
		return "", false, errors.New("the service answered more than one JSON value")
	}
	ip := net.ParseIP(a.IP)
	switch {
	case a.Reachable == nil:
		return "", false, errors.New(`the answer has no "reachable" flag`)
	case ip == nil:
		return "", false, errors.New(`the answer has no valid "ip"`)
	case a.Port == nil || *a.Port != port:
		return "", false, errors.New("the answer is about another port")
	}
	return ip.String(), *a.Reachable, nil
}
