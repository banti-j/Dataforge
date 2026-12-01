package store

import (
	"encoding/json"
	"errors"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"commerce360/backend/internal/auth"
)

var (
	ErrNotFound          = errors.New("record not found")
	ErrInsufficientStock = errors.New("insufficient stock")
	ErrDuplicateOrder    = errors.New("duplicate idempotency key")
)

type User struct {
	ID           int       `json:"user_id"`
	FullName     string    `json:"full_name"`
	Email        string    `json:"email"`
	Phone        string    `json:"phone"`
	PasswordHash string    `json:"password_hash"`
	Role         auth.Role `json:"role"`
	CreatedAt    time.Time `json:"created_at"`
}

// PublicUser is returned in API responses so PasswordHash is never exposed.
type PublicUser struct {
	ID        int       `json:"user_id"`
	FullName  string    `json:"full_name"`
	Email     string    `json:"email"`
	Phone     string    `json:"phone"`
	Role      auth.Role `json:"role"`
	CreatedAt time.Time `json:"created_at"`
}

func (u User) Public() PublicUser {
	return PublicUser{
		ID:        u.ID,
		FullName:  u.FullName,
		Email:     u.Email,
		Phone:     u.Phone,
		Role:      u.Role,
		CreatedAt: u.CreatedAt,
	}
}

type Branch struct {
	ID        int     `json:"branch_id"`
	Name      string  `json:"name"`
	City      string  `json:"city"`
	Phone     string  `json:"phone"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type Supplier struct {
	ID    int    `json:"supplier_id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Phone string `json:"phone"`
}

type Product struct {
	ID          int            `json:"product_id"`
	SKU         string         `json:"sku"`
	Name        string         `json:"name"`
	Category    string         `json:"category"`
	Description string         `json:"description"`
	PriceINR    float64        `json:"price_inr"`
	CostINR     float64        `json:"cost_inr"`
	Stock       int            `json:"stock"`
	Specs       map[string]any `json:"specs,omitempty"`
	UpdatedAt   time.Time      `json:"updated_at"`
}

type OrderItem struct {
	ProductID    int     `json:"product_id"`
	ProductName  string  `json:"product_name"`
	Quantity     int     `json:"quantity"`
	UnitPriceINR float64 `json:"unit_price_inr"`
}

type Order struct {
	ID             string      `json:"order_id"`
	BranchID       int         `json:"branch_id"`
	CustomerID     int         `json:"customer_id"`
	CustomerName   string      `json:"customer_name"`
	OrderType      string      `json:"order_type"` // retail | wholesale | offline_pos
	PaymentMethod  string      `json:"payment_method"`
	Status         string      `json:"status"` // confirmed | refunded
	Items          []OrderItem `json:"items"`
	TotalINR       float64     `json:"total_inr"`
	ProfitINR      float64     `json:"profit_inr"`
	IdempotencyKey string      `json:"idempotency_key,omitempty"`
	SimulatedPay   bool        `json:"simulated_payment"`
	CreatedAt      time.Time   `json:"created_at"`
}

type RepairJob struct {
	ID          int       `json:"repair_id"`
	BranchID    int       `json:"branch_id"`
	CustomerID  int       `json:"customer_id"`
	Mechanic    string    `json:"mechanic"`
	BicycleDesc string    `json:"bicycle_desc"`
	IssueNotes  string    `json:"issue_notes"`
	Status      string    `json:"status"` // queued | in_progress | completed | delivered
	FeeINR      float64   `json:"fee_inr"`
	CreatedAt   time.Time `json:"created_at"`
}

type StockMovement struct {
	ID          int       `json:"movement_id"`
	BranchID    int       `json:"branch_id"`
	ProductID   int       `json:"product_id"`
	Delta       int       `json:"delta"`
	Reason      string    `json:"reason"`
	ReferenceID string    `json:"reference_id"`
	CreatedAt   time.Time `json:"created_at"`
}

type OutboxEvent struct {
	ID            string         `json:"event_id"`
	AggregateType string         `json:"aggregate_type"`
	AggregateID   string         `json:"aggregate_id"`
	EventType     string         `json:"event_type"`
	Payload       map[string]any `json:"payload"`
	Published     bool           `json:"published"`
	CreatedAt     time.Time      `json:"created_at"`
}

