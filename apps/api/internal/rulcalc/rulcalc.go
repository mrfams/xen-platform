package rulcalc

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode"
)

// Eval is a small, safe expression evaluator. It supports arithmetic,
// comparisons, ternary-less conditionals via if(), and a tiny allow-list of
// functions. No I/O, no loops, bounded length and depth. This is the Phase C
// rules engine surface: rules are data (stored expressions), evaluated here.
//
// Grammar (precedence low -> high):
//   expr     := comparison
//   comparison := additive (('=='|'!='|'<'|'>'|'<='|'>=') additive)*
//   additive := multiplicative (('+'|'-') multiplicative)*
//   multiplicative := unary (('*'|'/') unary)*
//   unary    := ('-'|'!') unary | primary
//   primary  := number | ident | ident '(' args ')' | '(' expr ')'
// Values are float64 internally for expression math, but payroll money rules
// must return integer cents; callers round via RoundCents.

// Input is the variable map for one evaluation.
type Input map[string]float64

// MaxLen and MaxDepth bound the work.
const (
	MaxLen   = 2000
	MaxDepth = 64
)

// Eval evaluates expr with vars. It returns an error on any unsafe input.
func Eval(expr string, vars Input) (float64, error) {
	if len(expr) > MaxLen {
		return 0, fmt.Errorf("expression too long")
	}
	p := &parser{s: expr, vars: vars}
	v, err := p.parseExpr(0)
	if err != nil {
		return 0, err
	}
	p.skipWS()
	if p.i < len(p.s) {
		return 0, fmt.Errorf("unexpected trailing input at %d", p.i)
	}
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, fmt.Errorf("non-finite result")
	}
	return v, nil
}

// EvalCents evaluates and rounds half-up to the nearest integer (cents).
func EvalCents(expr string, vars Input) (int64, error) {
	v, err := Eval(expr, vars)
	if err != nil {
		return 0, err
	}
	if v < 0 {
		return int64(math.Round(v)), nil
	}
	return int64(math.Floor(v + 0.5)), nil
}

// TestCase is one input -> expected pair for a rule test.
type TestCase struct {
	Input    Input   `json:"input"`
	Expected float64 `json:"expected"`
	Tol      float64 `json:"tol,omitempty"`
}

// RunTests runs cases and returns the first mismatch, if any.
func RunTests(expr string, cases []TestCase) error {
	for i, tc := range cases {
		got, err := Eval(expr, tc.Input)
		if err != nil {
			return fmt.Errorf("case %d: eval error: %w", i, err)
		}
		tol := tc.Tol
		if tol == 0 {
			tol = 0.5 // half a cent of slack for money expressions
		}
		if math.Abs(got-tc.Expected) > tol {
			return fmt.Errorf("case %d: got %v, want %v", i, got, tc.Expected)
		}
	}
	return nil
}

type parser struct {
	s    string
	i    int
	vars Input
}

func (p *parser) skipWS() {
	for p.i < len(p.s) && unicode.IsSpace(rune(p.s[p.i])) {
		p.i++
	}
}

func (p *parser) parseExpr(depth int) (float64, error) {
	if depth > MaxDepth {
		return 0, fmt.Errorf("expression too deep")
	}
	return p.parseComparison(depth)
}

func (p *parser) parseComparison(depth int) (float64, error) {
	left, err := p.parseAdditive(depth)
	if err != nil {
		return 0, err
	}
	for {
		p.skipWS()
		op := ""
		for _, cand := range []string{"==", "!=", "<=", ">="} {
			if strings.HasPrefix(p.s[p.i:], cand) {
				op = cand
				break
			}
		}
		if op == "" && p.i < len(p.s) && (p.s[p.i] == '<' || p.s[p.i] == '>') {
			op = string(p.s[p.i])
		}
		if op == "" {
			return left, nil
		}
		p.i += len(op)
		right, err := p.parseAdditive(depth)
		if err != nil {
			return 0, err
		}
		left = compare(left, right, op)
	}
}

func compare(a, b float64, op string) float64 {
	var r bool
	switch op {
	case "==":
		r = a == b
	case "!=":
		r = a != b
	case "<":
		r = a < b
	case ">":
		r = a > b
	case "<=":
		r = a <= b
	case ">=":
		r = a >= b
	}
	if r {
		return 1
	}
	return 0
}

func (p *parser) parseAdditive(depth int) (float64, error) {
	left, err := p.parseMultiplicative(depth)
	if err != nil {
		return 0, err
	}
	for {
		p.skipWS()
		if p.i >= len(p.s) {
			return left, nil
		}
		c := p.s[p.i]
		if c != '+' && c != '-' {
			return left, nil
		}
		p.i++
		right, err := p.parseMultiplicative(depth)
		if err != nil {
			return 0, err
		}
		if c == '+' {
			left += right
		} else {
			left -= right
		}
	}
}

