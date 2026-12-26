package server

import (
	"net/http"
	"time"

	"github.com/betulaydurmuss/keelson/internal/check"
	"github.com/betulaydurmuss/keelson/internal/drift"
	"github.com/betulaydurmuss/keelson/internal/project"
	"github.com/betulaydurmuss/keelson/internal/report"
	"github.com/betulaydurmuss/keelson/internal/schema"
	"github.com/betulaydurmuss/keelson/internal/tree"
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

// layer is a file of an environment.
type layer struct {
	Name     string `json:"name"`
	Missing  bool   `json:"missing,omitempty"`
	Optional bool   `json:"optional,omitempty"`
	Error    string `json:"error,omitempty"`
	Values   int    `json:"values"` // that count in the end
}

// hides is a value of an earlier file that no longer counts.
type hides struct {
	Text string `json:"text"`
	File string `json:"file"`
	Line int    `json:"line"`
}

type setting struct {
	report.Value
	Hides []hides `json:"hides,omitempty"`
}

func (s *Server) env(w http.ResponseWriter, r *http.Request) {
	p := s.now()
	e := p.Env(r.URL.Query().Get("name"))
	if e == nil {
		writeError(w, http.StatusNotFound, "no such environment")
		return
	}
	over := map[string][]hides{}
	for _, o := range e.Overs {
		keys, err := tree.Split(o.Path)
		if err != nil {
			continue
		}
		text, _ := p.Schema.Show(keys, o.Below)
		over[o.Path] = append(over[o.Path], hides{text, o.Below.File, o.Below.Line})
	}
	values, used := []setting{}, map[string]int{}
	for _, v := range report.Values(p.Schema, e, false) {
		values = append(values, setting{v, over[v.Path]})
		used[v.File]++
	}
	files := []layer{}
	for _, f := range e.Files {
		l := layer{Name: f.Name, Missing: f.Missing, Optional: f.Optional, Values: used[f.Name]}
		if f.Err != nil {
			l.Error = f.Err.Error()
		}
		files = append(files, l)
	}
	writeJSON(w, http.StatusOK, struct {
		Name   string    `json:"name"`
		Live   bool      `json:"live"`
		Files  []layer   `json:"files"`
		Values []setting `json:"values"`
	}{e.Name, e.Live, files, values})
}

// schema sends the rules; defaults of secrets stay here.
func (s *Server) schema(w http.ResponseWriter, _ *http.Request) {
	out := *s.now().Schema
	out.Rules = []*schema.Rule{}
	for _, r := range s.now().Schema.Rules {
		c := *r
		if c.Secret && c.HasDefault {
			c.Default = schema.Hidden
		}
		out.Rules = append(out.Rules, &c)
	}
	writeJSON(w, http.StatusOK, out)
}
