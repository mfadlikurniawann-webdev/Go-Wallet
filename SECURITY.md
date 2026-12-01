# Keamanan

Ini proyek belajar, **bukan** e-wallet produksi. Jangan dipakai untuk uang sungguhan.

## Yang sudah diterapkan

| Area | Penerapan |
| --- | --- |
| Secret | Tidak ada password/secret di kode. Semua dari `.env` (di-ignore Git). Aplikasi menolak jalan kalau `JWT_SECRET` kosong, kurang dari 32 karakter, atau masih nilai contoh. |
| Password | Di-hash dengan bcrypt, tidak pernah disimpan atau dikirim balik dalam bentuk asli (`json:"-"`). |
| JWT | HS256 saja (mencegah serangan `alg: none`), kedaluwarsa 24 jam. |
| Login | Pesan error sama untuk "email tidak ada" dan "password salah", supaya tidak bisa menebak email terdaftar. |
| SQL | Semua query pakai parameter (`$1`, `$2`), aman dari SQL injection. |
| Saldo | `SELECT ... FOR UPDATE` + DB transaction + `CHECK (balance >= 0)` di database. |
| Error | Detail error internal hanya ditulis ke log server, client hanya menerima pesan umum. |
| HTTP | Timeout di server dan klien, batas body request 1 MB, `SetTrustedProxies(nil)`. |
| UI | Header `Content-Security-Policy` (hanya script dari server sendiri), anti-clickjacking, data ditampilkan via `textContent` (anti XSS), token di `sessionStorage`. |
| Docker | Port hanya di-bind ke `127.0.0.1`, container jalan sebagai user non-root. |

## Yang BELUM ada (latihan berikutnya)

- Rate limiting di `/api/login` (mencegah brute force password)
- HTTPS / TLS (di production biasanya ditangani reverse proxy seperti Nginx/Caddy)
- Refresh token dan logout (pencabutan token)
- Idempotency key di transfer (mencegah transfer dobel kalau client mengirim ulang)
- Autentikasi antar service (saat ini risk-service bisa dipanggil siapa saja yang bisa mengakses port-nya)

## Melaporkan celah keamanan

Kalau menemukan celah keamanan, mohon jangan dibuka sebagai issue publik.
Gunakan fitur **Security > Report a vulnerability** di halaman GitHub repo ini.
