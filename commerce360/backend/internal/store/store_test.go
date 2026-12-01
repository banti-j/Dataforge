package store

import (
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"

	"commerce360/backend/internal/auth"
)

func TestPersistedUserPasswordHashSurvivesReload(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	st1, err := NewStore(path)
	if err != nil {
		t.Fatalf("NewStore create failed: %v", err)
	}
	u1, ok := st1.FindUserByEmail("owner@commerce360.local")
	if !ok || !auth.VerifyPassword("owner123", u1.PasswordHash) {
		t.Fatal("initial owner password verification failed")
	}

	st2, err := NewStore(path)
	if err != nil {
		t.Fatalf("NewStore reload failed: %v", err)
	}
	u2, ok := st2.FindUserByEmail("owner@commerce360.local")
	if !ok || !auth.VerifyPassword("owner123", u2.PasswordHash) {
		t.Fatal("reloaded owner password verification failed")
	}
}

func TestConcurrentLastItemPurchasePreventsOversell(t *testing.T) {
	st, err := NewStore("")
	if err != nil {
		t.Fatalf("NewStore failed: %v", err)
	}
	// Set product 105 stock to exactly 1
	p, ok := st.GetProduct(105)
	if !ok {
		t.Fatal("expected seeded product 105")
	}
	p.Stock = 1
	if _, err := st.UpsertProduct("test", p); err != nil {
		t.Fatalf("UpsertProduct failed: %v", err)
	}

	var successes atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			_, _, err := st.PlaceOrder(PlaceOrderInput{
				BranchID:     1,
				CustomerID:   id + 1,
				CustomerName: "Buyer",
				Items:        []OrderItem{{ProductID: 105, Quantity: 1}},
			})
			if err == nil {
				successes.Add(1)
			}
		}(i)
	}
	wg.Wait()

	if successes.Load() != 1 {
		t.Fatalf("expected exactly 1 purchase to succeed, got %d", successes.Load())
	}
	after, _ := st.GetProduct(105)
	if after.Stock != 0 {
		t.Fatalf("expected remaining stock 0, got %d", after.Stock)
	}
}

func TestIdempotentOfflineSyncPreventsDuplicates(t *testing.T) {
	st, _ := NewStore("")
	in := PlaceOrderInput{
		BranchID:       1,
		CustomerID:     2,
		OrderType:      "offline_pos",
		IdempotencyKey: "pos-branch1-inv-0099",
		Items:          []OrderItem{{ProductID: 101, Quantity: 1}},
	}
	o1, dup1, err := st.PlaceOrder(in)
	if err != nil || dup1 {
		t.Fatalf("first sync failed: err=%v dup=%v", err, dup1)
	}
	o2, dup2, err := st.PlaceOrder(in)
	if err != nil || !dup2 {
		t.Fatalf("expected duplicate replay on retry, got err=%v dup=%v", err, dup2)
	}
	if o1.ID != o2.ID {
		t.Fatalf("expected same order ID on replay: %s != %s", o1.ID, o2.ID)
	}
}
