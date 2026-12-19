package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestSyntheticEndpoints(t *testing.T) {
	commit := "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	for _, tc := range []struct {
		name, path, sample, proxy string
		want                      map[string]any
	}{
		{"version", "/version", "synthetic merge", "", map[string]any{"commit": commit}},
		{"health", "/healthz", "synthetic merge", "", map[string]any{"ok": true}},
		{"baseline", "/sample", "synthetic merge", "true", map[string]any{"ok": true, "fixture": "synthetic merge"}},
		{"candidate", "/sample", "synthetic candidate", "true", map[string]any{"ok": true, "fixture": "synthetic candidate"}},
		{"fault direct", "/sample", "synthetic fault", "", map[string]any{"ok": true, "fixture": "synthetic fault"}},
		{"fault routed", "/sample", "synthetic fault", "true", map[string]any{"ok": false, "fixture": "synthetic fault"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tc.path, nil)
			req.Header.Set("X-Fleet-Isolated-Proxy", tc.proxy)
			response := httptest.NewRecorder()
			handler(commit, tc.sample).ServeHTTP(response, req)
			var observed map[string]any
			if response.Code != http.StatusOK || json.Unmarshal(response.Body.Bytes(), &observed) != nil || !reflect.DeepEqual(observed, tc.want) {
				t.Fatalf("expected %#v, got %d %s", tc.want, response.Code, response.Body.String())
			}
		})
	}
	response := httptest.NewRecorder()
	handler(commit, "synthetic merge").ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/other", nil))
	if response.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", response.Code)
	}
}
