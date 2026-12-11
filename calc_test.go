package main

import (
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
