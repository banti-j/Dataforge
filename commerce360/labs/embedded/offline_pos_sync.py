"""Phase 2 Lab: Embedded SQLite Offline POS + Idempotent Sync to Central Server."""

from __future__ import annotations

import sqlite3
import uuid


def run_offline_sync_demo() -> None:
    conn = sqlite3.connect(":memory:")
    cur = conn.cursor()
    cur.execute(
        """
        CREATE TABLE local_invoices (
            idempotency_key TEXT PRIMARY KEY,
            branch_id INT NOT NULL,
            product_id INT NOT NULL,
            quantity INT NOT NULL,
            total_inr REAL NOT NULL,
            synced INT NOT NULL DEFAULT 0
        )
        """
    )

    # 1. Simulate internet outage: create 20 offline invoices in local SQLite
    for i in range(1, 21):
        cur.execute(
            "INSERT INTO local_invoices VALUES (?, ?, ?, ?, ?, 0)",
            (f"offline-branch1-{uuid.uuid4().hex[:8]}-{i}", 1, 101, 1, 8500.0),
        )
    conn.commit()
    pending = cur.execute("SELECT COUNT(*) FROM local_invoices WHERE synced = 0").fetchone()[0]
    print(f"[Offline POS] Created {pending} offline invoices in SQLite.")

    # 2. Simulate central PostgreSQL idempotency table
    central_seen_keys: set[str] = set()
    central_orders: list[str] = []

    def sync_batch() -> tuple[int, int]:
        rows = cur.execute("SELECT idempotency_key FROM local_invoices WHERE synced = 0").fetchall()
        inserted, duplicates = 0, 0
        for (key,) in rows:
            if key in central_seen_keys:
                duplicates += 1
            else:
                central_seen_keys.add(key)
                central_orders.append(key)
                inserted += 1
            cur.execute("UPDATE local_invoices SET synced = 1 WHERE idempotency_key = ?", (key,))
        conn.commit()
        return inserted, duplicates

    ins1, dup1 = sync_batch()
    print(f"[Sync Attempt 1] inserted={ins1}, duplicates={dup1}, central_total={len(central_orders)}")

    # 3. Simulate network retry of the exact same batch (reset synced flag locally)
    cur.execute("UPDATE local_invoices SET synced = 0")
    conn.commit()
    ins2, dup2 = sync_batch()
    print(f"[Sync Retry]     inserted={ins2}, duplicates={dup2}, central_total={len(central_orders)}")
    assert len(central_orders) == 20, "Duplicate invoices created on retry!"
    print("PASS: Offline sync is 100% idempotent with zero duplicates.")


if __name__ == "__main__":
    run_offline_sync_demo()
