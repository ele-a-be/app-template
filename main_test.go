package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

func request(handler http.Handler, method, path string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func TestHealthz(t *testing.T) {
	rec := request(newHandler("preview", "test-host"), http.MethodGet, "/healthz")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body["status"] != "ok" {
		t.Fatalf("status body = %q", body["status"])
	}
}

func TestInfo(t *testing.T) {
	rec := request(newHandler("preview", "test-host"), http.MethodGet, "/api/info")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var body info
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body.Name != "ele-a-be app" || body.Env != "preview" || body.Hostname != "test-host" || body.Version != version {
		t.Fatalf("unexpected info: %+v", body)
	}
}

func TestUnknownAPINotFound(t *testing.T) {
	rec := request(newHandler("preview", "test-host"), http.MethodGet, "/api/unknown")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
}

func TestMethodNotAllowed(t *testing.T) {
	rec := request(newHandler("preview", "test-host"), http.MethodPost, "/")
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want 405", rec.Code)
	}
	if got := rec.Header().Get("Allow"); got != "GET, HEAD" {
		t.Fatalf("Allow = %q, want GET, HEAD", got)
	}
}

func TestStaticIndexSecurityHeadersAndSPAFallback(t *testing.T) {
	handler := newHandler("production", "test-host")
	rec := request(handler, http.MethodGet, "/")
	if rec.Code != http.StatusOK {
		t.Fatalf("index status = %d, want 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "text/html") {
		t.Fatalf("index Content-Type = %q", ct)
	}
	if rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("missing nosniff header")
	}
	if rec.Header().Get("Referrer-Policy") != "no-referrer" {
		t.Fatalf("missing referrer policy")
	}
	if rec.Header().Get("Cache-Control") != "no-cache" {
		t.Fatalf("index Cache-Control = %q", rec.Header().Get("Cache-Control"))
	}

	fallback := request(handler, http.MethodGet, "/apps/some/deep/link")
	if fallback.Code != http.StatusOK || !strings.Contains(fallback.Body.String(), "<div id=\"app\">") {
		t.Fatalf("SPA fallback failed: code=%d body=%q", fallback.Code, fallback.Body.String())
	}

	match := regexp.MustCompile(`(?:src|href)="(/assets/[^"]+)"`).FindStringSubmatch(rec.Body.String())
	if len(match) != 2 {
		t.Fatalf("index HTML has no /assets/ references: %q", rec.Body.String())
	}
	asset := request(handler, http.MethodGet, match[1])
	if asset.Code != http.StatusOK {
		t.Fatalf("asset %s status = %d", match[1], asset.Code)
	}
	if cc := asset.Header().Get("Cache-Control"); !strings.Contains(cc, "immutable") {
		t.Fatalf("asset Cache-Control = %q", cc)
	}
}
