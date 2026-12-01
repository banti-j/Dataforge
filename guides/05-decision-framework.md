# 05. Decision Framework: Which Database Should I Use?

Use this guide when designing a new system or answering system-design interview questions.

---

## Step 1: Ask 5 Questions About Your Data & Access Patterns

1. **What is the shape of the data?**
   - Rigid tables & relationships → **PostgreSQL**
   - Nested/varying JSON objects → **MongoDB** (or Postgres `JSONB`)
   - Nodes & multi-hop edges → **Neo4j**
   - Timestamped metrics → **TimescaleDB** / **InfluxDB**
   - AI embeddings → **Qdrant** / **`pgvector`**

2. **Is it OLTP (many small reads/writes) or OLAP (few huge analytical scans)?**
   - OLTP → **PostgreSQL**, **SQLite/Turso**, **MongoDB**
   - OLAP → **ClickHouse**, **DuckDB**

3. **What is your latency & durability requirement?**
   - <1ms ephemeral / cache → **Redis / Valkey**
   - Strong ACID durability → **PostgreSQL**
   - Massive global write availability (AP) → **Cassandra / ScyllaDB**

4. **How do users query it?**
   - Exact IDs / SQL joins → **PostgreSQL**
   - Fuzzy text + facets → **Elasticsearch / OpenSearch**
   - Meaning / semantic similarity → **Vector DB**
   - Graph paths (`A -> B -> C`) → **Neo4j**

5. **Where does it run?**
   - Local app / CLI / edge worker → **SQLite / Turso / DuckDB**
   - Centralized cloud backend → **PostgreSQL / ClickHouse / etc.**

---

## Step 2: Quick Scenario Cheat Sheet

| Real-World Problem | Best Choice | Why |
| :--- | :--- | :--- |
| Building a SaaS app / e-commerce backend | **PostgreSQL** | ACID transactions, joins, JSONB, mature ecosystem |
| Caching API responses & rate-limiting | **Redis / Valkey** | In-memory <1ms latency, atomic counters & TTLs |
| Product catalog where every category has different specs | **MongoDB** (or Postgres `JSONB`) | Flexible nested documents without rigid migrations |
| Real-time analytics dashboard over 500M events | **ClickHouse** | Columnar compression + vectorized `GROUP BY` |
| Analyzing 5GB of local Parquet/CSV files in Python | **DuckDB** | Zero-server, ultra-fast in-process columnar SQL |
| Search bar with typo tolerance & filters | **Elasticsearch / OpenSearch** | Inverted index + BM25 + fuzzy matching |
| AI chatbot with company docs (RAG) | **`pgvector`** (small) or **Qdrant** (large) | HNSW vector similarity + metadata filtering |
| Detecting money-laundering / fraud rings | **Neo4j** | Index-free adjacency for fast multi-hop traversals |
| Storing 1M IoT sensor readings per minute | **TimescaleDB** or **InfluxDB** | Time partitioning + high compression + time buckets |
| Global chat app / massive write-heavy feed | **ScyllaDB / Cassandra** | Masterless horizontal write scaling |
| Offline-first mobile app or edge-replicated SaaS | **SQLite / Turso (libSQL)** | Embedded zero-latency reads + sync |

---

## Common Anti-Patterns to Avoid
1. **Using MongoDB for relational data** with heavy joins → leads to painful application-side joins and data inconsistency.
2. **Using PostgreSQL for full-text fuzzy search at scale** → `LIKE '%term%'` causes full table scans; use Elasticsearch/OpenSearch (or Postgres `tsvector` for small scale).
3. **Using Redis as a primary database** → losing RAM or hitting memory limits can cause data loss or outages.
4. **Adding 6 databases on Day 1** → Operational overhead kills small teams. **Start with Postgres (+ Redis if needed)**, and introduce specialized stores only when you measure a real bottleneck.
