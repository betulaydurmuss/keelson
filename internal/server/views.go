package server

import (
	"net/http"
	"time"

	"github.com/betulaydurmuss/keelson/internal/check"
	"github.com/betulaydurmuss/keelson/internal/drift"
	"github.com/betulaydurmuss/keelson/internal/project"
)

// state is what the head of the page shows and what the stream sends.
type state struct {
	Name   string         `json:"name"`
	Schema string         `json:"schema"`
	Envs   []envState     `json:"envs"`
	Levels map[string]int `json:"levels"`
	Read   time.Time      `json:"read"`
	Count  int            `json:"count"`
	Error  string         `json:"error,omitempty"`
}

type envState struct {
	Name   string         `json:"name"`
	Live   bool           `json:"live"`
	Levels map[string]int `json:"levels"`
}

func (s *Server) state() state {
	p, n, msg := s.opt.Live.Now()
	out := state{Name: p.Name, Schema: p.Schema.File, Read: p.Read, Count: n, Error: msg, Levels: map[string]int{}}
	by := map[string]map[string]int{}
	for _, e := range p.Envs {
		by[e.Name] = map[string]int{}
		out.Envs = append(out.Envs, envState{e.Name, e.Live, by[e.Name]})
	}
	for _, f := range check.Run(p) {
		out.Levels[f.Level]++
		if m := by[f.Env]; m != nil {
			m[f.Level]++
		}
	}
	return out
}

func (s *Server) now() *project.Snapshot {
	p, _, _ := s.opt.Live.Now()
	return p
}

func (s *Server) board(w http.ResponseWriter, _ *http.Request) {
	p := s.now()
	writeJSON(w, http.StatusOK, drift.Build(p, check.Run(p)))
}

func (s *Server) findings(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, check.Run(s.now()))
}
