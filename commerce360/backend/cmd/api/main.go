package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"commerce360/backend/adapters"
	"commerce360/backend/internal/auth"
	"commerce360/backend/internal/cache"
	"commerce360/backend/internal/lab"
	"commerce360/backend/internal/store"
)

type Server struct {
	store    *store.Store
	cache    cache.Cache
	auth     *auth.Manager
	lab      *lab.Lab
	reqCount atomic.Int64
}

func newServer() (*Server, error) {
	dataPath := os.Getenv("DATA_FILE")
	if dataPath == "" {
		dataPath = "data/commerce360_state.json"
	}
	st, err := store.NewStore(dataPath)
	if err != nil {
		return nil, err
	}

	var c cache.Cache = cache.NewInMemoryCache()
	if addr := os.Getenv("CACHE_ADDR"); addr != "" && os.Getenv("USE_EXTERNAL_CACHE") == "true" {
		resp := adapters.NewRESPClient(addr)
		if err := resp.Ping(context.Background()); err == nil {
			log.Printf("Connected external RESP cache at %s", addr)
			c = resp
		} else {
			log.Printf("External cache unavailable (%v), falling back to InMemoryCache", err)
		}
	}

	return &Server{
		store: st,
		cache: c,
		auth:  auth.NewManager(os.Getenv("JWT_SECRET")),
		lab:   lab.NewLab(c),
	}, nil
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func (s *Server) currentClaims(r *http.Request) *auth.Claims {
	tok := auth.ExtractBearer(r)
	if tok == "" {
		return nil
	}
	claims, err := s.auth.Verify(tok)
	if err != nil {
		return nil
	}
	return claims
}

func (s *Server) requireAdmin(w http.ResponseWriter, r *http.Request) (*auth.Claims, bool) {
	claims := s.currentClaims(r)
	if claims == nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "authentication required"})
		return nil, false
	}
	if claims.Role != auth.RoleOwner && claims.Role != auth.RoleManager {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "admin role required"})
		return nil, false
	}
	return claims, true
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status":  "ok",
		"service": "commerce360-api",
		"time":    time.Now().UTC(),
	})
}

func (s *Server) handleMetrics(w http.ResponseWriter, _ *http.Request) {
	snap := s.store.AdminSnapshot()
	w.Header().Set("Content-Type", "text/plain; version=0.0.4")
	fmt.Fprintf(w, "# HELP commerce360_http_requests_total Total HTTP requests\n")
	fmt.Fprintf(w, "# TYPE commerce360_http_requests_total counter\n")
	fmt.Fprintf(w, "commerce360_http_requests_total %d\n", s.reqCount.Load())
	fmt.Fprintf(w, "commerce360_orders_total %v\n", snap["total_orders"])
	fmt.Fprintf(w, "commerce360_revenue_inr %.2f\n", snap["revenue_inr"])
}

