# DataForge — Modern Databases & Polyglot Engineering

This repository is organized into **two independent branches**, with `main` serving as the combined overview and index.

---

## Repository Branches

| Branch | Part | Purpose | Contents |
| :--- | :--- | :--- | :--- |
| **`main`** | Combined Overview | Index & roadmap combining both parts | This `README.md` + `.gitignore` |
| **`database-learning-kit`** | Part 1 | Conceptual & hands-on database selection guide | `README.md`, `guides/`, `examples/`, `docker-compose.yml` |
| **`commerce360`** | Part 2 | Full-stack multi-database engineering platform | `README.md`, `commerce360/` (Go API, Next.js UI, Python AI, Labs, Docs) |

---

## Part 1: Database Learning Kit (`database-learning-kit` branch)

Learn **all the most widely used and modern databases**, how they work internally, and **when to use which database and why**:
- **Relational & Edge:** PostgreSQL, SQLite, Turso (libSQL)
- **NoSQL (KV, Document, Wide-Column):** Redis / Valkey, MongoDB, Cassandra / ScyllaDB
- **Analytics & Time-Series:** ClickHouse, DuckDB, TimescaleDB
- **Search, Graph & Vector:** Elasticsearch / OpenSearch, Neo4j, Qdrant / `pgvector`
- **Hands-On Examples:** Zero-setup Python sandbox (`examples/local_sandbox.py`), side-by-side polyglot queries (`examples/polyglot_queries.md`), and Docker Compose stack.

Switch to Part 1:
```powershell
git checkout database-learning-kit
```

---

## Part 2: Commerce360 — Multi-Database Engineering Platform (`commerce360` branch)

A complete **Smart Bicycle Retail, Wholesale, Inventory, Repair & Database Engineering Platform** built across 14 progressive phases (`V0.1` → `V12.0`):
- **Frontend (`Next.js + TypeScript + Tailwind`):** Customer Portal, RBAC Admin Portal, and interactive **Database Engineering Lab**
- **Backend (`Golang`):** Modular monolith with JWT/RBAC, atomic order/stock locks, idempotent offline sync, fuzzy search, graph recommendations, spatial store discovery, and a swappable `Cache` / RESP2 adapter
- **AI & Analytics (`Python FastAPI`):** Local RAG with live price/stock verification, voice assistant endpoint, and PyArrow Parquet ETL
- **Profile-Based Docker Compose:** Run one database at a time (`postgres`, `mysql`, `mongo`, `redis`, `valkey`, `dragonfly`, `opensearch`, `qdrant`, `neo4j`, `cassandra`, `timescaledb`, `clickhouse`, `cockroachdb`)

Switch to Part 2:
```powershell
git checkout commerce360
```

---

## Golden Rule of Database Selection

> **Start with PostgreSQL.**  
> Add a specialized database only when you hit a measured bottleneck (latency, scale, query shape, or cost) that PostgreSQL cannot solve cleanly.
