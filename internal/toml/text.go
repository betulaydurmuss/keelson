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
