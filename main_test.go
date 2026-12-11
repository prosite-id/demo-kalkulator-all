package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	newMux().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if strings.TrimSpace(rec.Body.String()) != `{"ok":true}` {
		t.Fatalf("unexpected body: %s", rec.Body.String())
	}
}

func TestCalculate(t *testing.T) {
	cases := []struct {
		name, body string
		code       int
		want       string
	}{
		{"tambah", `{"a":1,"b":2,"op":"+"}`, 200, `{"result":3}`},
		{"bagi", `{"a":6,"b":3,"op":"/"}`, 200, `{"result":2}`},
		{"bagi nol", `{"a":1,"b":0,"op":"/"}`, 400, "nol"},
		{"operator salah", `{"a":1,"b":2,"op":"^"}`, 400, "operator"},
		{"operand hilang", `{"a":1,"op":"+"}`, 400, "wajib"},
		{"operand bukan angka", `{"a":"x","b":2,"op":"+"}`, 400, "JSON"},
		{"json rusak", `{`, 400, "JSON"},
		{"overflow", `{"a":1e308,"b":10,"op":"*"}`, 400, "jangkauan"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/calculate", strings.NewReader(c.body))
			rec := httptest.NewRecorder()
			newMux().ServeHTTP(rec, req)
			if rec.Code != c.code {
				t.Fatalf("expected %d, got %d: %s", c.code, rec.Code, rec.Body.String())
			}
			if !strings.Contains(rec.Body.String(), c.want) {
				t.Fatalf("expected %q in %s", c.want, rec.Body.String())
			}
		})
	}
}

func TestIndex(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	newMux().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "Kalkulator Sederhana") {
		t.Fatalf("expected title in body, got %s", rec.Body.String())
	}
}
