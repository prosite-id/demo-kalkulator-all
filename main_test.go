package main

import (
	"net/http"
	"net/http/httptest"
	"os/exec"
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
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node tidak tersedia")
	}
	out, err := exec.Command("node", "calc_test.js").CombinedOutput()
	if err != nil {
		t.Fatalf("calc_test.js gagal: %v\n%s", err, out)
	}
}

func TestIndexHasCalculatorButtons(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	newMux().ServeHTTP(rec, req)

	body := rec.Body.String()
	for _, want := range []string{
		`id="display"`,
		`data-key="0"`, `data-key="9"`,
		`data-key="+"`, `data-key="-"`, `data-key="*"`, `data-key="/"`,
		`data-key="."`,
		`data-action="equals"`, `data-action="clear"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("expected %q in index.html", want)
		}
	}
}
