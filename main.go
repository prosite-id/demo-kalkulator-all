package main

import (
	"embed"
	"encoding/json"
	"errors"
	"io/fs"
	"log"
	"math"
	"net/http"
	"os"
)

//go:embed public
var publicFiles embed.FS

// calcRequest menerima dua bentuk: {"expression": "2+3*4"} (dipakai UI) atau
// operasi biner {"a": 1, "b": 2, "op": "+"}.
type calcRequest struct {
	Expression *string  `json:"expression"`
	A          *float64 `json:"a"`
	B          *float64 `json:"b"`
	Op         string   `json:"op"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// calculate menghitung a op b dan menolak kasus khusus (operator tidak dikenal,
// pembagian dengan nol, hasil tak hingga/NaN).
func calculate(a, b float64, op string) (float64, error) {
	var res float64
	switch op {
	case "+":
		res = a + b
	case "-":
		res = a - b
	case "*":
		res = a * b
	case "/":
		if b == 0 {
			return 0, errors.New("pembagian dengan nol tidak diizinkan")
		}
		res = a / b
	default:
		return 0, errors.New("operator tidak valid, gunakan + - * /")
	}
	if math.IsInf(res, 0) || math.IsNaN(res) {
		return 0, errors.New("hasil di luar jangkauan")
	}
	return res, nil
}

func handleCalculate(w http.ResponseWriter, r *http.Request) {
	var req calcRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "body JSON tidak valid")
		return
	}
	var (
		result float64
		err    error
	)
	switch {
	case req.Expression != nil:
		result, err = Evaluate(*req.Expression)
	case req.A == nil || req.B == nil:
		writeError(w, http.StatusBadRequest, "operand a dan b wajib diisi berupa angka")
		return
	default:
		result, err = calculate(*req.A, *req.B, req.Op)
	}
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]float64{"result": result})
}

func newMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}`))
	})
	mux.HandleFunc("POST /api/calculate", handleCalculate)

	sub, err := fs.Sub(publicFiles, "public")
	if err != nil {
		log.Fatal(err)
	}
	mux.Handle("/", http.FileServer(http.FS(sub)))
	return mux
}

func listenAddr() string {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	return ":" + port
}

func main() {
	addr := listenAddr()
	log.Printf("Listening on %s", addr)
	if err := http.ListenAndServe(addr, newMux()); err != nil {
		log.Fatal(err)
	}
}
