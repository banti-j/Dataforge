# Commerce360 — Multi-Database Engineering Platform

**Domain:** Smart Bicycle Retail, Wholesale, Inventory & Service Management  
**Goal:** Master traditional, NoSQL, search, vector, graph, time-series, analytical, and distributed SQL databases by building **one evolving platform** from `V0.1` (CSV/JSON) to `V12.0` (polyglot production architecture).

---

## Project Structure

```text
commerce360/
├── frontend/                  # Next.js + TypeScript + Tailwind (Customer, Admin, Database Lab)
├── backend/                   # Golang Modular Monolith + DB Adapters
│   ├── cmd/api/               # HTTP API entrypoint
│   └── internal/cache/        # Common Cache interface (Redis / Valkey / EmberDB / Dragonfly)
├── ai-service/                # Python FastAPI (Embeddings, RAG, Ollama, Voice)
├── database/
│   └── schemas/               # SQL schemas, migrations, seeds
├── labs/
│   └── legacy-storage/        # Phase 0: Go CLI over CSV/JSON (no DBMS)
├── benchmarks/                # Synthetic bicycle dataset generator & k6/Go benchmarks
├── docs/                      # Architecture, 14-question DB study template, decisions
├── docker-compose.yml         # Profile-based DBs (run 1 at a time on limited RAM)
└── .env.example
```

---

## Quick Start

### 1. Generate Synthetic Bicycle Business Data
```bash
python benchmarks/generate_dataset.py --scale small
```

### 2. Phase 0 — Run the Legacy CSV Storage CLI (No DBMS)
```bash
cd labs/legacy-storage
go run . list
go run . search "Mountain"
```

### 3. Phase 1 — Run the Go Backend
```bash
cd backend
go run ./cmd/api
```

### 4. Spin Up Only the Database You Are Studying (Docker Profiles)
Because each database has its own Docker Compose profile, you never need to run all of them at once:

```bash
# Phase 1: PostgreSQL (+ pgvector & PostGIS ready)
docker compose --profile postgres up -d

# Phase 3: MongoDB
docker compose --profile mongo up -d

# Phase 4: Redis or Valkey or Dragonfly
docker compose --profile redis up -d
docker compose --profile valkey up -d
docker compose --profile dragonfly up -d

# Phase 5: OpenSearch
docker compose --profile opensearch up -d

# Phase 6: Qdrant
docker compose --profile qdrant up -d

# Phase 7: Neo4j
docker compose --profile neo4j up -d

# Phase 8: Cassandra
docker compose --profile cassandra up -d

# Phase 9: TimescaleDB
docker compose --profile timescaledb up -d

# Phase 10: ClickHouse
docker compose --profile clickhouse up -d
```

Stop any profile when done to free RAM:
```bash
docker compose --profile postgres down
```

---

## Phase Tracker (V0.1 → V12.0)

- [ ] **Phase 0 (V0.1)** — Traditional file storage (CSV, JSON, XML) → `labs/legacy-storage/`
- [ ] **Phase 1 (V1.0)** — Relational databases (PostgreSQL, MySQL, SQL Server) → `database/schemas/001_phase1_core.sql`
- [ ] **Phase 2 (V1.1)** — Embedded & offline storage (SQLite, RocksDB, bbolt)
- [ ] **Phase 3 (V2.0)** — Document databases (MongoDB vs Postgres JSONB)
- [ ] **Phase 4 (V3.0)** — In-memory caching (Redis, Valkey, EmberDB, Dragonfly, Garnet)
- [ ] **Phase 5 (V4.0)** — Full-text search (SQL `tsvector` → OpenSearch)
- [ ] **Phase 6 (V5.0)** — Vector databases & AI RAG (`pgvector`, ChromaDB, Qdrant)
- [ ] **Phase 7 (V6.0)** — Graph databases (Neo4j Cypher recommendations & fraud)
- [ ] **Phase 8 (V7.0)** — Wide-column NoSQL (Cassandra / ScyllaDB high-write events)
- [ ] **Phase 9 (V8.0)** — Time-series & spatial (TimescaleDB, PostGIS)
- [ ] **Phase 10 (V9.0)** — Analytical OLAP (DuckDB, ClickHouse)
- [ ] **Phase 11 (V10.0)** — Distributed SQL (CockroachDB)
- [ ] **Phase 12 (V11.0)** — Data engineering & lakehouse (Kafka/Redpanda, Parquet, Iceberg)
- [ ] **Phase 13 (V12.0)** — Security, benchmarking, backups & failure testing

Use [docs/database-study-template.md](docs/database-study-template.md) for every database you study.
