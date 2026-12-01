# Go-Wallet

Proyek belajar backend: sistem **e-wallet / ledger keuangan** sederhana dengan **Go** sebagai API utama
dan **Rust** sebagai microservice kecil pengecek risiko transfer.

Fokus utamanya bukan banyaknya fitur, tapi **integritas data**: saldo tidak boleh selisih,
tidak boleh minus, dan tidak boleh hilang walaupun ada ratusan transfer bersamaan.

> Proyek ini untuk belajar dan portofolio, **bukan** untuk uang sungguhan. Lihat [SECURITY.md](SECURITY.md).

## Arsitektur

```
                        ┌──────────────────────────┐
  Client (Postman,      │  wallet-api  (Go + Gin)  │        ┌──────────────────────┐
  REST Client, curl) ──►│  :8080                   │──────► │ risk-service (Rust)  │
                        │  auth JWT, top-up,       │  HTTP  │ :8081  POST /check   │
                        │  transfer, mutasi        │ ◄───── │ izinkan / tolak      │
                        └────────────┬─────────────┘        └──────────────────────┘
                                     │ SQL (BEGIN ... COMMIT)
                                     ▼
                              ┌──────────────┐
                              │ PostgreSQL   │
                              │ :5432        │
                              └──────────────┘
```

Alur transfer:

1. Go memvalidasi input (nominal > 0, penerima ada, bukan ke diri sendiri).
2. Go bertanya ke **risk-service (Rust)**: "user ini mau transfer Rp X, hari ini sudah Rp Y, boleh?"
3. Kalau diizinkan, Go menjalankan **DB transaction**: kunci kedua wallet → cek saldo → pindahkan → catat ledger → `COMMIT`.

## Konsep yang dipelajari

| Konsep | Lihat di file |
| --- | --- |
| DB Transaction (`BEGIN` / `COMMIT` / `ROLLBACK`) | `wallet-api/internal/wallet/repository.go` |
| Mencegah race condition dengan `SELECT ... FOR UPDATE` | `Transfer()` di file yang sama |
| Mencegah deadlock dengan urutan penguncian | `Transfer()` di file yang sama |
| Kenapa uang disimpan sebagai `BIGINT`, bukan float | `db/init.sql` |
| Layered architecture: Handler → Service → Repository | `wallet-api/internal/wallet/` |
| JWT + bcrypt | `wallet-api/internal/auth/` |
| Unit test dengan **testify** + **mock** | `wallet-api/internal/wallet/service_test.go` |
| Integration test konkurensi (20 goroutine sekaligus) | `wallet-api/internal/wallet/repository_integration_test.go` |
| Microservice HTTP di Rust (Axum) + unit test Rust | `risk-service/src/` |
| Konfigurasi aman lewat `.env` | `.env.example`, `wallet-api/internal/config/` |
| Docker multi-stage build + Docker Compose | `*/Dockerfile`, `docker-compose.yml` |

## Struktur folder

```
Go-Wallet/
├── db/init.sql                 # skema database (tabel users, wallets, ledger_entries)
├── wallet-api/                 # Go
│   ├── main.go                 # titik masuk: merakit semua komponen
│   └── internal/
│       ├── config/             # baca .env
│       ├── database/           # koneksi Postgres
│       ├── auth/               # JWT, bcrypt, middleware
│       ├── risk/               # klien HTTP ke risk-service
│       ├── user/               # register & login
│       └── wallet/             # saldo, top-up, transfer, mutasi  ← bagian terpenting
│   └── web/static/             # UI sederhana (HTML/CSS/JS) di http://localhost:8080
├── risk-service/               # Rust
│   └── src/
│       ├── main.rs             # server HTTP (Axum)
│       └── rules.rs            # aturan risiko + unit test
├── docker-compose.yml
├── requests.http               # contoh request siap pakai (VS Code REST Client)
└── .env.example                # contoh konfigurasi, salin jadi .env
```

## Persiapan

Yang wajib:

