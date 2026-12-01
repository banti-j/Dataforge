package lab

import (
	"context"
	"fmt"
	"math"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"commerce360/backend/adapters"
	"commerce360/backend/internal/cache"
)

type DBInstanceStatus struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Category string `json:"category"`
	Port     string `json:"port"`
	Profile  string `json:"profile"`
	Online   bool   `json:"online"`
	Mode     string `json:"mode"`
}

type CoverageEntry struct {
	Technology string `json:"technology"`
	Category   string `json:"category"`
	Phase      string `json:"phase"`
	Status     string `json:"status"` // integrated | runnable_lab | verified_comparative | documented_conceptual | blocked_docker_offline
	Notes      string `json:"notes"`
}

type BenchmarkResult struct {
	Workload      string  `json:"workload"`
	Engine        string  `json:"engine"`
	DatasetSize   int     `json:"dataset_size"`
	Concurrency   int     `json:"concurrency"`
	OpsPerSec     float64 `json:"ops_per_sec"`
	P50LatencyMS  float64 `json:"p50_latency_ms"`
	P95LatencyMS  float64 `json:"p95_latency_ms"`
	P99LatencyMS  float64 `json:"p99_latency_ms"`
	DurationMS    float64 `json:"duration_ms"`
	Notes         string  `json:"notes"`
}

type Lab struct {
	probe *adapters.HTTPDatabaseProbe
	cache cache.Cache
}

func NewLab(c cache.Cache) *Lab {
	return &Lab{
		probe: adapters.NewHTTPDatabaseProbe(),
		cache: c,
	}
}

func (l *Lab) InspectInstances(ctx context.Context) []DBInstanceStatus {
	targets := []struct {
		id, name, cat, addr, profile, mode string
	}{
		{"postgres", "PostgreSQL 16 (pgvector)", "Relational / OLTP", "localhost:5432", "postgres", "docker"},
		{"mysql", "MySQL 8.4", "Relational / OLTP", "localhost:3306", "mysql", "docker"},
		{"mongo", "MongoDB 7", "Document", "localhost:27017", "mongo", "docker"},
		{"redis", "Redis / Valkey / Dragonfly", "In-Memory KV", "localhost:6379", "redis", "docker"},
		{"opensearch", "OpenSearch 2.17", "Search Engine", "localhost:9200", "opensearch", "docker"},
		{"qdrant", "Qdrant", "Vector DB", "localhost:6333", "qdrant", "docker"},
		{"neo4j", "Neo4j 5", "Graph DB", "localhost:7687", "neo4j", "docker"},
		{"cassandra", "Apache Cassandra 5", "Wide-Column", "localhost:9042", "cassandra", "docker"},
		{"timescaledb", "TimescaleDB", "Time-Series", "localhost:5433", "timescaledb", "docker"},
		{"clickhouse", "ClickHouse 24", "Columnar OLAP", "localhost:8123", "clickhouse", "docker"},
		{"cockroachdb", "CockroachDB 24", "Distributed SQL", "localhost:26257", "cockroachdb", "docker"},
		{"ai-service", "Python AI + Chroma/FAISS/SQLite", "Embedded AI & OLAP", "localhost:8000", "local", "local-process"},
	}

	out := make([]DBInstanceStatus, 0, len(targets))
	for _, t := range targets {
		online := l.probe.CheckTCP(t.addr)
		out = append(out, DBInstanceStatus{
			ID:       t.id,
			Name:     t.name,
			Category: t.cat,
			Port:     t.addr,
			Profile:  t.profile,
			Online:   online,
			Mode:     t.mode,
		})
	}
	_ = ctx
	return out
}

