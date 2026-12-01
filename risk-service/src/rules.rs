//! Aturan risiko transfer. Sengaja dibuat sebagai fungsi murni (tanpa HTTP, tanpa database)
//! supaya gampang dites dan gampang ditambah aturan baru.

use serde::{Deserialize, Serialize};

/// Batas maksimal satu kali transfer: Rp 5.000.000
pub const MAX_PER_TRANSACTION: i64 = 5_000_000;
/// Batas total transfer keluar per hari: Rp 10.000.000
pub const MAX_PER_DAY: i64 = 10_000_000;

#[derive(Debug, Deserialize)]
pub struct CheckRequest {
    pub user_id: i64,
    pub amount: i64,
    /// Total transfer keluar hari ini, SEBELUM transaksi ini.
    pub today_total: i64,
}

#[derive(Debug, Serialize, PartialEq)]
pub struct CheckResult {
    pub allowed: bool,
    pub reason: String,
}

impl CheckResult {
    fn allow() -> Self {
        Self { allowed: true, reason: "ok".to_string() }
    }

    fn reject(reason: impl Into<String>) -> Self {
        Self { allowed: false, reason: reason.into() }
    }
}

pub fn evaluate(req: &CheckRequest) -> CheckResult {
    if req.amount <= 0 {
        return CheckResult::reject("nominal harus lebih dari 0");
    }

    if req.amount > MAX_PER_TRANSACTION {
        return CheckResult::reject(format!(
            "melebihi batas per transaksi (maksimal Rp {MAX_PER_TRANSACTION})"
        ));
    }

    // saturating_add: kalau hasilnya melebihi batas i64, nilainya "mentok" di i64::MAX
    // alih-alih overflow. Di Rust, overflow saat mode debug akan membuat program panic.
    if req.today_total.saturating_add(req.amount) > MAX_PER_DAY {
        return CheckResult::reject(format!(
            "melebihi batas transfer harian (maksimal Rp {MAX_PER_DAY})"
        ));
    }

    CheckResult::allow()
}

// Unit test Rust ditulis di file yang sama. Jalankan dengan: cargo test
#[cfg(test)]
mod tests {
    use super::*;

    fn req(amount: i64, today_total: i64) -> CheckRequest {
        CheckRequest { user_id: 1, amount, today_total }
    }

    #[test]
    fn transfer_normal_diizinkan() {
        assert!(evaluate(&req(100_000, 0)).allowed);
    }

    #[test]
    fn nominal_nol_atau_negatif_ditolak() {
        assert!(!evaluate(&req(0, 0)).allowed);
        assert!(!evaluate(&req(-500, 0)).allowed);
    }

    #[test]
    fn tepat_di_batas_per_transaksi_masih_boleh() {
        assert!(evaluate(&req(MAX_PER_TRANSACTION, 0)).allowed);
        assert!(!evaluate(&req(MAX_PER_TRANSACTION + 1, 0)).allowed);
    }

    #[test]
    fn melebihi_batas_harian_ditolak() {
        let result = evaluate(&req(2_000_000, 9_000_000));
        assert!(!result.allowed);
        assert!(result.reason.contains("harian"));
    }

    #[test]
    fn angka_sangat_besar_tidak_membuat_panic() {
        assert!(!evaluate(&req(1, i64::MAX)).allowed);
    }
}
