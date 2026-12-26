package report

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/betulaydurmuss/keelson/internal/check"
	"github.com/betulaydurmuss/keelson/internal/drift"
)

func place(file string, line int) string {
	if line == 0 {
		return file
	}
	return file + ":" + strconv.Itoa(line)
}

// Findings writes what is wrong, the worst first.
func Findings(w io.Writer, format string, fs []check.Finding) error {
	if format == JSON {
		return writeJSON(w, fs)
	}
	var b strings.Builder
	n := map[string]int{}
	for _, f := range fs {
		n[f.Level]++
	}
	heading(&b, format, 1, fmt.Sprintf("%s: %d bad, %s, %s", plural(len(fs), "finding"), n[check.Bad], plural(n[check.Warn], "warning"), plural(n[check.Info], "note")))
	if len(fs) == 0 {
		return finish(w, &b)
	}
	b.WriteString("\n")
	var rows [][]string
	for _, f := range fs {
		env := f.Env
		if env == "" {
			env = "all"
		}
		rows = append(rows, []string{f.Level, env, place(f.File, f.Line), f.Path, f.Text, f.Code})
	}
	table(&b, format, []string{"level", "env", "place", "setting", "what", "code"}, rows)
	return finish(w, &b)
}

// Drift writes environments side by side.
func Drift(w io.Writer, format string, envs []string, rows []drift.Row) error {
	if format == JSON {
		return writeJSON(w, rows)
	}
	var b strings.Builder
	var out [][]string
	for _, r := range rows {
		line := []string{r.Path, r.State}
		for _, c := range r.Cells {
			line = append(line, cellText(c))
		}
		out = append(out, line)
	}
	table(&b, format, append([]string{"setting", "state"}, envs...), out)
	return finish(w, &b)
}

func cellText(c drift.Cell) string {
	text := short(c.Text)
	switch {
	case c.State == drift.Unset:
		return "-"
	case c.State == drift.Outside:
		return ""
	case c.Mark != "":
		text += " " + c.Mark
	}
	if c.State == drift.Default {
		text += " (default)"
	}
	return text
}

func short(s string) string {
	if rs := []rune(s); len(rs) > 40 {
		return string(rs[:37]) + "..."
	}
	return s
}

// Codes lists what is looked for.
func Codes(w io.Writer, format string) error {
	if format == JSON {
		return writeJSON(w, check.Codes)
	}
	var b strings.Builder
	var rows [][]string
	for _, c := range check.Codes {
		rows = append(rows, []string{c.Code, c.Level, c.Title, c.Fix})
	}
	table(&b, format, []string{"code", "level", "what", "what to do"}, rows)
	return finish(w, &b)
}
