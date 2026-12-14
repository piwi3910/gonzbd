// Command tagging is the service of the first-party "Job tags" gonzbd plugin: a small
// HTTP server gonzbd posts job.added events to. See docs/plugins/tagging.md.
//
//	GONZBD_PLUGIN_SECRET   the signing secret shown when the plugin was enabled (required)
//	LISTEN                 the address to listen on (default 127.0.0.1:8098)
package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/piwi3910/gonzbd/plugins/tagging/tagger"
)

func main() {
	secret := os.Getenv("GONZBD_PLUGIN_SECRET")
	if secret == "" {
		log.Fatal("GONZBD_PLUGIN_SECRET is not set: it is the signing secret gonzbd showed when the plugin was enabled")
	}
	addr := os.Getenv("LISTEN")
	if addr == "" {
		addr = "127.0.0.1:8098"
	}
	srv := &http.Server{
		Addr:              addr,
		Handler:           tagger.Handler{Secret: secret, Log: log.Printf},
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
	}
	log.Printf("tagging service listening on %s", addr) //nolint:gosec // the operator's own LISTEN address
	log.Fatal(srv.ListenAndServe())
}