func (s *Server) handleRegister(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "POST required"})
		return
	}
	var req struct {
		FullName string `json:"full_name"`
		Email    string `json:"email"`
		Phone    string `json:"phone"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Email == "" || req.Password == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "full_name, email, and password required"})
		return
	}
	u, err := s.store.RegisterUser(req.FullName, req.Email, req.Phone, req.Password, auth.RoleCustomer)
	if err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	tok, _ := s.auth.Sign(u.ID, u.Email, u.Role, 24*time.Hour)
	writeJSON(w, http.StatusCreated, map[string]any{"token": tok, "user": u.Public()})
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "POST required"})
		return
	}
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid payload"})
		return
	}
	u, ok := s.store.FindUserByEmail(req.Email)
	if !ok || !auth.VerifyPassword(req.Password, u.PasswordHash) {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid credentials"})
		return
	}
	tok, _ := s.auth.Sign(u.ID, u.Email, u.Role, 24*time.Hour)
	writeJSON(w, http.StatusOK, map[string]any{"token": tok, "user": u.Public()})
}

func (s *Server) handleProducts(w http.ResponseWriter, r *http.Request) {
	cat := r.URL.Query().Get("category")
	maxPrice, _ := strconv.ParseFloat(r.URL.Query().Get("max_price"), 64)
	cacheKey := fmt.Sprintf("products:cat=%s:max=%.0f", cat, maxPrice)

	if cached, err := s.cache.Get(r.Context(), cacheKey); err == nil {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Cache", "HIT")
		_, _ = w.Write([]byte(cached))
		return
	}

	items := s.store.ListProducts(cat, maxPrice)
	raw, _ := json.Marshal(items)
	_ = s.cache.Set(r.Context(), cacheKey, string(raw), 30*time.Second)

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Cache", "MISS")
	_, _ = w.Write(raw)
}

func (s *Server) handleSearch(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	mode := r.URL.Query().Get("mode")
	if mode == "" {
		mode = "fuzzy"
	}
	items := s.store.SearchProducts(q, mode)
	writeJSON(w, http.StatusOK, map[string]any{
		"query":   q,
		"mode":    mode,
		"count":   len(items),
		"results": items,
	})
}

func (s *Server) handleOrders(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		custID, _ := strconv.Atoi(r.URL.Query().Get("customer_id"))
		writeJSON(w, http.StatusOK, s.store.ListOrders(custID))
	case http.MethodPost:
		var req store.PlaceOrderInput
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid order payload"})
			return
		}
		if claims := s.currentClaims(r); claims != nil && req.CustomerID == 0 {
			req.CustomerID = claims.UserID
			req.CustomerName = claims.Email
		}
		order, deduped, err := s.store.PlaceOrder(req)
		if err != nil {
			status := http.StatusBadRequest
			if errors.Is(err, store.ErrNotFound) {
				status = http.StatusNotFound
			} else if errors.Is(err, store.ErrInsufficientStock) {
				status = http.StatusConflict
			}
			writeJSON(w, status, map[string]string{"error": err.Error()})
			return
		}
		_ = s.cache.Delete(r.Context(), "products:cat=:max=0")
		writeJSON(w, http.StatusCreated, map[string]any{"order": order, "idempotent_replay": deduped})
	default:
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "GET or POST required"})
	}
}

func (s *Server) handleSyncInvoices(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "POST required"})
		return
	}
	var invoices []store.PlaceOrderInput
	if err := json.NewDecoder(r.Body).Decode(&invoices); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "expected JSON array of invoices"})
		return
	}
	synced, duplicates, conflicts := 0, 0, 0
	for _, inv := range invoices {
		inv.OrderType = "offline_pos"
		_, dup, err := s.store.PlaceOrder(inv)
		if err != nil {
			conflicts++
			continue
		}
		if dup {
			duplicates++
		} else {
			synced++
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"synced":     synced,
		"duplicates": duplicates,
		"conflicts":  conflicts,
	})
}

func (s *Server) handleNearbyStores(w http.ResponseWriter, r *http.Request) {
	lat, _ := strconv.ParseFloat(r.URL.Query().Get("lat"), 64)
	lon, _ := strconv.ParseFloat(r.URL.Query().Get("lon"), 64)
	radius, _ := strconv.ParseFloat(r.URL.Query().Get("radius_km"), 64)
	if lat == 0 && lon == 0 {
		lat, lon = 22.5726, 88.3639
	}
	writeJSON(w, http.StatusOK, s.store.NearbyBranches(lat, lon, radius))
}

func (s *Server) handleRecommendations(w http.ResponseWriter, r *http.Request) {
	pid, _ := strconv.Atoi(r.URL.Query().Get("product_id"))
	writeJSON(w, http.StatusOK, s.store.Recommend(pid))
}

func (s *Server) handleAdminProducts(w http.ResponseWriter, r *http.Request) {
	claims, ok := s.requireAdmin(w, r)
	if !ok {
		return
	}
	switch r.Method {
	case http.MethodPost, http.MethodPut:
		var p store.Product
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid product JSON"})
			return
		}
		saved, err := s.store.UpsertProduct(claims.Email, p)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		_ = s.cache.Delete(r.Context(), "products:cat=:max=0")
		writeJSON(w, http.StatusOK, saved)
	case http.MethodDelete:
		id, _ := strconv.Atoi(r.URL.Query().Get("id"))
		if err := s.store.DeleteProduct(claims.Email, id); err != nil {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
			return
		}
		_ = s.cache.Delete(r.Context(), "products:cat=:max=0")
		writeJSON(w, http.StatusOK, map[string]string{"deleted": strconv.Itoa(id)})
	default:
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
	}
}

func (s *Server) handleAdminAnalytics(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireAdmin(w, r); !ok {
		return
	}
	writeJSON(w, http.StatusOK, s.store.AdminSnapshot())
}

func (s *Server) handleAdminRepairs(w http.ResponseWriter, r *http.Request) {
	claims, ok := s.requireAdmin(w, r)
	if !ok {
		return
	}
	if r.Method == http.MethodGet {
		writeJSON(w, http.StatusOK, s.store.ListRepairs())
		return
	}
	if r.Method == http.MethodPost {
		var job store.RepairJob
		if err := json.NewDecoder(r.Body).Decode(&job); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid repair JSON"})
			return
		}
		writeJSON(w, http.StatusCreated, s.store.CreateRepair(claims.Email, job))
		return
	}
	writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "GET or POST required"})
}

func (s *Server) handleAdminRefund(w http.ResponseWriter, r *http.Request) {
	claims, ok := s.requireAdmin(w, r)
	if !ok {
		return
	}
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "POST required"})
		return
	}
	var req struct {
		OrderID string `json:"order_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.OrderID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "order_id required"})
		return
	}
	order, err := s.store.RefundOrder(claims.Email, req.OrderID)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, order)
}

