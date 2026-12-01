# Commerce360 Code Walkthrough & Learning Exercises

## 1. End-to-End Execution Trace: "Customer Places an Order"

```text
Frontend (frontend/src/app/page.tsx: checkout())
  -> POST http://localhost:8080/api/v1/orders (JWT Bearer + idempotency_key + items)
  -> Go Router & Middleware (backend/cmd/api/main.go: withCORS -> counted -> handleOrders)
  -> Auth Verification (backend/internal/auth/auth.go: Manager.Verify)
  -> Transactional Store (backend/internal/store/store.go: Store.PlaceOrder)
       1. Check idempotency_key (return existing order if replayed)
       2. Verify stock >= quantity for every item under mutex lock
       3. Deduct stock, append StockMovement, append Order, append OutboxEvent, append AuditLog
       4. Persist atomically via temp file + os.Rename
  -> Cache Invalidation (backend/internal/cache/cache.go: Cache.Delete("products:cat=:max=0"))
  -> HTTP 201 JSON response -> Frontend updates cart & reloads live stock
```

---

## 2. File-by-File Map

| File | Purpose | Key Symbols |
| :--- | :--- | :--- |
| `labs/legacy-storage/main.go` | Phase 0 CSV/JSON CLI without a DBMS | `loadProducts`, `saveProducts`, `main` |
| `database/schemas/001_phase1_core.sql` | Phase 1 PostgreSQL schema + outbox + seed data | `products`, `branch_inventory`, `orders`, `outbox_events` |
| `backend/internal/auth/auth.go` | HMAC-SHA256 JWT signing/verification + password hashing | `Manager.Sign`, `Manager.Verify`, `HashPassword` |
| `backend/internal/cache/cache.go` | Swappable Cache interface + thread-safe in-memory fallback | `Cache`, `InMemoryCache` |
| `backend/adapters/resp_cache.go` | Raw TCP RESP2 client for Redis / Valkey / Dragonfly / EmberDB | `RESPClient.Get`, `Set`, `Delete`, `Ping` |
| `backend/adapters/http_probes.go` | TCP/HTTP health probes + ClickHouse/Qdrant REST helpers | `HTTPDatabaseProbe` |
| `backend/internal/store/store.go` | Core business logic, ACID order lock, fuzzy search, graph recommend, spatial stores | `Store.PlaceOrder`, `SearchProducts`, `Recommend`, `NearbyBranches` |
| `backend/internal/lab/lab.go` | Live DB instance scanner, coverage matrix, and real benchmark runner | `InspectInstances`, `CoverageMatrix`, `RunBenchmark` |
| `backend/cmd/api/main.go` | HTTP API server, RBAC guards, Prometheus `/metrics` | `main`, `handleOrders`, `handleLabBenchmark` |
| `ai-service/main.py` | FastAPI RAG + live stock verification + Voice + Parquet analytics | `rag_query`, `voice_assist`, `parquet_analytics` |
| `labs/embedded/offline_pos_sync.py` | SQLite offline POS + idempotent sync retry test | `run_offline_sync_demo` |
| `labs/vector-benchmark/bench_vectors.py` | Exact NumPy vs FAISS vs ChromaDB Recall@5 & latency benchmark | `run_vector_benchmark` |
| `labs/data-pipeline/etl_parquet.py` | CSV -> Snappy Parquet ETL + PyArrow columnar sum | `run_pipeline` |
| `frontend/src/app/page.tsx` | Next.js Customer Portal, Admin Portal, Database Lab & Learn tabs | `Commerce360App` |

---

## 3. Practical Learning Exercises

Try these yourself before checking Section 4:

1. **Add a New Product Category Filter**: Add a `"Kids"` bicycle in `store.go` seed data and filter by `category=Kids` in `/api/v1/products`.
2. **Replace Cache Adapter**: Start `docker compose --profile valkey up -d`, set `USE_EXTERNAL_CACHE=true`, and observe `RESPClient` serving cache hits.
3. **Test Concurrent Purchases**: Run `go test -v ./internal/store` and inspect how `PlaceOrder` prevents overselling the last bicycle.
4. **Add a New Predefined Lab Query**: Add `olap_revenue_by_category` to `handleLabSafeQuery` in `backend/cmd/api/main.go`.
5. **Run Vector Recall Benchmark**: Execute `python labs/vector-benchmark/bench_vectors.py` and compare `FAISS` vs `ChromaDB` query latency.

---

## 4. Exercise Solutions (Reference)

- **Exercise 1**: Append a `Product{ID: 108, SKU: "BIKE-KIDS-108", Category: "Kids", ...}` inside `Store.seed()` in `backend/internal/store/store.go`, delete `backend/data/commerce360_state.json`, and restart `go run ./cmd/api`.
- **Exercise 2**: In PowerShell: `$env:USE_EXTERNAL_CACHE="true"; $env:CACHE_ADDR="localhost:6379"; go run ./cmd/api`.
- **Exercise 4**: Add a `case "olap_revenue_by_category":` branch inside `handleLabSafeQuery` returning `s.store.AdminSnapshot()["revenue_by_category"]`.
