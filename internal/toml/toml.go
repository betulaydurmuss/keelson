// Package toml reads TOML 1.0.
package toml

import (
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/betulaydurmuss/keelson/internal/tree"
)

const maxDepth = 100

// How a table came to be decides what may still be added to it.
type origin int

const (
	implied origin = iota // named by the header of a table inside it
	headed                // has a header of its own
	dotted                // made by a key with dots
	closed                // written inline
	rows                  // a list made by [[headers]]
)

type parser struct {
	src   string
	pos   int
	line  int
	from  int // start of the line
	depth int
	made  map[*tree.Node]origin
}

// Parse reads the text of a file.
func Parse(src string) (*tree.Doc, error) {
	src = strings.ReplaceAll(strings.TrimPrefix(src, "\ufeff"), "\r\n", "\n")
	p := &parser{src: src, line: 1, made: map[*tree.Node]origin{}}
	if !utf8.ValidString(src) {
		return nil, p.fail("the file is not UTF-8")
	}
	root := p.node(tree.Map)
	p.made[root] = headed
	table := root
	for {
		p.blanks()
		switch c := p.peek(); {
		case p.pos == len(p.src):
			return &tree.Doc{Root: root}, nil
		case c == '\n' || c == '#':
		case c == '[':
			t, err := p.header(root)
			if err != nil {
				return nil, err
			}
			table = t
		default:
			if err := p.pair(table); err != nil {
				return nil, err
			}
		}
		if err := p.lineEnd(); err != nil {
			return nil, err
		}
	}
}

func (p *parser) fail(msg string) error {
	return &tree.Error{Line: p.line, Col: p.pos - p.from + 1, Msg: msg}
}

func (p *parser) at(i int) byte {
	if p.pos+i < len(p.src) {
		return p.src[p.pos+i]
	}
	return 0
}

func (p *parser) peek() byte { return p.at(0) }

func (p *parser) next() byte {
	c := p.src[p.pos]
	p.pos++
	if c == '\n' {
		p.line++
		p.from = p.pos
	}
	return c
}

func (p *parser) node(k tree.Kind) *tree.Node {
	return &tree.Node{Kind: k, Line: p.line, Col: p.pos - p.from + 1}
}

func (p *parser) blanks() {
	for p.peek() == ' ' || p.peek() == '\t' {
		p.pos++
	}
}

func control(c byte) bool { return c < ' ' && c != '\t' || c == 0x7f }

// lineEnd reads a comment and the break after it.
func (p *parser) lineEnd() error {
	p.blanks()
	if p.peek() == '#' {
		for p.pos < len(p.src) && p.peek() != '\n' {
			if control(p.peek()) {
				return p.fail("a control character stands in this comment")
			}
			p.pos++
		}
	}
	if p.pos == len(p.src) {
		return nil
	}
	if p.peek() != '\n' {
		return p.fail("a new line is expected here")
	}
	p.next()
	return nil
}

func bare(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == '_'
}

// key reads a key, which may have parts joined by dots.
func (p *parser) key() ([]tree.Entry, error) {
	var out []tree.Entry
	for {
		p.blanks()
		e := tree.Entry{Line: p.line, Col: p.pos - p.from + 1}
		switch c := p.peek(); {
		case c == '"' || c == '\'':
			if p.at(1) == c && p.at(2) == c {
				return nil, p.fail("a key cannot go over lines")
			}
			text, err := p.short()
			if err != nil {
				return nil, err
			}
			e.Key = text
		case bare(c):
			start := p.pos
			for bare(p.peek()) {
				p.pos++
			}
			e.Key = p.src[start:p.pos]
		default:
			return nil, p.fail("a key is expected here; put it in quotes if it has other letters than a-z, 0-9, _ and -")
		}
		out = append(out, e)
		if p.blanks(); p.peek() != '.' {
			return out, nil
		}
		p.pos++
	}
}

// header reads [a.b] or [[a.b]] and returns the table that follows.
func (p *parser) header(root *tree.Node) (*tree.Node, error) {
	n := p.node(tree.Map)
	p.pos++
	row := p.peek() == '['
	if row {
		p.pos++
	}
	keys, err := p.key()
	if err != nil {
		return nil, err
	}
	if p.peek() != ']' || row && p.at(1) != ']' {
		return nil, p.fail("a closing ] is missing")
	}
	if p.pos++; row {
		p.pos++
	}
	t := root
	for i, e := range keys[:len(keys)-1] {
		v := t.Get(e.Key)
		if v == nil {
			v = &tree.Node{Kind: tree.Map, Line: e.Line, Col: e.Col}
			e.Value = v
			t.Set(e)
		}
		if p.made[v] == rows {
			v = v.Items[len(v.Items)-1].Value
		} else if v.Kind != tree.Map || p.made[v] == closed {
			return nil, twice(e, keys[:i+1])
		}
		t = v
	}
	e := keys[len(keys)-1]
	v := t.Get(e.Key)
	switch {
	case row && v == nil:
		list := &tree.Node{Kind: tree.List, Line: n.Line, Col: n.Col}
		p.made[list] = rows
		e.Value = list
		t.Set(e)
		v = list
		fallthrough
	case row && p.made[v] == rows:
		v.Items = append(v.Items, tree.Entry{Key: strconv.Itoa(len(v.Items)), Line: n.Line, Col: n.Col, Value: n})
	case !row && v == nil:
		e.Value = n
		t.Set(e)
	case !row && v.Kind == tree.Map && p.made[v] == implied:
		n = v
	default:
		return nil, twice(e, keys)
	}
	p.made[n] = headed
	return n, nil
}

func twice(e tree.Entry, keys []tree.Entry) error {
	var path []string
	for _, k := range keys {
		path = append(path, k.Key)
	}
	return &tree.Error{Line: e.Line, Col: e.Col, Msg: tree.Join(path...) + " is set already"}
}

