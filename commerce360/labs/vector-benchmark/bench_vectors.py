"""Phase 6 Lab: Vector Retrieval Benchmark (FAISS vs ChromaDB vs Exact NumPy Cosine)."""

from __future__ import annotations

import time
import chromadb
import faiss
import numpy as np


def run_vector_benchmark(n_docs: int = 2000, dim: int = 64, n_queries: int = 50, top_k: int = 5) -> None:
    rng = np.random.default_rng(42)
    docs = rng.normal(size=(n_docs, dim)).astype("float32")
    docs /= np.linalg.norm(docs, axis=1, keepdims=True)

    queries = rng.normal(size=(n_queries, dim)).astype("float32")
    queries /= np.linalg.norm(queries, axis=1, keepdims=True)

    # 1. Exact NumPy Cosine (Ground Truth)
    t0 = time.perf_counter()
    gt_indices = []
    for q in queries:
        sims = docs @ q
        gt_indices.append(set(np.argsort(-sims)[:top_k].tolist()))
    exact_ms = (time.perf_counter() - t0) * 1000

    # 2. FAISS IndexFlatIP
    t_build = time.perf_counter()
    index = faiss.IndexFlatIP(dim)
    index.add(docs)
    faiss_build_ms = (time.perf_counter() - t_build) * 1000

    t_q = time.perf_counter()
    _, faiss_ids = index.search(queries, top_k)
    faiss_query_ms = (time.perf_counter() - t_q) * 1000
    faiss_recall = np.mean([len(set(faiss_ids[i].tolist()) & gt_indices[i]) / top_k for i in range(n_queries)])

    # 3. ChromaDB (In-memory EphemeralClient)
    client = chromadb.EphemeralClient()
    coll = client.create_collection("c360_bench", metadata={"hnsw:space": "cosine"})
    t_cb = time.perf_counter()
    coll.add(
        ids=[str(i) for i in range(n_docs)],
        embeddings=docs.tolist(),
    )
    chroma_build_ms = (time.perf_counter() - t_cb) * 1000

    t_cq = time.perf_counter()
    res = coll.query(query_embeddings=queries.tolist(), n_results=top_k)
    chroma_query_ms = (time.perf_counter() - t_cq) * 1000
    chroma_recall = np.mean(
        [len({int(x) for x in res["ids"][i]} & gt_indices[i]) / top_k for i in range(n_queries)]
    )

    print(f"Vector Benchmark (docs={n_docs}, dim={dim}, queries={n_queries}, top_k={top_k})")
    print(f"  Exact NumPy : query={exact_ms:.2f}ms, recall@{top_k}=1.000")
    print(f"  FAISS FlatIP: build={faiss_build_ms:.2f}ms, query={faiss_query_ms:.2f}ms, recall@{top_k}={faiss_recall:.3f}")
    print(f"  Chroma HNSW : build={chroma_build_ms:.2f}ms, query={chroma_query_ms:.2f}ms, recall@{top_k}={chroma_recall:.3f}")


if __name__ == "__main__":
    run_vector_benchmark()