type AuditLog struct {
	ID        int       `json:"audit_id"`
	Actor     string    `json:"actor"`
	Action    string    `json:"action"`
	Target    string    `json:"target"`
	Details   string    `json:"details"`
	CreatedAt time.Time `json:"created_at"`
}

type persistedState struct {
	Users      []User          `json:"users"`
	Branches   []Branch        `json:"branches"`
	Suppliers  []Supplier      `json:"suppliers"`
	Products   []Product       `json:"products"`
	Orders     []Order         `json:"orders"`
	Repairs    []RepairJob     `json:"repairs"`
	Movements  []StockMovement `json:"movements"`
	Outbox     []OutboxEvent   `json:"outbox"`
	AuditLogs  []AuditLog      `json:"audit_logs"`
}

type Store struct {
	mu       sync.RWMutex
	filePath string
	state    persistedState
}

func NewStore(filePath string) (*Store, error) {
	s := &Store{filePath: filePath}
	if filePath != "" {
		if data, err := os.ReadFile(filePath); err == nil {
			if err := json.Unmarshal(data, &s.state); err == nil && len(s.state.Products) > 0 {
				return s, nil
			}
		}
	}
	s.seed()
	_ = s.persistLocked()
	return s, nil
}

func (s *Store) seed() {
	now := time.Now().UTC()
	s.state = persistedState{
		Users: []User{
			{ID: 1, FullName: "Store Owner", Email: "owner@commerce360.local", Phone: "+91-9000000000", PasswordHash: auth.HashPassword("owner123"), Role: auth.RoleOwner, CreatedAt: now},
			{ID: 2, FullName: "Aarav Sen", Email: "customer@commerce360.local", Phone: "+91-9000000010", PasswordHash: auth.HashPassword("customer123"), Role: auth.RoleCustomer, CreatedAt: now},
		},
		Branches: []Branch{
			{ID: 1, Name: "Main Showroom Kolkata", City: "Kolkata", Phone: "+91-9000000001", Latitude: 22.5726, Longitude: 88.3639},
			{ID: 2, Name: "Howrah Service Hub", City: "Howrah", Phone: "+91-9000000002", Latitude: 22.5958, Longitude: 88.2636},
			{ID: 3, Name: "Salt Lake Express Store", City: "Kolkata", Phone: "+91-9000000003", Latitude: 22.5867, Longitude: 88.4171},
		},
		Suppliers: []Supplier{
			{ID: 1, Name: "Hero Cycles Wholesale", Email: "b2b@herocycles.example", Phone: "+91-1140001001"},
			{ID: 2, Name: "EMotorad Mobility", Email: "dealers@emotorad.example", Phone: "+91-2040002002"},
		},
		Products: []Product{
			{ID: 101, SKU: "BIKE-HERO-101", Name: "Hero Sprint", Category: "Mountain", Description: "21-speed rugged mountain bicycle with front suspension and disc brakes for trails and daily rough roads.", PriceINR: 8500, CostINR: 6400, Stock: 15, Specs: map[string]any{"frame_size": "18in", "wheel_size": 26, "gears": 21, "brake": "disc"}, UpdatedAt: now},
			{ID: 102, SKU: "BIKE-ATLAS-102", Name: "Atlas Classic", Category: "Road", Description: "Comfortable single-speed commuter road bicycle with low maintenance steel frame for 10km daily travel.", PriceINR: 6500, CostINR: 4900, Stock: 20, Specs: map[string]any{"frame_size": "20in", "wheel_size": 28, "gears": 1, "brake": "caliper"}, UpdatedAt: now},
			{ID: 103, SKU: "BIKE-RODEO-103", Name: "Hercules Roadeo", Category: "Mountain", Description: "Alloy frame trail and city stunt mountain bicycle with dual disc brakes.", PriceINR: 9500, CostINR: 7200, Stock: 10, Specs: map[string]any{"frame_size": "18in", "wheel_size": 27.5, "gears": 21, "brake": "disc"}, UpdatedAt: now},
			{ID: 104, SKU: "BIKE-FF-104", Name: "Firefox Bad Attitude", Category: "Hybrid", Description: "Lightweight urban hybrid bicycle built for fast city commuting and fitness rides.", PriceINR: 14500, CostINR: 11200, Stock: 8, Specs: map[string]any{"frame_size": "19in", "wheel_size": 28, "gears": 7, "brake": "v-brake"}, UpdatedAt: now},
			{ID: 105, SKU: "EBIKE-EM-105", Name: "EMotorad X1", Category: "Electric", Description: "Pedal-assist electric commuter bicycle with 35km range and removable lithium battery.", PriceINR: 24999, CostINR: 19800, Stock: 5, Specs: map[string]any{"battery": "36V 7.65Ah", "motor_w": 250, "range_km": 35, "charging_hours": 4}, UpdatedAt: now},
			{ID: 106, SKU: "HELM-PRO-106", Name: "Mountain Cycling Helmet", Category: "Helmet", Description: "Ventilated polycarbonate cycling helmet with adjustable dial fit.", PriceINR: 1200, CostINR: 750, Stock: 35, Specs: map[string]any{"size": "M/L", "safety": "CE EN1078", "weight_g": 260}, UpdatedAt: now},
			{ID: 107, SKU: "ACC-LOCK-107", Name: "Heavy Duty U-Lock", Category: "Accessory", Description: "Hardened steel anti-theft bicycle U-lock with mounting bracket.", PriceINR: 850, CostINR: 480, Stock: 40, Specs: map[string]any{"material": "hardened_steel", "weight_g": 950}, UpdatedAt: now},
		},
		Repairs: []RepairJob{
			{ID: 1, BranchID: 1, CustomerID: 2, Mechanic: "Ramesh Das", BicycleDesc: "Hero Sprint 26T", IssueNotes: "Rear derailleur tuning and brake pad replacement", Status: "in_progress", FeeINR: 450, CreatedAt: now.Add(-24 * time.Hour)},
		},
	}
}

