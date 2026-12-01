# Commerce360 System Architecture

## 1. Actual Implemented Runtime Architecture

```mermaid
flowchart TB
    UI["Next.js Frontend (:3000)\nCustomer · Admin · Database Lab"] -->|REST + JWT| GoAPI["Go Modular Monolith (:8080)\ncmd/api/main.go"]
    UI -->|RAG & Voice| PyAI["Python FastAPI AI Service (:8000)\nai-service/main.py"]

    GoAPI --> Store["Transactional Store\ninternal/store/store.go"]
    GoAPI --> Cache["Cache Interface\ninternal/cache/cache.go"]
    GoAPI --> Lab["Benchmark & Probe Lab\ninternal/lab/lab.go"]

    Cache -.->|Optional TCP RESP2| Redis["Redis / Valkey / Dragonfly (:6379)"]
    Lab -.->|TCP/HTTP Probes| DockerDBs["Optional Docker Profiles\nPostgres · Mongo · OpenSearch · Qdrant\nNeo4j · Cassandra · ClickHouse · Timescale · Cockroach"]
    PyAI -->|Verify Live Price & Stock| GoAPI
    PyAI --> Vectors["Local Embeddings + ChromaDB / FAISS"]
    PyAI -.->|Optional LLM| Ollama["Ollama (:11434)"]
```

## 2. Order Processing & Transactional Outbox Sequence

```mermaid
sequenceDiagram
    participant C as Customer UI
    participant API as Go API (/api/v1/orders)
    participant S as Store (ACID Lock)
    participant Cache as Cache Interface
    participant Outbox as Outbox Events

    C->>API: POST /api/v1/orders (idempotency_key, items)
    API->>S: PlaceOrder(in)
    S->>S: Lock & check idempotency_key
    S->>S: Verify stock >= quantity for all items
    alt Insufficient stock
        S-->>API: ErrInsufficientStock
        API-->>C: 409 Conflict
    else Stock available
        S->>S: Deduct stock + record StockMovement + Order
        S->>Outbox: Append OrderCreated event
        S-->>API: Order confirmed (Simulated Payment)
        API->>Cache: Delete("products:cat=:max=0")
        API-->>C: 201 Created
    end
```

## 3. Cache-Aside Workflow (`GET /api/v1/products`)

```mermaid
flowchart LR
    Req["GET /api/v1/products"] --> Check{"Cache.Get(key)"}
    Check -->|HIT| ReturnHit["Return JSON (X-Cache: HIT)"]
    Check -->|MISS| ReadStore["Read Store.ListProducts()"]
    ReadStore --> Populate["Cache.Set(key, ttl=30s)"]
    Populate --> ReturnMiss["Return JSON (X-Cache: MISS)"]
```

## 4. Vector Search & Authoritative Verification (RAG)

```mermaid
flowchart LR
    Q["Customer Question + Budget"] --> Embed["embed_text() -> 8D Concept Vector"]
    Embed --> Sim["Cosine Similarity over Knowledge Docs"]
    Sim --> TopK["Top-K Candidate Docs"]
    TopK --> Verify["GET :8080/api/v1/products\nVerify Live Price & Stock"]
    Verify --> Filter["Filter by budget_inr"]
    Filter --> LLM{"Ollama Online?"}
    LLM -->|Yes| Gen["Ollama Local LLM"]
    LLM -->|No| Det["Deterministic Grounded Summary"]
```

## 5. Offline POS Sync & Local Parquet Analytics

```mermaid
flowchart LR
    POS["Offline SQLite POS\n(20 Invoices)"] -->|Reconnect Batch| Sync["POST /api/v1/sync/invoices"]
    Sync -->|Check idempotency_key| Dedup{"Already Seen?"}
    Dedup -->|Yes| Skip["Increment duplicates"]
    Dedup -->|No| Insert["Insert Order"]

    CSV["benchmarks/data/orders.csv"] -->|etl_parquet.py| PQ["orders.parquet (Snappy)"]
    PQ -->|PyArrow Columnar Read| OLAP["SUM(revenue_inr) Analytics"]
```
