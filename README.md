# Part 2: Commerce360 — Multi-Database Engineering Platform

**Branch:** `commerce360`  
*(See [`main`](https://github.com/banti-j/Dataforge/tree/main) for the combined overview, or [`database-learning-kit`](https://github.com/banti-j/Dataforge/tree/database-learning-kit) for the Part 1 database selection guides.)*

**Commerce360** is a complete, runnable **Smart Bicycle Retail, Wholesale, Inventory, Repair & Database Engineering Platform** built to teach how traditional, NoSQL, search, vector, graph, time-series, analytical, and distributed SQL databases work together in one evolving system.

---

## 1. System Architecture

![Part 2 Commerce360 System Architecture](assets/part2-commerce360-architecture.svg)

### Why Polyglot Architecture Matters Here
1. **Authoritative Source of Truth (`PostgreSQL` / Transactional Store):** Orders, payments, and stock deductions require ACID guarantees so two buyers never purchase the last bicycle simultaneously.
2. **Ephemeral Speed (`Redis / Valkey / Dragonfly`):** Sub-millisecond cache-aside reads (`X-Cache: HIT/MISS`) via a swappable `Cache` interface and RESP2 TCP client — while never trusting cache alone for financial stock checks.
3. **Discovery & AI (`OpenSearch` + `Qdrant / FAISS / ChromaDB`):** Typo-tolerant Levenshtein/inverted-index search plus semantic RAG that **verifies live prices and stock** against the Go API before answering.
4. **Offline Resilience (`SQLite`):** Branches can bill offline and synchronize batches idempotently using `idempotency_key` deduplication.
5. **Analytics (`ClickHouse` / `DuckDB` / `PyArrow Parquet`):** Columnar storage aggregates revenue and profit without overloading transactional tables.

---

## 2. What You Will Learn (14 Phases: `V0.1` → `V12.0`)

- **Phase 0 (Legacy File Storage):** Go CSV/JSON CLI (`commerce360/labs/legacy-storage/`) showing why DBMSs were invented (concurrency races, crash corruption, `O(N)` scans).
- **Phase 1 (Relational OLTP):** Complete bicycle retail schema (`commerce360/database/schemas/001_phase1_core.sql`), atomic checkout locks, and concurrency tests.
- **Phase 2 (Embedded & Offline):** SQLite offline POS billing & idempotent sync (`commerce360/labs/embedded/offline_pos_sync.py`).
- **Phase 3 (Document / JSONB):** Polymorphic bicycle/helmet/e-bike specs (`Product.Specs` + `mongo` Docker profile).
- **Phase 4 (In-Memory Caching):** Common `Cache` interface (`backend/internal/cache/cache.go`) + raw RESP2 TCP adapter (`backend/adapters/resp_cache.go`).
- **Phase 5 (Search Engines):** Substring vs. fuzzy Levenshtein & inverted-index search (`/api/v1/search`).
- **Phase 6 (Vector DBs & AI RAG):** FastAPI RAG service (`ai-service/main.py`) + FAISS vs ChromaDB Recall@5 benchmark (`labs/vector-benchmark/bench_vectors.py`).
- **Phase 7 (Graph Databases):** Co-purchase recommendation traversal (`/api/v1/recommendations` + `neo4j` Docker profile).
- **Phase 8–11 (Wide-Column, Time-Series, Spatial, OLAP & Distributed SQL):** Cassandra, TimescaleDB, Prometheus `/metrics`, Haversine/PostGIS nearby stores, ClickHouse, and CockroachDB profiles.
- **Phase 12–13 (Data Pipelines, Security & Reliability):** Transactional Outbox (`outbox_events`), PyArrow Parquet ETL (`labs/data-pipeline/etl_parquet.py`), JWT/RBAC, audit logs, and live benchmarking.

---

## 3. Folder Structure

```text
├── README.md                                  # You are here
├── assets/part2-commerce360-architecture.svg  # System architecture diagram
└── commerce360/
    ├── frontend/                              # Next.js 15 + TypeScript + Tailwind (Customer, Admin, Database Lab)
    ├── backend/                               # Go Modular Monolith (:8080) + RESP2/HTTP DB Adapters + Tests
    ├── ai-service/                            # Python FastAPI (:8000): RAG, Voice, Parquet Analytics
    ├── database/schemas/                      # PostgreSQL core schema + outbox + seed data
    ├── labs/                                  # Legacy CSV CLI, SQLite Offline Sync, Vector Benchmark, Parquet ETL
    ├── benchmarks/                            # Synthetic bicycle dataset generator
    ├── docs/                                  # ARCHITECTURE.md, DATABASE_HANDBOOK.md, CODE_WALKTHROUGH.md, OPERATIONS.md, TEST_AND_BENCHMARK_REPORT.md
    └── docker-compose.yml                     # Profile-based DBs (run 1 DB at a time on limited RAM)
```

---

## 4. Quick Start (Windows PowerShell)

Open 3 terminals inside `commerce360\`:

```powershell
# Terminal 1 — Go Backend API (:8080)
cd commerce360\backend
go run ./cmd/api

# Terminal 2 — Python AI & Parquet Service (:8000)
cd commerce360\ai-service
python -m uvicorn main:app --host 127.0.0.1 --port 8000

# Terminal 3 — Next.js Frontend (:3000)
cd commerce360\frontend
npm run dev
```

Open **http://localhost:3000** (Demo Owner Login: `owner@commerce360.local` / `owner123`).

### Optional: Spin Up One Database Profile at a Time
```powershell
cd commerce360
docker compose --profile postgres up -d
docker compose --profile postgres down
```

### Deep-Dive Documentation
- [ARCHITECTURE.md](commerce360/docs/ARCHITECTURE.md)
- [DATABASE_HANDBOOK.md](commerce360/docs/DATABASE_HANDBOOK.md)
- [CODE_WALKTHROUGH.md](commerce360/docs/CODE_WALKTHROUGH.md)
- [OPERATIONS.md](commerce360/docs/OPERATIONS.md)
- [TEST_AND_BENCHMARK_REPORT.md](commerce360/docs/TEST_AND_BENCHMARK_REPORT.md)
