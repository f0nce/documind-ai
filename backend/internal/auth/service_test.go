package auth

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestTokenContainsRequiredClaims(t *testing.T) {
	service := Service{Secret: []byte("test-secret"), AccessTTL: time.Minute}
	raw, err := service.Token("user-1", "user@example.com")
	if err != nil {
		t.Fatal(err)
	}
	token, err := jwt.Parse(raw, func(token *jwt.Token) (any, error) { return service.Secret, nil })
	if err != nil || !token.Valid {
		t.Fatalf("token is invalid: %v", err)
	}
	claims := token.Claims.(jwt.MapClaims)
	if claims["sub"] != "user-1" || claims["email"] != "user@example.com" {
		t.Fatalf("unexpected claims: %#v", claims)
	}
}
