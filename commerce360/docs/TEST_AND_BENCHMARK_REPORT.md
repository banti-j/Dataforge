# Commerce360 Test & Benchmark Report

All results below were directly executed and observed on this machine.

---

## 1. Automated Unit & Integration Tests

| Component | Command | Result | Verified Behaviour |
| :--- | :--- | :--- | :--- |
| Go Auth (`internal/auth`) | `go test -v ./...` | PASS (0.775s) | `TestJWTSignAndVerify`: HMAC-SHA256 token signing and role claim verification |
| Go Store (`internal/store`) | `go test -v ./...` | PASS (0.780s) | `TestConcurrentLastItemPurchasePreventsOversell` (10 goroutines, 1 succeeds, stock=0); `TestIdempotentOfflineSyncPreventsDuplicates` |
| Phase 0 CLI (`labs/legacy-storage`) | `go run . list`, `go run . search Mountain` | PASS (exit 0) | Reads/filters `products.csv` without a DBMS |
| Phase 2 Embedded SQLite (`labs/embedded/offline_pos_sync.py`) | `python labs/embedded/offline_pos_sync.py` | PASS (exit 0) | 20 offline invoices synced; retry produced 0 duplicates |
| Phase 12 Parquet ETL (`labs/data-pipeline/etl_parquet.py`) | `python labs/data-pipeline/etl_parquet.py` | PASS (exit 0) | 500 rows CSV (26.0 KB) → Snappy Parquet (15.2 KB) in 42.53 ms |
| Next.js Frontend (`frontend/`) | `npm run build` | PASS (exit 0) | Compiled cleanly in 7.3s; TypeScript & lint passed; 4/4 static pages generated |

---

## 2. Live API Verification

- **Go API (`:8080`)**: Verified `GET /health` (`200 OK`), `GET /api/v1/search?q=mountan&mode=fuzzy` (`200 OK`), and `POST /api/v1/lab/benchmark` (`200 OK`).
- **Python AI Service (`:8000`)**: Verified `GET /health` (`200 OK`), `POST /api/v1/rag/query` (`200 OK`), and `GET /api/v1/analytics/parquet` (`200 OK`).

---

## 3. Measured Benchmarks

### A. Go In-Process Benchmark (`POST /api/v1/lab/benchmark`, `dataset_size=1000`, `concurrency=4`)
- **In-Memory Cache (`SET` + `GET`)**: `1,173,709 ops/sec`, `0.85 ms` total duration.
- **Row vs Columnar OLAP & Substring vs Inverted Index**: Executed in `< 1 ms` at 1,000 rows (`250` matched docs).

### B. Vector Retrieval Benchmark (`labs/vector-benchmark/bench_vectors.py`, `docs=2000`, `dim=64`, `queries=50`, `top_k=5`)
- **Exact NumPy Cosine**: `query=3.39 ms`, `recall@5=1.000`
- **FAISS `IndexFlatIP`**: `build=1.09 ms`, `query=2.24 ms`, `recall@5=1.000`
- **ChromaDB HNSW**: `build=164.98 ms`, `query=12.61 ms`, `recall@5=1.000`
