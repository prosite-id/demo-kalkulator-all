package main

import (
	"errors"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestEvaluate(t *testing.T) {
	cases := []struct {
		expr string
		want float64
	}{
		{"1+2", 3},
		{"2+3*4", 14},
		{"(2+3)*4", 20},
		{"10-4-3", 3},
		{"100/10/5", 2},
		{"-3+5", 2},
		{"2*-3", -6},
		{" 1.5 + 2.5 ", 4},
		{"2*(3+(4-1))", 12},
	}
	for _, c := range cases {
		got, err := Evaluate(c.expr)
		if err != nil || math.Abs(got-c.want) > 1e-9 {
			t.Errorf("Evaluate(%q) = %v, %v; want %v", c.expr, got, err, c.want)
		}
	}
}

func TestEvaluateErrors(t *testing.T) {
	for _, expr := range []string{"", "1+", "(1+2", "1+2)", "abc", "1..2+1", "2 3"} {
		if _, err := Evaluate(expr); err == nil {
			t.Errorf("Evaluate(%q) expected error", expr)
		}
	}
	if _, err := Evaluate("1/0"); err != errDivZero {
		t.Errorf("expected errDivZero, got %v", err)
	}
}

func TestCalculateEndpoint(t *testing.T) {
	post := func(body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/api/calculate", strings.NewReader(body))
		rec := httptest.NewRecorder()
		newMux().ServeHTTP(rec, req)
		return rec
	}
	rec := post(`{"expression":"2+3*4"}`)
	if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != `{"result":14}` {
		t.Fatalf("unexpected: %d %s", rec.Code, rec.Body.String())
	}
	if rec := post(`{"expression":"1/0"}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
	if rec := post(`nope`); rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestCalculateFunc(t *testing.T) {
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
