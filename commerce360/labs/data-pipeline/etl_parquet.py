"""Phase 12 Lab: Local ETL Pipeline (CSV -> PyArrow Parquet -> Columnar Analytics)."""

from __future__ import annotations

from pathlib import Path
import time
import pyarrow.csv as pv
import pyarrow.compute as pc
import pyarrow.parquet as pq


def run_pipeline() -> None:
    root = Path(__file__).resolve().parents[2]
    csv_path = root / "benchmarks" / "data" / "orders.csv"
    parquet_path = root / "benchmarks" / "data" / "orders.parquet"

    if not csv_path.exists():
        raise FileNotFoundError(f"Missing {csv_path}; run benchmarks/generate_dataset.py first.")

    t0 = time.perf_counter()
    table = pv.read_csv(csv_path)
    pq.write_table(table, parquet_path, compression="snappy")
    etl_ms = (time.perf_counter() - t0) * 1000

    t1 = time.perf_counter()
    # Columnar read: read ONLY category and revenue_inr columns!
    col_table = pq.read_table(parquet_path, columns=["category", "revenue_inr"])
    total_rev = pc.sum(col_table["revenue_inr"]).as_py()
    query_ms = (time.perf_counter() - t1) * 1000

    csv_kb = csv_path.stat().st_size / 1024
    pq_kb = parquet_path.stat().st_size / 1024
    print(f"[ETL] Converted {table.num_rows} rows CSV ({csv_kb:.1f} KB) -> Parquet ({pq_kb:.1f} KB) in {etl_ms:.2f} ms")
    print(f"[OLAP] Columnar sum(revenue_inr)={total_rev:,.2f} INR in {query_ms:.2f} ms")


if __name__ == "__main__":
    run_pipeline()
