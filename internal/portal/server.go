// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package portal

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

//go:embed assets/*
var assets embed.FS

const cookieName = "nemocua_portal"

var taskIDPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,127}$`)

type Monitor interface {
	Overview(context.Context) ([]Agent, error)
	Task(context.Context, string, string) (TaskDetail, error)
	Events(context.Context, string, string, int) (EventPage, error)
}

type Server struct {
	source         Monitor
	bootstrap      string
	session        string
	actionToken    string
	mux            *http.ServeMux
	Controls       Controller
	controlContext context.Context
	cancelControls context.CancelFunc
	ops            operations
}

func New(source Monitor) *Server {
	s := &Server{source: source, bootstrap: rand.Text(), session: rand.Text(), actionToken: rand.Text(), mux: http.NewServeMux()}
	s.controlContext, s.cancelControls = context.WithCancel(context.Background())
	s.ops.items, s.ops.active = make(map[string]Operation), make(map[string]string)
	s.mux.HandleFunc("POST /api/session", s.login)
	s.mux.HandleFunc("GET /api/agents", s.overview)
	s.mux.HandleFunc("GET /api/agents/{agent}/tasks/{task}", s.task)
	s.mux.HandleFunc("GET /api/agents/{agent}/tasks/{task}/events", s.events)
	s.mux.HandleFunc("POST /api/agents/{agent}/actions", s.control)
	s.mux.HandleFunc("GET /api/operations/{operation}", s.operation)
	s.mux.HandleFunc("/api/", func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "unknown portal route", http.StatusNotFound)
	})
	for _, pattern := range []string{"GET /{$}", "GET /index.html", "GET /app.js", "GET /controls.js", "GET /app.css", "GET /icon.svg"} {
		s.mux.HandleFunc(pattern, s.asset)
	}
	return s
}

// Run serves on loopback until cancellation. The URL fragment is never sent in
// an HTTP request or a Referer header, and the browser removes it after login.
func (s *Server) Run(ctx context.Context, address string, out io.Writer) error {
	defer s.cancelControls()
	address, err := listenAddress(address)
	if err != nil {
		return err
	}
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return err
	}
	defer func() { _ = listener.Close() }()
	if _, err := fmt.Fprintf(out, "Agent monitoring portal: http://%s/#token=%s\nKeep this process running. Press Ctrl+C to stop.\n", listener.Addr(), s.bootstrap); err != nil {
		return err
	}
	server := &http.Server{Handler: s.Handler(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second,
		WriteTimeout: 35 * time.Second, IdleTimeout: time.Minute}
	result := make(chan error, 1)
	go func() { result <- server.Serve(listener) }()
	select {
	case err := <-result:
		return err
	case <-ctx.Done():
		// Close also cancels in-flight sandbox reads through request contexts.
		return server.Close()
	}
}

func listenAddress(address string) (string, error) {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return "", fmt.Errorf("portal requires a loopback listen address: %w", err)
	}
	switch host {
	case "localhost", "127.0.0.1":
		return net.JoinHostPort("127.0.0.1", port), nil
	case "::1":
		return net.JoinHostPort(host, port), nil
	default:
		return "", errors.New("portal requires a loopback address: 127.0.0.1, localhost, or [::1]")
	}
}

func (s *Server) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self'; connect-src 'self'; img-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'; object-src 'none'")
		if !localRequest(r) {
			http.Error(w, "local requests only", http.StatusForbidden)
			return
		}
		if strings.HasPrefix(r.URL.Path, "/api/") && r.URL.Path != "/api/session" && !s.authorized(r) {
			http.Error(w, "open the portal link printed by nemocua portal", http.StatusUnauthorized)
			return
		}
		if strings.HasPrefix(r.URL.Path, "/api/") && r.URL.Path != "/api/session" &&
			subtle.ConstantTimeCompare([]byte(r.Header.Get("X-NemoCUA-Action")), []byte(s.actionToken)) != 1 {
			http.Error(w, "Open the complete link printed by nemocua portal to connect this browser.", http.StatusForbidden)
			return
		}
		s.mux.ServeHTTP(w, r)
	})
}

func localRequest(r *http.Request) bool {
	host := r.Host
	if name, _, err := net.SplitHostPort(host); err == nil {
		host = name
	}
	if host != "127.0.0.1" && host != "localhost" && host != "::1" {
		return false
	}
	if site := r.Header.Get("Sec-Fetch-Site"); site != "" && site != "same-origin" && site != "none" {
		return false
	}
	if origin := r.Header.Get("Origin"); origin != "" {
		parsed, err := url.Parse(origin)
		return err == nil && parsed.Scheme == "http" && parsed.Host == r.Host
	}
	return true
}

func (s *Server) authorized(r *http.Request) bool {
	cookie, err := r.Cookie(cookieName)
	return err == nil && subtle.ConstantTimeCompare([]byte(cookie.Value), []byte(s.session)) == 1
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	if subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+s.bootstrap)) != 1 {
		http.Error(w, "invalid portal token", http.StatusUnauthorized)
		return
	}
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: s.session, Path: "/",
		HttpOnly: true, SameSite: http.SameSiteStrictMode})
	respondJSON(w, map[string]string{"action_token": s.actionToken})
}

func (s *Server) overview(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
	defer cancel()
	agents, err := s.source.Overview(ctx)
	if err != nil {
		respondError(w, err)
		return
	}
	respondJSON(w, map[string]any{"agents": agents, "checked_at": time.Now().UTC(), "controls_enabled": s.Controls != nil})
}

func validTask(w http.ResponseWriter, r *http.Request) bool {
	if !taskIDPattern.MatchString(r.PathValue("task")) {
		http.Error(w, "invalid task ID", http.StatusBadRequest)
		return false
	}
	return true
}

func (s *Server) task(w http.ResponseWriter, r *http.Request) {
	if !validTask(w, r) {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
	defer cancel()
	detail, err := s.source.Task(ctx, r.PathValue("agent"), r.PathValue("task"))
	if err != nil {
		respondError(w, err)
		return
	}
	respondJSON(w, detail)
}

func (s *Server) events(w http.ResponseWriter, r *http.Request) {
	if !validTask(w, r) {
		return
	}
	after := 0
	if value := r.URL.Query().Get("after"); value != "" {
		var err error
		after, err = strconv.Atoi(value)
		if err != nil || after < 0 {
			http.Error(w, "after must be a nonnegative event sequence number", http.StatusBadRequest)
			return
		}
	}
	ctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
	defer cancel()
	page, err := s.source.Events(ctx, r.PathValue("agent"), r.PathValue("task"), after)
	if err != nil {
		respondError(w, err)
		return
	}
	respondJSON(w, page)
}

func (s *Server) asset(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/")
	if name == "" {
		name = "index.html"
	}
	// Do not expose directories or turn unknown API paths into a successful page.
	if name != "index.html" && name != "app.css" && name != "app.js" && name != "controls.js" && name != "icon.svg" {
		http.NotFound(w, r)
		return
	}
	root, err := fs.Sub(assets, "assets")
	if err != nil {
		http.Error(w, "portal assets unavailable", http.StatusInternalServerError)
		return
	}
	http.ServeFileFS(w, r, root, name)
}

func respondError(w http.ResponseWriter, err error) {
	if errors.Is(err, ErrNotFound) {
		http.Error(w, "agent not found in the local registry", http.StatusNotFound)
		return
	}
	http.Error(w, "Cannot read agent data. Check the sandbox and its managed gateway with the CLI.", http.StatusBadGateway)
}

func respondJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(value)
}
