//! risk-service: service kecil yang memutuskan apakah sebuah transfer boleh dilakukan.
//!
//! wallet-api (Go) memanggil `POST /check` sebelum memindahkan saldo.
//! Semua aturan ada di `rules.rs`, file ini hanya urusan HTTP.

mod rules;

use axum::{
    Json, Router,
    routing::{get, post},
};

use rules::{CheckRequest, CheckResult};

#[tokio::main]
async fn main() {
    let port = std::env::var("PORT").unwrap_or_else(|_| "8081".to_string());
    let addr = format!("0.0.0.0:{port}");

    let app = Router::new()
        .route("/health", get(health))
        .route("/check", post(check));

    let listener = tokio::net::TcpListener::bind(&addr)
        .await
        .expect("gagal membuka port");
    println!("risk-service berjalan di http://{addr}");

    axum::serve(listener, app).await.expect("server berhenti karena error");
}

async fn health() -> &'static str {
    "ok"
}

// `Json(req)` otomatis mengubah body JSON menjadi struct CheckRequest.
// Kalau JSON-nya tidak valid, axum langsung membalas 4xx tanpa masuk ke fungsi ini.
async fn check(Json(req): Json<CheckRequest>) -> Json<CheckResult> {
    let result = rules::evaluate(&req);
    println!(
        "check user_id={} amount={} today_total={} -> allowed={} ({})",
        req.user_id, req.amount, req.today_total, result.allowed, result.reason
    );
    Json(result)
}
