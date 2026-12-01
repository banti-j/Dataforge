# Commerce360 Database Engineering Handbook

A concise, practical reference covering every database category in Commerce360 — how it works internally, when to use it, and when to avoid it.

---

## 1. Phase 0: Flat Files (CSV / JSON / XML) & Pre-Relational Models
- **Internal storage**: Sequential text records on disk (`labs/legacy-storage/products.csv`).
- **Why DBMSs were invented**: Simultaneous writers overwrite each other, mid-write crashes corrupt files, and there are no foreign-key constraints or indexes (`O(N)` full scans).
- **Historical models**:
  - **Hierarchical (IBM IMS)**: Tree of parent-child records (fast 1:N, rigid M:N).
  - **Network (IDMS)**: Pointer-linked records supporting M:N, but queries require navigating physical pointers.
  - **Object-Oriented (ObjectDB)**: Persists language objects directly; tight coupling to app classes.

## 2. Phase 1: Relational OLTP (PostgreSQL, MySQL, MariaDB, SQL Server, Oracle)
- **Storage & Indexing**: Row-oriented heap/clustered pages + B-Tree indexes (`O(log N)`). PostgreSQL uses **MVCC** (Multi-Version Concurrency Control) + **WAL** (Write-Ahead Log) for ACID transactions.
- **When to use**: Orders, payments, inventory, user accounts — anywhere strict consistency and joins matter. **PostgreSQL is the Commerce360 default.**
- **When to avoid**: Petabyte-scale OLAP aggregations or sub-ms ephemeral caching.

## 3. Phase 2: Embedded & Edge (SQLite, bbolt, RocksDB, LevelDB, LMDB, libSQL/Turso)
- **SQLite**: Single-file serverless SQL engine; ideal for offline POS (`labs/embedded/offline_pos_sync.py`), mobile, and CLI tools.
- **Embedded KV**: `RocksDB` / `LevelDB` use **LSM-Trees** (write-optimized MemTable + SSTables); `LMDB` / `bbolt` use **memory-mapped B+Trees** (ultra-fast reads).

## 4. Phase 3: Document Databases (MongoDB, CouchDB, Couchbase vs Postgres JSONB)
- **Storage**: Self-contained BSON/JSON documents. Great for polymorphic product specs (bicycles vs helmets vs e-bikes).
- **Rule**: Keep PostgreSQL `JSONB` unless document nesting, horizontal sharding, or developer ergonomics clearly favor MongoDB.

## 5. Phase 4: In-Memory Stores (Redis, Valkey, Dragonfly, EmberDB, Garnet, KeyDB, Memcached)
- **Storage**: Data in RAM with optional AOF/RDB snapshots; <1ms latency.
- **Commerce360 Adapter**: `backend/internal/cache/cache.go` + `backend/adapters/resp_cache.go` (RESP2 TCP client).
- **Rule**: Never authorize financial stock purchases from cache alone; always verify in the transactional DB.

## 6. Phase 5: Search Engines (OpenSearch, Elasticsearch, Meilisearch, Typesense)
- **Indexing**: **Inverted Index** mapping tokens → posting lists, scored with **BM25** + Levenshtein fuzzy edit distance.
- **Commerce360**: Compare `mode=substring` vs `mode=fuzzy` on `/api/v1/search`.

## 7. Phase 6: Vector Databases & RAG (`pgvector`, Qdrant, ChromaDB, Milvus, Weaviate, LanceDB, FAISS)
- **Indexing**: **HNSW** (Hierarchical Navigable Small World) graphs or IVF for Approximate Nearest Neighbor (ANN) search.
- **Library vs DBMS**: **FAISS** is an in-memory similarity library; **Qdrant / ChromaDB / pgvector** add persistence, metadata filtering, and APIs.
- **Critical Rule**: Always verify live price and stock from PostgreSQL/Go API after vector retrieval!

## 8. Phase 7–11: Graph, Wide-Column, Time-Series, Spatial, OLAP & Distributed SQL
- **Graph (Neo4j / Memgraph)**: Index-free adjacency for multi-hop co-purchase & fraud rings.
- **Wide-Column (Cassandra / ScyllaDB)**: Masterless ring, Partition Key + Clustering Key, LSM-trees + SSTables. Built for massive write throughput with known query patterns.
- **Time-Series (TimescaleDB / InfluxDB / Prometheus) & Spatial (PostGIS)**: Hypertables + time buckets; R-Tree/GiST indexes for `ST_DWithin` nearby store queries.
- **OLAP (ClickHouse / DuckDB / Parquet)**: Columnar storage + compression + vectorized SIMD scans (`labs/data-pipeline/etl_parquet.py`).
- **Distributed SQL (CockroachDB / YugabyteDB / TiDB)**: Raft consensus across nodes for multi-region ACID transactions.

## 9. Section 9: Modern & Emerging Databases
- **SurrealDB**: Multi-model (document + graph + relational) in Rust.
- **ArangoDB**: Native multi-model (document + graph + key-value).
- **Gel (formerly EdgeDB)**: Graph-relational layer over PostgreSQL with EdgeQL.
- **FoundationDB**: Distributed ordered key-value store with strict serializability (powers Apple/Snowflake metadata).
- **FerretDB**: Open-source MongoDB wire-protocol proxy backed by PostgreSQL.
- **TigerBeetle**: Purpose-built financial accounting/ledger database (1M+ TPS double-entry transfers).
- **immudb**: Cryptographically verifiable, tamper-evident immutable database using Merkle trees.
