package main

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

var (
	errDivZero = errors.New("pembagian dengan nol")
	errSyntax  = errors.New("ekspresi tidak valid")
)

type parser struct {
	s   string
	pos int
}

// Evaluate menghitung ekspresi aritmetika (+ - * / dan tanda kurung)
// dengan urutan operasi standar.
func Evaluate(expr string) (float64, error) {
	p := &parser{s: expr}
	v, err := p.expr()
	if err != nil {
		return 0, err
	}
	p.skip()
	if p.pos != len(p.s) {
		return 0, errSyntax
	}
	if math.IsInf(v, 0) || math.IsNaN(v) {
		return 0, errSyntax
	}
	return v, nil
}

func (p *parser) skip() {
	for p.pos < len(p.s) && (p.s[p.pos] == ' ' || p.s[p.pos] == '\t') {
		p.pos++
	}
}

func (p *parser) peek() byte {
	p.skip()
	if p.pos < len(p.s) {
		return p.s[p.pos]
	}
	return 0
}

func (p *parser) expr() (float64, error) {
	v, err := p.term()
	if err != nil {
		return 0, err
	}
	for {
		switch p.peek() {
		case '+':
			p.pos++
			r, err := p.term()
			if err != nil {
				return 0, err
			}
			v += r
		case '-':
			p.pos++
			r, err := p.term()
			if err != nil {
				return 0, err
			}
			v -= r
		default:
			return v, nil
		}
	}
}

func (p *parser) term() (float64, error) {
	v, err := p.factor()
	if err != nil {
		return 0, err
	}
	for {
		switch p.peek() {
		case '*':
			p.pos++
			r, err := p.factor()
			if err != nil {
				return 0, err
			}
			v *= r
		case '/':
			p.pos++
			r, err := p.factor()
			if err != nil {
				return 0, err
			}
			if r == 0 {
				return 0, errDivZero
			}
			v /= r
		default:
			return v, nil
		}
	}
}

func (p *parser) factor() (float64, error) {
	switch p.peek() {
	case '-':
		p.pos++
		v, err := p.factor()
		return -v, err
	case '+':
		p.pos++
		return p.factor()
	case '(':
		p.pos++
		v, err := p.expr()
		if err != nil {
			return 0, err
		}
		if p.peek() != ')' {
			return 0, errSyntax
		}
		p.pos++
		return v, nil
	}
	start := p.pos
	for p.pos < len(p.s) && (p.s[p.pos] >= '0' && p.s[p.pos] <= '9' || p.s[p.pos] == '.') {
		p.pos++
	}
	if start == p.pos {
		return 0, errSyntax
	}
	v, err := strconv.ParseFloat(strings.TrimSpace(p.s[start:p.pos]), 64)
	if err != nil {
		return 0, errSyntax
	}
	return v, nil
}

var (
	ErrDivisionByZero  = errors.New("pembagian dengan nol")
	ErrUnknownOperator = errors.New("operator tidak dikenal")
)

// Calculate menghitung "a op b" untuk op salah satu dari + - * /.
func Calculate(a float64, op string, b float64) (float64, error) {
	switch op {
	case "+":
		return a + b, nil
	case "-":
		return a - b, nil
	case "*":
		return a * b, nil
	case "/":
		if b == 0 {
			return 0, ErrDivisionByZero
		}
		return a / b, nil
	}
	return 0, fmt.Errorf("%w: %q", ErrUnknownOperator, op)
}
