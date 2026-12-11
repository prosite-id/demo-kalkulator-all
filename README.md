# Aplikasi Kalkulator Sederhana — PT. Digitalin Solusi

Aplikasi web kalkulator berbasis Go (`net/http`) dan antarmuka statis.

## Serah Terima Singkat

### Menjalankan
```
go run .            # port default 8080
PORT=3000 go run .  # port kustom
```

### Test & pemeriksaan
```
go test ./...
go vet ./...
```

### Struktur
- `main.go` — server HTTP (`http.NewServeMux`), melayani frontend dari `public/` (di-embed dengan `//go:embed`).
- `main_test.go` — test dengan `net/http/httptest`.
- `public/` — HTML/CSS/JS statis kalkulator.

### Endpoint
- `GET /health` → `200 {"ok":true}`
- `GET /` → antarmuka web kalkulator

### Konfigurasi
- `PORT` — port server (default `8080`).
- `DATA_DIR` — lokasi file JSON penyimpanan data (fallback `/tmp/kalkulator-data` atau memori bila filesystem read-only).
