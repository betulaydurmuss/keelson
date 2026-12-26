// Package dotenv reads .env files.
package dotenv

import (
	"regexp"
	"strings"

	"github.com/betulaydurmuss/keelson/internal/tree"
)

type reader struct {
	src  string
	pos  int
	line int
	from int // start of the line
	doc  *tree.Doc
}

func (r *reader) fail(msg string) error {
	return &tree.Error{Line: r.line, Col: r.pos - r.from + 1, Msg: msg}
}

func (r *reader) peek() byte {
	if r.pos < len(r.src) {
		return r.src[r.pos]
	}
	return 0
}

func (r *reader) next() byte {
	c := r.src[r.pos]
	r.pos++
	if c == '\n' {
		r.line++
		r.from = r.pos
	}
	return c
}

func (r *reader) blanks() {
	for r.peek() == ' ' || r.peek() == '\t' {
		r.pos++
	}
}

// rest takes everything up to the end of the line.
func (r *reader) rest() string {
	s, _, _ := strings.Cut(r.src[r.pos:], "\n")
	r.pos += len(s)
	return s
}

var name = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_.-]*`)

// Parse reads the text of a file. All values are loose strings.
func Parse(src string) (*tree.Doc, error) {
	src = strings.ReplaceAll(strings.TrimPrefix(src, "\ufeff"), "\r\n", "\n")
	r := &reader{src: src, line: 1, doc: &tree.Doc{Root: &tree.Node{Kind: tree.Map, Line: 1, Col: 1}}}
	for r.pos < len(src) {
		r.blanks()
		if r.peek() == '#' {
			r.rest()
		}
		if r.pos == len(src) {
			break
		}
		if r.peek() == '\n' {
			r.next()
			continue
		}
		if err := r.entry(); err != nil {
			return nil, err
		}
	}
	return r.doc, nil
}

func (r *reader) entry() error {
	if s := r.src[r.pos:]; strings.HasPrefix(s, "export ") || strings.HasPrefix(s, "export\t") {
		r.pos += len("export")
		r.blanks()
	}
	key := name.FindString(r.src[r.pos:])
	if key == "" {
		return r.fail("a name is expected here, with letters, digits and _")
	}
	e := tree.Entry{Key: key, Line: r.line, Col: r.pos - r.from + 1}
	r.pos += len(key)
	r.blanks()
	if r.peek() != '=' {
		return r.fail("a = is expected after the name")
	}
	r.pos++
	r.blanks()
	n := &tree.Node{Kind: tree.String, Line: r.line, Col: r.pos - r.from + 1, Loose: true}
	switch q := r.peek(); q {
	case '"', '\'', '`':
		text, err := r.quoted(q, key)
		if err != nil {
			return err
		}
		n.Text = text
	default:
		text := r.rest()
		for i := range text {
			if text[i] == '#' && (i == 0 || text[i-1] == ' ' || text[i-1] == '\t') {
				text = text[:i]
				break
			}
		}
		n.Text = r.expand(strings.TrimRight(text, " \t"), key, n)
	}
	e.Value = n
	if !r.doc.Root.Set(e) {
		r.doc.Notes = append(r.doc.Notes, tree.Note{Code: tree.Duplicate, Line: e.Line, Col: e.Col, Path: tree.Join(key), Text: key + " is set twice; the last one counts"})
	}
	return nil
}

func (r *reader) quoted(q byte, key string) (string, error) {
	open := r.fail("the quote is never closed")
	at := &tree.Node{Line: r.line, Col: r.pos - r.from + 1}
	r.pos++
	var b strings.Builder
	for {
		if r.pos == len(r.src) {
			return "", open
		}
		c := r.next()
		if c == q {
			break
		}
		if c == '\\' && q == '"' && r.pos < len(r.src) {
			switch c = r.next(); c {
			case 'n':
				b.WriteByte('\n')
			case 'r':
				b.WriteByte('\r')
			case 't':
				b.WriteByte('\t')
			case '"', '\\':
				b.WriteByte(c)
			case '$':
				b.WriteString("\x00") // not a variable
			default:
				b.WriteByte('\\')
				b.WriteByte(c)
			}
			continue
		}
		b.WriteByte(c)
	}
	r.blanks()
	if c := r.peek(); c != 0 && c != '\n' && c != '#' {
		return "", r.fail("nothing may follow the closing quote")
	}
	r.rest()
	if q != '"' {
		return b.String(), nil
	}
	return strings.ReplaceAll(r.expand(b.String(), key, at), "\x00", "$"), nil
}

var variable = regexp.MustCompile(`\$(?:\{([A-Za-z_][A-Za-z0-9_]*)(?:(:?-)([^{}]*))?\}|([A-Za-z_][A-Za-z0-9_]*))`)

// expand puts in variables that were set further up. Others stay as they
// are written, with a note.
func (r *reader) expand(s, key string, at *tree.Node) string {
	return variable.ReplaceAllStringFunc(s, func(all string) string {
		m := variable.FindStringSubmatch(all)
		v := r.doc.Root.Get(m[1] + m[4])
		switch {
		case v != nil && (v.Text != "" || m[2] != ":-"):
			return v.Text
		case m[2] != "":
			return m[3]
		}
		text := "it uses a variable that is not set above it"
		if m[1] != "" { // without braces it may be a part of a password
			text = "it uses ${" + m[1] + "}, which is not set above it"
		}
		r.doc.Notes = append(r.doc.Notes, tree.Note{Code: tree.Unresolved, Line: at.Line, Col: at.Col, Path: tree.Join(key), Text: text})
		return all
	})
}
