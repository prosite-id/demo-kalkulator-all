# Materi Kebutuhan — Aplikasi Kalkulator Sederhana

## Tujuan
Aplikasi web kalkulator sederhana untuk PT. Digitalin Solusi: pengguna memasukkan angka dan operator, lalu melihat hasilnya di browser.

## Ruang Lingkup (usulan)
- Operasi dasar: tambah, kurang, kali, bagi.
- Antarmuka web statis (`public/`) yang dilayani server Go.
- Riwayat perhitungan disimpan sebagai file JSON lokal di `DATA_DIR`.

## Kebutuhan Fungsional
| ID | Kebutuhan |
|----|-----------|
| F-1 | Pengguna dapat menghitung dua operand dengan operator `+`, `-`, `*`, `/`. |
| F-2 | Pembagian dengan nol menampilkan pesan galat, bukan hasil. |
| F-3 | Pengguna dapat melihat riwayat perhitungan terakhir. |
| F-4 | Pengguna dapat menghapus riwayat. |

## Kebutuhan Non-Fungsional
- `GET /health` mengembalikan `200 {"ok":true}`.
- Port dari env `PORT` (default `8080`).
- Berjalan pada filesystem read-only (fallback `/tmp/kalkulator-data` atau memori).
- Tanpa kredensial di kode.

## Pertanyaan Klarifikasi untuk Klien
1. Apakah perlu operasi lanjutan (persen, pangkat, akar, tanda kurung)?
2. Apakah riwayat bersifat per pengguna atau satu daftar bersama? Perlu login?
3. Berapa lama/banyak riwayat yang disimpan?
4. Berapa presisi desimal yang diharapkan, dan bagaimana pembulatannya?
5. Apakah perlu dukungan input keyboard dan tampilan mobile?
6. Bahasa antarmuka: hanya Indonesia, atau juga Inggris?
7. Target lingkungan deploy dan kriteria penerimaan (acceptance) akhir?

## Asumsi Sementara
Tanpa jawaban klien: operasi dasar saja, riwayat satu daftar bersama tanpa login, antarmuka berbahasa Indonesia, responsif untuk mobile.
