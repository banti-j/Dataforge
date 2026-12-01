# Commerce360 Operations & Startup Guide (Windows PowerShell)

## 1. Local Startup (No Docker Required)

Open 3 PowerShell terminals inside `C:\Users\Banti Joarder\Desktop\Dataforge\commerce360`:

### Terminal 1 — Go Backend API (`:8080`)
```powershell
cd backend
go run ./cmd/api
```

### Terminal 2 — Python AI & Analytics Service (`:8000`)
```powershell
cd ai-service
python -m uvicorn main:app --host 127.0.0.1 --port 8000
```
*(Open `http://localhost:8000/health` in your browser — on Windows, `0.0.0.0` is not a valid browser URL and gives `ERR_ADDRESS_INVALID`.)*

### Terminal 3 — Next.js Frontend (`:3000`)
```powershell
cd frontend
npm run dev
```

Open `http://localhost:3000` in your browser.

---

## 2. Running Individual Databases with Docker Profiles

Start Docker Desktop first, then launch only the database you are studying:

```powershell
# Start PostgreSQL
docker compose --profile postgres up -d

# Check logs / stop
docker compose --profile postgres logs -f
docker compose --profile postgres down
```

Available profiles: `postgres`, `mysql`, `mongo`, `redis`, `valkey`, `dragonfly`, `opensearch`, `qdrant`, `neo4j`, `cassandra`, `timescaledb`, `clickhouse`, `cockroachdb`.

---

## 3. Backup & Restore (PostgreSQL Profile)

```powershell
# Backup
docker exec c360-postgres pg_dump -U commerce360 commerce360 > backup.sql

# Restore
Get-Content backup.sql | docker exec -i c360-postgres psql -U commerce360 -d commerce360
```

---

## 4. Security & Monitoring
- **JWT Auth & RBAC**: Implemented in `backend/internal/auth/auth.go` (`owner`, `manager`, `cashier`, `mechanic`, `customer`).
- **Safe Query Lab**: `/api/v1/lab/query` only executes whitelisted `query_id` handlers — never raw user SQL.
- **Prometheus Metrics**: Scrape `http://localhost:8080/metrics`.
