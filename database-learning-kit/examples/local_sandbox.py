"""DataForge Local Sandbox: Interactive demonstration of 5 database paradigms.

Uses only the Python standard library so you can run it immediately with zero setup:
    python examples/local_sandbox.py
"""

from collections import defaultdict, deque
import math
import sqlite3


def demo_relational_oltp() -> None:
    """Demonstrates ACID transactions & foreign-key integrity (PostgreSQL / SQLite)."""
    print("\n=== 1. RELATIONAL OLTP (SQLite / PostgreSQL model) ===")
    conn = sqlite3.connect(":memory:")
    cur = conn.cursor()
    cur.execute("PRAGMA foreign_keys = ON;")
    cur.execute("CREATE TABLE inventory (sku TEXT PRIMARY KEY, stock INT CHECK (stock >= 0));")
    cur.execute("CREATE TABLE orders (id INTEGER PRIMARY KEY, sku TEXT REFERENCES inventory(sku));")
    cur.execute("INSERT INTO inventory VALUES ('KB-75', 1);")
    conn.commit()

    # Successful atomic order
    with conn:
        cur.execute("UPDATE inventory SET stock = stock - 1 WHERE sku = 'KB-75';")
        cur.execute("INSERT INTO orders (sku) VALUES ('KB-75');")
    print("Order 1 succeeded. Remaining stock:", cur.execute("SELECT stock FROM inventory").fetchone()[0])

    # Second order violates CHECK (stock >= 0) -> rolls back automatically
    try:
        with conn:
            cur.execute("UPDATE inventory SET stock = stock - 1 WHERE sku = 'KB-75';")
            cur.execute("INSERT INTO orders (sku) VALUES ('KB-75');")
    except sqlite3.IntegrityError as exc:
        print("Order 2 rolled back by ACID constraint:", exc)
    conn.close()


def demo_columnar_olap() -> None:
    """Contrasts row-oriented storage vs columnar storage (ClickHouse / DuckDB model)."""
    print("\n=== 2. COLUMNAR OLAP (ClickHouse / DuckDB model) ===")
    # Row store: every record is bundled together
    rows = [
        {"id": 1, "user": "alice", "country": "IN", "amount": 120},
        {"id": 2, "user": "bob", "country": "US", "amount": 80},
        {"id": 3, "user": "carol", "country": "IN", "amount": 200},
    ]
    # Column store: each column is stored contiguously
    columns = {
        "country": ["IN", "US", "IN"],
        "amount": [120, 80, 200],
    }

    # Aggregation: SUM(amount) WHERE country = 'IN'
    # Columnar engine ignores 'id' and 'user' completely!
    total_in = sum(amt for c, amt in zip(columns["country"], columns["amount"]) if c == "IN")
    print(f"Total IN revenue (read only 2 columns out of {len(rows[0])}): ${total_in}")


def demo_inverted_index_search() -> None:
    """Demonstrates how Elasticsearch/OpenSearch inverted indexes work."""
    print("\n=== 3. INVERTED INDEX SEARCH (Elasticsearch / OpenSearch model) ===")
    docs = {
        1: "Wireless Mechanical Keyboard RGB",
        2: "Ergonomic Wireless Mouse",
        3: "Fleece Winter Blanket",
    }
    inverted_index: dict[str, set[int]] = defaultdict(set)
    for doc_id, text in docs.items():
        for token in text.lower().split():
            inverted_index[token].add(doc_id)

    query_tokens = ["wireless", "keyboard"]
    matches = set.intersection(*(inverted_index[t] for t in query_tokens))
    print(f"Query {query_tokens} matched doc IDs {matches}: {[docs[i] for i in matches]}")


def demo_vector_search() -> None:
    """Demonstrates cosine similarity search (Qdrant / pgvector model)."""
    print("\n=== 4. VECTOR SIMILARITY SEARCH (Qdrant / pgvector model) ===")
    # Toy 4D embeddings: [cozy, tech, outdoor, kitchen]
    catalog = {
        "Fleece Blanket": [0.95, 0.02, 0.10, 0.05],
        "Spiced Chai Tea": [0.85, 0.00, 0.05, 0.60],
        "Mechanical Keyboard": [0.05, 0.98, 0.00, 0.00],
        "Camping Tent": [0.20, 0.10, 0.95, 0.05],
    }
    query_vec = [0.90, 0.00, 0.05, 0.30]  # "something warm and cozy for a rainy evening"

    def cosine_sim(a: list[float], b: list[float]) -> float:
        dot = sum(x * y for x, y in zip(a, b))
        norm = math.sqrt(sum(x * x for x in a)) * math.sqrt(sum(y * y for y in b))
        return dot / norm if norm else 0.0

    ranked = sorted(
        ((name, cosine_sim(query_vec, vec)) for name, vec in catalog.items()),
        key=lambda item: item[1],
        reverse=True,
    )
    print("Top semantic matches:")
    for name, score in ranked[:2]:
        print(f"  - {name}: similarity={score:.3f}")


def demo_graph_traversal() -> None:
    """Demonstrates multi-hop graph traversal (Neo4j model)."""
    print("\n=== 5. GRAPH TRAVERSAL (Neo4j model) ===")
    # Adjacency list: User <-> Shared Device/Card <-> Other User
    graph = {
        "user:alice": ["card:9911", "addr:blr_1"],
        "card:9911": ["user:alice", "user:bob"],
        "user:bob": ["card:9911", "device:xyz"],
        "device:xyz": ["user:bob", "user:mallory"],
        "user:mallory": ["device:xyz"],
    }

    start = "user:alice"
    visited = {start}
    queue = deque([(start, 0)])
    linked_users = []

    while queue:
        node, hops = queue.popleft()
        if node.startswith("user:") and node != start:
            linked_users.append((node, hops))
        for neighbor in graph.get(node, []):
            if neighbor not in visited:
                visited.add(neighbor)
                queue.append((neighbor, hops + 1))

    print(f"Accounts connected to {start} (fraud ring check): {linked_users}")


if __name__ == "__main__":
    demo_relational_oltp()
    demo_columnar_olap()
    demo_inverted_index_search()
    demo_vector_search()
    demo_graph_traversal()
    print("\nAll 5 paradigms demonstrated successfully!")