func (s *Store) persistLocked() error {
	if s.filePath == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(s.filePath), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s.state, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.filePath + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, s.filePath)
}

func (s *Store) FindUserByEmail(email string) (User, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, u := range s.state.Users {
		if strings.EqualFold(u.Email, email) {
			return u, true
		}
	}
	return User{}, false
}

func (s *Store) RegisterUser(fullName, email, phone, password string, role auth.Role) (User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, u := range s.state.Users {
		if strings.EqualFold(u.Email, email) {
			return User{}, errors.New("email already registered")
		}
	}
	u := User{
		ID:           len(s.state.Users) + 1,
		FullName:     fullName,
		Email:        email,
		Phone:        phone,
		PasswordHash: auth.HashPassword(password),
		Role:         role,
		CreatedAt:    time.Now().UTC(),
	}
	s.state.Users = append(s.state.Users, u)
	s.appendAuditLocked(email, "user.register", "users", "Registered "+string(role))
	_ = s.persistLocked()
	return u, nil
}

func (s *Store) ListProducts(category string, maxPrice float64) []Product {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []Product
	for _, p := range s.state.Products {
		if category != "" && !strings.EqualFold(p.Category, category) {
			continue
		}
		if maxPrice > 0 && p.PriceINR > maxPrice {
			continue
		}
		out = append(out, p)
	}
	return out
}

func (s *Store) GetProduct(id int) (Product, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, p := range s.state.Products {
		if p.ID == id {
			return p, true
		}
	}
	return Product{}, false
}

func (s *Store) UpsertProduct(actor string, p Product) (Product, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now().UTC()
	p.UpdatedAt = now
	for i := range s.state.Products {
		if s.state.Products[i].ID == p.ID && p.ID != 0 {
			s.state.Products[i] = p
			s.appendOutboxLocked("product", p.SKU, "ProductUpdated", map[string]any{"product_id": p.ID, "price_inr": p.PriceINR, "stock": p.Stock})
			s.appendAuditLocked(actor, "product.update", p.SKU, "Updated product")
			_ = s.persistLocked()
			return p, nil
		}
	}
	maxID := 100
	for _, existing := range s.state.Products {
		if existing.ID > maxID {
			maxID = existing.ID
		}
	}
	if p.ID == 0 {
		p.ID = maxID + 1
	}
	s.state.Products = append(s.state.Products, p)
	s.appendOutboxLocked("product", p.SKU, "ProductCreated", map[string]any{"product_id": p.ID, "price_inr": p.PriceINR})
	s.appendAuditLocked(actor, "product.create", p.SKU, "Created product")
	_ = s.persistLocked()
	return p, nil
}

