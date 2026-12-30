// Package acmetest is a small in-process ACME server (RFC 8555) for tests: it validates HTTP-01
// challenges by fetching them and DNS-01 challenges by asking a lookup function for the TXT records
// (wildcard names included), and issues certificates from a throwaway CA. It does not check JWS
// signatures; the client library is tested upstream. Tests never talk to Let's Encrypt.
package acmetest

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Server is the fake authority.
type Server struct {
	*httptest.Server

	mu       sync.Mutex
	requests int
	orders   int
	issued   int
	nonce    int
	ca       *x509.Certificate
	caKey    *ecdsa.PrivateKey
	caDER    []byte
	accounts map[string]string // kid -> jwk thumbprint
	authz    map[string]*authz
	ords     map[string]*order
	chalFrom string
	lifetime time.Duration
	now      func() time.Time
	refuse   *refusal
	invalid  bool
	dns      func(name string) []string
}

type refusal struct {
	status     int
	typ        string
	retryAfter int
}

type authz struct {
	domain, token, status string
	thumb                 string
	wildcard              bool
}

type order struct {
	domains  []string
	authzIDs []string
	status   string
	cert     string
}

// New starts a fake authority. challengeAddr is the host:port where HTTP-01 challenges are fetched,
// whatever the domain being proved is called.
func New(challengeAddr string) *Server {
	s := &Server{chalFrom: challengeAddr, accounts: map[string]string{}, authz: map[string]*authz{}, ords: map[string]*order{},
		lifetime: 90 * 24 * time.Hour, now: time.Now}
	s.caKey, _ = ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "Gonzo test CA"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(10 * 365 * 24 * time.Hour),
		IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign,
	}
	s.caDER, _ = x509.CreateCertificate(rand.Reader, tmpl, tmpl, &s.caKey.PublicKey, s.caKey)
	s.ca, _ = x509.ParseCertificate(s.caDER)
	s.Server = httptest.NewServer(http.HandlerFunc(s.serve))
	return s
}

// SetLifetime sets how long issued certificates last; SetClock sets the clock they are dated by.
func (s *Server) SetLifetime(d time.Duration) { s.mu.Lock(); s.lifetime = d; s.mu.Unlock() }

// SetClock sets the clock certificates are dated by.
func (s *Server) SetClock(now func() time.Time) { s.mu.Lock(); s.now = now; s.mu.Unlock() }

// FailOrders makes new orders fail with the status and problem type (for example 429 and
// "urn:ietf:params:acme:error:rateLimited"); a zero status stops failing them.
func (s *Server) FailOrders(status int, typ string, retryAfter int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if status == 0 {
		s.refuse = nil
		return
	}
	s.refuse = &refusal{status, typ, retryAfter}
}

// SetDNS sets where DNS-01 challenges look: lookup returns the values of the TXT records at a name
// such as "_acme-challenge.example.com" (no trailing dot). Without it every DNS-01 challenge fails.
func (s *Server) SetDNS(lookup func(name string) []string) {
	s.mu.Lock()
	s.dns = lookup
	s.mu.Unlock()
}

// FailValidation makes every challenge fail validation.
func (s *Server) FailValidation(on bool) { s.mu.Lock(); s.invalid = on; s.mu.Unlock() }

// Requests is the number of requests the server has answered, of any kind.
func (s *Server) Requests() int { s.mu.Lock(); defer s.mu.Unlock(); return s.requests }

// Orders is the number of orders created.
func (s *Server) Orders() int { s.mu.Lock(); defer s.mu.Unlock(); return s.orders }

// Issued is the number of certificates issued.
func (s *Server) Issued() int { s.mu.Lock(); defer s.mu.Unlock(); return s.issued }

// Root is the CA certificate, to verify what was issued against.
func (s *Server) Root() *x509.Certificate { return s.ca }

// DirectoryURL is the URL of the directory.
func (s *Server) DirectoryURL() string { return s.URL + "/directory" }