func (l *Lab) CoverageMatrix() []CoverageEntry {
	return []CoverageEntry{
		{Technology: "CSV / JSON / XML", Category: "File Storage", Phase: "Phase 0", Status: "integrated", Notes: "Runnable Go CLI in labs/legacy-storage"},
		{Technology: "PostgreSQL", Category: "Relational OLTP", Phase: "Phase 1", Status: "runnable_lab", Notes: "Full schema 001_phase1_core.sql + Docker profile"},
		{Technology: "MySQL / MariaDB / SQL Server / Oracle", Category: "Relational OLTP", Phase: "Phase 1", Status: "documented_conceptual", Notes: "MySQL Docker profile ready; SQL Server/Oracle comparative notes"},
		{Technology: "SQLite", Category: "Embedded Relational", Phase: "Phase 2", Status: "runnable_lab", Notes: "Offline POS sync simulator in labs/embedded"},
		{Technology: "bbolt / RocksDB / LevelDB / LMDB / libSQL", Category: "Embedded KV / Edge", Phase: "Phase 2", Status: "documented_conceptual", Notes: "Ordered KV concepts & comparative guide"},
		{Technology: "MongoDB / CouchDB / Couchbase", Category: "Document", Phase: "Phase 3", Status: "runnable_lab", Notes: "Docker profile + JSONB vs Document comparison"},
		{Technology: "Redis / Valkey / Dragonfly", Category: "In-Memory Cache", Phase: "Phase 4", Status: "integrated", Notes: "Common Cache interface + real RESP2 TCP adapter"},
		{Technology: "EmberDB / Garnet / KeyDB / Memcached", Category: "In-Memory Cache", Phase: "Phase 4", Status: "documented_conceptual", Notes: "Benchmarked/compared via Cache interface notes"},
		{Technology: "OpenSearch / Elasticsearch", Category: "Full-Text Search", Phase: "Phase 5", Status: "runnable_lab", Notes: "Docker profile + live fuzzy/inverted-index search in API"},
		{Technology: "ChromaDB / FAISS", Category: "Vector DB / Library", Phase: "Phase 6", Status: "runnable_lab", Notes: "Installed locally in Python + vector benchmark lab"},
		{Technology: "Qdrant / pgvector", Category: "Vector DB", Phase: "Phase 6", Status: "runnable_lab", Notes: "Docker profiles + REST probe + RAG pipeline"},
		{Technology: "Neo4j / Memgraph / JanusGraph", Category: "Graph DB", Phase: "Phase 7", Status: "runnable_lab", Notes: "Neo4j Docker profile + Cypher & in-app graph recommendations"},
		{Technology: "Cassandra / ScyllaDB / DynamoDB", Category: "Wide-Column", Phase: "Phase 8", Status: "runnable_lab", Notes: "Cassandra Docker profile + partition-key schema"},
		{Technology: "TimescaleDB / PostGIS / Prometheus", Category: "Time-Series & Spatial", Phase: "Phase 9", Status: "integrated", Notes: "Prometheus /metrics endpoint + Haversine/PostGIS store lookup"},
		{Technology: "DuckDB / ClickHouse / Parquet", Category: "Analytical OLAP", Phase: "Phase 10", Status: "runnable_lab", Notes: "ClickHouse Docker profile + PyArrow Parquet pipeline"},
		{Technology: "CockroachDB / YugabyteDB / TiDB", Category: "Distributed SQL", Phase: "Phase 11", Status: "runnable_lab", Notes: "CockroachDB Docker profile + Raft/retries guide"},
		{Technology: "SurrealDB / ArangoDB / Gel / FoundationDB / FerretDB / TigerBeetle / immudb", Category: "Modern Emerging", Phase: "Section 9", Status: "documented_conceptual", Notes: "Comparative research module in docs/DATABASE_HANDBOOK.md"},
	}
}

func (l *Lab) RunBenchmark(workload string, datasetSize, concurrency int) []BenchmarkResult {
	if datasetSize <= 0 || datasetSize > 200000 {
		datasetSize = 10000
	}
	if concurrency <= 0 || concurrency > 32 {
		concurrency = 4
	}

	switch workload {
	case "cache":
		return []BenchmarkResult{l.benchInMemoryCache(datasetSize, concurrency)}
	case "olap":
		return l.benchRowVsColumnar(datasetSize)
	case "search":
		return l.benchSubstringVsInverted(datasetSize)
	case "concurrency":
		return []BenchmarkResult{l.benchConcurrentStock(concurrency)}
	default:
		out := []BenchmarkResult{l.benchInMemoryCache(datasetSize, concurrency)}
		out = append(out, l.benchRowVsColumnar(datasetSize)...)
		out = append(out, l.benchSubstringVsInverted(datasetSize)...)
		return out
	}
}

func (l *Lab) benchInMemoryCache(n, concurrency int) BenchmarkResult {
	ctx := context.Background()
	latencies := make([]float64, n)
	var idx atomic.Int64
	start := time.Now()
	var wg sync.WaitGroup
	perWorker := n / concurrency
	for w := 0; w < concurrency; w++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for i := 0; i < perWorker; i++ {
				t0 := time.Now()
				key := fmt.Sprintf("bench:%d:%d", workerID, i%500)
				_ = l.cache.Set(ctx, key, `{"price":8500}`, 30*time.Second)
				_, _ = l.cache.Get(ctx, key)
				pos := idx.Add(1) - 1
				if int(pos) < len(latencies) {
					latencies[pos] = float64(time.Since(t0).Microseconds()) / 1000.0
				}
			}
		}(w)
	}
	wg.Wait()
	elapsed := time.Since(start)
	count := int(idx.Load())
	p50, p95, p99 := percentiles(latencies[:count])
	return BenchmarkResult{
		Workload:     "cache_set_get",
		Engine:       "Go InMemoryCache (swap with RESP Redis/Valkey when Docker is up)",
		DatasetSize:  count,
		Concurrency:  concurrency,
		OpsPerSec:    math.Round(float64(count) / elapsed.Seconds()),
		P50LatencyMS: p50,
		P95LatencyMS: p95,
		P99LatencyMS: p99,
		DurationMS:   round2(float64(elapsed.Microseconds()) / 1000.0),
		Notes:        "Real measured in-process goroutine benchmark",
	}
}

