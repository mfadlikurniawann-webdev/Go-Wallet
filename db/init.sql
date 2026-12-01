-- Skema database Go-Wallet.
-- File ini otomatis dijalankan oleh container Postgres saat pertama kali dibuat
-- (lihat volume di docker-compose.yml).
--
-- Catatan penting: uang disimpan sebagai BIGINT (rupiah utuh), BUKAN float.
-- Float tidak presisi: 0.1 + 0.2 = 0.30000000000000004. Untuk uang itu fatal.

CREATE TABLE users (
    id            BIGSERIAL PRIMARY KEY,
    name          TEXT        NOT NULL,
    email         TEXT        NOT NULL UNIQUE,
    password_hash TEXT        NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Satu user punya satu wallet.
CREATE TABLE wallets (
    id         BIGSERIAL PRIMARY KEY,
    user_id    BIGINT      NOT NULL UNIQUE REFERENCES users (id),
    -- CHECK ini jaring pengaman terakhir: walaupun ada bug di kode,
    -- database akan MENOLAK saldo negatif.
    balance    BIGINT      NOT NULL DEFAULT 0 CHECK (balance >= 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Ledger = buku besar. Setiap perubahan saldo WAJIB punya catatan di sini.
-- Transfer menghasilkan 2 baris: TRANSFER_OUT (pengirim) dan TRANSFER_IN (penerima).
CREATE TABLE ledger_entries (
    id                     BIGSERIAL PRIMARY KEY,
    wallet_id              BIGINT      NOT NULL REFERENCES wallets (id),
    type                   TEXT        NOT NULL CHECK (type IN ('TOPUP', 'TRANSFER_IN', 'TRANSFER_OUT')),
    amount                 BIGINT      NOT NULL CHECK (amount > 0),
    balance_after          BIGINT      NOT NULL,
    counterparty_wallet_id BIGINT REFERENCES wallets (id),
    note                   TEXT        NOT NULL DEFAULT '',
    created_at             TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Index agar "riwayat mutasi terbaru milik wallet X" tetap cepat walau datanya jutaan baris.
CREATE INDEX idx_ledger_wallet_created ON ledger_entries (wallet_id, created_at DESC);