func (s *Server) problem(w http.ResponseWriter, status int, typ, detail string) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"type": typ, "detail": detail, "status": status})
}

func (s *Server) newNonce(w http.ResponseWriter) {
	s.nonce++
	w.Header().Set("Replay-Nonce", "n"+strconv.Itoa(s.nonce))
}

func (s *Server) serve(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.requests++
	s.newNonce(w)
	w.Header().Set("Cache-Control", "no-store")
	path := r.URL.Path
	if path == "/directory" {
		writeJSON(w, 200, map[string]string{
			"newNonce": s.URL + "/nonce", "newAccount": s.URL + "/acct", "newOrder": s.URL + "/order",
			"revokeCert": s.URL + "/revoke", "keyChange": s.URL + "/keychange",
		})
		return
	}
	if path == "/nonce" {
		w.WriteHeader(204)
		return
	}
	if r.Method != http.MethodPost {
		s.problem(w, 405, "urn:ietf:params:acme:error:malformed", "POST only")
		return
	}
	hdr, payload, err := parseJWS(r)
	if err != nil {
		s.problem(w, 400, "urn:ietf:params:acme:error:malformed", err.Error())
		return
	}
	switch {
	case path == "/acct":
		s.newAccount(w, hdr)
	case path == "/order":
		s.newOrder(w, hdr, payload)
	case strings.HasPrefix(path, "/authz/"):
		s.getAuthz(w, strings.TrimPrefix(path, "/authz/"))
	case strings.HasPrefix(path, "/chall/"):
		s.acceptChallenge(w, strings.TrimPrefix(path, "/chall/"))
	case strings.HasPrefix(path, "/finalize/"):
		s.finalize(w, strings.TrimPrefix(path, "/finalize/"), payload)
	case strings.HasPrefix(path, "/order/"):
		s.getOrder(w, strings.TrimPrefix(path, "/order/"))
	case strings.HasPrefix(path, "/cert/"):
		s.getCert(w, strings.TrimPrefix(path, "/cert/"))
	default:
		s.problem(w, 404, "urn:ietf:params:acme:error:malformed", "no such resource")
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

type protected struct {
	JWK map[string]string `json:"jwk"`
	KID string            `json:"kid"`
}

func parseJWS(r *http.Request) (protected, []byte, error) {
	var env struct{ Protected, Payload string }
	b, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err := json.Unmarshal(b, &env); err != nil {
		return protected{}, nil, err
	}
	var p protected
	pb, err := base64.RawURLEncoding.DecodeString(env.Protected)
	if err != nil {
		return p, nil, err
	}
	if err := json.Unmarshal(pb, &p); err != nil {
		return p, nil, err
	}
	payload, _ := base64.RawURLEncoding.DecodeString(env.Payload)
	return p, payload, nil
}

func thumbprint(jwk map[string]string) string {
	s := fmt.Sprintf(`{"crv":%q,"kty":%q,"x":%q,"y":%q}`, jwk["crv"], jwk["kty"], jwk["x"], jwk["y"])
	sum := sha256.Sum256([]byte(s))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

func (s *Server) newAccount(w http.ResponseWriter, h protected) {
	tp := thumbprint(h.JWK)
	kid := s.URL + "/acct/" + tp[:8]
	status := 201
	if _, ok := s.accounts[kid]; ok {
		status = 200
	}
	s.accounts[kid] = tp
	w.Header().Set("Location", kid)
	writeJSON(w, status, map[string]any{"status": "valid"})
}

func (s *Server) newOrder(w http.ResponseWriter, h protected, payload []byte) {
	tp, ok := s.accounts[h.KID]
	if !ok {
		s.problem(w, 401, "urn:ietf:params:acme:error:accountDoesNotExist", "unknown account")
		return
	}
	if s.refuse != nil {
		if s.refuse.retryAfter > 0 {
			w.Header().Set("Retry-After", strconv.Itoa(s.refuse.retryAfter))
		}
		s.problem(w, s.refuse.status, s.refuse.typ, "the fake authority refuses orders")
		return
	}
	var req struct {
		Identifiers []struct{ Type, Value string } `json:"identifiers"`
	}
	if err := json.Unmarshal(payload, &req); err != nil || len(req.Identifiers) == 0 {
		s.problem(w, 400, "urn:ietf:params:acme:error:malformed", "no identifiers")
		return
	}
	s.orders++
	id := strconv.Itoa(s.orders)
	o := &order{status: "pending"}
	for i, ident := range req.Identifiers {
		aid := fmt.Sprintf("%s-%d", id, i)
		tok := base64.RawURLEncoding.EncodeToString([]byte("token-" + aid))
		base, wild := strings.CutPrefix(ident.Value, "*.")
		s.authz[aid] = &authz{domain: base, token: tok, status: "pending", thumb: tp, wildcard: wild}
		o.domains = append(o.domains, ident.Value)
		o.authzIDs = append(o.authzIDs, aid)
	}
	s.ords[id] = o
	w.Header().Set("Location", s.URL+"/order/"+id)
	writeJSON(w, 201, s.orderJSON(id, o))
}

func (s *Server) orderJSON(id string, o *order) map[string]any {
	var az []string
	var ids []map[string]string
	for i, a := range o.authzIDs {
		az = append(az, s.URL+"/authz/"+a)
		ids = append(ids, map[string]string{"type": "dns", "value": o.domains[i]})
	}
	m := map[string]any{"status": o.status, "identifiers": ids, "authorizations": az, "finalize": s.URL + "/finalize/" + id}
	if o.cert != "" {
		m["certificate"] = s.URL + "/cert/" + o.cert
	}
	return m
}

func (s *Server) getAuthz(w http.ResponseWriter, id string) {
	a, ok := s.authz[id]
	if !ok {
		s.problem(w, 404, "urn:ietf:params:acme:error:malformed", "no such authorization")
		return
	}
	chal := func(typ string) map[string]any {
		c := map[string]any{"type": typ, "url": s.URL + "/chall/" + id + "/" + typ, "token": a.token, "status": a.status}
		if a.status == "invalid" {
			c["error"] = map[string]any{"type": "urn:ietf:params:acme:error:unauthorized", "detail": "the fake authority could not fetch the challenge", "status": 403}
		}
		return c
	}
	chals := []any{chal("http-01"), chal("dns-01")}
	if a.wildcard {
		chals = []any{chal("dns-01")} // a wildcard name is proved through DNS only
	}
	writeJSON(w, 200, map[string]any{
		"status": a.status, "identifier": map[string]string{"type": "dns", "value": a.domain}, "wildcard": a.wildcard,
		"challenges": chals,
	})
}

func (s *Server) acceptChallenge(w http.ResponseWriter, rest string) {
	id, typ, _ := strings.Cut(rest, "/")
	a, ok := s.authz[id]
	if !ok {
		s.problem(w, 404, "urn:ietf:params:acme:error:malformed", "no such challenge")
		return
	}
	if typ == "http-01" && a.status == "pending" {
		a.status = "invalid"
		if !s.invalid && s.fetchChallenge(a) {
			a.status = "valid"
		}
	}
	if typ == "dns-01" && a.status == "pending" {
		a.status = "invalid"
		if !s.invalid && s.checkDNS(a) {
			a.status = "valid"
		}
	}
	writeJSON(w, 200, map[string]any{"type": typ, "url": s.URL + "/chall/" + rest, "token": a.token, "status": a.status})
}

// fetchChallenge does what an authority does: fetch the token on the domain's port 80 (here the
// address the test named) and compare it with the key authorization.
func (s *Server) fetchChallenge(a *authz) bool {
	req, _ := http.NewRequest(http.MethodGet, "http://"+s.chalFrom+"/.well-known/acme-challenge/"+a.token, nil)
	req.Host = a.domain
	c := &http.Client{Timeout: 5 * time.Second}
	s.mu.Unlock() // the answer comes through the test's own server, which may call back into us
	resp, err := c.Do(req)
	s.mu.Lock()
	if err != nil {
		return false
	}
	defer func() { _ = resp.Body.Close() }()
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	return resp.StatusCode == 200 && string(b) == a.token+"."+a.thumb
}

// checkDNS does what an authority does for DNS-01: look for a TXT record at _acme-challenge.<name>
// holding the digest of the key authorization.
func (s *Server) checkDNS(a *authz) bool {
	lookup := s.dns
	if lookup == nil {
		return false
	}
	sum := sha256.Sum256([]byte(a.token + "." + a.thumb))
	want := base64.RawURLEncoding.EncodeToString(sum[:])
	s.mu.Unlock() // the lookup may call back into the test's own provider
	got := lookup("_acme-challenge." + a.domain)
	s.mu.Lock()
	for _, v := range got {
		if v == want {
			return true
		}
	}
	return false
}

func (s *Server) getOrder(w http.ResponseWriter, id string) {
	o, ok := s.ords[id]
	if !ok {
		s.problem(w, 404, "urn:ietf:params:acme:error:malformed", "no such order")
		return
	}
	if o.status == "pending" {
		o.status = "ready"
		for _, a := range o.authzIDs {
			switch s.authz[a].status {
			case "invalid":
				o.status = "invalid"
			case "pending":
				if o.status == "ready" {
					o.status = "pending"
				}
			}
		}
	}
	writeJSON(w, 200, s.orderJSON(id, o))
}

func (s *Server) finalize(w http.ResponseWriter, id string, payload []byte) {
	o, ok := s.ords[id]
	if !ok || (o.status != "ready" && o.status != "pending") {
		s.problem(w, 403, "urn:ietf:params:acme:error:orderNotReady", "the order is not ready")
		return
	}
	for _, a := range o.authzIDs {
		if s.authz[a].status != "valid" {
			s.problem(w, 403, "urn:ietf:params:acme:error:orderNotReady", "an authorization is not valid")
			return
		}
	}
	var req struct{ CSR string }
	_ = json.Unmarshal(payload, &req)
	der, err := base64.RawURLEncoding.DecodeString(req.CSR)
	var csr *x509.CertificateRequest
	if err == nil {
		csr, err = x509.ParseCertificateRequest(der)
	}
	if err != nil {
		s.problem(w, 400, "urn:ietf:params:acme:error:badCSR", "bad CSR")
		return
	}
	s.issued++
	now := s.now()
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(int64(100 + s.issued)), Subject: pkix.Name{CommonName: o.domains[0]},
		DNSNames: o.domains, NotBefore: now.Add(-time.Minute), NotAfter: now.Add(s.lifetime),
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	leaf, err := x509.CreateCertificate(rand.Reader, tmpl, s.ca, csr.PublicKey, s.caKey)
	if err != nil {
		s.problem(w, 500, "urn:ietf:params:acme:error:serverInternal", err.Error())
		return
	}
	o.status, o.cert = "valid", id
	s.ords["cert-"+id] = &order{cert: string(leaf)}
	writeJSON(w, 200, s.orderJSON(id, o))
}

func (s *Server) getCert(w http.ResponseWriter, id string) {
	o, ok := s.ords["cert-"+id]
	if !ok {
		s.problem(w, 404, "urn:ietf:params:acme:error:malformed", "no such certificate")
		return
	}
	pemOf := func(der []byte) string {
		return "-----BEGIN CERTIFICATE-----\n" + wrap(base64.StdEncoding.EncodeToString(der)) + "-----END CERTIFICATE-----\n"
	}
	w.Header().Set("Content-Type", "application/pem-certificate-chain")
	_, _ = w.Write([]byte(pemOf([]byte(o.cert)) + pemOf(s.caDER)))
}

func wrap(s string) string {
	var b strings.Builder
	for len(s) > 64 {
		b.WriteString(s[:64] + "\n")
		s = s[64:]
	}
	b.WriteString(s + "\n")
	return b.String()
}