func (s *Server) handleLabInstances(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.lab.InspectInstances(r.Context()))
}

func (s *Server) handleLabCoverage(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.lab.CoverageMatrix())
}

func (s *Server) handleLabBenchmark(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "POST required"})
		return
	}
	var req struct {
		Workload    string `json:"workload"`
		DatasetSize int    `json:"dataset_size"`
		Concurrency int    `json:"concurrency"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	results := s.lab.RunBenchmark(req.Workload, req.DatasetSize, req.Concurrency)
	writeJSON(w, http.StatusOK, results)
}

func (s *Server) handleLabSafeQuery(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "POST required"})
		return
	}
	var req struct {
		QueryID string `json:"query_id"`
		Param   string `json:"param"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid payload"})
		return
	}
	switch req.QueryID {
	case "oltp_low_stock":
		all := s.store.ListProducts("", 0)
		var low []store.Product
		for _, p := range all {
			if p.Stock <= 10 {
				low = append(low, p)
			}
		}
		writeJSON(w, http.StatusOK, map[string]any{"paradigm": "Relational OLTP", "sql": "SELECT * FROM products WHERE stock <= 10;", "rows": low})
	case "doc_ebike_specs":
		all := s.store.ListProducts("Electric", 0)
		writeJSON(w, http.StatusOK, map[string]any{"paradigm": "Document / JSONB", "query": `db.products.find({category:"Electric"})`, "rows": all})
	case "search_fuzzy":
		term := strings.TrimSpace(req.Param)
		if term == "" {
			term = "mountan"
		}
		writeJSON(w, http.StatusOK, map[string]any{"paradigm": "Inverted Index / Fuzzy Search", "query": term, "rows": s.store.SearchProducts(term, "fuzzy")})
	case "graph_recommend":
		pid, _ := strconv.Atoi(req.Param)
		if pid == 0 {
			pid = 101
		}
		writeJSON(w, http.StatusOK, map[string]any{"paradigm": "Graph Traversal", "cypher": "MATCH (c)-[:PURCHASED]->(p)<-[:PURCHASED]-(other)-[:PURCHASED]->(rec) RETURN rec", "rows": s.store.Recommend(pid)})
	case "spatial_nearby":
		writeJSON(w, http.StatusOK, map[string]any{"paradigm": "Spatial / PostGIS", "sql": "SELECT name FROM stores WHERE ST_DWithin(location, point, 15000);", "rows": s.store.NearbyBranches(22.5726, 88.3639, 15)})
	default:
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "unknown predefined query_id"})
	}
}

func main() {
	srv, err := newServer()
	if err != nil {
		log.Fatalf("startup failed: %v", err)
	}

	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/health", srv.handleHealth)
	mux.HandleFunc("/metrics", srv.handleMetrics)
	mux.HandleFunc("/api/v1/auth/register", srv.handleRegister)
	mux.HandleFunc("/api/v1/auth/login", srv.handleLogin)
	mux.HandleFunc("/api/v1/products", srv.handleProducts)
	mux.HandleFunc("/api/v1/search", srv.handleSearch)
	mux.HandleFunc("/api/v1/orders", srv.handleOrders)
	mux.HandleFunc("/api/v1/sync/invoices", srv.handleSyncInvoices)
	mux.HandleFunc("/api/v1/stores/nearby", srv.handleNearbyStores)
	mux.HandleFunc("/api/v1/recommendations", srv.handleRecommendations)

	mux.HandleFunc("/api/v1/admin/products", srv.handleAdminProducts)
	mux.HandleFunc("/api/v1/admin/analytics", srv.handleAdminAnalytics)
	mux.HandleFunc("/api/v1/admin/repairs", srv.handleAdminRepairs)
	mux.HandleFunc("/api/v1/admin/refund", srv.handleAdminRefund)

	mux.HandleFunc("/api/v1/lab/instances", srv.handleLabInstances)
	mux.HandleFunc("/api/v1/lab/coverage", srv.handleLabCoverage)
	mux.HandleFunc("/api/v1/lab/benchmark", srv.handleLabBenchmark)
	mux.HandleFunc("/api/v1/lab/query", srv.handleLabSafeQuery)

	counted := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		srv.reqCount.Add(1)
		mux.ServeHTTP(w, r)
	})

	log.Printf("Commerce360 Go API listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, withCORS(counted)))
}
