package tree

import (
	"slices"
	"testing"
)

func TestPaths(t *testing.T) {
	for _, keys := range [][]string{{"a"}, {"a", "b c", "0"}, {"a.b", "c"}, {""}, {`q"`, "x"}, {"é"}} {
		got, err := Split(Join(keys...))
		if err != nil || !slices.Equal(got, keys) {
			t.Errorf("%q: %q %v", keys, got, err)
		}
	}
	if got, _ := Split(`a.*."*".**`); !slices.Equal(got, []string{"a", "*", `"*"`, "**"}) {
		t.Errorf("%q", got)
	}
	for _, s := range []string{"", ".", "a.", "a..b", `"a`, `"a"b`} {
		if got, err := Split(s); err == nil {
			t.Errorf("%q gave %q", s, got)
		}
	}
}
