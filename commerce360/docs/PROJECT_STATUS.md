# Commerce360 Project Status & Database Coverage Matrix

## 1. Environment & Hardware Audit
- **OS**: Windows
- **Go**: `go1.27.1 windows/amd64` (Verified)
- **Python**: `Python 3.10.1` (`fastapi`, `uvicorn`, `chromadb`, `faiss-cpu`, `pyarrow`, `pandas`, `numpy`, `httpx`, `pytest` installed & verified)
- **Node.js / npm**: `v24.3.0` / `npm 11.4.2`
- **Docker**: `29.5.3` installed; **Blocker**: Docker Engine daemon pipe (`//./pipe/docker_engine`) is currently not running in this environment, so live container tests for external Docker profiles are marked as environment-blocked until Docker Desktop is started.

---

## 2. Phase Completion Tracker

| Phase | Description | Status | Evidence |
| :--- | :--- | :--- | :--- |
| **Phase 0** | Legacy CSV/JSON CLI | Completed | `labs/legacy-storage/main.go` |
| **Phase 1** | Relational Schema & ACID Orders | Completed | `database/schemas/001_phase1_core.sql`, `store_test.go` |
| **Phase 2** | Embedded SQLite Offline Sync | Completed | `labs/embedded/offline_pos_sync.py` |
| **Phase 3** | Document / JSONB Specs | Completed | `Product.Specs` + Docker `mongo` profile |
| **Phase 4** | Cache Interface + RESP2 Adapter | Completed | `internal/cache/cache.go`, `adapters/resp_cache.go` |
| **Phase 5** | Fuzzy / Inverted-Index Search | Completed | `Store.SearchProducts`, `/api/v1/search` |
| **Phase 6** | Vector RAG + Live Stock Check | Completed | `ai-service/main.py`, `labs/vector-benchmark/bench_vectors.py` |
| **Phase 7** | Graph Co-Purchase Recommendations | Completed | `Store.Recommend`, `/api/v1/recommendations` |
| **Phase 8** | Wide-Column Cassandra Lab | Docker Profile + Schema | `docker-compose.yml` (`cassandra` profile) |
| **Phase 9** | Time-Series & Spatial Stores | Integrated | `/metrics` + `NearbyBranches` Haversine/PostGIS model |
| **Phase 10** | OLAP (Row vs Columnar + Parquet) | Completed | `internal/lab/lab.go`, `labs/data-pipeline/etl_parquet.py` |
| **Phase 11** | Distributed SQL | Docker Profile | `docker-compose.yml` (`cockroachdb` profile) |
| **Phase 12** | Outbox + Parquet ETL Pipeline | Completed | `outbox_events` + `etl_parquet.py` |
| **Phase 13** | RBAC, Audit Logs, Tests, Benchmarks | Completed | `auth_test.go`, `store_test.go`, `/api/v1/lab/benchmark` |
