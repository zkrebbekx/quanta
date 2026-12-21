package quanta

import (
	"errors"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// maxExponent bounds the exponent accepted in a unit expression. It is far
// larger than any dimension can hold, and exists so that a hostile input such
// as "m^999999999" cannot make the parser compute an astronomically large
// rational factor.
const maxExponent = 1000

// maxDepth bounds parenthesis nesting, so that deeply nested input cannot
// exhaust the goroutine stack.
const maxDepth = 64

type tokKind int

const (
	tkEOF tokKind = iota
	tkIdent
	tkInt
	tkSup // a run of Unicode superscript characters, already decoded
	tkMul
	tkDiv
	tkPow
	tkMinus
	tkPlus
	tkLParen
	tkRParen
)

type token struct {
	kind tokKind
	text string
	num  int
	pos  int
}

// isIdentRune reports whether r may appear in a unit symbol. Letters cover the
// bulk of it; the extras admit symbols such as °C, Ω, Δ°C, % and currency
// codes written with a currency sign.
func isIdentRune(r rune) bool {
	if unicode.IsLetter(r) || unicode.In(r, unicode.Sc) {
		return true
	}
	switch r {
	case '°', '\'', '"', '_', '%':
		return true
	}
	return false
}

// superscriptValue decodes a Unicode superscript digit or sign.
func superscriptValue(r rune) (digit, sign int, ok bool) {
	switch r {
	case '⁻':
		return 0, -1, true
	case '⁺':
		return 0, 1, true
	case '⁰':
		return 0, 0, true
	case '¹':
		return 1, 0, true
	case '²':
		return 2, 0, true
	case '³':
		return 3, 0, true
	case '⁴':
		return 4, 0, true
	case '⁵':
		return 5, 0, true
	case '⁶':
		return 6, 0, true
	case '⁷':
		return 7, 0, true
	case '⁸':
		return 8, 0, true
	case '⁹':
		return 9, 0, true
	}
	return 0, 0, false
}

// punctKind returns the token kind of a one-rune operator or parenthesis.
func punctKind(r rune) (tokKind, bool) {
	switch r {
	case '(':
		return tkLParen, true
	case ')':
		return tkRParen, true
	case '/', '÷':
		return tkDiv, true
	case '·', '⋅', '×', '.':
		return tkMul, true
	case '^':
		return tkPow, true
	case '-', '−':
		return tkMinus, true
	case '+':
		return tkPlus, true
	}
	return tkEOF, false
}

// lexer splits a unit expression into tokens.
type lexer struct {
	s    string
	i    int
	toks []token
}

// lex splits a unit expression into tokens, recording each token's byte offset.
func lex(s string) ([]token, error) {
	// Most unit expressions are a few tokens long.
	lx := &lexer{s: s, toks: make([]token, 0, 8)}
	for lx.i < len(s) {
		if err := lx.step(); err != nil {
			return nil, err
		}
	}
	lx.toks = append(lx.toks, token{kind: tkEOF, pos: len(s)})
	return lx.toks, nil
}

// step reads the token (or the white space) that starts at lx.i.
func (lx *lexer) step() error {
	r, w := utf8.DecodeRuneInString(lx.s[lx.i:])
	switch {
	case r == utf8.RuneError && w <= 1:
		return parseErr(lx.s, lx.i, ErrSyntax, "invalid UTF-8")
	case unicode.IsSpace(r):
		lx.i += w
		return nil
	case r == '*':
		lx.star()
		return nil
	case r >= '0' && r <= '9':
		return lx.integer()
	}
	if kind, ok := punctKind(r); ok {
		lx.toks = append(lx.toks, token{kind: kind, pos: lx.i})
		lx.i += w
		return nil
	}
	if d, sign, ok := superscriptValue(r); ok {
		return lx.superscript(d, sign, w)
	}
	if isIdentRune(r) {
		lx.ident()
		return nil
	}
	return parseErr(lx.s, lx.i, ErrSyntax, "unexpected character %q", string(r))
}

// star reads "*" (multiplication) or "**" (exponentiation).
func (lx *lexer) star() {
	start := lx.i
	lx.i++
	if lx.i < len(lx.s) && lx.s[lx.i] == '*' {
		lx.i++
		lx.toks = append(lx.toks, token{kind: tkPow, pos: start})
		return
	}
	lx.toks = append(lx.toks, token{kind: tkMul, pos: start})
}

// integer reads a run of ASCII digits.
func (lx *lexer) integer() error {
	start := lx.i
	lx.i += digitRun(lx.s, lx.i)
	n, err := strconv.Atoi(lx.s[start:lx.i])
	if err != nil || n > maxExponent {
		return parseErr(lx.s, start, ErrExponentRange, "integer %q out of range", lx.s[start:lx.i])
	}
	lx.toks = append(lx.toks, token{kind: tkInt, num: n, text: lx.s[start:lx.i], pos: start})
	return nil
}

// superscript reads a run of superscript digits, with an optional leading
// superscript sign. d and sign are the decoded first rune, w its width.
func (lx *lexer) superscript(d, sign, w int) error {
	start := lx.i
	value, mul, seen := d, 1, sign == 0
	if sign != 0 {
		mul = sign
		value = 0
	}
	lx.i += w
	for lx.i < len(lx.s) {
		r, w2 := utf8.DecodeRuneInString(lx.s[lx.i:])
		d2, s2, ok := superscriptValue(r)
		if !ok || s2 != 0 {
			break
		}
		value = value*10 + d2
		seen = true
		lx.i += w2
	}
	if !seen {
		return parseErr(lx.s, start, ErrSyntax, "superscript sign with no digits")
	}
	if value > maxExponent {
		return parseErr(lx.s, start, ErrExponentRange, "exponent %d out of range", value)
	}
	lx.toks = append(lx.toks, token{kind: tkSup, num: value * mul, pos: start})
	return nil
}

// ident reads a unit symbol.
func (lx *lexer) ident() {
	start := lx.i
	for lx.i < len(lx.s) {
		r, w := utf8.DecodeRuneInString(lx.s[lx.i:])
		if !isIdentRune(r) {
			break
		}
		lx.i += w
	}
	lx.toks = append(lx.toks, token{kind: tkIdent, text: lx.s[start:lx.i], pos: start})
}

// parser is a recursive-descent parser over a token stream.
type parser struct {
	reg   *Registry
	input string
	toks  []token
	i     int
	depth int
}

func (p *parser) peek() token { return p.toks[p.i] }
func (p *parser) next() token { t := p.toks[p.i]; p.i++; return t }

func (p *parser) errAt(pos int, sentinel error, format string, args ...any) error {
	return parseErr(p.input, pos, sentinel, format, args...)
}

// wrap turns an error from unit algebra into a positioned parse error,
// preserving the sentinel so errors.Is still matches.
func (p *parser) wrap(pos int, err error) error {
	switch {
	case errors.Is(err, ErrAffineUnit):
		return p.errAt(pos, ErrAffineUnit,
			"an affine unit cannot appear in a compound unit expression")
	case errors.Is(err, ErrExponentRange):
		return p.errAt(pos, ErrExponentRange, "dimension exponent out of range")
	default:
		return p.errAt(pos, ErrSyntax, "%s", err)
	}
}

// parseExpr parses a sequence of terms combined by multiplication and
// division. Both operators bind equally and associate to the left, so
// "a/b/c" means "(a/b)/c" — that is, a·b⁻¹·c⁻¹.
func (p *parser) parseExpr() (Unit, error) {
	u, err := p.parseTerm()
	if err != nil {
		return Unit{}, err
	}
	for {
		t := p.peek()
		var sign int
		switch t.kind {
		case tkMul:
			p.next()
			sign = 1
		case tkDiv:
			p.next()
			sign = -1
		case tkIdent, tkInt, tkLParen:
			// Juxtaposition (usually a space) is multiplication.
			sign = 1
		case tkEOF, tkSup, tkPow, tkMinus, tkPlus, tkRParen:
			return u, nil
		}
		rhs, err := p.parseTerm()
		if err != nil {
			return Unit{}, err
		}
		out, err := combine(u, rhs, sign)
		if err != nil {
			return Unit{}, p.wrap(t.pos, err)
		}
		u = out
	}
}

// parseTerm parses an atom with an optional exponent.
func (p *parser) parseTerm() (Unit, error) {
	u, err := p.parseAtom()
	if err != nil {
		return Unit{}, err
	}
	t := p.peek()
	var exp int
	switch t.kind {
	case tkPow:
		p.next()
		exp, err = p.parseExponent()
		if err != nil {
			return Unit{}, err
		}
	case tkSup:
		p.next()
		exp = t.num
	case tkEOF, tkIdent, tkInt, tkMul, tkDiv, tkMinus, tkPlus, tkLParen, tkRParen:
		return u, nil
	}
	if exp == 1 {
		return u, nil
	}
	out, err := powUnit(u, exp)
	if err != nil {
		return Unit{}, p.wrap(t.pos, err)
	}
	return out, nil
}

// parseExponent reads the signed integer that follows "^" or "**".
func (p *parser) parseExponent() (int, error) {
	sign := 1
	switch p.peek().kind {
	case tkMinus:
		p.next()
		sign = -1
	case tkPlus:
		p.next()
	case tkEOF, tkIdent, tkInt, tkSup, tkMul, tkDiv, tkPow, tkLParen, tkRParen:
	}
	t := p.peek()
	if t.kind != tkInt && t.kind != tkSup {
		return 0, p.errAt(t.pos, ErrSyntax, "expected an integer exponent")
	}
	p.next()
	return sign * t.num, nil
}

// parseAtom parses a unit symbol, a parenthesised expression, or the literal 1.
func (p *parser) parseAtom() (Unit, error) {
	t := p.next()
	switch t.kind {
	case tkIdent:
		u, ok := p.reg.resolve(t.text)
		if !ok {
			return Unit{}, p.errAt(t.pos, ErrUnknownUnit, "unknown unit %q", t.text)
		}
		return u, nil

	case tkLParen:
		if p.depth >= maxDepth {
			return Unit{}, p.errAt(t.pos, ErrSyntax, "expression nested too deeply")
		}
		p.depth++
		u, err := p.parseExpr()
		p.depth--
		if err != nil {
			return Unit{}, err
		}
		if got := p.next(); got.kind != tkRParen {
			return Unit{}, p.errAt(got.pos, ErrSyntax, "expected %q", ")")
		}
		return u, nil

	case tkInt:
		if t.num != 1 {
			return Unit{}, p.errAt(t.pos, ErrSyntax,
				"only the numeral 1 may appear in a unit expression, not %d", t.num)
		}
		return One, nil

	case tkEOF:
		return Unit{}, p.errAt(t.pos, ErrSyntax, "unexpected end of input")

	case tkSup, tkMul, tkDiv, tkPow, tkMinus, tkPlus, tkRParen:
	}
	return Unit{}, p.errAt(t.pos, ErrSyntax, "unexpected %q", tokenText(t, p.input))
}

// tokenText renders a token for an error message.
func tokenText(t token, input string) string {
	if t.text != "" {
		return t.text
	}
	if t.pos < len(input) {
		r, _ := utf8.DecodeRuneInString(input[t.pos:])
		return string(r)
	}
	return "end of input"
}

// ParseUnit parses a compound unit expression against the registry.
//
// The grammar accepts unit symbols, SI and binary prefixes, parentheses,
// multiplication (written "·", "*", "×", "." or simply a space), division
// ("/"), and integer exponents written "^2", "**2" or with Unicode
// superscripts ("²"). Exponents may be negative, and the numeral 1 may stand
// alone as a numerator, so "1/s", "s^-1" and "s⁻¹" all denote the hertz.
//
// Multiplication and division bind equally and associate to the left:
// "J/kg·K" parses as "(J/kg)·K", which is probably not what was meant — write
// "J/(kg·K)". This is stated rather than guessed at, because unit strings in
// the wild disagree with each other.
//
// An exact registered symbol always wins over a prefixed reading: "min" is the
// minute, not a milli-inch, and "cd" is the candela, not a centi-day.
//
// Affine units such as °C may be parsed alone but not as part of a compound
// expression; that returns an error wrapping [ErrAffineUnit]. An empty or
// blank expression denotes the dimensionless unit one.
//
// Errors are always a [*ParseError] carrying the input and the byte offset of
// the problem, wrapping [ErrSyntax], [ErrUnknownUnit], [ErrAffineUnit] or
// [ErrExponentRange].
func (r *Registry) ParseUnit(s string) (Unit, error) {
	if strings.TrimSpace(s) == "" {
		return One, nil
	}
	toks, err := lex(s)
	if err != nil {
		return Unit{}, err
	}
	p := &parser{reg: r, input: s, toks: toks}
	u, err := p.parseExpr()
	if err != nil {
		return Unit{}, err
	}
	if t := p.peek(); t.kind != tkEOF {
		return Unit{}, p.errAt(t.pos, ErrSyntax, "unexpected %q", tokenText(t, s))
	}
	return u, nil
}

// MustParseUnit is [Registry.ParseUnit] for expressions known to be valid, such
// as package-level variables and tests. It panics on error.
func (r *Registry) MustParseUnit(s string) Unit {
	u, err := r.ParseUnit(s)
	if err != nil {
		// Must* functions panic by contract, like regexp.MustCompile.
		// ast-grep-ignore: no-panic-in-library
		panic(err)
	}
	return u
}

// Parse parses a quantity: a float64 magnitude followed by an optional unit
// expression, as in "9.81 m/s^2", "1.5 kW·h", "-40 °C" or "1e3" (which is the
// dimensionless 1000). The space between magnitude and unit is optional.
//
// The unit part is parsed by [Registry.ParseUnit] and obeys all of its rules.
func (r *Registry) Parse(s string) (Quantity, error) {
	trimmed := strings.TrimSpace(s)
	if trimmed == "" {
		return Quantity{}, parseErr(s, 0, ErrSyntax, "empty quantity")
	}
	n := numberPrefixLen(trimmed)
	if n == 0 {
		return Quantity{}, parseErr(s, strings.Index(s, trimmed), ErrSyntax,
			"expected a number at the start of the quantity")
	}
	v, err := strconv.ParseFloat(trimmed[:n], 64)
	if err != nil {
		return Quantity{}, parseErr(s, strings.Index(s, trimmed), ErrSyntax,
			"invalid number %q", trimmed[:n])
	}
	u, err := r.ParseUnit(trimmed[n:])
	if err != nil {
		if pe, ok := errors.AsType[*ParseError](err); ok {
			// Re-anchor the offset onto the original input.
			pe.Offset += strings.Index(s, trimmed) + n
			pe.Input = s
		}
		return Quantity{}, err
	}
	return Quantity{value: v, unit: u}, nil
}

// MustParse is [Registry.Parse] for inputs known to be valid, such as
// package-level variables and tests. It panics on error.
func (r *Registry) MustParse(s string) Quantity {
	q, err := r.Parse(s)
	if err != nil {
		// Must* functions panic by contract, like regexp.MustCompile.
		// ast-grep-ignore: no-panic-in-library
		panic(err)
	}
	return q
}

// numberPrefixLen returns the length of the longest prefix of s that looks like
// a float64 literal. It stops before an exponent marker that is not followed by
// digits, so that "5eV" reads as 5 electronvolts rather than a broken exponent.
func numberPrefixLen(s string) int {
	i := signLen(s, 0)
	n := digitRun(s, i)
	i += n
	digits := n
	if i < len(s) && s[i] == '.' {
		n = digitRun(s, i+1)
		i += 1 + n
		digits += n
	}
	if digits == 0 {
		return 0
	}
	if i < len(s) && (s[i] == 'e' || s[i] == 'E') {
		j := i + 1
		j += signLen(s, j)
		if n := digitRun(s, j); n > 0 {
			i = j + n
		}
	}
	return i
}

// signLen returns 1 if s[i] is an ASCII sign, else 0.
func signLen(s string, i int) int {
	if i < len(s) && (s[i] == '+' || s[i] == '-') {
		return 1
	}
	return 0
}

// digitRun returns the number of ASCII digits in s from i on.
func digitRun(s string, i int) int {
	n := 0
	for i+n < len(s) && s[i+n] >= '0' && s[i+n] <= '9' {
		n++
	}
	return n
}
