# Portfolio Tracker API (Go + Mongo + Docker)

A small, production-style **Golang** service that stores positions and returns a computed **portfolio view**.
- Framework: **Gin**
- DB: **MongoDB** (with composite unique index on `userId+symbol`)
- Concurrency: **goroutines + bounded semaphore** for price fetching
- Containerized: **Docker + Compose**
- Price source: **DummyFetcher** (swap later for real market data)

## Quick Start

### Local (no Docker)
```bash
cp .env.example .env
go mod tidy
go run ./cmd/api
# -> listening on :8080
