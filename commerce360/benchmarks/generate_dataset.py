"""Synthetic bicycle business dataset generator for Commerce360 benchmarks & labs."""

import argparse
import csv
from datetime import datetime, timedelta
import json
from pathlib import Path
import random

SCALES = {
    "small": {"customers": 100, "products": 50, "orders": 500, "events": 2000},
    "initial": {"customers": 1000, "products": 500, "orders": 10000, "events": 50000},
}

CATEGORIES = ["Mountain", "Road", "Hybrid", "Electric", "Kids", "Helmet", "Accessory"]
BRANDS = ["Hero", "Atlas", "Hercules", "Firefox", "EMotorad", "Trek", "Btwin"]


def generate(scale: str, out_dir: Path) -> None:
    cfg = SCALES[scale]
    out_dir.mkdir(parents=True, exist_ok=True)
    rng = random.Random(42)

    # 1. Products (CSV + JSON for Phase 0, 1, 3, 10)
    products = []
    for pid in range(1, cfg["products"] + 1):
        cat = rng.choice(CATEGORIES)
        brand = rng.choice(BRANDS)
        price = rng.randint(800, 45000) if cat not in ("Helmet", "Accessory") else rng.randint(300, 3500)
        products.append(
            {
                "product_id": pid,
                "sku": f"C360-{cat[:3].upper()}-{pid:04d}",
                "name": f"{brand} {cat} {pid}",
                "category": cat,
                "price_inr": price,
                "stock": rng.randint(0, 40),
            }
        )

    with (out_dir / "products.csv").open("w", newline="", encoding="utf-8") as f:
        writer = csv.DictWriter(f, fieldnames=list(products[0].keys()))
        writer.writeheader()
        writer.writerows(products)

    with (out_dir / "products.json").open("w", encoding="utf-8") as f:
        json.dump(products, f, indent=2)

    # 2. Orders (CSV for Phase 1 & Phase 10 OLAP benchmarks)
    base_time = datetime(2026, 1, 1)
    with (out_dir / "orders.csv").open("w", newline="", encoding="utf-8") as f:
        writer = csv.writer(f)
        writer.writerow(["order_id", "customer_id", "product_id", "category", "quantity", "revenue_inr", "profit_inr", "created_at"])
        for oid in range(1, cfg["orders"] + 1):
            prod = rng.choice(products)
            qty = rng.randint(1, 3)
            rev = prod["price_inr"] * qty
            profit = round(rev * rng.uniform(0.12, 0.28), 2)
            ts = (base_time + timedelta(minutes=rng.randint(0, 400000))).isoformat()
            writer.writerow([oid, rng.randint(1, cfg["customers"]), prod["product_id"], prod["category"], qty, rev, profit, ts])

    print(f"Generated '{scale}' dataset in {out_dir}: {cfg}")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description="Generate Commerce360 synthetic datasets.")
    parser.add_argument("--scale", choices=SCALES.keys(), default="small")
    parser.add_argument("--out", type=Path, default=Path(__file__).parent / "data")
    args = parser.parse_args()
    generate(args.scale, args.out)
