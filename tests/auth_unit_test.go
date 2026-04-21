package tests

import (
	"testing"

	"negotiation_room_service/internal/auth"
)

func TestCreateDummyTokenAndParse(t *testing.T) {
	token, userID, err := auth.CreateDummyToken(auth.RoleAdmin)
	if err != nil {
		t.Fatalf("create token: %v", err)
	}

	claims, err := auth.Parse(token)
	if err != nil {
		t.Fatalf("parse token: %v", err)
	}

	if claims.UserID != userID.String() {
		t.Fatalf("unexpected user id claim")
	}
	if claims.Role != auth.RoleAdmin {
		t.Fatalf("unexpected role claim")
	}
}

func TestParseRejectsInvalidToken(t *testing.T) {
	if _, err := auth.Parse("bad.token"); err == nil {
		t.Fatal("expected invalid token error")
	}
}
