# DataForge — Modern Databases & Multi-Database Engineering

One unified repository containing **two complete parts** side by side:

| Folder | Part | Purpose | Entry Point |
| :--- | :--- | :--- | :--- |
| **[`database-learning-kit/`](database-learning-kit/)** | **Part 1** | Conceptual & hands-on database selection guides | [database-learning-kit/README.md](database-learning-kit/README.md) |
| **[`commerce360/`](commerce360/)** | **Part 2** | Full-stack **Commerce360** multi-database engineering platform | [commerce360/README.md](commerce360/README.md) |

---

## Part 1: Database Learning Kit (`database-learning-kit/`)

![Part 1 Polyglot Database Architecture](assets/part1-database-architecture.svg)

### Why It Exists & What You Will Learn
Modern applications rarely rely on a single database for everything. Part 1 teaches **polyglot persistence** — understanding how 11+ database paradigms work internally, their trade-offs (CAP theorem, row vs. columnar storage, B-Trees vs. LSM-Trees vs. HNSW vs. inverted indexes), and **when to use which database and why**.

- **Guides (`database-learning-kit/guides/`):** Relational & Edge (`PostgreSQL`, `SQLite`, `Turso`), NoSQL (`Redis/Valkey`, `MongoDB`, `Cassandra/ScyllaDB`), Analytics & Time-Series (`ClickHouse`, `DuckDB`, `TimescaleDB`), Search/Graph/Vector (`OpenSearch`, `Neo4j`, `Qdrant/pgvector`), and a 5-question **Decision Framework**.
- **Runnable Sandbox (`database-learning-kit/examples/local_sandbox.py`):** Zero-dependency Python demo comparing ACID OLTP, columnar OLAP, inverted-index search, cosine vector similarity, and graph BFS.

---

## Part 2: Commerce360 — Multi-Database Engineering Platform (`commerce360/`)

![Part 2 Commerce360 System Architecture](assets/part2-commerce360-architecture.svg)

### Why It Exists & What You Will Learn
Instead of building 20 disconnected toy demos, **Commerce360** models one realistic **Smart Bicycle Retail, Wholesale, Inventory & Repair Platform** across **14 progressive engineering phases (`V0.1` → `V12.0`)**:

- **Customer Portal, RBAC Admin Portal & Interactive Database Lab** in **Next.js + TypeScript + Tailwind CSS**.
- **Golang Modular Monolith (`:8080`)** with JWT/RBAC, atomic order/stock locks, idempotent offline POS sync, fuzzy search, graph recommendations, spatial store discovery, Transactional Outbox events, Prometheus `/metrics`, and a swappable `Cache` / RESP2 TCP adapter.
- **Python FastAPI AI & Analytics Service (`:8000`)** with semantic RAG + live price/stock verification, voice assistant endpoint, and PyArrow Parquet OLAP ETL.
- **Independent Docker Compose Profiles** so limited-RAM laptops can spin up one database at a time (`postgres`, `mysql`, `mongo`, `redis`, `valkey`, `dragonfly`, `opensearch`, `qdrant`, `neo4j`, `cassandra`, `timescaledb`, `clickhouse`, `cockroachdb`).

---

## Privacy & Security
- Real `.env` files, private keys (`*.key`, `*.pem`), local SQLite/DB files (`*.db`, `*.sqlite`), and runtime data directories are excluded via `.gitignore` and are never committed to GitHub.
