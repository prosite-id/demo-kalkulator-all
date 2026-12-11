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
- `calc.go` — logika kalkulasi untuk `POST /api/calculate`.
- `main_test.go`, `calc_test.go` — test Go (`net/http/httptest`).
- `public/` — HTML/CSS/JS statis kalkulator.
- `testdata/calc_test.js` — test JS untuk `public/calc.js`.
- `Dockerfile` — build image aplikasi.
- `docs/kebutuhan.md` — materi kebutuhan.

### Endpoint
- `GET /health` → `200 {"ok":true}`
- `POST /api/calculate` → menghitung ekspresi kalkulator
- `/` → file statis dari `public/` (antarmuka web kalkulator); pola ini tidak dibatasi method, path yang tidak ada di `public/` mengembalikan 404

### Konfigurasi
- `PORT` — port server (default `8080`).

Saat ini aplikasi belum menyimpan data apa pun. `DATA_DIR` (penyimpanan JSON lokal) direncanakan, belum diimplementasikan.

## Deployment

Variabel environment (lihat `.env.example`): `PORT` (default `8080`) dan `DATA_DIR` (belum dipakai aplikasi saat ini).

```
docker build -t kalkulator .
docker run -p 8080:8080 -v kalkulator-data:/data kalkulator
```

Health check: `GET /health` mengembalikan `200 {"ok":true}`.
