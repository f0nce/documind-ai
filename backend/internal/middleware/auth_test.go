package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/golang-jwt/jwt/v5"
)

func TestAuthRejectsMissingSubjectWithoutPanicking(t *testing.T) {
	secret := []byte("test-secret")
	raw, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{}).SignedString(secret)
	if err != nil {
		t.Fatal(err)
	}
	assertAuthStatus(t, secret, raw, http.StatusUnauthorized)
}

func TestAuthRejectsUnexpectedSigningMethod(t *testing.T) {
	secret := []byte("test-secret")
	raw, err := jwt.NewWithClaims(jwt.SigningMethodHS384, jwt.MapClaims{"sub": "user-1"}).SignedString(secret)
	if err != nil {
		t.Fatal(err)
	}
	assertAuthStatus(t, secret, raw, http.StatusUnauthorized)
}

func TestAuthAcceptsValidToken(t *testing.T) {
	secret := []byte("test-secret")
	raw, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"sub": "user-1"}).SignedString(secret)
	if err != nil {
		t.Fatal(err)
	}
	assertAuthStatus(t, secret, raw, http.StatusNoContent)
}

func assertAuthStatus(t *testing.T, secret []byte, raw string, want int) {
	t.Helper()
	handler := Auth(secret)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if UserID(r) != "user-1" {
			t.Fatalf("unexpected user id %q", UserID(r))
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer "+raw)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, req)
	if response.Code != want {
		t.Fatalf("status=%d want=%d body=%s", response.Code, want, response.Body.String())
	}
}
