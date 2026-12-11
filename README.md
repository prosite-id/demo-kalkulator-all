# Aplikasi Kalkulator Sederhana — PT. Digitalin Solusi

Aplikasi web kalkulator berbasis Go (`net/http`) dan antarmuka statis.

## Menjalankan

```
go run .          # server di :8080 (ubah dengan env PORT)
go vet ./...
go test ./...
```

Endpoint: `GET /health` mengembalikan `{"ok":true}`; antarmuka statis dilayani dari folder `public/`.
