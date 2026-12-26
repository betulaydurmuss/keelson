package toml

import (
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

var stamp = regexp.MustCompile(`^(?:[0-9]{4}-[0-9]{2}-[0-9]{2})?(?:(?:^|[Tt ])[0-9]{2}:[0-9]{2}:[0-9]{2}(?:\.[0-9]+)?(?:[Zz]|[-+][0-9]{2}:[0-9]{2})?)?$`)

// moment checks a date, a time or both, and returns it in one spelling.
func moment(s string) (string, bool) {
	if !stamp.MatchString(s) {
		return "", false
	}
	s = strings.ToUpper(strings.Replace(s, " ", "T", 1))
	for _, layout := range []string{time.RFC3339, "2006-01-02T15:04:05", time.DateOnly, time.TimeOnly} {
		if _, err := time.Parse(layout, s); err == nil {
			return s, true
		}
	}
	return "", false
}

// short reads a text in single or double quotes on one line.
func (p *parser) short() (string, error) {
	open := p.fail("the quote is never closed on this line")
	q := p.next()
	var b strings.Builder
	for {
		if p.pos == len(p.src) || p.peek() == '\n' {
			return "", open
		}
		c := p.next()
		switch {
		case c == q:
			return b.String(), nil
		case c == '\\' && q == '"':
			if err := p.escape(&b); err != nil {
				return "", err
			}
		case control(c):
			p.pos--
			return "", p.fail("a control character stands in this text")
		default:
			b.WriteByte(c)
		}
	}
}

// long reads a text in three quotes, which may go over lines.
func (p *parser) long() (string, error) {
	open := p.fail("the three quotes are never closed")
	q := p.peek()
	end := strings.Repeat(string(q), 3)
	p.pos += 3
	if p.peek() == '\n' {
		p.next()
	}
	var b strings.Builder
	for {
		if p.pos == len(p.src) {
			return "", open
		}
		if strings.HasPrefix(p.src[p.pos:], end) {
			p.pos += 3
			for range 2 { // up to two quotes may stand right before the end
				if p.peek() == q {
					b.WriteByte(q)
					p.pos++
				}
			}
			return b.String(), nil
		}
		c := p.next()
		switch {
		case c == '\\' && q == '"':
			if p.wrapped() {
				continue
			}
			if err := p.escape(&b); err != nil {
				return "", err
			}
		case control(c) && c != '\n':
			p.pos--
			return "", p.fail("a control character stands in this text")
		default:
			b.WriteByte(c)
		}
	}
}

// wrapped skips a break after a backslash and the spaces that follow.
func (p *parser) wrapped() bool {
	end := p.pos
	for end < len(p.src) && (p.src[end] == ' ' || p.src[end] == '\t') {
		end++
	}
	if end == len(p.src) || p.src[end] != '\n' {
		return false
	}
	for c := p.peek(); c == ' ' || c == '\t' || c == '\n'; c = p.peek() {
		p.next()
	}
	return true
}

var escapes = map[byte]string{'b': "\b", 't': "\t", 'n': "\n", 'f': "\f", 'r': "\r", '"': `"`, '\\': `\`}

func (p *parser) escape(b *strings.Builder) error {
	c := p.peek()
	p.pos++
	if s, ok := escapes[c]; ok {
		b.WriteString(s)
		return nil
	}
	n := map[byte]int{'u': 4, 'U': 8}[c]
	if n == 0 {
		p.pos--
		return p.fail("this backslash means nothing; write two, or use single quotes")
	}
	if p.pos+n <= len(p.src) {
		if v, err := strconv.ParseUint(p.src[p.pos:p.pos+n], 16, 31); err == nil && utf8.ValidRune(rune(v)) { //nolint:gosec // 31 bits
			b.WriteRune(rune(v)) //nolint:gosec // 31 bits
			p.pos += n
			return nil
		}
	}
	return p.fail(strconv.Itoa(n) + " hex digits of a letter are expected here")
}
