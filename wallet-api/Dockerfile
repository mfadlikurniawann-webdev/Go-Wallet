# Tahap 1: compile
FROM golang:1.26-alpine AS builder
WORKDIR /app

# Download dependency dulu (di-cache Docker selama go.mod/go.sum tidak berubah)
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /wallet-api .

# Tahap 2: image akhir yang kecil
FROM alpine:3.22
COPY --from=builder /wallet-api /usr/local/bin/wallet-api

# Jangan jalankan sebagai root di dalam container.
USER 65534:65534

ENV GIN_MODE=release
EXPOSE 8080
CMD ["wallet-api"]
