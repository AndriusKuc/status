// Package server exposes the site over HTTP using only the standard library.
package server

import (
	"bytes"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/AndriusKuc/status/internal/site"
)

const (
	pageCache   = "public, max-age=300"
	posterCache = "public, max-age=86400"
	staticCache = "public, max-age=86400"
)

type Options struct {
	// BaseURL is the public address of the site, such as
	// "https://kafana.example.com". When empty it is taken from each request.
	BaseURL string
	Logger  *slog.Logger
}

type handler struct {
	site    *site.Site
	baseURL string
	log     *slog.Logger
}

func New(s *site.Site, opts Options) http.Handler {
	h := &handler{
		site:    s,
		baseURL: strings.TrimRight(opts.BaseURL, "/"),
		log:     opts.Logger,
	}
	if h.log == nil {
		h.log = slog.New(slog.DiscardHandler)
	}

	static := http.StripPrefix("/static/", http.FileServerFS(s.Static()))

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", h.home)
	mux.HandleFunc("GET /{file}", h.item(site.Full))
	mux.HandleFunc("GET /small/{file}", h.item(site.Small))
	mux.HandleFunc("GET /menu.json", h.menu)
	mux.HandleFunc("GET /healthz", h.health)
	mux.Handle("GET /static/", cached(staticCache, static))
	mux.HandleFunc("GET /", h.notFound(formatHTML, site.Full))

	return h.logged(shared(mux))
}

type format string

const (
	formatHTML format = ""
	formatJPEG format = "jpg"
	formatJSON format = "json"
)

// target splits a path segment such as "404.jpg" into its code and format.
func target(file string) (code int, f format, ok bool) {
	name, ext, _ := strings.Cut(file, ".")
	if len(name) != 3 {
		return 0, "", false
	}
	code, err := strconv.Atoi(name)
	if err != nil {
		return 0, "", false
	}
	switch f = format(ext); f {
	case formatHTML, formatJPEG, formatJSON:
		return code, f, true
	}
	return 0, "", false
}

func (h *handler) home(w http.ResponseWriter, r *http.Request) {
	var buf bytes.Buffer
	if err := h.site.Home(&buf, h.base(r)); err != nil {
		h.fail(w, r, err)
		return
	}
	writeHTML(w, http.StatusOK, buf.Bytes())
}

func (h *handler) item(size site.Size) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		code, f, ok := target(r.PathValue("file"))
		if !ok || (size == site.Small && f != formatJPEG) {
			h.notFound(formatHTML, size)(w, r)
			return
		}

		var err error
		switch f {
		case formatJPEG:
			err = h.poster(w, r, code, size)
		case formatJSON:
			err = h.json(w, r, code, http.StatusOK)
		default:
			err = h.page(w, r, code, http.StatusOK)
		}
		switch {
		case errors.Is(err, site.ErrNotFound):
			h.notFound(f, size)(w, r)
		case err != nil:
			h.fail(w, r, err)
		}
	}
}

func (h *handler) menu(w http.ResponseWriter, r *http.Request) {
	var buf bytes.Buffer
	if err := h.site.MenuJSON(&buf, h.base(r)); err != nil {
		h.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, buf.Bytes())
}

func (h *handler) health(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte("ok\n"))
}

// notFound answers with the 404 dish in the format that was asked for.
func (h *handler) notFound(f format, size site.Size) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var err error
		switch f {
		case formatJPEG:
			var p site.Poster
			if p, err = h.site.Poster(http.StatusNotFound, size); err == nil {
				w.Header().Set("Content-Type", "image/jpeg")
				w.Header().Set("Cache-Control", "no-store")
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write(p.JPEG)
			}
		case formatJSON:
			err = h.json(w, r, http.StatusNotFound, http.StatusNotFound)
		default:
			err = h.page(w, r, http.StatusNotFound, http.StatusNotFound)
		}
		if err != nil {
			http.Error(w, http.StatusText(http.StatusNotFound), http.StatusNotFound)
		}
	}
}

func (h *handler) page(w http.ResponseWriter, r *http.Request, code, status int) error {
	var buf bytes.Buffer
	if err := h.site.Page(&buf, h.base(r), code); err != nil {
		return err
	}
	writeHTML(w, status, buf.Bytes())
	return nil
}

func (h *handler) json(w http.ResponseWriter, r *http.Request, code, status int) error {
	var buf bytes.Buffer
	if err := h.site.JSON(&buf, h.base(r), code); err != nil {
		return err
	}
	writeJSON(w, status, buf.Bytes())
	return nil
}

func (h *handler) poster(w http.ResponseWriter, r *http.Request, code int, size site.Size) error {
	p, err := h.site.Poster(code, size)
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Cache-Control", posterCache)
	w.Header().Set("ETag", strconv.Quote(p.Sum))
	http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(p.JPEG))
	return nil
}

func (h *handler) fail(w http.ResponseWriter, r *http.Request, err error) {
	h.log.ErrorContext(r.Context(), "request failed", "path", r.URL.Path, "error", err)
	http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
}

func (h *handler) base(r *http.Request) string {
	if h.baseURL != "" {
		return h.baseURL
	}
	scheme := "http"
	if r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https" {
		scheme = "https"
	}
	return scheme + "://" + r.Host
}

func writeHTML(w http.ResponseWriter, status int, body []byte) {
	write(w, status, "text/html; charset=utf-8", body)
}

func writeJSON(w http.ResponseWriter, status int, body []byte) {
	write(w, status, "application/json; charset=utf-8", body)
}

func write(w http.ResponseWriter, status int, contentType string, body []byte) {
	w.Header().Set("Content-Type", contentType)
	if status == http.StatusOK {
		w.Header().Set("Cache-Control", pageCache)
	} else {
		w.Header().Set("Cache-Control", "no-store")
	}
	w.WriteHeader(status)
	_, _ = w.Write(body)
}