func (p *parser) parseMultiplicative(depth int) (float64, error) {
	left, err := p.parseUnary(depth)
	if err != nil {
		return 0, err
	}
	for {
		p.skipWS()
		if p.i >= len(p.s) {
			return left, nil
		}
		c := p.s[p.i]
		if c != '*' && c != '/' {
			return left, nil
		}
		p.i++
		right, err := p.parseUnary(depth)
		if err != nil {
			return 0, err
		}
		if c == '*' {
			left *= right
		} else {
			if right == 0 {
				return 0, fmt.Errorf("division by zero")
			}
			left /= right
		}
	}
}

func (p *parser) parseUnary(depth int) (float64, error) {
	p.skipWS()
	if p.i < len(p.s) && p.s[p.i] == '-' {
		p.i++
		v, err := p.parseUnary(depth + 1)
		if err != nil {
			return 0, err
		}
		return -v, nil
	}
	if p.i < len(p.s) && p.s[p.i] == '!' {
		p.i++
		v, err := p.parseUnary(depth + 1)
		if err != nil {
			return 0, err
		}
		if v == 0 {
			return 1, nil
		}
		return 0, nil
	}
	return p.parsePrimary(depth)
}

func (p *parser) parsePrimary(depth int) (float64, error) {
	p.skipWS()
	if p.i >= len(p.s) {
		return 0, fmt.Errorf("unexpected end of expression")
	}
	c := p.s[p.i]
	if c == '(' {
		p.i++
		v, err := p.parseExpr(depth + 1)
		if err != nil {
			return 0, err
		}
		p.skipWS()
		if p.i >= len(p.s) || p.s[p.i] != ')' {
			return 0, fmt.Errorf("missing closing paren")
		}
		p.i++
		return v, nil
	}
	if c >= '0' && c <= '9' || c == '.' {
		start := p.i
		for p.i < len(p.s) && (p.s[p.i] >= '0' && p.s[p.i] <= '9' || p.s[p.i] == '.') {
			p.i++
		}
		n, err := strconv.ParseFloat(p.s[start:p.i], 64)
		if err != nil {
			return 0, fmt.Errorf("bad number")
		}
		return n, nil
	}
	if isIdentStart(c) {
		start := p.i
		for p.i < len(p.s) && isIdentPart(p.s[p.i]) {
			p.i++
		}
		name := p.s[start:p.i]
		p.skipWS()
		if p.i < len(p.s) && p.s[p.i] == '(' {
			return p.parseCall(name, depth)
		}
		v, ok := p.vars[name]
		if !ok {
			return 0, fmt.Errorf("unknown variable %q", name)
		}
		return v, nil
	}
	return 0, fmt.Errorf("unexpected character %q", c)
}

func (p *parser) parseCall(name string, depth int) (float64, error) {
	p.i++ // consume '('
	var args []float64
	p.skipWS()
	if p.i < len(p.s) && p.s[p.i] == ')' {
		p.i++
		return callFunc(name, args)
	}
	for {
		v, err := p.parseExpr(depth + 1)
		if err != nil {
			return 0, err
		}
		args = append(args, v)
		p.skipWS()
		if p.i >= len(p.s) {
			return 0, fmt.Errorf("unterminated call")
		}
		if p.s[p.i] == ',' {
			p.i++
			continue
		}
		if p.s[p.i] == ')' {
			p.i++
			break
		}
		return 0, fmt.Errorf("unexpected character in call")
	}
	return callFunc(name, args)
}

func callFunc(name string, args []float64) (float64, error) {
	switch name {
	case "min":
		if len(args) == 0 {
			return 0, fmt.Errorf("min needs args")
		}
		m := args[0]
		for _, a := range args[1:] {
			if a < m {
				m = a
			}
		}
		return m, nil
	case "max":
		if len(args) == 0 {
			return 0, fmt.Errorf("max needs args")
		}
		m := args[0]
		for _, a := range args[1:] {
			if a > m {
				m = a
			}
		}
		return m, nil
	case "if":
		if len(args) != 3 {
			return 0, fmt.Errorf("if needs 3 args")
		}
		if args[0] != 0 {
			return args[1], nil
		}
		return args[2], nil
	case "round":
		if len(args) != 1 {
			return 0, fmt.Errorf("round needs 1 arg")
		}
		return math.Round(args[0]), nil
	case "abs":
		if len(args) != 1 {
			return 0, fmt.Errorf("abs needs 1 arg")
		}
		return math.Abs(args[0]), nil
	}
	return 0, fmt.Errorf("unknown function %q", name)
}

func isIdentStart(c byte) bool {
	return c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func isIdentPart(c byte) bool {
	return isIdentStart(c) || (c >= '0' && c <= '9') || c == '.'
}