// pair reads key = value into a table.
func (p *parser) pair(t *tree.Node) error {
	keys, err := p.key()
	if err != nil {
		return err
	}
	if p.peek() != '=' {
		return p.fail("a = is expected after the key")
	}
	p.pos++
	p.blanks()
	v, err := p.value()
	if err != nil {
		return err
	}
	for i, e := range keys[:len(keys)-1] {
		sub := t.Get(e.Key)
		if sub == nil {
			sub = &tree.Node{Kind: tree.Map, Line: e.Line, Col: e.Col}
			p.made[sub] = dotted
			e.Value = sub
			t.Set(e)
		}
		if sub.Kind != tree.Map || p.made[sub] != dotted {
			return twice(e, keys[:i+1])
		}
		t = sub
	}
	e := keys[len(keys)-1]
	if e.Value = v; t.Get(e.Key) != nil {
		return twice(e, keys)
	}
	t.Set(e)
	return nil
}

func (p *parser) value() (*tree.Node, error) {
	if p.depth++; p.depth > maxDepth {
		return nil, p.fail("the values are nested too deep")
	}
	defer func() { p.depth-- }()
	n := p.node(tree.String)
	var err error
	switch c := p.peek(); c {
	case '"', '\'':
		if p.at(1) == c && p.at(2) == c {
			n.Text, err = p.long()
		} else {
			n.Text, err = p.short()
		}
		return n, err
	case '[':
		return p.list()
	case '{':
		return p.inline()
	}
	return n, p.word(n)
}

func (p *parser) list() (*tree.Node, error) {
	n := p.node(tree.List)
	p.made[n] = closed
	p.pos++
	for {
		if err := p.gap(); err != nil {
			return nil, err
		}
		if p.peek() == ']' {
			p.pos++
			return n, nil
		}
		v, err := p.value()
		if err != nil {
			return nil, err
		}
		n.Items = append(n.Items, tree.Entry{Key: strconv.Itoa(len(n.Items)), Line: v.Line, Col: v.Col, Value: v})
		if err := p.gap(); err != nil {
			return nil, err
		}
		if p.peek() == ',' {
			p.pos++
		} else if p.peek() != ']' {
			return nil, p.fail("a comma or ] is expected here")
		}
	}
}

// gap skips breaks and comments inside a list.
func (p *parser) gap() error {
	for {
		p.blanks()
		if c := p.peek(); p.pos == len(p.src) || c != '\n' && c != '#' {
			return nil
		}
		if err := p.lineEnd(); err != nil {
			return err
		}
	}
}

func (p *parser) inline() (*tree.Node, error) {
	n := p.node(tree.Map)
	p.pos++
	if p.blanks(); p.peek() == '}' {
		p.pos++
		p.shut(n)
		return n, nil
	}
	for {
		if p.blanks(); p.peek() == '\n' {
			return nil, p.fail("a table in braces has to stay on one line")
		}
		if err := p.pair(n); err != nil {
			return nil, err
		}
		p.blanks()
		switch p.peek() {
		case ',':
			p.pos++
			continue
		case '}':
			p.pos++
			p.shut(n)
			return n, nil
		}
		return nil, p.fail("a comma or } is expected here, on the same line")
	}
}

// shut keeps later lines from adding to a table written inline.
func (p *parser) shut(n *tree.Node) {
	p.made[n] = closed
	for _, e := range n.Items {
		p.shut(e.Value)
	}
}

const digits = `(?:0|[1-9](?:_?[0-9])*)`

var (
	decimal = regexp.MustCompile(`^[-+]?` + digits + `$`)
	based   = regexp.MustCompile(`^0(?:x[0-9A-Fa-f](?:_?[0-9A-Fa-f])*|o[0-7](?:_?[0-7])*|b[01](?:_?[01])*)$`)
	float   = regexp.MustCompile(`^[-+]?` + digits + `(?:\.[0-9](?:_?[0-9])*)?(?:[eE][-+]?[0-9](?:_?[0-9])*)?$`)
	word    = regexp.MustCompile(`^(?:[0-9]{4}-[0-9]{2}-[0-9]{2} [0-9]{2}:)?[A-Za-z0-9+._:-]*`)
)

// word reads a value without quotes or brackets.
func (p *parser) word(n *tree.Node) error {
	s := word.FindString(p.src[p.pos:])
	num := strings.ReplaceAll(s, "_", "")
	switch {
	case s == "":
		return p.fail("a value is expected here")
	case s == "true" || s == "false":
		n.Kind, n.Text = tree.Bool, s
	case decimal.MatchString(s) || based.MatchString(s):
		base := 10
		if based.MatchString(s) {
			base = 0
		}
		i, err := strconv.ParseInt(num, base, 64)
		if err != nil {
			return p.fail("this number is larger than 64 bits")
		}
		n.Kind, n.Text = tree.Int, strconv.FormatInt(i, 10)
	case float.MatchString(s):
		f, err := strconv.ParseFloat(num, 64)
		if err != nil {
			return p.fail("this number is too large")
		}
		n.Kind, n.Text = tree.Float, strconv.FormatFloat(f, 'g', -1, 64)
	case strings.TrimLeft(s, "+-") == "inf" || strings.TrimLeft(s, "+-") == "nan":
		if len(s) > 4 {
			return p.fail("this is no number")
		}
		n.Kind, n.Text = tree.Float, strings.TrimPrefix(s, "+")
	default:
		t, ok := moment(s)
		if !ok {
			return p.fail("this is no value; texts need quotes")
		}
		n.Kind, n.Text = tree.Time, t
	}
	p.pos += len(s)
	return nil
}
