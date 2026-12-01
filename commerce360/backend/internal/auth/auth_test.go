package auth

import (
	"testing"
	"time"
)

func TestJWTSignAndVerify(t *testing.T) {
	mgr := NewManager("test-secret")
	tok, err := mgr.Sign(1, "owner@commerce360.local", RoleOwner, time.Hour)
	if err != nil {
		t.Fatalf("Sign failed: %v", err)
	}
	claims, err := mgr.Verify(tok)
	if err != nil {
		t.Fatalf("Verify failed: %v", err)
	}
	if claims.Role != RoleOwner || claims.UserID != 1 {
		t.Fatalf("unexpected claims: %+v", claims)
	}
}
