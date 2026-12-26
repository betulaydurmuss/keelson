package yaml

import (
	"strconv"
	"strings"
	"unicode/utf16"

	"github.com/betulaydurmuss/keelson/internal/tree"
)

// flow reads a value that does not depend on indentation: [a, b], {a: b},
// a text in quotes, an alias or, inside brackets, a plain text.
func (p *parser) flow() (*tree.Node, error) {
	if p.depth++; p.depth > maxDepth {
		return nil, p.fail("the values are nested too deep")
	}
	defer func() { p.depth-- }()
	switch p.peek() {
	case '[':
		return p.flowList()
	case '{':
		return p.flowTable()
	case '"', '\'':
		n := p.node(tree.String)
		text, err := p.quoted()
		n.Text = text
		return n, err
	case '*':
		return p.alias()
	case '&', '!':
		var pr props
		if err := p.props(&pr); err != nil {
			return nil, err
		}
		p.gap()
		n, err := p.flow()
		if err != nil {
			return nil, err
		}
		return p.finish(n, pr)
	}
	return p.flowPlain()
}

func (p *parser) alias() (*tree.Node, error) {
	i := 1
	for !space(p.at(i)) && !strings.ContainsRune(",[]{}", rune(p.at(i))) {
		i++
	}
	n := p.anchors[p.src[p.pos+1:p.pos+i]]
	if n == nil {
		return nil, p.fail("there is no such anchor above; a text that starts with * needs quotes")
	}
	if p.size += n.Size(); p.size > maxNodes {
		return nil, p.fail("the aliases of this file unfold into too much")
	}
	p.pos += i
	return n, nil
}

// gap skips everything between values in brackets.
func (p *parser) gap() {
	for p.pos < len(p.src) {
		switch c := p.peek(); {
		case c == ' ' || c == '\t' || c == '\n':
			p.next()
		case c == '#' && (p.col() == 0 || space(p.at(-1))):
			p.pos += len(p.lineRest())
		default:
			return
		}
	}
}

// comma moves on to the next value or over the closing bracket.
func (p *parser) comma(end byte) (done bool, err error) {
	p.gap()
	switch c := p.peek(); {
	case p.pos == len(p.src):
		return false, p.fail("a closing " + string(end) + " is missing")
	case c == ',':
		p.next()
		p.gap()
		if p.peek() == end {
			p.next()
			return true, nil
		}
	case c == end:
		p.next()
		return true, nil
	default:
		return false, p.fail("a comma or " + string(end) + " is expected here")
	}
	return false, nil
}

func (p *parser) flowList() (*tree.Node, error) {
	n := p.node(tree.List)
	p.next()
	p.gap()
	if p.peek() == ']' {
		p.next()
		return n, nil
	}
	for {
		e := tree.Entry{Key: strconv.Itoa(len(n.Items)), Line: p.line, Col: p.col() + 1}
		p.path = append(p.path, e.Key)
		v, err := p.flow()
		if err != nil {
			return nil, err
		}
		p.path = p.path[:len(p.path)-1]
		if p.gap(); p.peek() == ':' {
			return nil, p.fail("write a pair inside a list as {key: value}")
		}
		e.Value = v
		n.Items = append(n.Items, e)
		if done, err := p.comma(']'); done || err != nil {
			return n, err
		}
	}
}

func (p *parser) flowTable() (*tree.Node, error) {
	n := p.node(tree.Map)
	p.next()
	p.gap()
	if p.peek() == '}' {
		p.next()
		return n, nil
	}
	for {
		e := tree.Entry{Line: p.line, Col: p.col() + 1}
		if strings.ContainsRune("[{*&!", rune(p.peek())) {
			return nil, p.fail("only a text can be a key")
		}
		quoted := p.peek() == '"' || p.peek() == '\''
		k := p.node(tree.String)
		var err error
		if quoted {
			k.Text, err = p.quoted()
		} else {
			k.Text, err = p.flowText()
		}
		if err != nil {
			return nil, err
		}
		e.Key, e.Value = k.Text, p.node(tree.Null)
		p.path = append(p.path, e.Key)
		p.gap()
		if p.peek() == ':' {
			p.next()
			p.gap()
			if c := p.peek(); c != ',' && c != '}' {
				if e.Value, err = p.flow(); err != nil {
					return nil, err
				}
			}
		} else if !quoted && strings.Contains(e.Key, ":") {
			return nil, &tree.Error{Line: e.Line, Col: e.Col, Msg: "put a space after the colon"}
		}
		p.set(n, e)
		p.path = p.path[:len(p.path)-1]
		if done, err := p.comma('}'); done || err != nil {
			return n, err
		}
	}
}