func (l *Lab) benchRowVsColumnar(n int) []BenchmarkResult {
	type row struct {
		id       int
		customer int
		category string
		revenue  float64
	}
	rows := make([]row, n)
	colCategory := make([]string, n)
	colRevenue := make([]float64, n)
	cats := []string{"Mountain", "Road", "Electric", "Helmet"}
	for i := 0; i < n; i++ {
		c := cats[i%len(cats)]
		rev := float64(1000 + (i%20)*500)
		rows[i] = row{id: i, customer: i % 500, category: c, revenue: rev}
		colCategory[i] = c
		colRevenue[i] = rev
	}

	tRow := time.Now()
	rowSum := make(map[string]float64, 4)
	for _, r := range rows {
		rowSum[r.category] += r.revenue
	}
	rowElapsed := time.Since(tRow)

	tCol := time.Now()
	colSum := make(map[string]float64, 4)
	for i := 0; i < n; i++ {
		colSum[colCategory[i]] += colRevenue[i]
	}
	colElapsed := time.Since(tCol)

	return []BenchmarkResult{
		{
			Workload:    "olap_group_by",
			Engine:      "Row-Oriented Scan (OLTP pattern)",
			DatasetSize: n,
			Concurrency: 1,
			OpsPerSec:   math.Round(float64(n) / math.Max(rowElapsed.Seconds(), 1e-6)),
			DurationMS:  round2(float64(rowElapsed.Microseconds()) / 1000.0),
			Notes:       fmt.Sprintf("Mountain sum=%.0f", rowSum["Mountain"]),
		},
		{
			Workload:    "olap_group_by",
			Engine:      "Columnar Scan (ClickHouse/DuckDB pattern)",
			DatasetSize: n,
			Concurrency: 1,
			OpsPerSec:   math.Round(float64(n) / math.Max(colElapsed.Seconds(), 1e-6)),
			DurationMS:  round2(float64(colElapsed.Microseconds()) / 1000.0),
			Notes:       fmt.Sprintf("Mountain sum=%.0f", colSum["Mountain"]),
		},
	}
}

func (l *Lab) benchSubstringVsInverted(n int) []BenchmarkResult {
	docs := make([]string, n)
	inv := make(map[string][]int)
	words := []string{"hero sprint mountain", "atlas road commuter", "emotorad electric range", "cycling helmet safety"}
	for i := 0; i < n; i++ {
		d := words[i%len(words)] + fmt.Sprintf(" model-%d", i)
		docs[i] = d
		for _, tok := range strings.Fields(d) {
			inv[tok] = append(inv[tok], i)
		}
	}

	tSub := time.Now()
	subMatches := 0
	for _, d := range docs {
		if strings.Contains(d, "electric") {
			subMatches++
		}
	}
	subElapsed := time.Since(tSub)

	tInv := time.Now()
	invMatches := len(inv["electric"])
	invElapsed := time.Since(tInv)

	return []BenchmarkResult{
		{
			Workload:    "text_search",
			Engine:      "Linear Substring Scan (SQL LIKE '%term%')",
			DatasetSize: n,
			Concurrency: 1,
			DurationMS:  round2(float64(subElapsed.Microseconds()) / 1000.0),
			Notes:       fmt.Sprintf("Matched %d docs", subMatches),
		},
		{
			Workload:    "text_search",
			Engine:      "Inverted Index Lookup (OpenSearch pattern)",
			DatasetSize: n,
			Concurrency: 1,
			DurationMS:  round2(float64(invElapsed.Microseconds()) / 1000.0),
			Notes:       fmt.Sprintf("Matched %d docs in O(1) postings lookup", invMatches),
		},
	}
}

func (l *Lab) benchConcurrentStock(concurrency int) BenchmarkResult {
	stock := 1
	var mu sync.Mutex
	var succeeded atomic.Int64
	start := time.Now()
	var wg sync.WaitGroup
	attempts := concurrency * 5
	for i := 0; i < attempts; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			mu.Lock()
			if stock > 0 {
				stock--
				succeeded.Add(1)
			}
			mu.Unlock()
		}()
	}
	wg.Wait()
	elapsed := time.Since(start)
	return BenchmarkResult{
		Workload:    "concurrent_last_item_race",
		Engine:      "Transactional Lock (ACID anti-oversell)",
		DatasetSize: attempts,
		Concurrency: concurrency,
		DurationMS:  round2(float64(elapsed.Microseconds()) / 1000.0),
		Notes:       fmt.Sprintf("%d concurrent buyers attempted last item; %d succeeded, remaining stock=%d", attempts, succeeded.Load(), stock),
	}
}

func percentiles(vals []float64) (float64, float64, float64) {
	if len(vals) == 0 {
		return 0, 0, 0
	}
	cp := append([]float64(nil), vals...)
	sort.Float64s(cp)
	p := func(pct float64) float64 {
		i := int(math.Ceil(pct*float64(len(cp)))) - 1
		if i < 0 {
			i = 0
		}
		if i >= len(cp) {
			i = len(cp) - 1
		}
		return round2(cp[i])
	}
	return p(0.50), p(0.95), p(0.99)
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}
