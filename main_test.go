package main

import (
	"net/http"
	"net/http/httptest"
	"os/exec"
	"path/filepath"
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

func TestIndexAccessibility(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	newMux().ServeHTTP(rec, req)

	body := rec.Body.String()
	for _, want := range []string{`aria-live="polite"`, `addEventListener("keydown"`, `<main>`, `aria-label="C, hapus semua"`, `aria-label="Koma desimal"`, `closest('button, a[href]')`} {
		if !strings.Contains(body, want) {
			t.Fatalf("expected %q in body", want)
		}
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

func TestCalcLogic(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node tidak tersedia")
	}
	script, _ := filepath.Abs("testdata/calc_test.js")
	calc, _ := filepath.Abs("public/calc.js")
	if out, err := exec.Command(node, script, calc).CombinedOutput(); err != nil {
		t.Fatalf("logika kalkulator gagal: %v\n%s", err, out)
	}
}

func TestIndexHasCalculatorUI(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	newMux().ServeHTTP(rec, req)

	body := rec.Body.String()
	for _, want := range []string{
		`id="value"`, `id="expr"`,
		`data-num="0"`, `data-num="1"`, `data-num="2"`, `data-num="3"`, `data-num="4"`,
		`data-num="5"`, `data-num="6"`, `data-num="7"`, `data-num="8"`, `data-num="9"`,
		`data-num="."`,
		`data-op="+"`, `data-op="-"`, `data-op="*"`, `data-op="/"`,
		`data-action="equals"`, `data-action="clear"`, `data-action="back"`,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("expected %q in body", want)
		}
	}
}

func TestListenAddr(t *testing.T) {
	t.Setenv("PORT", "")
	if got := listenAddr(); got != ":8080" {
		t.Fatalf("expected :8080, got %s", got)
	}
	t.Setenv("PORT", "9090")
	if got := listenAddr(); got != ":9090" {
		t.Fatalf("expected :9090, got %s", got)
	}
}

func TestIndexCrossDeviceMarkup(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	newMux().ServeHTTP(rec, req)

	body := strings.ToLower(rec.Body.String())
	for _, want := range []string{
		"<!doctype html>",
		`<meta charset="utf-8"`,
		`name="viewport" content="width=device-width, initial-scale=1"`,
		`<html lang="id">`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("expected %q in index.html", want)
		}
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
		t.Errorf("expected text/html content type, got %q", ct)
	}
}

func TestNotFound(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/tidak-ada", nil)
	rec := httptest.NewRecorder()
	newMux().ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec.Code)
	}
}