func (s *Store) DeleteProduct(actor string, id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, p := range s.state.Products {
		if p.ID == id {
			s.state.Products = append(s.state.Products[:i], s.state.Products[i+1:]...)
			s.appendOutboxLocked("product", p.SKU, "ProductDeleted", map[string]any{"product_id": id})
			s.appendAuditLocked(actor, "product.delete", p.SKU, "Deleted product")
			_ = s.persistLocked()
			return nil
		}
	}
	return ErrNotFound
}

type PlaceOrderInput struct {
	BranchID       int
	CustomerID     int
	CustomerName   string
	OrderType      string
	PaymentMethod  string
	IdempotencyKey string
	Items          []OrderItem
}

func (s *Store) PlaceOrder(in PlaceOrderInput) (Order, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if in.IdempotencyKey != "" {
		for _, existing := range s.state.Orders {
			if existing.IdempotencyKey == in.IdempotencyKey {
				return existing, true, nil
			}
		}
	}

	if len(in.Items) == 0 {
		return Order{}, false, errors.New("order must contain at least one item")
	}

	// Validate stock atomically before mutating anything (ACID all-or-nothing)
	prodIdx := make(map[int]int)
	for i, p := range s.state.Products {
		prodIdx[p.ID] = i
	}

	var total, costTotal float64
	resolvedItems := make([]OrderItem, 0, len(in.Items))
	for _, item := range in.Items {
		if item.Quantity <= 0 {
			return Order{}, false, errors.New("quantity must be positive")
		}
		idx, ok := prodIdx[item.ProductID]
		if !ok {
			return Order{}, false, ErrNotFound
		}
		p := s.state.Products[idx]
		if p.Stock < item.Quantity {
			return Order{}, false, ErrInsufficientStock
		}
		resolvedItems = append(resolvedItems, OrderItem{
			ProductID:    p.ID,
			ProductName:  p.Name,
			Quantity:     item.Quantity,
			UnitPriceINR: p.PriceINR,
		})
		total += p.PriceINR * float64(item.Quantity)
		costTotal += p.CostINR * float64(item.Quantity)
	}

	now := time.Now().UTC()
	orderID := time.Now().Format("ORD-20060102-150405.000000")
	for _, item := range resolvedItems {
		idx := prodIdx[item.ProductID]
		s.state.Products[idx].Stock -= item.Quantity
		s.state.Products[idx].UpdatedAt = now
		s.state.Movements = append(s.state.Movements, StockMovement{
			ID:          len(s.state.Movements) + 1,
			BranchID:    maxInt(in.BranchID, 1),
			ProductID:   item.ProductID,
			Delta:       -item.Quantity,
			Reason:      "sale",
			ReferenceID: orderID,
			CreatedAt:   now,
		})
	}

	order := Order{
		ID:             orderID,
		BranchID:       maxInt(in.BranchID, 1),
		CustomerID:     in.CustomerID,
		CustomerName:   in.CustomerName,
		OrderType:      defaultStr(in.OrderType, "retail"),
		PaymentMethod:  defaultStr(in.PaymentMethod, "upi"),
		Status:         "confirmed",
		Items:          resolvedItems,
		TotalINR:       total,
		ProfitINR:      total - costTotal,
		IdempotencyKey: in.IdempotencyKey,
		SimulatedPay:   true,
		CreatedAt:      now,
	}
	s.state.Orders = append(s.state.Orders, order)
	s.appendOutboxLocked("order", orderID, "OrderCreated", map[string]any{
		"order_id":  orderID,
		"total_inr": total,
		"items":     len(resolvedItems),
	})
	s.appendAuditLocked(defaultStr(in.CustomerName, "customer"), "order.create", orderID, "Simulated payment confirmed")
	_ = s.persistLocked()
	return order, false, nil
}

