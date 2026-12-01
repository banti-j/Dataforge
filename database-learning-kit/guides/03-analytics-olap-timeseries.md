# 03. Analytics (OLAP) & Time-Series Databases

## Row-Oriented (OLTP) vs. Columnar (OLAP)

```text
Row-Oriented (Postgres):  [id=1, user=A, amount=50, country=IN] [id=2, user=B, amount=90, country=US]
Columnar (ClickHouse):    id:[1,2]  user:[A,B]  amount:[50,90]  country:[IN,US]
```

If you run `SELECT SUM(amount) FROM orders`:
- **Postgres** must read entire rows from disk (including unused columns).
- **ClickHouse / DuckDB** reads **only** the `amount` column, compresses identical values together (e.g., `country`), and processes them with CPU SIMD vectorization — often **100x–1000x faster** for aggregations.

---

## 1. ClickHouse — Real-Time Columnar OLAP

**How it works:** Distributed columnar database designed for sub-second analytical queries over **billions/trillions of rows**.

### Use in DataForge Commerce
- **Clickstream & Funnel Analytics**: "Conversion rate by country, device, and campaign over the last 90 days."
- **Real-Time Seller Dashboards**: Aggregating millions of page views and orders live.

### When to Use
- User-facing analytics dashboards, log/trace analytics, ad-tech, high-volume event tracking.

### When NOT to Use
- Frequent single-row `UPDATE` or `DELETE` operations (OLAP engines batch/merge immutable data parts).
- Transactional checkout flows.

---

## 2. DuckDB — Embedded In-Process OLAP ("The SQLite of Analytics")

**How it works:** Runs **inside your Python/Node/CLI process** with zero server setup. Reads **Parquet, CSV, JSON, and S3** files directly using vectorized columnar execution.

### Use in DataForge Commerce
- Data science / BI scripts analyzing 10GB of exported order Parquet files on a laptop.
- Lightweight backend analytics without paying for or managing a ClickHouse/Snowflake cluster.

### When to Use
- Local data engineering, ETL pipelines, querying Parquet/CSV files with SQL, notebook exploration.

### When NOT to Use
- High-concurrency multi-user web applications writing simultaneously.

---

## 3. TimescaleDB — Time-Series on PostgreSQL

*(Other notable dedicated time-series DBs: **InfluxDB**, **QuestDB**.)*

**How it works:** TimescaleDB is a PostgreSQL extension that automatically partitions data into **hypertables** by time chunks, adds **90%+ columnar compression** for older chunks, and provides SQL helpers like `time_bucket('5 minutes', ts)` and continuous aggregates.

### Use in DataForge Commerce
- **Warehouse IoT Sensors**: Temperature & humidity readings every 5 seconds from cold-storage units.
- **Infrastructure Metrics**: API latency & CPU usage over time.

### When to Use
- Timestamped metrics, IoT telemetry, financial tick data — especially when you want to **JOIN** time-series data with relational metadata (e.g., joining `sensor_readings` with `warehouses`).

### When NOT to Use
- Non-temporal data or unstructured document/graph workloads.
