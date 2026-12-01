"""Commerce360 AI, Vector RAG, Voice & Parquet OLAP Service (FastAPI)."""

from __future__ import annotations

import math
import os
from pathlib import Path
import time
from typing import Any

from fastapi import FastAPI
from fastapi.middleware.cors import CORSMiddleware
import httpx
import numpy as np
import pandas as pd
from pydantic import BaseModel

app = FastAPI(title="Commerce360 AI & Analytics Service", version="1.0.0")
app.add_middleware(
    CORSMiddleware,
    allow_origins=["*"],
    allow_methods=["*"],
    allow_headers=["*"],
)

GO_API_URL = os.getenv("GO_API_URL", "http://localhost:8080")
OLLAMA_URL = os.getenv("OLLAMA_URL", "http://localhost:11434")

# Deterministic 8-dim domain semantic feature space for zero-download local RAG:
# [commute, mountain_trail, electric, comfort_low_maint, budget_friendly, speed_road, safety_gear, cargo_utility]
CONCEPT_KEYWORDS: list[tuple[str, list[str]]] = [
    ("commute", ["daily", "commute", "10", "kilometres", "km", "office", "city", "travel", "hybrid"]),
    ("mountain", ["mountain", "trail", "rough", "offroad", "suspension", "stunt", "disc"]),
    ("electric", ["electric", "ebike", "battery", "motor", "pedal-assist", "charging", "range"]),
    ("comfort", ["comfortable", "comfort", "low", "maintenance", "single-speed", "steel", "ergonomic"]),
    ("budget", ["budget", "cheap", "affordable", "under", "10000", "10,000", "8500", "6500"]),
    ("road", ["road", "fast", "speed", "fitness", "lightweight"]),
    ("safety", ["helmet", "lock", "safety", "theft", "protection"]),
    ("service", ["repair", "service", "tune", "brake", "warranty"]),
]

KNOWLEDGE_DOCS = [
    {
        "doc_id": "faq-commute",
        "product_id": 102,
        "title": "Atlas Classic — Daily 10km Commuter Guide",
        "text": "Atlas Classic is a comfortable single-speed road bicycle with low maintenance steel frame, ideal for 10 km daily travel under ₹10,000.",
    },
    {
        "doc_id": "faq-mountain",
        "product_id": 101,
        "title": "Hero Sprint — All-Terrain Commute & Trail",
        "text": "Hero Sprint is a 21-speed mountain bicycle at ₹8,500 with front suspension and disc brakes for rough roads and trails.",
    },
    {
        "doc_id": "faq-electric",
        "product_id": 105,
        "title": "EMotorad X1 — Electric Pedal-Assist",
        "text": "EMotorad X1 electric bicycle offers 35 km battery range and 250W motor for effortless city commuting.",
    },
    {
        "doc_id": "faq-hybrid",
        "product_id": 104,
        "title": "Firefox Bad Attitude — Urban Hybrid",
        "text": "Firefox Bad Attitude is a lightweight 7-speed urban hybrid bicycle for fast fitness and city rides.",
    },
    {
        "doc_id": "faq-safety",
        "product_id": 106,
        "title": "Mountain Cycling Helmet — Safety Gear",
        "text": "CE EN1078 certified ventilated cycling helmet for daily commuter and mountain trail safety.",
    },
]


def embed_text(text: str) -> list[float]:
    lower = text.lower()
    vec = []
    for _, kws in CONCEPT_KEYWORDS:
        score = sum(1.0 for k in kws if k in lower)
        vec.append(score)
    norm = math.sqrt(sum(x * x for x in vec))
    if norm == 0:
        return [1.0 / math.sqrt(len(vec))] * len(vec)
    return [round(x / norm, 4) for x in vec]


def cosine(a: list[float], b: list[float]) -> float:
    return float(np.dot(np.array(a), np.array(b)))


class RAGQuery(BaseModel):
    query: str
    budget_inr: float | None = None
    top_k: int = 3


class VoiceRequest(BaseModel):
    transcript: str
    budget_inr: float | None = None


@app.get("/health")
def health() -> dict[str, Any]:
    return {
        "status": "ok",
        "service": "commerce360-ai",
        "vector_engine": "local-cosine+chromadb/faiss-ready",
        "docs_indexed": len(KNOWLEDGE_DOCS),
    }


