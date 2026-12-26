package yaml

import (
	"math"
	"regexp"
	"strconv"
	"strings"

	"github.com/betulaydurmuss/keelson/internal/tree"
)

// first refuses letters a plain text cannot start with.
func (p *parser) first() error {
	c := p.peek()
	if strings.ContainsRune(",[]{}#&*!|>'\"%@`", rune(c)) || strings.ContainsRune("-?:", rune(c)) && space(p.at(1)) {
		return p.fail("a text cannot start with " + string(c) + "; put it in quotes")
	}
	return nil
}

// plain reads a text without quotes, which may go on over lines.
func (p *parser) plain(parent int, str bool) (*tree.Node, error) {
	if err := p.first(); err != nil {
		return nil, err
	}
	n := p.node(tree.String)
	line, comment := p.plainLine()
	text := []byte(line)
	for !comment {
		back, breaks := p.place, 0
		for p.peek() == '\n' || p.peek() == ' ' || p.peek() == '\t' {
			if p.next() == '\n' {
				breaks++
			}
		}
		if p.done() || breaks == 0 || p.col() <= parent || p.peek() == '#' {
			p.place = back
			break
		}
		if p.keyAhead() {
			return nil, p.fail("a key cannot stand here, the line above has a value already; check the indentation")
		}
		var more string
		more, comment = p.plainLine()
		text = append(fold(text, breaks), more...)
	}
	n.Text = string(text)
	if !str {
		p.resolve(n)
	}
	return n, nil
}

func fold(b []byte, breaks int) []byte {
	if breaks == 1 {
		return append(b, ' ')
	}
	return append(b, strings.Repeat("\n", breaks-1)...)
}

func (p *parser) plainLine() (text string, comment bool) {
	s := p.lineRest()
	for i := 1; i < len(s); i++ {
		if s[i] == '#' && space(s[i-1]) {
			s, comment = s[:i], true
		}
	}
	p.pos += len(s)
	return strings.TrimRight(s, " \t"), comment
}

var (
	integer = regexp.MustCompile(`^[-+]?[0-9]+$`)
	float   = regexp.MustCompile(`^[-+]?(\.[0-9]+|[0-9]+(\.[0-9]*)?)([eE][-+]?[0-9]+)?$`)
	oldBool = regexp.MustCompile(`^(?:yes|Yes|YES|no|No|NO|on|On|ON|off|Off|OFF)$`)
	oldOct  = regexp.MustCompile(`^[-+]?0[0-7]+$`)
	clock   = regexp.MustCompile(`^[-+]?[1-9][0-9]*(:[0-5]?[0-9])+$`)
	lostEnd = regexp.MustCompile(`^[0-9]+\.[0-9]*[1-9]0+$|^[0-9]+\.[1-9]0+$`)
)

// resolve finds out what a text without quotes stands for, after the core
// schema of YAML 1.2.
func (p *parser) resolve(n *tree.Node) {
	s := n.Text
	switch s {
	case "", "~", "null", "Null", "NULL":
		n.Kind, n.Text = tree.Null, ""
		return
	case "true", "True", "TRUE", "false", "False", "FALSE":
		n.Kind, n.Text = tree.Bool, strings.ToLower(s)
		return
	case ".nan", ".NaN", ".NAN":
		n.Kind, n.Text = tree.Float, "nan"
		return
	}
	if t := strings.ToLower(strings.TrimLeft(s, "+-")); t == ".inf" && len(s) <= 5 {
		n.Kind, n.Text = tree.Float, strings.TrimPrefix(strings.Replace(strings.ToLower(s), ".", "", 1), "+")
		return
	}
	p.traps(n)
	if i, ok := whole(s); ok {
		n.Kind, n.Text = tree.Int, strconv.FormatInt(i, 10)
	} else if float.MatchString(s) {
		if f, err := strconv.ParseFloat(s, 64); err == nil && !math.IsInf(f, 0) {
			n.Kind, n.Text = tree.Float, strconv.FormatFloat(f, 'g', -1, 64)
		}
	}
}

