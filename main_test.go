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
