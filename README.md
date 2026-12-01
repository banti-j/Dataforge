# DataForge: Modern Database Architecture & Learning Project

**DataForge** is a hands-on reference project designed to help you master **the most widely used and modern databases**, understand **how they differ under the hood**, and know **exactly when to use which database (and why)**.

Instead of studying databases in isolation, this project models a single realistic system — **DataForge Commerce** (an AI-powered e-commerce & analytics platform) — where each feature naturally maps to the database paradigm built for it.

---

## 1. The Big Picture: One App, Many Databases (Polyglot Persistence)

```mermaid
flowchart TB
    Client["Web / Mobile Client"] --> API["API Gateway / App Server"]

    API -->|"Auth, Cart, Orders (ACID)"| PG["PostgreSQL\n(Relational OLTP)"]
    API -->|"Sessions, Rate Limits, Cache"| RD["Redis / Valkey\n(In-Memory KV)"]
    API -->|"Product Catalog & Specs"| MG["MongoDB\n(Document Store)"]
    API -->|"Typo-Tolerant Search"| ES["Elasticsearch / OpenSearch\n(Full-Text Search)"]
    API -->|"Semantic & AI RAG Search"| QD["Qdrant / pgvector\n(Vector DB)"]
    API -->|"Recommendations & Fraud Rings"| N4["Neo4j\n(Graph DB)"]
    API -->|"Clickstream & Revenue OLAP"| CH["ClickHouse\n(Columnar OLAP)"]
    API -->|"IoT Warehouse Telemetry"| TS["TimescaleDB\n(Time-Series)"]
    API -->|"Local / Edge / Offline Sync"| TQ["SQLite / Turso (libSQL)\n(Embedded / Edge SQL)"]
    API -->|"Ad-hoc Parquet / CSV Analysis"| DK["DuckDB\n(Embedded OLAP)"]
    API -->|"High-Write Activity Feeds"| CS["Cassandra / ScyllaDB\n(Wide-Column)"]
```

---

## 2. Master Database Comparison Matrix

| Database | Category / Paradigm | Best At | Avoid When | Consistency / CAP |
| :--- | :--- | :--- | :--- | :--- |
| **PostgreSQL** | Relational (OLTP) + JSONB + `pgvector` | Transactions, complex joins, strict schemas, financial data, general-purpose default | Petabyte-scale OLAP scans or extreme multi-region active-active writes | Strong (ACID) |
| **SQLite / Turso (libSQL)** | Embedded / Edge Relational | Local-first apps, mobile, CLI tools, read-heavy edge apps (Turso) | High-concurrency multi-writer workloads on a single file | Strong (ACID) / Eventual (replicas) |
| **Redis / Valkey** | In-Memory Key-Value & Data Structures | Sub-ms caching, sessions, rate limiting, leaderboards, pub/sub, queues | Primary source of truth for large datasets that exceed RAM | Tunable / Eventual |
| **MongoDB** | Document Store (BSON/JSON) | Polymorphic data (e.g., product catalogs with varying attributes), rapid iteration | Heavy multi-table joins or strict relational integrity across many entities | Tunable (Strong by default on primary) |
| **Cassandra / ScyllaDB** | Wide-Column Distributed NoSQL | Massive write throughput, linear horizontal scaling, multi-region uptime | Ad-hoc queries, joins, aggregations, or small datasets | Tunable (AP by default) |
| **ClickHouse** | Columnar OLAP | Real-time analytics, logs, clickstreams, `GROUP BY` over billions of rows | Point updates/deletes (`UPDATE` single row) or OLTP transactions | Eventual / Atomic parts |
| **DuckDB** | Embedded In-Process OLAP | Fast analytical SQL directly on Parquet, CSV, JSON, or Pandas/Polars locally | Multi-user concurrent web backend serving | Strong (single-writer) |
| **TimescaleDB** | Time-Series (Postgres extension) | IoT sensors, metrics, financial ticks, time-bucketed rollups + relational joins | Unstructured documents or graph traversals | Strong (ACID) |
| **Elasticsearch / OpenSearch** | Inverted-Index Search Engine | Full-text search, fuzzy/typo matching, faceted filters, log exploration | Primary transactional database | Near real-time (Eventual) |
| **Neo4j** | Native Graph Database | Multi-hop relationships (fraud rings, social networks, supply chains) | Bulk table scans or simple key-value lookups | Strong (ACID) |
| **Qdrant / Pinecone / Milvus** | Vector Database | Semantic search, RAG (LLM memory), image/audio similarity, hybrid filtering | Exact financial math or relational joins | Tunable / Eventual |

---

## 3. Project Structure

```text
Dataforge/
├── README.md                              # You are here: overview + decision matrix
├── docker-compose.yml                     # Spin up Postgres, Redis, Mongo, ClickHouse, Qdrant, Neo4j
├── guides/
│   ├── 01-relational-and-edge.md          # PostgreSQL, SQLite, Turso (libSQL)
│   ├── 02-nosql-kv-doc-widecolumn.md      # Redis/Valkey, MongoDB, Cassandra/ScyllaDB
│   ├── 03-analytics-olap-timeseries.md    # ClickHouse, DuckDB, TimescaleDB
│   ├── 04-search-graph-vector.md          # Elasticsearch, Neo4j, Qdrant/pgvector
│   └── 05-decision-framework.md           # Real-world scenarios & how to choose
└── examples/
    ├── local_sandbox.py                   # Zero-setup runnable Python demo (SQLite vs Columnar vs Vector vs Graph concepts)
    ├── requirements.txt                   # Optional client libraries for the Docker stack
    └── polyglot_queries.md                # Side-by-side query examples for the same e-commerce data
```

---

## 4. Quick Start

### Option A: Run the Zero-Setup Local Sandbox (Python 3.10+)
No Docker or external installs required — uses Python's standard library (`sqlite3`, `math`, `collections`) to demonstrate **Row-oriented OLTP vs. Columnar OLAP vs. Inverted Index Search vs. Vector Cosine Similarity vs. Graph BFS**:

```bash
python examples/local_sandbox.py
```

### Option B: Spin Up Real Databases with Docker
Start PostgreSQL, Redis, MongoDB, ClickHouse, Qdrant, and Neo4j locally:

```bash
docker compose up -d
```

Then read through the [guides/](guides/05-decision-framework.md) in order!

---

## 5. Golden Rule of Database Selection

> **Start with PostgreSQL.**  
> Add a specialized database only when you hit a **specific bottleneck** (latency, scale, query shape, or cost) that Postgres cannot solve cleanly.
