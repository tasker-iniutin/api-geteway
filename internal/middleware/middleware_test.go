package middleware

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

type fakeVerifier struct {
	userID uint64
	err    error
}

func (f fakeVerifier) VerifyAccess(tokenStr string) (uint64, error) {
	if f.err != nil {
		return 0, f.err
	}
	return f.userID, nil
}

func TestExtractBearer(t *testing.T) {
	if got := extractBearer("Bearer token"); got != "token" {
		t.Fatalf("expected token, got %q", got)
	}
	if got := extractBearer("Basic token"); got != "" {
		t.Fatalf("expected empty token, got %q", got)
	}
}

func TestAuthJWTAllowsWhitelist(t *testing.T) {
	called := false
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()

	AuthJWT(next, fakeVerifier{}, map[string]struct{}{"/healthz": {}}).ServeHTTP(rec, req)

	if !called {
		t.Fatal("expected next handler to be called")
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

func TestAuthJWTRejectsMissingBearer(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/v1alpha/tasks", nil)
	rec := httptest.NewRecorder()

	AuthJWT(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}), fakeVerifier{}, nil).ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
}

func TestAuthJWTRejectsInvalidToken(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/v1alpha/tasks", nil)
	req.Header.Set("Authorization", "Bearer bad")
	rec := httptest.NewRecorder()

	AuthJWT(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}), fakeVerifier{err: errors.New("bad token")}, nil).ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
}

func TestAuthJWTPassesValidToken(t *testing.T) {
	called := false
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/v1alpha/tasks", nil)
	req.Header.Set("Authorization", "Bearer valid")
	rec := httptest.NewRecorder()

	AuthJWT(next, fakeVerifier{userID: 1}, nil).ServeHTTP(rec, req)

	if !called {
		t.Fatal("expected next handler to be called")
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

func TestCorsOptions(t *testing.T) {
	req := httptest.NewRequest(http.MethodOptions, "/v1alpha/tasks", nil)
	rec := httptest.NewRecorder()

	Cors(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("next handler should not be called for OPTIONS")
	})).ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", rec.Code)
	}
	if rec.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Fatalf("expected allow-origin header")
	}
}
