// Synthetic HTTP fixture for the unpublished C1/C2 delivery rehearsal.
package main

import (
	_ "embed"
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"
)

//go:embed fixture.txt
var fixture string

var revision = "unconfigured"

func handler(commit, sample string) http.Handler {
	mux := http.NewServeMux()
	reply := func(w http.ResponseWriter, data map[string]any) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(data)
	}
	mux.HandleFunc("GET /version", func(w http.ResponseWriter, r *http.Request) {
		reply(w, map[string]any{"commit": commit})
	})
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		reply(w, map[string]any{"ok": true})
	})
	mux.HandleFunc("GET /sample", func(w http.ResponseWriter, r *http.Request) {
		ok := sample != "synthetic fault" || r.Header.Get("X-Fleet-Isolated-Proxy") == ""
		reply(w, map[string]any{"ok": ok, "fixture": sample})
	})
	return mux
}

func main() {
	server := &http.Server{Addr: ":8000", Handler: handler(revision, strings.TrimSpace(fixture)), ReadHeaderTimeout: 3 * time.Second}
	log.Fatal(server.ListenAndServe())
}
