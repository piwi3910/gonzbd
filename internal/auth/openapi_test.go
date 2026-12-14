package auth

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	openapi "github.com/piwi3910/gonzbd/api"
)

func TestOpenAPISecurityMatchesPermissions(t *testing.T) {
	// Fails when an operation of api/openapi.yaml states a scope or security schemes that the
	// middleware does not enforce, or omits them: what the reference tells a client to send is
	// what the server accepts.
	var doc struct {
		Security   []map[string]any                `yaml:"security"`
		Paths      map[string]map[string]yaml.Node `yaml:"paths"`
		Components struct {
			SecuritySchemes map[string]any `yaml:"securitySchemes"`
		} `yaml:"components"`
	}
	if err := yaml.Unmarshal(openapi.Spec, &doc); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"cookieAuth", "csrfToken", "bearerAuth", "apiKeyHeader"} {
		if doc.Components.SecuritySchemes[name] == nil {
			t.Errorf("securityScheme %s is not defined", name)
		}
	}
	if len(doc.Security) != 3 {
		t.Fatalf("the default security is %v: want cookie+csrf, bearer and API key alternatives", doc.Security)
	}
	param := regexp.MustCompile(`\{[^}]*\}`)
	n := 0
	for p, item := range doc.Paths {
		for m, node := range item {
			method := strings.ToUpper(m)
			if !map[string]bool{"GET": true, "PUT": true, "POST": true, "PATCH": true, "DELETE": true}[method] {
				continue
			}
			var op struct {
				Scope    string                 `yaml:"x-required-scope"`
				Security *[]map[string][]string `yaml:"security"`
			}
			if err := node.Decode(&op); err != nil {
				t.Fatalf("%s %s: %v", method, p, err)
			}
			n++
			concrete := param.ReplaceAllString(p, "x")
			name := method + " " + p
			want := RequiredScope(method, concrete)
			if op.Scope != want {
				t.Errorf("%s: x-required-scope is %q, the middleware requires %q", name, op.Scope, want)
			}
			var wantSec string
			switch {
			case want == "none":
				wantSec = "[]"
			case want == "session":
				wantSec = "[map[cookieAuth:[] csrfToken:[]]]"
			case !KeysMayCall(method, concrete):
				wantSec = "[map[cookieAuth:[] csrfToken:[]] map[bearerAuth:[]]]"
			}
			got := ""
			if op.Security != nil {
				got = fmt.Sprint(*op.Security)
			}
			if got != wantSec {
				t.Errorf("%s: security is %q, want %q (empty: the default)", name, got, wantSec)
			}
		}
	}
	if n < 200 {
		t.Fatalf("only %d operations read", n)
	}
}