- [Go 1.26+](https://go.dev/dl/)
- [Docker Desktop](https://www.docker.com/products/docker-desktop/)

Opsional (hanya kalau ingin menjalankan/mengubah kode Rust tanpa Docker):

- [Rust](https://rustup.rs/), install lewat `rustup`

### 1. Buat file `.env`

```powershell
# PowerShell
Copy-Item .env.example .env
```

```bash
# Bash / Git Bash
cp .env.example .env
```

Lalu buka `.env` dan ganti:

- `POSTGRES_PASSWORD`: password acak (huruf dan angka saja). Samakan juga di `DATABASE_URL`.
- `JWT_SECRET`: string acak minimal 32 karakter. Di Git Bash bisa pakai `openssl rand -hex 32`.
- `POSTGRES_PORT`: biarkan `5432`, kecuali di laptop sudah ada PostgreSQL lain. Kalau begitu ganti ke `5433`
  dan sesuaikan port di `DATABASE_URL`.

> **Jangan pernah commit file `.env`.** File ini sudah ada di `.gitignore`.

## Cara menjalankan

### Opsi A: semua di Docker (paling gampang, tidak perlu install Rust)

```bash
docker compose up --build
```

Pertama kali akan agak lama karena Docker meng-compile Rust. Setelah selesai:

- wallet-api: http://localhost:8080/health
- risk-service: http://localhost:8081/health

### Opsi B: Go di laptop, database di Docker (enak untuk development)

```bash
# 1. Jalankan Postgres saja
docker compose up -d postgres

# 2. (opsional) jalankan risk-service. Pilih salah satu:
docker compose up -d risk-service      # lewat Docker
cd risk-service && cargo run           # kalau Rust sudah terinstall

# 3. Jalankan API Go
cd wallet-api
go run .
```

Kalau risk-service tidak dijalankan, kosongkan `RISK_SERVICE_URL` di `.env`.
Semua transfer akan otomatis diizinkan, jadi bagian Go bisa dipelajari dulu.

## Mencoba lewat browser (UI)

Setelah server jalan, buka **http://localhost:8080**. Ada UI sederhana untuk daftar/masuk, top-up,
transfer, dan melihat riwayat mutasi. File UI-nya ada di `wallet-api/web/static/` (HTML + CSS + JS
tanpa framework) dan ikut tertanam di binary Go lewat `go:embed`.

## Mencoba API

Cara termudah: buka `requests.http` di VS Code, install extension **REST Client**, lalu klik **Send Request**.

| Method | Endpoint | Auth | Body |
| --- | --- | --- | --- |
| `GET` | `/health` | - | - |
| `POST` | `/api/register` | - | `{"name","email","password"}` |
| `POST` | `/api/login` | - | `{"email","password"}` → `{"token"}` |
| `GET` | `/api/wallet` | Bearer | - |
| `POST` | `/api/wallet/topup` | Bearer | `{"amount": 100000}` |
| `POST` | `/api/wallet/transfer` | Bearer | `{"to_email","amount","note"}` |
| `GET` | `/api/wallet/transactions?limit=20` | Bearer | - |

Aturan risk-service (lihat `risk-service/src/rules.rs`):

- Maksimal **Rp 5.000.000** per transaksi
- Maksimal **Rp 10.000.000** total transfer keluar per hari

Contoh dengan `curl` (di PowerShell pakai `curl.exe`, karena `curl` di sana adalah alias lain):

```bash
curl -X POST http://localhost:8080/api/register -H "Content-Type: application/json" \
  -d '{"name":"Andi","email":"andi@example.com","password":"password123"}'
```

## Testing

### Unit test Go (tanpa database)

```bash
cd wallet-api
go test ./...
```

### Integration test konkurensi (butuh Postgres jalan)

Test ini mengirim 20 transfer **bersamaan** dari wallet bersaldo Rp 1.000 (masing-masing Rp 100),
lalu memastikan tepat 10 berhasil dan saldo tidak pernah minus. Ada juga test transfer bolak-balik
A↔B untuk membuktikan tidak ada deadlock.

```powershell
# PowerShell (isi password sesuai .env)
$env:TEST_DATABASE_URL="postgres://wallet:PASSWORD_ANDA@localhost:5432/wallet?sslmode=disable"
go test ./... -v
```

```bash
# Bash
TEST_DATABASE_URL="postgres://wallet:PASSWORD_ANDA@localhost:5432/wallet?sslmode=disable" go test ./... -v
```

> Coba hapus `FOR UPDATE` di `repository.go`, lalu jalankan test lagi. Test akan gagal.
> Itu cara paling cepat untuk *melihat sendiri* race condition.

### Unit test Rust

```bash
cd risk-service
cargo test
```

## Roadmap belajar (ide pengembangan)

Kerjakan bertahap, satu per satu:

1. **Pagination** riwayat mutasi (`?cursor=`), bukan hanya `limit`.
2. **Idempotency key** di transfer: header `Idempotency-Key` supaya klik dua kali tidak transfer dua kali.
3. **Rate limiting** di endpoint login.
4. **Redis**: cache saldo, atau leaderboard "top transaksi".
5. **Migration tool** (misal `golang-migrate`) menggantikan `db/init.sql`.
6. **Graceful shutdown**: server menyelesaikan request yang sedang jalan sebelum mati.
7. **CI GitHub Actions**: jalankan `go test` dan `cargo test` otomatis setiap push.
8. Pindahkan pengecekan batas harian ke dalam DB transaction (saat ini ada celah kecil:
   dua transfer bersamaan bisa sama-sama lolos cek harian). Bisa jadi bahan diskusi saat interview.

## Reset database

Skema di `db/init.sql` hanya dijalankan saat volume Postgres pertama kali dibuat.
Kalau mengubah skema, hapus volume-nya (semua data hilang):

```bash
docker compose down -v
```