func whole(s string) (int64, bool) {
	base, digits := 10, s
	if strings.HasPrefix(s, "0x") {
		base, digits = 16, s[2:]
	} else if strings.HasPrefix(s, "0o") {
		base, digits = 8, s[2:]
	}
	if base == 10 && !integer.MatchString(s) || strings.ContainsAny(digits, "_") || base != 10 && strings.ContainsAny(digits, "+-") {
		return 0, false
	}
	i, err := strconv.ParseInt(digits, base, 64)
	return i, err == nil
}

// traps notes texts that readers do not agree on.
func (p *parser) traps(n *tree.Node) {
	s, msg := n.Text, ""
	switch {
	case oldBool.MatchString(s):
		msg = s + " is a text here, but true or false for readers of YAML 1.1"
	case oldOct.MatchString(s):
		msg = s + " is read as an octal number by YAML 1.1"
	case clock.MatchString(s):
		msg = s + " is a number of seconds for readers of YAML 1.1"
	case lostEnd.MatchString(s):
		msg = s + " is a number and loses its last zero"
	default:
		return
	}
	p.note(tree.Trap, msg+"; quote it or write it another way", n.Line, n.Col)
}

// literal reads a text after | or >.
func (p *parser) literal(parent int) (*tree.Node, error) {
	n := p.node(tree.String)
	folded := p.next() == '>'
	chomp, indent := byte(0), -1
	for ; !space(p.peek()); p.pos++ {
		switch c := p.peek(); {
		case (c == '-' || c == '+') && chomp == 0:
			chomp = c
		case c >= '1' && c <= '9' && indent < 0:
			indent = max(parent, 0) + int(c-'0')
		default:
			return nil, p.fail("only + or - and a digit may follow | and >")
		}
	}
	if err := p.lineEnd(); err != nil {
		return nil, err
	}
	p.pos += len(p.lineRest())
	var lines []string
	for p.pos < len(p.src) {
		p.next() // the end of the line before
		line := p.lineRest()
		deep := len(line) - len(strings.TrimLeft(line, " "))
		if blank := deep == len(line); !blank {
			if indent < 0 {
				indent = deep
			}
			if deep < indent || deep <= parent || p.marker("---") || p.marker("...") {
				break
			}
		}
		if indent < 0 { // empty lines before the text
			line = line[len(line):]
			p.pos += deep
		}
		lines = append(lines, line[min(len(line), max(indent, 0)):])
		p.pos += len(line)
	}
	end := len(lines)
	for end > 0 && lines[end-1] == "" {
		end--
	}
	text := strings.Join(lines[:end], "\n")
	if folded {
		text = foldLines(lines[:end])
	}
	switch {
	case chomp == '+':
		text += strings.Repeat("\n", len(lines)-end)
		if end > 0 && !strings.HasSuffix(p.src[:p.pos], "\n") {
			break
		}
		if end > 0 && len(lines) == end {
			text += "\n"
		}
	case chomp == 0 && end > 0:
		text += "\n"
	}
	n.Text = text
	return n, nil
}

// foldLines joins lines with spaces. Empty lines and lines that are
// indented further keep their breaks.
func foldLines(lines []string) string {
	var b strings.Builder
	breaks := 0
	for i, l := range lines {
		if l == "" {
			breaks++
			continue
		}
		if i > 0 {
			prev := i - 1
			for prev > 0 && lines[prev] == "" {
				prev--
			}
			switch deep := l[0] == ' ' || l[0] == '\t' || lines[prev] != "" && (lines[prev][0] == ' ' || lines[prev][0] == '\t'); {
			case deep || lines[prev] == "":
				b.WriteString(strings.Repeat("\n", i-prev))
				if lines[prev] == "" { // the text starts with empty lines
					break
				}
			case breaks > 0:
				b.WriteString(strings.Repeat("\n", breaks))
			default:
				b.WriteByte(' ')
			}
		}
		b.WriteString(l)
		breaks = 0
	}
	return b.String()
}