func (s *Store) RefundOrder(actor, orderID string) (Order, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.state.Orders {
		if s.state.Orders[i].ID == orderID {
			if s.state.Orders[i].Status == "refunded" {
				return s.state.Orders[i], nil
			}
			s.state.Orders[i].Status = "refunded"
			for _, item := range s.state.Orders[i].Items {
				for pi := range s.state.Products {
					if s.state.Products[pi].ID == item.ProductID {
						s.state.Products[pi].Stock += item.Quantity
						s.state.Movements = append(s.state.Movements, StockMovement{
							ID:          len(s.state.Movements) + 1,
							BranchID:    s.state.Orders[i].BranchID,
							ProductID:   item.ProductID,
							Delta:       item.Quantity,
							Reason:      "return",
							ReferenceID: orderID,
							CreatedAt:   time.Now().UTC(),
						})
					}
				}
			}
			s.appendOutboxLocked("order", orderID, "OrderRefunded", map[string]any{"order_id": orderID})
			s.appendAuditLocked(actor, "order.refund", orderID, "Restored inventory and refunded")
			_ = s.persistLocked()
			return s.state.Orders[i], nil
		}
	}
	return Order{}, ErrNotFound
}

func (s *Store) ListOrders(customerID int) []Order {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []Order
	for i := len(s.state.Orders) - 1; i >= 0; i-- {
		o := s.state.Orders[i]
		if customerID > 0 && o.CustomerID != customerID {
			continue
		}
		out = append(out, o)
	}
	return out
}

func (s *Store) SearchProducts(query, mode string) []Product {
	s.mu.RLock()
	defer s.mu.RUnlock()
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return append([]Product(nil), s.state.Products...)
	}

	type scored struct {
		p     Product
		score int
	}
	var results []scored
	tokens := strings.Fields(q)

	for _, p := range s.state.Products {
		haystack := strings.ToLower(p.Name + " " + p.Category + " " + p.Description + " " + p.SKU)
		if mode == "substring" {
			if strings.Contains(haystack, q) {
				results = append(results, scored{p: p, score: 100})
			}
			continue
		}
		score := 0
		words := strings.Fields(haystack)
		for _, qt := range tokens {
			if strings.Contains(haystack, qt) {
				score += 20
			} else if mode == "fuzzy" || mode == "fulltext" {
				for _, w := range words {
					if levenshtein(qt, w) <= 2 {
						score += 10
						break
					}
				}
			}
		}
		if score > 0 {
			results = append(results, scored{p: p, score: score})
		}
	}

	sort.Slice(results, func(i, j int) bool { return results[i].score > results[j].score })
	out := make([]Product, len(results))
	for i, r := range results {
		out[i] = r.p
	}
	return out
}

func (s *Store) NearbyBranches(lat, lon, radiusKM float64) []map[string]any {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []map[string]any
	for _, b := range s.state.Branches {
		dist := haversineKM(lat, lon, b.Latitude, b.Longitude)
		if radiusKM <= 0 || dist <= radiusKM {
			out = append(out, map[string]any{
				"branch_id":   b.ID,
				"name":        b.Name,
				"city":        b.City,
				"phone":       b.Phone,
				"latitude":    b.Latitude,
				"longitude":   b.Longitude,
				"distance_km": math.Round(dist*100) / 100,
			})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i]["distance_km"].(float64) < out[j]["distance_km"].(float64)
	})
	return out
}

func (s *Store) Recommend(productID int) []Product {
	s.mu.RLock()
	defer s.mu.RUnlock()
	// Graph co-purchase + category compatibility heuristic
	coPurchase := make(map[int]int)
	for _, o := range s.state.Orders {
		hasTarget := false
		for _, it := range o.Items {
			if it.ProductID == productID {
				hasTarget = true
				break
			}
		}
		if hasTarget {
			for _, it := range o.Items {
				if it.ProductID != productID {
					coPurchase[it.ProductID] += it.Quantity
				}
			}
		}
	}

	var out []Product
	for _, p := range s.state.Products {
		if p.ID == productID {
			continue
		}
		if coPurchase[p.ID] > 0 || p.Category == "Helmet" || p.Category == "Accessory" {
			out = append(out, p)
		}
	}
	if len(out) > 4 {
		return out[:4]
	}
	return out
}

