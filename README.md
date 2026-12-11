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
- `/` → file statis dari `public/` (antarmuka web kalkulator); pola ini tidak dibatasi method, path yang tidak ada di `public/` mengembalikan 404

### Konfigurasi
- `PORT` — port server (default `8080`).

Saat ini aplikasi belum menyimpan data apa pun. `DATA_DIR` (penyimpanan JSON lokal) direncanakan, belum diimplementasikan.
