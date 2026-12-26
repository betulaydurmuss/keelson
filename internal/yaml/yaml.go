// Package yaml reads the part of YAML 1.2 that settings are written in:
// maps, lists, all kinds of scalars, anchors and merges. Several documents
// in one file, keys that are no scalars and tags of programs are refused.
package yaml

import (
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/betulaydurmuss/keelson/internal/tree"
)

const (
	maxDepth = 100
	maxNodes = 200_000 // that aliases may add
)

type place struct {
	pos  int
	line int
	from int // start of the line
}

type parser struct {
	place
	src     string
	depth   int
	margin  int // the column of the key or dash whose value is read
	size    int
	anchors map[string]*tree.Node
	path    []string
	notes   []tree.Note
}

// Parse reads the text of a file.
func Parse(src string) (*tree.Doc, error) {
	src = strings.ReplaceAll(strings.TrimPrefix(src, "\ufeff"), "\r\n", "\n")
	p := &parser{src: src, place: place{line: 1}, anchors: map[string]*tree.Node{}}
	if !utf8.ValidString(src) {
		return nil, p.fail("the file is not UTF-8")
	}
	if err := p.start(); err != nil {
		return nil, err
	}
	n, err := p.block(-1, true, false)
	if err != nil {
		return nil, err
	}
	if err := p.end(); err != nil {
		return nil, err
	}
	return &tree.Doc{Root: n, Notes: p.notes}, nil
}

// start skips directives and the line that opens a document.
func (p *parser) start() error {
	if err := p.skip(); err != nil {
		return err
	}
	for p.peek() == '%' && p.col() == 0 {
		p.pos += len(p.lineRest())
		if err := p.skip(); err != nil {
			return err
		}
	}
	if p.marker("---") {
		p.pos += 3
	}
	return nil
}

// end makes sure that nothing is left.
func (p *parser) end() error {
	if err := p.skip(); err != nil {
		return err
	}
	for p.marker("...") || p.marker("---") {
		p.pos += 3
		if err := p.skip(); err != nil {
			return err
		}
		if p.pos < len(p.src) && !p.marker("...") && !p.marker("---") {
			return p.fail("a second document starts here; settings are one document")
		}
	}
	if p.pos < len(p.src) {
		return p.fail("this does not belong to anything above; check the indentation")
	}
	return nil
}

func (p *parser) fail(msg string) error {
	return &tree.Error{Line: p.line, Col: p.col() + 1, Msg: msg}
}

func (p *parser) col() int { return p.pos - p.from }

func (p *parser) at(i int) byte {
	if p.pos+i < len(p.src) {
		return p.src[p.pos+i]
	}
	return 0
}

func (p *parser) peek() byte { return p.at(0) }

func space(c byte) bool { return c == 0 || c == ' ' || c == '\t' || c == '\n' }

func (p *parser) next() byte {
	c := p.src[p.pos]
	p.pos++
	if c == '\n' {
		p.line++
		p.from = p.pos
	}
	return c
}

func (p *parser) lineRest() string {
	s, _, _ := strings.Cut(p.src[p.pos:], "\n")
	return s
}

// skip moves to the next thing that is no space and no comment.
func (p *parser) skip() error {
	for p.pos < len(p.src) {
		switch c := p.peek(); {
		case c == '\n' || c == ' ':
			p.next()
		case c == '\t':
			if strings.Trim(p.src[p.from:p.pos], " ") == "" {
				if s := strings.TrimLeft(p.lineRest(), " \t"); s != "" && s[0] != '#' {
					return p.fail("YAML does not take tabs for indentation; use spaces")
				}
			}
			p.next()
		case c == '#' && (p.col() == 0 || space(p.at(-1))):
			p.pos += len(p.lineRest())
		default:
			return nil
		}
	}
	return nil
}

// marker tells whether a line that divides documents starts here.
func (p *parser) marker(m string) bool {
	return p.col() == 0 && strings.HasPrefix(p.src[p.pos:], m) && space(p.at(3))
}

func (p *parser) done() bool {
	return p.pos == len(p.src) || p.marker("---") || p.marker("...")
}

func (p *parser) dash() bool { return p.peek() == '-' && space(p.at(1)) }