func (s *Store) CreateRepair(actor string, job RepairJob) RepairJob {
	s.mu.Lock()
	defer s.mu.Unlock()
	job.ID = len(s.state.Repairs) + 1
	job.CreatedAt = time.Now().UTC()
	if job.Status == "" {
		job.Status = "queued"
	}
	s.state.Repairs = append(s.state.Repairs, job)
	s.appendAuditLocked(actor, "repair.create", job.BicycleDesc, "Created repair job")
	_ = s.persistLocked()
	return job
}

func (s *Store) ListRepairs() []RepairJob {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]RepairJob(nil), s.state.Repairs...)
}

func (s *Store) AdminSnapshot() map[string]any {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var revenue, profit float64
	byCategory := make(map[string]float64)
	prodCat := make(map[int]string)
	for _, p := range s.state.Products {
		prodCat[p.ID] = p.Category
	}
	confirmed := 0
	for _, o := range s.state.Orders {
		if o.Status == "confirmed" {
			confirmed++
			revenue += o.TotalINR
			profit += o.ProfitINR
			for _, it := range o.Items {
				byCategory[prodCat[it.ProductID]] += it.UnitPriceINR * float64(it.Quantity)
			}
		}
	}
	return map[string]any{
		"total_products":     len(s.state.Products),
		"total_customers":    len(s.state.Users),
		"total_orders":       confirmed,
		"revenue_inr":        revenue,
		"profit_inr":         profit,
		"revenue_by_category": byCategory,
		"branches":           s.state.Branches,
		"suppliers":          s.state.Suppliers,
		"recent_movements":   tailMovements(s.state.Movements, 15),
		"audit_logs":         tailAudits(s.state.AuditLogs, 20),
		"outbox_events":      tailOutbox(s.state.Outbox, 20),
	}
}

func (s *Store) appendOutboxLocked(aggType, aggID, eventType string, payload map[string]any) {
	s.state.Outbox = append(s.state.Outbox, OutboxEvent{
		ID:            time.Now().Format("EVT-20060102-150405.000000"),
		AggregateType: aggType,
		AggregateID:   aggID,
		EventType:     eventType,
		Payload:       payload,
		Published:     false,
		CreatedAt:     time.Now().UTC(),
	})
}

func (s *Store) appendAuditLocked(actor, action, target, details string) {
	s.state.AuditLogs = append(s.state.AuditLogs, AuditLog{
		ID:        len(s.state.AuditLogs) + 1,
		Actor:     actor,
		Action:    action,
		Target:    target,
		Details:   details,
		CreatedAt: time.Now().UTC(),
	})
}

func tailMovements(in []StockMovement, n int) []StockMovement {
	if len(in) <= n {
		return in
	}
	return in[len(in)-n:]
}

func tailAudits(in []AuditLog, n int) []AuditLog {
	if len(in) <= n {
		return in
	}
	return in[len(in)-n:]
}

func tailOutbox(in []OutboxEvent, n int) []OutboxEvent {
	if len(in) <= n {
		return in
	}
	return in[len(in)-n:]
}

func haversineKM(lat1, lon1, lat2, lon2 float64) float64 {
	const r = 6371.0
	dLat := (lat2 - lat1) * math.Pi / 180
	dLon := (lon2 - lon1) * math.Pi / 180
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1*math.Pi/180)*math.Cos(lat2*math.Pi/180)*
			math.Sin(dLon/2)*math.Sin(dLon/2)
	return r * 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
}

func levenshtein(a, b string) int {
	if len(a) == 0 {
		return len(b)
	}
	if len(b) == 0 {
		return len(a)
	}
	prev := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		curr := make([]int, len(b)+1)
		curr[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			curr[j] = minInt(minInt(curr[j-1]+1, prev[j]+1), prev[j-1]+cost)
		}
		prev = curr
	}
	return prev[len(b)]
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func defaultStr(v, fallback string) string {
	if strings.TrimSpace(v) == "" {
		return fallback
	}
	return v
}
