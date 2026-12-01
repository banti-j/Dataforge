# 02. NoSQL: Key-Value, Document & Wide-Column

"NoSQL" isn't one thing — it's **three very different architectures** built to solve specific bottlenecks of traditional relational databases.

---

## 1. Redis / Valkey — In-Memory Key-Value & Data Structures

*(Note: **Valkey** is the Linux Foundation open-source fork of Redis after Redis changed its license in 2024; both share the same protocol and commands.)*

**How it works:** Keeps data in **RAM** rather than disk (with optional async snapshots/AOF), giving **sub-millisecond (<1ms)** latency. It's not just `key -> string`; it has native Hashes, Lists, Sets, Sorted Sets, Streams, and HyperLogLog.

### Use in DataForge Commerce
- **Session Store & Auth Tokens** (`SETEX session:abc 3600 ...`)
- **API Rate Limiting** (sliding window with Sorted Sets or atomic `INCR` + `EXPIRE`)
- **Real-Time Leaderboards** (`ZADD trending_products 150 "sku-42"`)
- **Pub/Sub & Job Queues** (order confirmation emails)

### When to Use
- Caching database queries, sessions, feature flags, rate limits, distributed locks.

### When NOT to Use
- As your **only** database for durable business records (RAM is expensive and persistence is secondary).

---

## 2. MongoDB — Document Store

**How it works:** Stores self-contained **JSON-like documents (BSON)** in collections. Related data is often **embedded** in one document instead of split across 5 normalized tables.

### Use in DataForge Commerce
- **Product Catalog**: A laptop has `cpu`, `ram_gb`, `screen_inches`; a t-shirt has `size`, `color`, `fabric`. Embedding specs in one document avoids sparse columns or complex EAV tables.

```json
{
  "_id": "prod_101",
  "name": "Mechanical Keyboard",
  "category": "electronics",
  "specs": { "switches": "Cherry MX Brown", "wireless": true, "layout": "75%" },
  "tags": ["gaming", "ergonomic"]
}
```

### When to Use
- **Polymorphic schemas** (every item has different attributes).
- Content management systems (CMS), product catalogs, event payloads.
- When you read/write an entire aggregate object at once.

### When NOT to Use
- Data with **many-to-many relationships** and frequent cross-entity joins (use PostgreSQL).
- Financial ledgers requiring complex multi-table relational integrity.

---

## 3. Apache Cassandra / ScyllaDB — Wide-Column Distributed NoSQL

*(**ScyllaDB** is a C++ drop-in replacement for Cassandra with much lower tail latency.)*

**How it works:** Masterless ring architecture. Every node is equal; data is partitioned by a **Partition Key** across nodes using consistent hashing. Writes go to an in-memory Memtable + append-only CommitLog, making **writes blazingly fast**.

### Use in DataForge Commerce
- **User Activity Feeds / Order Audit Logs** at massive scale (millions of writes/sec).
- **Chat Messages** partitioned by `(channel_id, message_timestamp)`.

### When to Use
- **Write-heavy workloads** (telemetry, messaging, IoT ingestion, audit trails).
- You need **linear horizontal scaling** and **zero single point of failure** across multiple regions.

### When NOT to Use
- Ad-hoc queries! In Cassandra, **you must design tables around your exact queries**. No joins, no arbitrary `WHERE` clauses without secondary indexes.