func (p *parser) node(k tree.Kind) *tree.Node {
	return &tree.Node{Kind: k, Line: p.line, Col: p.col() + 1}
}

func (p *parser) note(code, text string, line, col int) {
	p.notes = append(p.notes, tree.Note{Code: code, Line: line, Col: col, Path: tree.Join(p.path...), Text: text})
}

// props are what may stand before a value.
type props struct {
	anchor string
	str    bool // !!str
	line   int
}

func (p *parser) props(out *props) error {
	c := p.next()
	n := 0
	for !space(p.at(n)) && !strings.ContainsRune(",[]{}", rune(p.at(n))) {
		n++
	}
	name := p.src[p.pos : p.pos+n]
	out.line = p.line
	switch {
	case c == '&' && out.anchor != "":
		return p.fail("a value has one anchor")
	case c == '&' && name != "":
		out.anchor = name
	case c == '!' && name == "!str":
		out.str = true
	case c == '!' && (name == "!int" || name == "!float" || name == "!bool" || name == "!null" || name == "!map" || name == "!seq"):
	default:
		p.pos--
		return p.fail("this tag is not supported; a text that starts with ! or & needs quotes")
	}
	p.pos += n
	return nil
}

// block reads the value that belongs to a key or a dash at column parent.
// compact allows a map or list on the same line, as after a dash; dash
// allows a list that is not indented further than the key.
func (p *parser) block(parent int, compact, dash bool) (*tree.Node, error) {
	if p.depth++; p.depth > maxDepth {
		return nil, p.fail("the values are nested too deep")
	}
	defer func(m int) { p.depth--; p.margin = m }(p.margin)
	p.margin = parent
	null, before := p.node(tree.Null), p.line
	var pr props
	for {
		if err := p.skip(); err != nil {
			return nil, err
		}
		if p.line != before {
			compact = true
		}
		if p.done() || p.line != before && p.col() <= parent && (!dash || p.col() != parent || !p.dash()) {
			return p.finish(null, pr)
		}
		if c := p.peek(); c != '&' && c != '!' {
			break
		}
		if err := p.props(&pr); err != nil {
			return nil, err
		}
	}
	n, err := p.value(parent, compact, pr)
	if err != nil {
		return nil, err
	}
	return p.finish(n, pr)
}

func (p *parser) finish(n *tree.Node, pr props) (*tree.Node, error) {
	if pr.str && n.Kind == tree.Null {
		n.Kind = tree.String
	}
	if pr.anchor != "" {
		p.anchors[pr.anchor] = n
	}
	return n, nil
}

func (p *parser) value(parent int, compact bool, pr props) (*tree.Node, error) {
	key := p.keyAhead()
	switch {
	case !compact && p.dash():
		return nil, p.fail("a list starts on a line of its own")
	case !compact && key:
		return nil, p.fail("there is a second key on this line; quote the value or move it down")
	case key && pr.line == p.line:
		return nil, p.fail("put the anchor or tag on the line above the map")
	case p.dash():
		return p.list(p.col())
	case key:
		return p.table(p.col())
	}
	switch c := p.peek(); {
	case c == '?' && space(p.at(1)):
		return nil, p.fail("keys written with ? are not supported")
	case c == '|' || c == '>':
		return p.literal(parent)
	case c == '[' || c == '{' || c == '"' || c == '\'' || c == '*':
		n, err := p.flow()
		if err != nil {
			return nil, err
		}
		return n, p.lineEnd()
	}
	return p.plain(parent, pr.str)
}

func (p *parser) lineEnd() error {
	after := p.pos
	for p.peek() == ' ' || p.peek() == '\t' {
		p.pos++
	}
	if c := p.peek(); p.pos == len(p.src) || c == '\n' || c == '#' && p.pos > after {
		return nil
	}
	return p.fail("nothing may follow the value on this line")
}

