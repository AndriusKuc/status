package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/AndriusKuc/status/assets"
	"github.com/AndriusKuc/status/internal/site"
)

func newServer(t *testing.T, opts Options) http.Handler {
	t.Helper()
	s, err := site.New(assets.FS())
	if err != nil {
		t.Fatal(err)
	}
	return New(s, opts)
}

func get(h http.Handler, path string, header ...string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	for i := 0; i+1 < len(header); i += 2 {
		req.Header.Set(header[i], header[i+1])
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestRoutes(t *testing.T) {
	h := newServer(t, Options{})

	const (
		html = "text/html; charset=utf-8"
		data = "application/json; charset=utf-8"
		jpeg = "image/jpeg"
	)
	tests := []struct {
		path        string
		status      int
		contentType string
	}{
		{"/", http.StatusOK, html},
		{"/200", http.StatusOK, html},
		{"/200.jpg", http.StatusOK, jpeg},
		{"/small/200.jpg", http.StatusOK, jpeg},
		{"/200.json", http.StatusOK, data},
		{"/menu.json", http.StatusOK, data},
		{"/healthz", http.StatusOK, "text/plain; charset=utf-8"},
		{"/static/style.css", http.StatusOK, "text/css; charset=utf-8"},

		{"/999", http.StatusNotFound, html},
		{"/999.jpg", http.StatusNotFound, jpeg},
		{"/small/999.jpg", http.StatusNotFound, jpeg},
		{"/999.json", http.StatusNotFound, data},
		{"/200.png", http.StatusNotFound, html},
		{"/small/200", http.StatusNotFound, html},
		{"/burek", http.StatusNotFound, html},
		{"/0200", http.StatusNotFound, html},
		{"/a/b/c", http.StatusNotFound, html},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			rec := get(h, tt.path)
			if rec.Code != tt.status {
				t.Errorf("status = %d, want %d", rec.Code, tt.status)
			}
			if got := rec.Header().Get("Content-Type"); got != tt.contentType {
				t.Errorf("content type = %q, want %q", got, tt.contentType)
			}
			if rec.Body.Len() == 0 {
				t.Error("empty body")
			}
		})
	}
}

func TestUnknownCodeIsAnsweredWithThe404Dish(t *testing.T) {
	h := newServer(t, Options{})

	var doc site.Document
	if err := json.Unmarshal(get(h, "/999.json").Body.Bytes(), &doc); err != nil {
		t.Fatal(err)
	}
	if doc.StatusCode != http.StatusNotFound {
		t.Errorf("status_code = %d, want 404", doc.StatusCode)
	}
}

func TestOnlyReadsAreAllowed(t *testing.T) {
	h := newServer(t, Options{})

	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodDelete} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(method, "/200", nil))
		if rec.Code != http.StatusMethodNotAllowed {
			t.Errorf("%s /200 = %d, want 405", method, rec.Code)
		}
	}

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodHead, "/200.jpg", nil))
	if rec.Code != http.StatusOK || rec.Body.Len() != 0 {
		t.Errorf("HEAD /200.jpg = %d with %d body bytes, want 200 with none", rec.Code, rec.Body.Len())
	}
}

func TestPostersCanBeRevalidatedAndRanged(t *testing.T) {
	h := newServer(t, Options{})

	first := get(h, "/418.jpg")
	etag := first.Header().Get("ETag")
	if etag == "" {
		t.Fatal("poster has no ETag")
	}

	if rec := get(h, "/418.jpg", "If-None-Match", etag); rec.Code != http.StatusNotModified {
		t.Errorf("revalidation = %d, want 304", rec.Code)
	}
	if rec := get(h, "/418.jpg", "Range", "bytes=0-99"); rec.Code != http.StatusPartialContent || rec.Body.Len() != 100 {
		t.Errorf("range request = %d with %d bytes, want 206 with 100", rec.Code, rec.Body.Len())
	}
}

func TestResponsesCanBeEmbeddedAnywhere(t *testing.T) {
	h := newServer(t, Options{})

	for _, path := range []string{"/200.jpg", "/200.json", "/menu.json"} {
		if got := get(h, path).Header().Get("Access-Control-Allow-Origin"); got != "*" {
			t.Errorf("%s: Access-Control-Allow-Origin = %q, want *", path, got)
		}
	}
}

func TestBaseURL(t *testing.T) {
	tests := []struct {
		name   string
		opts   Options
		header []string
		want   string
	}{
		{"from the request", Options{}, nil, "http://example.com/200.jpg"},
		{"behind a TLS proxy", Options{}, []string{"X-Forwarded-Proto", "https"}, "https://example.com/200.jpg"},
		{"configured", Options{BaseURL: "https://kafana.example/menu/"}, nil, "https://kafana.example/menu/200.jpg"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body := get(newServer(t, tt.opts), "/200.json", tt.header...).Body.String()
			if !strings.Contains(body, `"`+tt.want+`"`) {
				t.Errorf("response does not link to %s:\n%s", tt.want, body)
			}
		})
	}
}
