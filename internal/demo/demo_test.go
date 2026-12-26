package demo

import (
	"strings"
	"testing"

	"github.com/betulaydurmuss/keelson/internal/check"
	"github.com/betulaydurmuss/keelson/internal/project"
)

func TestHarbour(t *testing.T) {
	dir := t.TempDir()
	if err := Write(dir); err != nil {
		t.Fatal(err)
	}
	if Write(dir) == nil {
		t.Error("wrote over it")
	}
	s, err := project.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, f := range check.Run(s) {
		got = append(got, f.Code+" "+f.Env+" "+f.Path)
		if f.Code == "unknown-key" && f.Path == "server.time_out" && !strings.Contains(f.Text, "is it server.timeout?") {
			t.Error(f.Text)
		}
	}
	all := strings.Join(got, "\n")
	for _, w := range []string{"missing dev docks.toy.depth", "not-allowed prod log.level", "out-of-range prod berths.max_ships", "wrong-type staging SEED_DATA", "not-same  log.format", "shared-secret  PILOT_API_KEY",
		"placeholder prod SESSION_SECRET", "unknown-key prod server.time_out", "gap  docks.toy.length", "deprecated staging RADIO_CHANNEL", "yaml-trap dev fog_horn", "stray-space prod MAIL_RELAY", "repeated staging berths.max_ships"} {
		if !strings.Contains(all, w) {
			t.Errorf("no %q in\n%s", w, all)
		}
	}
}
