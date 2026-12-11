# Aplikasi Kalkulator Sederhana — PT. Digitalin Solusi

Aplikasi web kalkulator berbasis Go (`net/http`) dan antarmuka statis.

## Deployment

Variabel environment (lihat `.env.example`): `PORT` (default `8080`) dan `DATA_DIR`.

```
docker build -t kalkulator .
docker run -p 8080:8080 -v kalkulator-data:/data kalkulator
```

Health check: `GET /health` mengembalikan `200 {"ok":true}`.
