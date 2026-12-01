# Commerce360 — Multi-Database Engineering Platform

**Branch:** `commerce360` (Part 2 of DataForge)  
**Domain:** Smart Bicycle Retail, Wholesale, Inventory, Repair & Service Management

This branch contains the complete **Commerce360** full-stack application, Database Engineering Lab, AI/RAG service, synthetic dataset generators, and runnable multi-database labs.

See [commerce360/README.md](commerce360/README.md) for the full project guide, Docker profiles, and phase tracker, or [commerce360/docs/OPERATIONS.md](commerce360/docs/OPERATIONS.md) for Windows PowerShell startup commands.

---

## Quick Start

```powershell
# Terminal 1: Go API (:8080)
cd commerce360\backend
go run ./cmd/api

# Terminal 2: Python AI & Parquet Service (:8000)
cd commerce360\ai-service
python -m uvicorn main:app --host 127.0.0.1 --port 8000

# Terminal 3: Next.js Frontend (:3000)
cd commerce360\frontend
npm run dev
```

Open `http://localhost:3000`.
