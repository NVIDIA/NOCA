// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package portal

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

type monitorStub struct {
	agents []Agent
	err    error
}

func (m monitorStub) Overview(context.Context) ([]Agent, error) { return m.agents, m.err }
func (m monitorStub) Task(context.Context, string, string) (TaskDetail, error) {
	return TaskDetail{Task: Task{ID: "t1", Query: "Check a result", State: "completed"},
		Plan: json.RawMessage(`{"steps":[]}`)}, m.err
}
func (m monitorStub) Events(context.Context, string, string, int) (EventPage, error) {
	return EventPage{Events: []Event{}}, m.err
}

func portalRequest(s *Server, method, path string, authenticated bool) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, "http://127.0.0.1:8087"+path, nil)
	if authenticated {
		r.AddCookie(&http.Cookie{Name: cookieName, Value: s.session})
		r.Header.Set("X-NemoCUA-Action", s.actionToken)
	}
	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, r)
	return w
}

func TestAPINeedsSessionAndBootstrapMintsHTTPOnlyCookie(t *testing.T) {
	s := New(monitorStub{agents: []Agent{}})
	if w := portalRequest(s, "GET", "/api/agents", false); w.Code != http.StatusUnauthorized {
		t.Fatal(w.Code)
	}
	r := httptest.NewRequest("POST", "http://127.0.0.1:8087/api/session", nil)
	r.Header.Set("Authorization", "Bearer "+s.bootstrap)
	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, r)
	cookies := w.Result().Cookies()
	if w.Code != http.StatusOK || len(cookies) != 1 || !cookies[0].HttpOnly || cookies[0].SameSite != http.SameSiteStrictMode {
		t.Fatalf("login code=%d cookies=%+v", w.Code, cookies)
	}
	if w := portalRequest(s, "GET", "/api/agents", true); w.Code != http.StatusOK {
		t.Fatal(w.Code)
	}
}

func TestPortalRejectsForeignHostsAndOrigins(t *testing.T) {
	s := New(monitorStub{})
	for _, test := range []struct{ host, origin, site string }{
		{"attacker.example:8087", "", ""},
		{"127.0.0.1:8087", "https://attacker.example", ""},
		{"127.0.0.1:8087", "", "cross-site"},
		{"127.0.0.1:8087", "http://localhost:8087", ""},
	} {
		r := httptest.NewRequest("GET", "http://"+test.host+"/api/agents", nil)
		r.Header.Set("Origin", test.origin)
		r.Header.Set("Sec-Fetch-Site", test.site)
		r.AddCookie(&http.Cookie{Name: cookieName, Value: s.session})
		w := httptest.NewRecorder()
		s.Handler().ServeHTTP(w, r)
		if w.Code != http.StatusForbidden {
			t.Fatalf("request %+v: %d", test, w.Code)
		}
	}
}

func TestPortalReadOnlyRoutesAndInputValidation(t *testing.T) {
	s := New(monitorStub{})
	for _, test := range []struct {
		method, path string
		status       int
	}{
		{"GET", "/api/agents/a/tasks/t1", 200},
		{"GET", "/api/agents/a/tasks/t1/events?after=123", 200},
		{"GET", "/api/agents/a/tasks/t1/events?after=-1", 400},
		{"GET", "/api/agents/a/tasks/t1/events?after=x", 400},
		{"GET", "/api/agents/a/tasks/--bad", 400},
		{"POST", "/api/agents/a/tasks/t1", 404},
		{"DELETE", "/api/agents/a/tasks/t1", 404},
		{"GET", "/api/unknown", 404},
		{"POST", "/api/session", 401},
	} {
		if w := portalRequest(s, test.method, test.path, true); w.Code != test.status {
			t.Errorf("%s %s: %d != %d", test.method, test.path, w.Code, test.status)
		}
	}
}

func TestAssetsAreLocalAndUnknownPathsAreNotTheShell(t *testing.T) {
	s := New(monitorStub{})
	for _, path := range []string{"/", "/app.js", "/app.css"} {
		w := portalRequest(s, "GET", path, false)
		if w.Code != 200 || w.Header().Get("Cache-Control") != "no-store" || !strings.Contains(w.Header().Get("Content-Security-Policy"), "frame-ancestors 'none'") {
			t.Fatalf("asset %s: %d headers=%v", path, w.Code, w.Header())
		}
	}
	if w := portalRequest(s, "GET", "/does-not-exist", false); w.Code != 404 {
		t.Fatal(w.Code)
	}
}

func TestListenAddressCannotExposePortalToTheNetwork(t *testing.T) {
	for _, address := range []string{":8087", "0.0.0.0:8087", "[::]:8087", "example.com:8087"} {
		if _, err := listenAddress(address); err == nil {
			t.Errorf("accepted %q", address)
		}
	}
	for _, address := range []string{"127.0.0.1:0", "localhost:8087", "[::1]:8087"} {
		if _, err := listenAddress(address); err != nil {
			t.Errorf("rejected %q: %v", address, err)
		}
	}
}

func TestErrorsDoNotExposeCommandDiagnostics(t *testing.T) {
	s := New(monitorStub{err: errors.New("provider-secret")})
	w := portalRequest(s, "GET", "/api/agents/a/tasks/t1", true)
	if w.Code != http.StatusBadGateway || strings.Contains(w.Body.String(), "provider-secret") {
		t.Fatalf("code=%d body=%s", w.Code, w.Body)
	}
	s.source = monitorStub{err: ErrNotFound}
	if w := portalRequest(s, "GET", "/api/agents/a/tasks/t1", true); w.Code != http.StatusNotFound {
		t.Fatal(w.Code)
	}
}

func TestRunPrintsLocalAccessLinkAndClosesOnCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	var out strings.Builder
	if err := New(monitorStub{}).Run(ctx, "127.0.0.1:0", &out); err != nil {
		t.Fatal(err)
	}
	link := strings.Fields(out.String())[3]
	parsed, err := url.Parse(link)
	if err != nil || !strings.HasPrefix(parsed.Fragment, "token=") || parsed.Query().Get("token") != "" {
		t.Fatal("access link must use a fragment token")
	}
	connection, err := net.DialTimeout("tcp", parsed.Host, 100*time.Millisecond)
	if err == nil {
		_ = connection.Close()
		t.Fatal("server still listening after cancellation")
	}
}

func TestMonitoringCookieAloneCannotAuthorizeReads(t *testing.T) {
	server := New(monitorStub{agents: []Agent{}})
	for _, endpoint := range []string{"/api/agents", "/api/agents/a/tasks/t1", "/api/agents/a/tasks/t1/events", "/api/operations/operation"} {
		request := httptest.NewRequest("GET", "http://127.0.0.1:8087"+endpoint, nil)
		request.AddCookie(&http.Cookie{Name: cookieName, Value: server.session})
		response := httptest.NewRecorder()
		server.Handler().ServeHTTP(response, request)
		if response.Code != http.StatusForbidden {
			t.Fatalf("cookie-only request to %s returned %d", endpoint, response.Code)
		}
	}
}
