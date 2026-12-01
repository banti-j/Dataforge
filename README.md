# Part 1: DataForge — Modern Database Architecture & Learning Kit

**Branch:** `database-learning-kit`  
*(See [`main`](https://github.com/banti-j/Dataforge/tree/main) for the combined overview, or [`commerce360`](https://github.com/banti-j/Dataforge/tree/commerce360) for the full-stack Go + Next.js + Python AI platform.)*

**DataForge Learning Kit** teaches you **the most widely used and modern databases**, **how they work internally**, and **exactly when to use which database (and why)** by modeling one unified e-commerce & AI domain.

---

## 1. Architecture & Polyglot Persistence

![Part 1 Polyglot Database Architecture](assets/part1-database-architecture.svg)

### Why This Matters
Using the wrong database creates massive engineering pain:
- Running `LIKE '%term%'` on millions of rows in PostgreSQL causes slow full-table scans → **OpenSearch / Elasticsearch** solves this with an inverted index.
- Running multi-hop fraud-ring `JOIN`s in SQL degrades exponentially → **Neo4j** solves this with index-free adjacency.
- Scanning 100M rows for `SUM(revenue)` in a row-oriented OLTP DB wastes disk I/O → **ClickHouse / DuckDB** solves this with columnar compression and vectorized execution.
- Querying `"something cozy for a rainy evening"` in SQL fails on keywords → **Qdrant / `pgvector`** solves this with HNSW vector similarity.

---

## 2. What You Will Learn

1. **[01-relational-and-edge.md](guides/01-relational-and-edge.md)** — ACID transactions, MVCC, WAL, B-Trees, `JSONB`, and when to choose **PostgreSQL** vs **SQLite / Turso (libSQL)**.
2. **[02-nosql-kv-doc-widecolumn.md](guides/02-nosql-kv-doc-widecolumn.md)** — In-memory data structures (**Redis / Valkey**), polymorphic documents (**MongoDB**), and masterless LSM-Tree write scaling (**Cassandra / ScyllaDB**).
3. **[03-analytics-olap-timeseries.md](guides/03-analytics-olap-timeseries.md)** — Row vs. Columnar storage (**ClickHouse**, **DuckDB**) and time-bucketed telemetry (**TimescaleDB**).
4. **[04-search-graph-vector.md](guides/04-search-graph-vector.md)** — Inverted indexes & BM25 (**Elasticsearch / OpenSearch**), native graphs (**Neo4j**), and HNSW semantic RAG (**Qdrant / `pgvector`**).
5. **[05-decision-framework.md](guides/05-decision-framework.md)** — A 5-question selection framework, real-world scenario cheat sheet, and common anti-patterns to avoid.

---

## 3. Master Database Comparison Matrix

| Database | Paradigm | Best At | Avoid When | Consistency / CAP |
| :--- | :--- | :--- | :--- | :--- |
| **PostgreSQL** | Relational (OLTP) + JSONB + `pgvector` | Transactions, joins, strict schemas, financial data, general-purpose default | Petabyte OLAP scans or multi-region active-active writes | Strong (ACID) |
| **SQLite / Turso** | Embedded / Edge SQL | Local-first apps, mobile, CLI tools, low-latency edge reads | High-concurrency multi-writer single-file workloads | Strong / Eventual |
| **Redis / Valkey** | In-Memory KV | Sub-ms caching, sessions, rate limiting, leaderboards, pub/sub | Primary durable storage exceeding RAM | Tunable / Eventual |
| **MongoDB** | Document Store | Polymorphic catalogs, nested aggregates, rapid iteration | Heavy many-to-many joins or financial ledgers | Tunable |
| **Cassandra / ScyllaDB** | Wide-Column NoSQL | Massive write throughput, multi-region availability | Ad-hoc queries, joins, or small datasets | Tunable (AP) |
| **ClickHouse** | Columnar OLAP | Sub-second `GROUP BY` over billions of rows | Frequent single-row `UPDATE`/`DELETE` | Eventual / Atomic parts |
| **DuckDB** | Embedded OLAP | Local SQL over Parquet, CSV, JSON, Pandas/Polars | Concurrent multi-user web backends | Strong (single-writer) |
| **TimescaleDB** | Time-Series | IoT sensors, metrics, time-bucketed rollups + SQL joins | Unstructured documents or graphs | Strong (ACID) |
| **OpenSearch / ES** | Search Engine | Fuzzy/typo-tolerant search, facets, log exploration | Primary transactional database | Near real-time |
| **Neo4j** | Graph DB | Multi-hop recommendations, fraud rings, supply chains | Bulk table scans or simple KV lookups | Strong (ACID) |
| **Qdrant / `pgvector`** | Vector DB | Semantic search, AI RAG, hybrid vector + metadata filters | Exact financial math or relational joins | Tunable / Eventual |

---

## 4. Folder Structure

```text
├── README.md                              # You are here
├── assets/part1-database-architecture.svg # Architecture diagram
├── docker-compose.yml                     # Local containers for Postgres, Valkey, Mongo, ClickHouse, Qdrant, Neo4j
├── guides/                                # 5 deep-dive guides + decision framework
└── examples/
    ├── local_sandbox.py                   # Zero-setup Python demo (OLTP, OLAP, Inverted Index, Vector, Graph)
    ├── polyglot_queries.md                # Side-by-side queries for the same domain across 6 DBs
    └── requirements.txt                   # Optional Python DB drivers
```

---

## 5. Quick Start

```powershell
# Run the zero-dependency Python sandbox demonstrating 5 database paradigms:
python examples/local_sandbox.py

# Optional: spin up real containers with Docker:
docker compose up -d
```

> **Golden Rule:** Start with **PostgreSQL**. Introduce a specialized database only when you hit a measured bottleneck in latency, scale, or query shape.
