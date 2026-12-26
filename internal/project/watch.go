package project

import (
	"fmt"
	"os"
	"strings"
	"sync"
)

// Live is a project that is watched.
type Live struct {
	mu    sync.Mutex
	file  string
	now   *Snapshot
	state string
	err   string // of the last try to read it again
	count int
	subs  map[chan struct{}]bool
}

// Watch reads a project to be watched.
func Watch(name string) (*Live, error) {
	file, err := Find(name)
	if err != nil {
		return nil, err
	}
	s, err := Load(file)
	if err != nil {
		return nil, err
	}
	return &Live{file: file, now: s, state: state(file, s), count: 1, subs: map[chan struct{}]bool{}}, nil
}

// state is a text that changes when one of the files does.
func state(file string, s *Snapshot) string {
	var b strings.Builder
	look := func(name string) {
		if info, err := os.Stat(name); err == nil {
			fmt.Fprintf(&b, "%d %d", info.Size(), info.ModTime().UnixNano())
		}
		b.WriteByte('\n')
	}
	look(file)
	for _, e := range s.Envs {
		for _, f := range e.Env.Files {
			look(s.path(f))
		}
	}
	return b.String()
}

// Now returns the last snapshot, how often it was read and what went wrong
// since.
func (l *Live) Now() (*Snapshot, int, string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.now, l.count, l.err
}

// Refresh looks whether a file changed and reads the project again. When
// the schema cannot be read the last snapshot stays.
func (l *Live) Refresh() {
	old, _, _ := l.Now()
	at := state(l.file, old)
	l.mu.Lock()
	if at == l.state {
		l.mu.Unlock()
		return
	}
	l.state = at
	l.mu.Unlock()
	next, err := Load(l.file)
	l.mu.Lock()
	defer l.mu.Unlock()
	if err != nil {
		if l.err == err.Error() {
			return
		}
		l.err = err.Error()
	} else {
		l.now, l.err, l.state = next, "", state(l.file, next)
	}
	l.count++
	for c := range l.subs {
		select {
		case c <- struct{}{}:
		default:
		}
	}
}

// Subscribe returns a channel that gets a value after changes, and a
// function that ends that.
func (l *Live) Subscribe() (<-chan struct{}, func()) {
	c := make(chan struct{}, 1)
	l.mu.Lock()
	defer l.mu.Unlock()
	l.subs[c] = true
	return c, func() {
		l.mu.Lock()
		defer l.mu.Unlock()
		delete(l.subs, c)
	}
}
