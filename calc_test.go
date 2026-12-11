package main

import (
	"errors"
	"testing"
)

func TestCalculate(t *testing.T) {
	tests := []struct {
		name string
		a    float64
		op   string
		b    float64
		want float64
		err  error
	}{
		{"tambah", 2, "+", 3, 5, nil},
		{"kurang", 2, "-", 3, -1, nil},
		{"kali", 4, "*", 2.5, 10, nil},
		{"bagi", 7, "/", 2, 3.5, nil},
		{"tambah negatif", -2, "+", -3, -5, nil},
		{"kali nol", 9, "*", 0, 0, nil},
		{"nol dibagi", 0, "/", 5, 0, nil},
		{"bagi nol", 1, "/", 0, 0, ErrDivisionByZero},
		{"operator tak dikenal", 1, "%", 2, 0, ErrUnknownOperator},
		{"operator kosong", 1, "", 2, 0, ErrUnknownOperator},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Calculate(tt.a, tt.op, tt.b)
			if !errors.Is(err, tt.err) {
				t.Fatalf("err = %v, want %v", err, tt.err)
			}
			if got != tt.want {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
		})
	}
}
