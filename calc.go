package main

import (
	"errors"
	"fmt"
)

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
