package report

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/betulaydurmuss/keelson/internal/check"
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
