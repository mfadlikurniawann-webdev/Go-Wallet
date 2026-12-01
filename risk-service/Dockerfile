# Tahap 1: compile. Image ini besar (berisi compiler Rust), tapi hanya dipakai saat build.
FROM rust:1-slim-bookworm AS builder
WORKDIR /app

COPY Cargo.toml Cargo.lock* ./
COPY src ./src
RUN cargo test --release && cargo build --release

# Tahap 2: image akhir yang kecil, hanya berisi binary hasil compile.
FROM debian:bookworm-slim
COPY --from=builder /app/target/release/risk-service /usr/local/bin/risk-service

# Jangan jalankan sebagai root di dalam container.
USER 65534:65534

ENV PORT=8081
EXPOSE 8081
CMD ["risk-service"]
