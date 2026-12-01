# 01. Relational (OLTP) & Edge Databases

## Core Concept: Row-Oriented Storage & ACID Transactions

Relational databases store data in **tables (rows and columns)** with **foreign keys** and **ACID guarantees**:
- **Atomicity**: All-or-nothing transactions (e.g., debit buyer + credit seller).
- **Consistency**: Constraints (unique emails, non-negative stock) are never violated.
- **Isolation**: Concurrent transactions don't corrupt each other.
- **Durability**: Committed data survives crashes via Write-Ahead Logging (WAL).

---

## 1. PostgreSQL — The Modern Default

**What it is:** An enterprise-grade, open-source object-relational database. Today, Postgres is effectively a **multi-model platform** thanks to extensions (`JSONB` for documents, `pgvector` for AI embeddings, `PostGIS` for geospatial, `TimescaleDB` for time-series).

### Use in DataForge Commerce
- `users`, `orders`, `order_items`, `payments`, `inventory`
- Any workflow where losing or duplicating a row is unacceptable (checkout, refunds, ledger).

### When to Use PostgreSQL
- **90% of new applications** (SaaS, e-commerce, fintech, internal tools).
- You need strict data integrity, joins, and transactions.
- You want JSON flexibility (`JSONB`) *and* relational structure in one place.

### When NOT to Use PostgreSQL
- Analytical `GROUP BY` / `SUM` scans over **billions of rows** (use ClickHouse/DuckDB).
- Extreme multi-region active-active write throughput (use Cassandra/ScyllaDB or CockroachDB/Spanner).
- Sub-millisecond ephemeral cache / rate-limiting (use Redis/Valkey).

---

## 2. SQLite & Turso (libSQL) — Embedded & Edge Relational

**What they are:**
- **SQLite**: A single-file, serverless SQL engine embedded directly inside your application process. Zero network hop!
- **Turso (libSQL)**: A modern fork/evolution of SQLite built for the **cloud and edge**. It lets you embed read-replicas close to users globally (or create a separate database per tenant) while syncing to a primary.

### Use in DataForge Commerce
- Offline-first mobile cart / POS (Point of Sale) terminal syncing when online.
- Per-tenant isolated databases in multi-tenant SaaS.

### When to Use SQLite / Turso
- Mobile apps, desktop apps, CLI tools, IoT devices.
- Read-heavy edge APIs (Cloudflare Workers, Vercel Edge, Fly.io) needing <5ms reads.
- Multi-tenant apps where **database-per-user** simplifies isolation and backups.

### When NOT to Use SQLite (Standalone)
- High-concurrency write workloads from multiple app servers (single-writer lock per file).
- Very large multi-terabyte datasets.
