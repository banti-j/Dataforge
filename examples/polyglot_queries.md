# Polyglot Queries: Same E-Commerce Domain Across 6 Databases

See how the **exact same DataForge Commerce domain** is queried in each database's native language.

---

## 1. PostgreSQL (ACID Order Checkout)
```sql
BEGIN;

UPDATE inventory
SET stock = stock - 1
WHERE sku = 'KB-75-WL' AND stock >= 1;

INSERT INTO orders (user_id, sku, total_cents)
VALUES (42, 'KB-75-WL', 12900);

COMMIT;
```
**Why Postgres?** Guarantees stock never goes negative under concurrent checkouts.

---

## 2. Redis / Valkey (Rate Limiting & Trending Leaderboard)
```redis
# Rate limit user 42 to 100 requests/min
INCR ratelimit:user:42:17330000
EXPIRE ratelimit:user:42:17330000 60

# Increment product popularity score
ZINCRBY trending_products 1 "KB-75-WL"
ZREVRANGE trending_products 0 4 WITHSCORES
```
**Why Redis/Valkey?** Atomic in-memory counters and sorted sets in <1ms.

---

## 3. MongoDB (Polymorphic Product Catalog)
```javascript
db.products.find({
  category: "electronics",
  "specs.wireless": true,
  tags: "ergonomic"
})
```
**Why MongoDB?** Nested `specs` differ per category without schema migrations.

---

## 4. ClickHouse (Real-Time Revenue Analytics)
```sql
SELECT
    toStartOfDay(event_time) AS day,
    country,
    count() AS orders,
    sum(total_cents) / 100 AS revenue_usd
FROM order_events
WHERE event_time >= now() - INTERVAL 30 DAY
GROUP BY day, country
ORDER BY revenue_usd DESC;
```
**Why ClickHouse?** Scans only `event_time`, `country`, and `total_cents` columns across millions of rows in milliseconds.

---

## 5. Neo4j (Fraud Ring Detection via Cypher)
```cypher
MATCH (u1:User {id: 42})-[:USED_CARD|SHIPPED_TO*1..3]-(u2:User)
WHERE u1 <> u2
RETURN DISTINCT u2.id AS linked_account, length(path) AS hops;
```
**Why Neo4j?** Multi-hop relationship traversal without expensive SQL self-joins.

---

## 6. Qdrant / Vector Search (Semantic Product Discovery)
```python
# Query: "something cozy for a rainy winter evening" -> embedded as [0.92, 0.05, ...]
client.search(
    collection_name="products",
    query_vector=query_embedding,
    query_filter={"must": [{"key": "in_stock", "match": {"value": True}}]},
    limit=5,
)
```
**Why Qdrant?** Finds conceptually similar items using HNSW vector distance + metadata filters.