// keyAhead tells whether a key and a colon come next.
func (p *parser) keyAhead() bool {
	s := p.lineRest()
	if s == "" || strings.ContainsRune("[{|>?&!#", rune(s[0])) && (s[0] != '?' || space(p.at(1))) {
		return false
	}
	if q := s[0]; q == '"' || q == '\'' {
		i := 1
		for ; i < len(s) && s[i] != q; i++ {
			if s[i] == '\\' && q == '"' {
				i++
			}
		}
		for i < len(s) && q == '\'' && strings.HasPrefix(s[i:], "''") {
			for i += 2; i < len(s) && s[i] != q; {
				i++
			}
		}
		if i >= len(s) {
			return false
		}
		s = strings.TrimLeft(s[i+1:], " \t")
		return s != "" && s[0] == ':' && (len(s) == 1 || space(s[1]))
	}
	for i := range len(s) {
		if s[i] == ':' && (i+1 == len(s) || space(s[i+1])) {
			return true
		}
		if s[i] == '#' && i > 0 && space(s[i-1]) {
			return false
		}
	}
	return false
}

func (p *parser) list(col int) (*tree.Node, error) {
	n := p.node(tree.List)
	for {
		e := tree.Entry{Key: strconv.Itoa(len(n.Items)), Line: p.line, Col: p.col() + 1}
		p.next()
		p.path = append(p.path, e.Key)
		v, err := p.block(col, true, false)
		if err != nil {
			return nil, err
		}
		p.path = p.path[:len(p.path)-1]
		e.Value = v
		n.Items = append(n.Items, e)
		if more, err := p.more(col); !more || err != nil {
			return n, err
		}
		if !p.dash() {
			return n, nil
		}
	}
}

// more tells whether something follows at the same column.
func (p *parser) more(col int) (bool, error) {
	if err := p.skip(); err != nil {
		return false, err
	}
	if p.done() || p.col() < col {
		return false, nil
	}
	if p.col() > col {
		return false, p.fail("this line is indented further than the ones it belongs to")
	}
	return true, nil
}

func (p *parser) table(col int) (*tree.Node, error) {
	n := p.node(tree.Map)
	var merged []*tree.Node
	for {
		if !p.keyAhead() {
			return nil, p.fail("a key with a colon and a space is expected here")
		}
		e := tree.Entry{Line: p.line, Col: p.col() + 1}
		merge := false
		if c := p.peek(); c == '"' || c == '\'' {
			text, err := p.quoted()
			if err != nil {
				return nil, err
			}
			e.Key = text
			p.pos += strings.IndexByte(p.lineRest(), ':')
		} else {
			if err := p.first(); err != nil {
				return nil, err
			}
			i := 0
			for p.at(i) != ':' || !space(p.at(i+1)) {
				i++
			}
			e.Key = strings.TrimRight(p.src[p.pos:p.pos+i], " \t")
			merge = e.Key == "<<"
			p.pos += i
		}
		p.next()
		p.path = append(p.path, e.Key)
		v, err := p.block(col, false, true)
		if err != nil {
			return nil, err
		}
		if e.Value = v; merge {
			if merged, err = p.sources(merged, v); err != nil {
				return nil, err
			}
		} else {
			p.set(n, e)
		}
		p.path = p.path[:len(p.path)-1]
		if more, err := p.more(col); !more || err != nil {
			mergeInto(n, merged)
			return n, err
		}
	}
}

// set adds an entry; the path ends with its key.
func (p *parser) set(n *tree.Node, e tree.Entry) {
	if !n.Set(e) {
		p.note(tree.Duplicate, e.Key+" is set twice in this map; the last one counts, and strict readers refuse the file", e.Line, e.Col)
	}
}

// sources collects the maps named by a merge key.
func (p *parser) sources(to []*tree.Node, v *tree.Node) ([]*tree.Node, error) {
	from := []*tree.Node{v}
	if v.Kind == tree.List {
		from = nil
		for _, e := range v.Items {
			from = append(from, e.Value)
		}
	}
	for _, f := range from {
		if f.Kind != tree.Map {
			return nil, &tree.Error{Line: v.Line, Col: v.Col, Msg: "<< takes a map or a list of maps"}
		}
	}
	return append(to, from...), nil
}

// mergeInto adds what is not set; the first source wins.
func mergeInto(n *tree.Node, from []*tree.Node) {
	for _, f := range from {
		for _, e := range f.Items {
			if n.Get(e.Key) == nil {
				n.Set(e)
			}
		}
	}
}