func (p *parser) flowPlain() (*tree.Node, error) {
	n := p.node(tree.String)
	text, err := p.flowText()
	if err != nil {
		return nil, err
	}
	n.Text = text
	p.resolve(n)
	return n, nil
}

func (p *parser) flowText() (string, error) {
	if p.pos == len(p.src) {
		return "", p.fail("a closing bracket is missing")
	}
	if err := p.first(); err != nil {
		return "", err
	}
	start := p.pos
	for p.pos < len(p.src) {
		c := p.peek()
		if strings.ContainsRune(",[]{}\n", rune(c)) || c == ':' && (space(p.at(1)) || strings.ContainsRune(",[]{}", rune(p.at(1)))) || c == '#' && space(p.at(-1)) {
			break
		}
		p.pos++
	}
	return strings.TrimRight(p.src[start:p.pos], " \t"), nil
}

// quoted reads a text in quotes. Breaks in it are folded.
func (p *parser) quoted() (string, error) {
	open := p.fail("the quote is never closed")
	q := p.next()
	var b []byte
	keep := 0 // spaces before this were written on purpose
	for {
		if p.pos == len(p.src) {
			return "", open
		}
		c := p.next()
		switch {
		case c == q && q == '\'' && p.peek() == '\'':
			p.next()
			b = append(b, c)
		case c == q:
			return string(b), nil
		case c == '\\' && q == '"':
			s, err := p.escape()
			if err != nil {
				return "", err
			}
			b = append(b, s...)
			keep = len(b)
		case c == '\n':
			for len(b) > keep && (b[len(b)-1] == ' ' || b[len(b)-1] == '\t') {
				b = b[:len(b)-1]
			}
			breaks := 1
			for p.peek() == ' ' || p.peek() == '\t' || p.peek() == '\n' {
				if p.next() == '\n' {
					breaks++
				}
			}
			if p.col() <= p.margin && p.pos < len(p.src) {
				return "", p.fail("a text in quotes has to be indented where it goes on")
			}
			b = fold(b, breaks)
			keep = len(b)
		default:
			b = append(b, c)
		}
	}
}

var escapes = map[byte]string{
	'0': "\x00", 'a': "\a", 'b': "\b", 't': "\t", '\t': "\t", 'n': "\n", 'v': "\v", 'f': "\f", 'r': "\r", 'e': "\x1b",
	' ': " ", '"': `"`, '/': "/", '\\': `\`, 'N': "\u0085", '_': "\u00a0", 'L': "\u2028", 'P': "\u2029",
}

func (p *parser) escape() (string, error) {
	if p.pos == len(p.src) {
		return "", p.fail("the quote is never closed")
	}
	c := p.next()
	if s, ok := escapes[c]; ok {
		return s, nil
	}
	switch c {
	case '\n': // the break does not count
		for p.peek() == ' ' || p.peek() == '\t' {
			p.next()
		}
		return "", nil
	case 'x':
		r, err := p.hex(2)
		return string(r), err
	case 'U':
		r, err := p.hex(8)
		return string(r), err
	case 'u':
		r, err := p.hex(4)
		if err == nil && utf16.IsSurrogate(r) && p.at(0) == '\\' && p.at(1) == 'u' { // as JSON writes them
			p.pos += 2
			var low rune
			low, err = p.hex(4)
			r = utf16.DecodeRune(r, low)
		}
		return string(r), err
	}
	p.pos--
	return "", p.fail(`\` + string(c) + " means nothing in a text; write \\\\ for a backslash or use single quotes")
}

func (p *parser) hex(n int) (rune, error) {
	if p.pos+n <= len(p.src) {
		if v, err := strconv.ParseUint(p.src[p.pos:p.pos+n], 16, 32); err == nil && v <= 0x10ffff {
			p.pos += n
			return rune(v), nil
		}
	}
	return 0, p.fail("hex digits are expected here")
}
