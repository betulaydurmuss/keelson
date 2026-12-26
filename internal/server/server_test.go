package server

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/betulaydurmuss/keelson/internal/demo"
	"github.com/betulaydurmuss/keelson/internal/project"
)

func newServer(t *testing.T, change func(*Options)) *Server {
	t.Helper()
	dir := t.TempDir()
	if err := demo.Write(dir); err != nil {
		t.Fatal(err)
	}
	live, err := project.Watch(dir)
	if err != nil {
		t.Fatal(err)
	}
	opt := Options{Live: live, Meta: Meta{Version: "test", Mode: "demo", Started: time.Now()}}
	if change != nil {
		change(&opt)
	}
	return New(opt)
}

func ask(t *testing.T, s *Server, method, path, body string, head ...string) (int, string) {
	t.Helper()
	r := httptest.NewRequest(method, "http://127.0.0.1"+path, strings.NewReader(body))
	for i := 0; i < len(head); i += 2 {
		if head[i] == "Host" {
			r.Host = head[i+1]
		}
		r.Header.Set(head[i], head[i+1])
	}
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)
	return w.Code, w.Body.String()
}

func TestAnswers(t *testing.T) {
	s := newServer(t, nil)
	for _, x := range []struct {
		method, path, body string
		code               int
		want               []string
	}{
		{"GET", "/healthz", "", 200, []string{"ok"}},
		{"GET", "/", "", 200, []string{"<title>keelson</title>"}},
		{"GET", "/api/meta", "", 200, []string{`"mode":"demo"`, `"name":"prod","live":true`, `"bad":6`, `"count":1`}},
		{"GET", "/api/board", "", 200, []string{`"path":"server.port","state":"same"`, `"mark":"B"`, `"state":"default"`, `"state":"outside"`}},
		{"GET", "/api/findings", "", 200, []string{"out-of-range", `"file":"config/prod.toml","line":10`}},
		{"GET", "/api/env?name=prod", "", 200, []string{`"live":true`, `"hides":[{"text":"24","file":"config/base.yaml"`, `"values":9`}},
		{"GET", "/api/env?name=qa", "", 404, []string{"no such environment"}},
		{"GET", "/api/schema", "", 200, []string{`"path":"docks.*.depth"`, `"extra":"warn"`}},
		{"GET", "/api/codes", "", 200, []string{"yaml-trap"}},
		{"DELETE", "/api/codes", "", 405, nil},
	} {
		code, body := ask(t, s, x.method, x.path, x.body)
		if code != x.code {
			t.Errorf("%s %s: %d %.200s", x.method, x.path, code, body)
		}
		for _, w := range x.want {
			if !strings.Contains(body, w) {
				t.Errorf("%s %s: no %s in %.900s", x.method, x.path, w, body)
			}
		}
	}
}

// No answer may hold a secret of the made-up project.
func TestNoSecrets(t *testing.T) {
	s := newServer(t, nil)
	for _, p := range []string{"/api/meta", "/api/board", "/api/findings", "/api/env?name=dev", "/api/env?name=staging", "/api/env?name=prod", "/api/schema"} {
		_, body := ask(t, s, "GET", p, "")
		for _, w := range []string{"not-a-key-only", "session-for-development", "low-tide", "made-up-key", "grey-gulls", "nine-anchors", "CHANGE_ME", "harbour:harbour"} {
			if strings.Contains(body, w) {
				t.Errorf("%s tells %q", p, w)
			}
		}
	}
}