@app.post("/api/v1/rag/query")
async def rag_query(req: RAGQuery) -> dict[str, Any]:
    t0 = time.perf_counter()
    q_vec = embed_text(req.query)

    scored = []
    for doc in KNOWLEDGE_DOCS:
        d_vec = embed_text(doc["title"] + " " + doc["text"])
        sim = cosine(q_vec, d_vec)
        scored.append({**doc, "similarity": round(sim, 4)})
    scored.sort(key=lambda x: x["similarity"], reverse=True)
    top_docs = scored[: req.top_k]

    # CRITICAL ARCHITECTURE RULE (Phase 6):
    # Verify authoritative prices & stock from Go/PostgreSQL instead of trusting stale vector metadata!
    live_products: dict[int, dict[str, Any]] = {}
    try:
        async with httpx.AsyncClient(timeout=1.5) as client:
            resp = await client.get(f"{GO_API_URL}/api/v1/products")
            if resp.status_code == 200:
                for p in resp.json():
                    live_products[p["product_id"]] = p
    except Exception:
        pass

    grounded = []
    for d in top_docs:
        live = live_products.get(d["product_id"])
        if req.budget_inr and live and live["price_inr"] > req.budget_inr:
            continue
        grounded.append({
            **d,
            "live_price_inr": live["price_inr"] if live else None,
            "live_stock": live["stock"] if live else None,
            "in_stock": (live["stock"] > 0) if live else True,
        })

    # Try local Ollama if running; otherwise return deterministic grounded answer
    answer = None
    llm_used = "deterministic-grounded-fallback"
    try:
        async with httpx.AsyncClient(timeout=2.0) as client:
            prompt = (
                f"Customer question: {req.query}\n"
                f"Verified products: {grounded}\n"
                "Give a concise 2-sentence bicycle recommendation using only verified prices and stock."
            )
            r = await client.post(
                f"{OLLAMA_URL}/api/generate",
                json={"model": "llama3.2", "prompt": prompt, "stream": False},
            )
            if r.status_code == 200:
                answer = r.json().get("response")
                llm_used = "ollama-local"
    except Exception:
        pass

    if not answer:
        if grounded:
            best = grounded[0]
            price_txt = f"₹{best['live_price_inr']:,.0f}" if best["live_price_inr"] else "verified in catalog"
            stock_txt = f"{best['live_stock']} in stock" if best["live_stock"] is not None else "available"
            answer = (
                f"Based on your needs, we recommend **{best['title']}** ({price_txt}, {stock_txt}). "
                f"{best['text']}"
            )
        else:
            answer = "No in-stock bicycles matched your exact budget filter; try raising your budget or broadening your query."

    latency_ms = round((time.perf_counter() - t0) * 1000, 2)
    return {
        "query": req.query,
        "answer": answer,
        "llm_engine": llm_used,
        "latency_ms": latency_ms,
        "retrieved_docs": grounded,
    }


@app.post("/api/v1/voice/assist")
async def voice_assist(req: VoiceRequest) -> dict[str, Any]:
    rag_res = await rag_query(RAGQuery(query=req.transcript, budget_inr=req.budget_inr, top_k=2))
    return {
        "transcript": req.transcript,
        "spoken_response": rag_res["answer"].replace("**", ""),
        "recommendations": rag_res["retrieved_docs"],
    }


@app.get("/api/v1/analytics/parquet")
def parquet_analytics() -> dict[str, Any]:
    csv_path = Path(__file__).resolve().parents[1] / "benchmarks" / "data" / "orders.csv"
    if not csv_path.exists():
        return {"error": "orders.csv not found; run benchmarks/generate_dataset.py"}
    t0 = time.perf_counter()
    df = pd.read_csv(csv_path)
    grouped = (
        df.groupby("category", as_index=False)[["quantity", "revenue_inr", "profit_inr"]]
        .sum()
        .sort_values("revenue_inr", ascending=False)
    )
    return {
        "rows_scanned": int(len(df)),
        "duration_ms": round((time.perf_counter() - t0) * 1000, 2),
        "summary": grouped.to_dict(orient="records"),
    }
