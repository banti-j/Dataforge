# DataForge — Modern Databases & Multi-Database Engineering

> **Why aren't the project folders shown here on `main`?**  
> In Git, each branch holds a separate part of the repository. **`main`** is the clean combined entry point & architecture overview. Switch branches using the branch dropdown (`main ▾`) at the top-left of GitHub or the links below to explore each part's full codebase.

---

## Repository Branches

| Branch | Part | Direct GitHub Link | What It Contains |
| :--- | :--- | :--- | :--- |
| **`main`** | Overview | [View `main`](https://github.com/banti-j/Dataforge/tree/main) | Combined architecture, diagrams & navigation |
| **`database-learning-kit`** | **Part 1** | [Open `database-learning-kit`](https://github.com/banti-j/Dataforge/tree/database-learning-kit) | Conceptual & hands-on database selection guides (`guides/`, `examples/`, `docker-compose.yml`) |
| **`commerce360`** | **Part 2** | [Open `commerce360`](https://github.com/banti-j/Dataforge/tree/commerce360) | Full-stack **Commerce360** platform (`commerce360/`: Go API, Next.js UI, Python AI, Labs, Docs) |

---

## Part 1: Database Learning Kit (`database-learning-kit` branch)

![Part 1 Polyglot Database Architecture](assets/part1-database-architecture.svg)

### Why It Exists & What You Will Learn
Modern applications rarely rely on a single database for everything. Part 1 teaches **polyglot persistence** — understanding how 11+ database paradigms work internally, their trade-offs (CAP theorem, row vs. columnar storage, B-Trees vs. LSM-Trees vs. HNSW vs. inverted indexes), and **when to use which database and why**.

- **Guides (`guides/`):** Relational & Edge (`PostgreSQL`, `SQLite`, `Turso`), NoSQL (`Redis/Valkey`, `MongoDB`, `Cassandra/ScyllaDB`), Analytics & Time-Series (`ClickHouse`, `DuckDB`, `TimescaleDB`), Search/Graph/Vector (`OpenSearch`, `Neo4j`, `Qdrant/pgvector`), and a 5-question **Decision Framework**.
- **Runnable Sandbox (`examples/local_sandbox.py`):** Zero-dependency Python demo comparing ACID OLTP, columnar OLAP, inverted-index search, cosine vector similarity, and graph BFS.

```powershell
git checkout database-learning-kit
```

---

## Part 2: Commerce360 — Multi-Database Engineering Platform (`commerce360` branch)

![Part 2 Commerce360 System Architecture](assets/part2-commerce360-architecture.svg)

### Why It Exists & What You Will Learn
Instead of building 20 disconnected toy demos, **Commerce360** models one realistic **Smart Bicycle Retail, Wholesale, Inventory & Repair Platform** across **14 progressive engineering phases (`V0.1` → `V12.0`)**:

- **Customer Portal, RBAC Admin Portal & Interactive Database Lab** in **Next.js + TypeScript + Tailwind CSS**.
- **Golang Modular Monolith (`:8080`)** with JWT/RBAC, atomic order/stock locks, idempotent offline POS sync, fuzzy search, graph recommendations, spatial store discovery, Transactional Outbox events, Prometheus `/metrics`, and a swappable `Cache` / RESP2 TCP adapter.
- **Python FastAPI AI & Analytics Service (`:8000`)** with semantic RAG + live price/stock verification, voice assistant endpoint, and PyArrow Parquet OLAP ETL.
- **Independent Docker Compose Profiles** so limited-RAM laptops can spin up one database at a time (`postgres`, `mysql`, `mongo`, `redis`, `valkey`, `dragonfly`, `opensearch`, `qdrant`, `neo4j`, `cassandra`, `timescaledb`, `clickhouse`, `cockroachdb`).

```powershell
git checkout commerce360
```

---

## Privacy & Security Note
- Real `.env` files, private keys (`*.key`, `*.pem`), local SQLite/DB files (`*.db`, `*.sqlite`), and runtime data directories are excluded via `.gitignore` and are never committed to GitHub.
- Note that `.gitignore` itself is a standard public Git configuration file (it contains no secrets — only filename patterns telling Git what to keep private).
