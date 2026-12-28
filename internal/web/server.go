// Package web serves the gst web UI: server-rendered HTML forms over the jwk,
// clientcredentials, pkce and jwt packages.
package web

import (
	"bytes"
	"embed"
	"fmt"
	"html/template"
	"log/slog"
	"net/http"
)

//go:embed templates/*.html
var templateFS embed.FS

// Server renders the web UI. Create one with New.
type Server struct {
	logger    *slog.Logger
	templates map[string]*template.Template
}

// New parses the embedded templates and returns a Server.
func New(logger *slog.Logger) (*Server, error) {
	funcs := template.FuncMap{
		"add": func(a, b int) int { return a + b },
	}

	templates := make(map[string]*template.Template)
	for _, name := range []string{"index", "jwk", "cc", "pkce", "jwt"} {
		t, err := template.New("").Funcs(funcs).ParseFS(templateFS, "templates/base.html", "templates/"+name+".html")
		if err != nil {
			return nil, fmt.Errorf("parsing %s template: %w", name, err)
		}
		templates[name] = t
	}
	return &Server{logger: logger, templates: templates}, nil
}

// Handler returns the router for every page.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.handleIndex)
	mux.HandleFunc("GET /jwk", s.handleJWKGet)
	mux.HandleFunc("POST /jwk", s.handleJWKPost)
	mux.HandleFunc("GET /client-credentials", s.handleCCGet)
	mux.HandleFunc("POST /client-credentials", s.handleCCPost)
	mux.HandleFunc("GET /pkce", s.handlePKCEGet)
	mux.HandleFunc("POST /pkce", s.handlePKCEPost)
	mux.HandleFunc("GET /jwt", s.handleJWTGet)
	mux.HandleFunc("POST /jwt", s.handleJWTPost)
	return mux
}

// render executes a page into a buffer first, so a template failure becomes a
// clean 500 instead of half a page.
func (s *Server) render(w http.ResponseWriter, name string, data any) {
	tmpl, ok := s.templates[name]
	if !ok {
		s.serverError(w, fmt.Errorf("template %q not found", name))
		return
	}
	var buf bytes.Buffer
	if err := tmpl.ExecuteTemplate(&buf, "base", data); err != nil {
		s.serverError(w, fmt.Errorf("rendering %s: %w", name, err))
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if _, err := buf.WriteTo(w); err != nil {
		s.logger.Debug("writing response", "page", name, "error", err)
	}
}

func (s *Server) serverError(w http.ResponseWriter, err error) {
	s.logger.Error("request failed", "error", err)
	http.Error(w, "internal server error", http.StatusInternalServerError)
}
