package servers

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"strings"
	"testing"

	"github.com/piwi3910/gonzbd/internal/nntptest"
)

// Fails if the address family or the proxy is not stored, if the proxy
// password reaches an API response, if saving the masked form back loses the
// stored password, or if a bad value is accepted.
func TestServerNetworkSettings(t *testing.T) {
	e := newEnv(t)
	body := serverBody(1)
	body["ip_version"] = "ipv6"
	body["proxy"] = "socks5://bob:hunter2@proxy.lan:1080"
	j := e.create(t, body)
	if j.IPVersion != "ipv6" || j.Proxy != "socks5://bob:********@proxy.lan:1080" {
		t.Fatalf("created = %+v", j)
	}
	_, raw := e.do(t, "GET", "/api/v1/servers/"+j.ID, nil)
	if strings.Contains(string(raw), "hunter2") {
		t.Fatalf("the proxy password is in the response: %s", raw)
	}
	s, err := e.m.repo.Get(context.Background(), j.ID)
	if err != nil || s.Proxy != "socks5://bob:hunter2@proxy.lan:1080" || s.IPVersion != IPv6 {
		t.Fatalf("stored = %+v, %v", s, err)
	}

	put := serverBody(1)
	put["ip_version"], put["proxy"] = "ipv4", j.Proxy // the masked form back
	if code, b := e.do(t, "PUT", "/api/v1/servers/"+j.ID, put); code != http.StatusOK {
		t.Fatalf("put: %d %s", code, b)
	}
	s, _ = e.m.repo.Get(context.Background(), j.ID)
	if s.Proxy != "socks5://bob:hunter2@proxy.lan:1080" || s.IPVersion != IPv4 {
		t.Fatalf("after save: %+v", s)
	}

	for field, v := range map[string]string{"ip_version": "ipv5", "proxy": "http://p:3128"} {
		b := serverBody(2)
		b[field] = v
		code, out := e.do(t, "POST", "/api/v1/servers", b)
		var er map[string]string
		_ = json.Unmarshal(out, &er)
		if code != http.StatusBadRequest || er["field"] != field {
			t.Errorf("%s=%q: %d %s", field, v, code, out)
		}
	}

	if def := e.create(t, serverBody(3)); def.IPVersion != "auto" || def.Proxy != "" {
		t.Errorf("defaults = %q %q", def.IPVersion, def.Proxy)
	}
}

// Fails if the connection test does not say which family and proxy it used,
// or blames the wrong stage for an unreachable proxy or a missing family.
func TestConnectionTestReportsFamilyAndProxy(t *testing.T) {
	ctx := context.Background()
	srv := nntptest.NewServer(t, nntptest.Options{})
	host, port := hostPort(t, srv.Addr())

	r := Test(ctx, Server{Host: host, Port: port})
	if !r.OK || r.AddressFamily != "IPv4" || r.Address != host || r.Proxy != "" || r.IPVersion != "auto" {
		t.Fatalf("auto: %+v", r)
	}
	r = Test(ctx, Server{Host: host, Port: port, IPVersion: IPv4})
	if !r.OK || r.AddressFamily != "IPv4" || r.IPVersion != "ipv4" {
		t.Fatalf("ipv4: %+v", r)
	}
	r = Test(ctx, Server{Host: host, Port: port, IPVersion: IPv6})
	if r.OK || r.Stage != StageDNS || !strings.Contains(r.Message, "no IPv6 address") {
		t.Fatalf("ipv6 against an IPv4 address: %+v", r)
	}

	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	dead := ln.Addr().String()
	_ = ln.Close()
	r = Test(ctx, Server{Host: host, Port: port, EffectiveProxy: "socks5://u:secretpw@" + dead})
	if r.OK || r.Stage != StageProxy || r.Proxy != "socks5://"+dead {
		t.Fatalf("dead proxy: %+v", r)
	}
	if b, _ := json.Marshal(r); strings.Contains(string(b), "secretpw") {
		t.Fatalf("the proxy password is in the result: %s", b)
	}
}

// TestConnectionTestReportsPipelining fails if "Test connection" does not say
// whether the server takes pipelined requests, with the depth it would use.
func TestConnectionTestReportsPipelining(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct {
		name      string
		no        bool
		supported bool
		used      int
		summary   string
	}{
		{"supported", false, true, 8, "Pipelining: supported (depth used: 8)"},
		{"not supported", true, false, 1, "Pipelining: not supported (depth used: 1)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv := nntptest.NewServer(t, nntptest.Options{NoPipelining: tc.no})
			host, port := hostPort(t, srv.Addr())
			r := Test(ctx, Server{Host: host, Port: port, PipelineDepth: 8})
			p := r.Pipelining
			if !r.OK || p == nil || p.Supported != tc.supported || p.DepthUsed != tc.used || p.Configured != 8 || p.Summary != tc.summary || p.Detail == "" {
				t.Fatalf("result %+v, pipelining %+v", r, p)
			}
		})
	}
	srv := nntptest.NewServer(t, nntptest.Options{})
	host, port := hostPort(t, srv.Addr())
	if r := Test(ctx, Server{Host: host, Port: port, PipelineDepth: 1}); r.Pipelining != nil {
		t.Fatalf("depth 1 has nothing to check, got %+v", r.Pipelining)
	}
}
