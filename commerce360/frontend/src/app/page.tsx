"use client";

import React, { useEffect, useState } from "react";

const GO_API = process.env.NEXT_PUBLIC_GO_API || "http://localhost:8080";
const AI_API = process.env.NEXT_PUBLIC_AI_API || "http://localhost:8000";

type Product = {
  product_id: number;
  sku: string;
  name: string;
  category: string;
  description: string;
  price_inr: number;
  stock: number;
  specs?: Record<string, unknown>;
};

type DBInstance = {
  id: string;
  name: string;
  category: string;
  port: string;
  profile: string;
  online: boolean;
  mode: string;
};

type CoverageEntry = {
  technology: string;
  category: string;
  phase: string;
  status: string;
  notes: string;
};

type BenchmarkResult = {
  workload: string;
  engine: string;
  dataset_size: number;
  concurrency: number;
  ops_per_sec: number;
  p50_latency_ms: number;
  p95_latency_ms: number;
  p99_latency_ms: number;
  duration_ms: number;
  notes: string;
};

export default function Commerce360App() {
  const [tab, setTab] = useState<"customer" | "admin" | "lab" | "learn">("customer");
  const [products, setProducts] = useState<Product[]>([]);
  const [category, setCategory] = useState("");
  const [searchQuery, setSearchQuery] = useState("");
  const [searchMode, setSearchMode] = useState("fuzzy");
  const [cart, setCart] = useState<{ product: Product; quantity: number }[]>([]);
  const [token, setToken] = useState<string>("");
  const [userEmail, setUserEmail] = useState<string>("");
  const [userRole, setUserRole] = useState<string>("");
  const [loginEmail, setLoginEmail] = useState("owner@commerce360.local");
  const [loginPassword, setLoginPassword] = useState("owner123");
  const [statusMsg, setStatusMsg] = useState<string>("");

  // AI Assistant
  const [aiQuery, setAiQuery] = useState("I need a bicycle for travelling 10 kilometres daily under 10000 comfortable");
  const [aiBudget, setAiBudget] = useState("10000");
  const [aiAnswer, setAiAnswer] = useState<any>(null);

  // Nearby Stores
  const [stores, setStores] = useState<any[]>([]);

  // Admin
  const [analytics, setAnalytics] = useState<any>(null);
  const [repairs, setRepairs] = useState<any[]>([]);

  // Database Lab
  const [instances, setInstances] = useState<DBInstance[]>([]);
  const [coverage, setCoverage] = useState<CoverageEntry[]>([]);
  const [benchWorkload, setBenchWorkload] = useState("all");
  const [benchSize, setBenchSize] = useState(10000);
  const [benchResults, setBenchResults] = useState<BenchmarkResult[]>([]);
  const [safeQueryId, setSafeQueryId] = useState("oltp_low_stock");
  const [safeQueryParam, setSafeQueryParam] = useState("mountan");
  const [safeQueryOut, setSafeQueryOut] = useState<any>(null);

  async function loadProducts(cat = category) {
    try {
      const qs = cat ? `?category=${encodeURIComponent(cat)}` : "";
      const res = await fetch(`${GO_API}/api/v1/products${qs}`);
      if (res.ok) setProducts(await res.json());
    } catch {
      setStatusMsg("Go API offline on :8080 — start `go run ./cmd/api` in commerce360/backend");
    }
  }

  async function runSearch() {
    if (!searchQuery.trim()) return loadProducts();
    const res = await fetch(`${GO_API}/api/v1/search?q=${encodeURIComponent(searchQuery)}&mode=${searchMode}`);
    if (res.ok) {
      const data = await res.json();
      setProducts(data.results || []);
    }
  }

  async function handleLogin(e: React.FormEvent) {
    e.preventDefault();
    const res = await fetch(`${GO_API}/api/v1/auth/login`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ email: loginEmail, password: loginPassword }),
    });
    const data = await res.json();
    if (res.ok) {
      setToken(data.token);
      setUserEmail(data.user.email);
      setUserRole(data.user.role);
      setStatusMsg(`Signed in as ${data.user.email} (${data.user.role})`);
    } else {
      setStatusMsg(data.error || "Login failed");
    }
  }

  async function checkout() {
    if (cart.length === 0) return;
    const res = await fetch(`${GO_API}/api/v1/orders`, {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        ...(token ? { Authorization: `Bearer ${token}` } : {}),
      },
      body: JSON.stringify({
        branch_id: 1,
        payment_method: "upi",
        idempotency_key: `web-${Date.now()}`,
        items: cart.map((c) => ({ product_id: c.product.product_id, quantity: c.quantity })),
      }),
    });
    const data = await res.json();
    if (res.ok) {
      setCart([]);
      setStatusMsg(`Order ${data.order.order_id} confirmed (Simulated Payment: ₹${data.order.total_inr})`);
      loadProducts();
    } else {
      setStatusMsg(`Order failed: ${data.error}`);
    }
  }

  async function askAI() {
    try {
      const res = await fetch(`${AI_API}/api/v1/rag/query`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ query: aiQuery, budget_inr: Number(aiBudget) || null, top_k: 3 }),
      });
      if (res.ok) setAiAnswer(await res.json());
    } catch {
      setAiAnswer({ answer: "Python AI Service offline on :8000 — run `uvicorn main:app --port 8000` in commerce360/ai-service." });
    }
  }

  async function loadNearbyStores() {
    const res = await fetch(`${GO_API}/api/v1/stores/nearby?lat=22.5726&lon=88.3639&radius_km=25`);
    if (res.ok) setStores(await res.json());
  }

  async function loadAdmin() {
    if (!token) return;
    const [aRes, rRes] = await Promise.all([
      fetch(`${GO_API}/api/v1/admin/analytics`, { headers: { Authorization: `Bearer ${token}` } }),
      fetch(`${GO_API}/api/v1/admin/repairs`, { headers: { Authorization: `Bearer ${token}` } }),
    ]);
    if (aRes.ok) setAnalytics(await aRes.json());
    if (rRes.ok) setRepairs(await rRes.json());
  }

  async function loadLab() {
    const [iRes, cRes] = await Promise.all([
      fetch(`${GO_API}/api/v1/lab/instances`),
      fetch(`${GO_API}/api/v1/lab/coverage`),
    ]);
    if (iRes.ok) setInstances(await iRes.json());
    if (cRes.ok) setCoverage(await cRes.json());
  }

  async function runBenchmark() {
    const res = await fetch(`${GO_API}/api/v1/lab/benchmark`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ workload: benchWorkload, dataset_size: benchSize, concurrency: 4 }),
    });
    if (res.ok) setBenchResults(await res.json());
  }

  async function runSafeQuery() {
    const res = await fetch(`${GO_API}/api/v1/lab/query`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ query_id: safeQueryId, param: safeQueryParam }),
    });
    if (res.ok) setSafeQueryOut(await res.json());
  }

  useEffect(() => {
    loadProducts();
    loadNearbyStores();
  }, []);

  useEffect(() => {
    if (tab === "admin") loadAdmin();
    if (tab === "lab") loadLab();
  }, [tab, token]);

  return (
    <div className="max-w-7xl mx-auto p-6 space-y-6">
      {/* Header */}
      <header className="flex flex-wrap items-center justify-between gap-4 border-b border-slate-800 pb-4">
        <div>
          <h1 className="text-2xl font-bold text-white">Commerce360 — Multi-Database Platform</h1>
          <p className="text-sm text-slate-400">
            Bicycle Retail, Wholesale, Inventory, AI RAG &amp; Interactive Database Engineering Lab (Synthetic Data · Simulated Payments)
          </p>
        </div>
        <div className="flex gap-2">
          {(["customer", "admin", "lab", "learn"] as const).map((t) => (
            <button
              key={t}
              onClick={() => setTab(t)}
              className={`px-4 py-2 rounded-lg text-sm font-medium capitalize ${
                tab === t ? "bg-indigo-600 text-white" : "bg-slate-800 text-slate-300 hover:bg-slate-700"
              }`}
            >
              {t === "lab" ? "Database Lab" : t}
            </button>
          ))}
        </div>
      </header>

      {/* Auth + Status Bar */}
      <div className="flex flex-wrap items-center justify-between gap-4 bg-slate-900 border border-slate-800 rounded-xl p-4">
        <form onSubmit={handleLogin} className="flex flex-wrap items-center gap-2">
          <input
            value={loginEmail}
            onChange={(e) => setLoginEmail(e.target.value)}
            placeholder="Email"
            className="bg-slate-800 border border-slate-700 rounded px-3 py-1.5 text-sm"
          />
          <input
            type="password"
            value={loginPassword}
            onChange={(e) => setLoginPassword(e.target.value)}
            placeholder="Password"
            className="bg-slate-800 border border-slate-700 rounded px-3 py-1.5 text-sm"
          />
          <button type="submit" className="bg-emerald-600 hover:bg-emerald-500 text-white px-3 py-1.5 rounded text-sm">
            Sign In
          </button>
          {userEmail && (
            <span className="text-xs text-emerald-400 ml-2">
              Active: {userEmail} ({userRole})
            </span>
          )}
        </form>
        {statusMsg && <span className="text-xs text-amber-300">{statusMsg}</span>}
      </div>

      {/* CUSTOMER PORTAL */}
      {tab === "customer" && (
        <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
          <div className="lg:col-span-2 space-y-4">
            <div className="flex flex-wrap gap-2">
              <input
                value={searchQuery}
                onChange={(e) => setSearchQuery(e.target.value)}
                placeholder="Try 'mountan' or 'electric'..."
                className="flex-1 bg-slate-900 border border-slate-700 rounded-lg px-3 py-2 text-sm"
              />
              <select
                value={searchMode}
                onChange={(e) => setSearchMode(e.target.value)}
                className="bg-slate-900 border border-slate-700 rounded-lg px-3 py-2 text-sm"
              >
                <option value="fuzzy">Fuzzy / Typo Tolerant</option>
                <option value="substring">Basic Substring</option>
              </select>
              <button onClick={runSearch} className="bg-indigo-600 px-4 py-2 rounded-lg text-sm font-medium">
                Search
              </button>
              <select
                value={category}
                onChange={(e) => {
                  setCategory(e.target.value);
                  loadProducts(e.target.value);
                }}
                className="bg-slate-900 border border-slate-700 rounded-lg px-3 py-2 text-sm"
              >
                <option value="">All Categories</option>
                <option value="Mountain">Mountain</option>
                <option value="Road">Road</option>
                <option value="Hybrid">Hybrid</option>
                <option value="Electric">Electric</option>
                <option value="Helmet">Helmet</option>
                <option value="Accessory">Accessory</option>
              </select>
            </div>

            <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
              {products.map((p) => (
                <div key={p.product_id} className="bg-slate-900 border border-slate-800 rounded-xl p-4 flex flex-col justify-between">
                  <div>
                    <div className="flex justify-between items-start">
                      <span className="text-xs px-2 py-0.5 rounded bg-slate-800 text-indigo-300">{p.category}</span>
                      <span className="text-xs text-slate-400">Stock: {p.stock}</span>
                    </div>
                    <h3 className="text-lg font-semibold text-white mt-2">{p.name}</h3>
                    <p className="text-xs text-slate-400 mt-1">{p.description}</p>
                  </div>
                  <div className="flex items-center justify-between mt-4 pt-3 border-t border-slate-800">
                    <span className="text-lg font-bold text-emerald-400">₹{p.price_inr.toLocaleString()}</span>
                    <button
                      disabled={p.stock <= 0}
                      onClick={() =>
                        setCart((prev) => {
                          const existing = prev.find((c) => c.product.product_id === p.product_id);
                          if (existing) {
                            return prev.map((c) =>
                              c.product.product_id === p.product_id ? { ...c, quantity: c.quantity + 1 } : c
                            );
                          }
                          return [...prev, { product: p, quantity: 1 }];
                        })
                      }
                      className="bg-indigo-600 disabled:bg-slate-700 px-3 py-1.5 rounded text-xs font-medium"
                    >
                      {p.stock > 0 ? "Add to Cart" : "Out of Stock"}
                    </button>
                  </div>
                </div>
              ))}
            </div>
          </div>

          <div className="space-y-4">
            {/* Cart */}
            <div className="bg-slate-900 border border-slate-800 rounded-xl p-4 space-y-3">
              <h2 className="font-semibold text-white">Shopping Cart (Simulated Checkout)</h2>
              {cart.length === 0 ? (
                <p className="text-xs text-slate-400">Cart is empty.</p>
              ) : (
                <>
                  {cart.map((c) => (
                    <div key={c.product.product_id} className="flex justify-between text-sm">
                      <span>
                        {c.product.name} × {c.quantity}
                      </span>
                      <span>₹{(c.product.price_inr * c.quantity).toLocaleString()}</span>
                    </div>
                  ))}
                  <button onClick={checkout} className="w-full bg-emerald-600 hover:bg-emerald-500 py-2 rounded-lg text-sm font-medium">
                    Place Order (UPI Simulated)
                  </button>
                </>
              )}
            </div>

            {/* AI RAG Assistant */}
            <div className="bg-slate-900 border border-slate-800 rounded-xl p-4 space-y-3">
              <h2 className="font-semibold text-white">AI Bicycle Assistant (RAG + Live Stock Check)</h2>
              <textarea
                rows={3}
                value={aiQuery}
                onChange={(e) => setAiQuery(e.target.value)}
                className="w-full bg-slate-800 border border-slate-700 rounded p-2 text-xs"
              />
              <div className="flex gap-2">
                <input
                  value={aiBudget}
                  onChange={(e) => setAiBudget(e.target.value)}
                  placeholder="Max budget ₹"
                  className="w-28 bg-slate-800 border border-slate-700 rounded px-2 py-1 text-xs"
                />
                <button onClick={askAI} className="flex-1 bg-indigo-600 py-1.5 rounded text-xs font-medium">
                  Ask AI Assistant
                </button>
              </div>
              {aiAnswer && (
                <div className="bg-slate-800/70 rounded p-3 text-xs space-y-1">
                  <p className="text-emerald-300">{aiAnswer.answer}</p>
                  {aiAnswer.llm_engine && (
                    <p className="text-slate-400">
                      Engine: {aiAnswer.llm_engine} · {aiAnswer.latency_ms}ms
                    </p>
                  )}
                </div>
              )}
            </div>

            {/* Nearby Stores */}
            <div className="bg-slate-900 border border-slate-800 rounded-xl p-4 space-y-2">
              <h2 className="font-semibold text-white">Nearby Stores (Spatial / PostGIS Model)</h2>
              {stores.map((s) => (
                <div key={s.branch_id} className="text-xs flex justify-between border-b border-slate-800 pb-1">
                  <span>
                    {s.name} ({s.city})
                  </span>
                  <span className="text-indigo-300">{s.distance_km} km</span>
                </div>
              ))}
            </div>
          </div>
        </div>
      )}

      {/* ADMIN PORTAL */}
      {tab === "admin" && (
        <div className="space-y-4">
          {!analytics ? (
            <div className="bg-slate-900 border border-slate-800 rounded-xl p-6 text-sm text-amber-300">
              Sign in as Owner (`owner@commerce360.local` / `owner123`) to view RBAC-protected Admin Analytics, Repairs, Audit Logs &amp; Outbox Events.
            </div>
          ) : (
            <div className="grid grid-cols-1 md:grid-cols-4 gap-4">
              <div className="bg-slate-900 border border-slate-800 rounded-xl p-4">
                <div className="text-xs text-slate-400">Confirmed Orders</div>
                <div className="text-2xl font-bold text-white">{analytics.total_orders}</div>
              </div>
              <div className="bg-slate-900 border border-slate-800 rounded-xl p-4">
                <div className="text-xs text-slate-400">Revenue (INR)</div>
                <div className="text-2xl font-bold text-emerald-400">₹{Number(analytics.revenue_inr).toLocaleString()}</div>
              </div>
              <div className="bg-slate-900 border border-slate-800 rounded-xl p-4">
                <div className="text-xs text-slate-400">Net Profit (INR)</div>
                <div className="text-2xl font-bold text-indigo-400">₹{Number(analytics.profit_inr).toLocaleString()}</div>
              </div>
              <div className="bg-slate-900 border border-slate-800 rounded-xl p-4">
                <div className="text-xs text-slate-400">Repair Jobs</div>
                <div className="text-2xl font-bold text-white">{repairs.length}</div>
              </div>
            </div>
          )}
          {analytics && (
            <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
              <div className="bg-slate-900 border border-slate-800 rounded-xl p-4">
                <h3 className="font-semibold text-white mb-2">Transactional Outbox Events</h3>
                <pre className="text-xs text-slate-300 overflow-auto max-h-64">
                  {JSON.stringify(analytics.outbox_events, null, 2)}
                </pre>
              </div>
              <div className="bg-slate-900 border border-slate-800 rounded-xl p-4">
                <h3 className="font-semibold text-white mb-2">Audit Logs</h3>
                <pre className="text-xs text-slate-300 overflow-auto max-h-64">
                  {JSON.stringify(analytics.audit_logs, null, 2)}
                </pre>
              </div>
            </div>
          )}
        </div>
      )}

      {/* DATABASE ENGINEERING LAB */}
      {tab === "lab" && (
        <div className="space-y-6">
          <div className="bg-slate-900 border border-slate-800 rounded-xl p-4">
            <h2 className="font-semibold text-white mb-3">Live Database Instance Health</h2>
            <div className="grid grid-cols-2 md:grid-cols-4 gap-3">
              {instances.map((db) => (
                <div key={db.id} className="bg-slate-800/60 border border-slate-700 rounded-lg p-3 text-xs">
                  <div className="flex items-center justify-between">
                    <span className="font-semibold text-white">{db.name}</span>
                    <span className={`px-2 py-0.5 rounded ${db.online ? "bg-emerald-900 text-emerald-300" : "bg-slate-700 text-slate-300"}`}>
                      {db.online ? "ONLINE" : "OFFLINE"}
                    </span>
                  </div>
                  <div className="text-slate-400 mt-1">
                    {db.category} · {db.port}
                  </div>
                </div>
              ))}
            </div>
          </div>

          <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
            <div className="bg-slate-900 border border-slate-800 rounded-xl p-4 space-y-3">
              <h2 className="font-semibold text-white">Live Benchmark Runner (Real Measured Timings)</h2>
              <div className="flex flex-wrap gap-2">
                <select value={benchWorkload} onChange={(e) => setBenchWorkload(e.target.value)} className="bg-slate-800 rounded px-3 py-1.5 text-xs">
                  <option value="all">All Core Workloads</option>
                  <option value="cache">In-Memory Cache (SET/GET)</option>
                  <option value="olap">Row vs Columnar OLAP</option>
                  <option value="search">Substring vs Inverted Index</option>
                  <option value="concurrency">Concurrent Last-Item Race</option>
                </select>
                <select value={benchSize} onChange={(e) => setBenchSize(Number(e.target.value))} className="bg-slate-800 rounded px-3 py-1.5 text-xs">
                  <option value={1000}>1,000 records</option>
                  <option value={10000}>10,000 records</option>
                  <option value={100000}>100,000 records</option>
                </select>
                <button onClick={runBenchmark} className="bg-indigo-600 px-4 py-1.5 rounded text-xs font-medium">
                  Execute Benchmark
                </button>
              </div>
              {benchResults.length > 0 && (
                <div className="space-y-2">
                  {benchResults.map((b, i) => (
                    <div key={i} className="bg-slate-800/70 rounded p-3 text-xs">
                      <div className="font-semibold text-emerald-300">
                        {b.workload} — {b.engine}
                      </div>
                      <div className="text-slate-300 mt-1">
                        Duration: {b.duration_ms} ms · Ops/sec: {b.ops_per_sec || "—"} · P99: {b.p99_latency_ms || "—"} ms
                      </div>
                      <div className="text-slate-400">{b.notes}</div>
                    </div>
                  ))}
                </div>
              )}
            </div>

            <div className="bg-slate-900 border border-slate-800 rounded-xl p-4 space-y-3">
              <h2 className="font-semibold text-white">Safe Predefined Query Laboratory</h2>
              <div className="flex flex-wrap gap-2">
                <select value={safeQueryId} onChange={(e) => setSafeQueryId(e.target.value)} className="bg-slate-800 rounded px-3 py-1.5 text-xs">
                  <option value="oltp_low_stock">OLTP: Low Stock Alert</option>
                  <option value="doc_ebike_specs">Document/JSONB: Electric Specs</option>
                  <option value="search_fuzzy">Search: Fuzzy Typo Query</option>
                  <option value="graph_recommend">Graph: Co-Purchase Recommend</option>
                  <option value="spatial_nearby">Spatial: Nearby Stores</option>
                </select>
                <input
                  value={safeQueryParam}
                  onChange={(e) => setSafeQueryParam(e.target.value)}
                  placeholder="Optional param"
                  className="bg-slate-800 rounded px-2 py-1.5 text-xs w-32"
                />
                <button onClick={runSafeQuery} className="bg-emerald-600 px-4 py-1.5 rounded text-xs font-medium">
                  Run Query
                </button>
              </div>
              {safeQueryOut && (
                <pre className="bg-slate-800/70 rounded p-3 text-xs text-slate-300 overflow-auto max-h-64">
                  {JSON.stringify(safeQueryOut, null, 2)}
                </pre>
              )}
            </div>
          </div>

          <div className="bg-slate-900 border border-slate-800 rounded-xl p-4">
            <h2 className="font-semibold text-white mb-3">Database Implementation Coverage Matrix</h2>
            <div className="overflow-x-auto">
              <table className="w-full text-xs text-left">
                <thead className="text-slate-400 border-b border-slate-800">
                  <tr>
                    <th className="py-2 pr-4">Technology</th>
                    <th className="py-2 pr-4">Category</th>
                    <th className="py-2 pr-4">Phase</th>
                    <th className="py-2 pr-4">Status</th>
                    <th className="py-2">Notes</th>
                  </tr>
                </thead>
                <tbody>
                  {coverage.map((c, idx) => (
                    <tr key={idx} className="border-b border-slate-800/60">
                      <td className="py-2 pr-4 font-medium text-white">{c.technology}</td>
                      <td className="py-2 pr-4 text-slate-300">{c.category}</td>
                      <td className="py-2 pr-4 text-slate-400">{c.phase}</td>
                      <td className="py-2 pr-4">
                        <span className="px-2 py-0.5 rounded bg-slate-800 text-indigo-300">{c.status}</span>
                      </td>
                      <td className="py-2 text-slate-400">{c.notes}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </div>
        </div>
      )}

      {/* LEARNING GUIDE */}
      {tab === "learn" && (
        <div className="bg-slate-900 border border-slate-800 rounded-xl p-6 space-y-3 text-sm text-slate-300">
          <h2 className="text-lg font-semibold text-white">Commerce360 Learning Documentation</h2>
          <p>
            Start with <code className="text-indigo-300">docs/DATABASE_HANDBOOK.md</code>,{" "}
            <code className="text-indigo-300">docs/ARCHITECTURE.md</code>, and{" "}
            <code className="text-indigo-300">docs/CODE_WALKTHROUGH.md</code> inside{" "}
            <code className="text-indigo-300">commerce360/</code>.
          </p>
          <p>
            Golden Rule: <strong>PostgreSQL is the authoritative system of record</strong>. Add Redis/Valkey for caching, OpenSearch for fuzzy search, Qdrant/pgvector for semantic RAG, Neo4j for multi-hop graph traversal, and ClickHouse/DuckDB for analytical OLAP only when the workload demands it.
          </p>
        </div>
      )}
    </div>
  );
}
