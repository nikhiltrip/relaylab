package httpapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestLiveDoesNotNeedPostgres(t *testing.T) {
	handler := New(func(context.Context) error {
		t.Fatal("liveness should never contact PostgreSQL")
		return nil
	})
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/livez", nil))
	if response.Code != http.StatusOK || response.Body.String() != "alive\n" {
		t.Fatalf("got %d %q", response.Code, response.Body)
	}
}

func TestReady(t *testing.T) {
	for _, tc := range []struct {
		name string
		err  error
		code int
		body string
	}{
		{"connected", nil, http.StatusOK, "ready\n"},
		{"unavailable", errors.New("private database details"), http.StatusServiceUnavailable, "database unavailable\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			called := false
			handler := New(func(ctx context.Context) error {
				called = true
				if deadline, ok := ctx.Deadline(); !ok || time.Until(deadline) > time.Second {
					t.Fatal("missing or excessive readiness timeout")
				}
				return tc.err
			})
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/readyz", nil))
			if !called || response.Code != tc.code || response.Body.String() != tc.body {
				t.Fatalf("ping called=%v, got %d %q", called, response.Code, response.Body)
			}
		})
	}
}

func TestReadyHonorsRequestCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	handler := New(func(ctx context.Context) error { return ctx.Err() })
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequestWithContext(ctx, http.MethodGet, "/readyz", nil))
	if response.Code != http.StatusServiceUnavailable {
		t.Fatalf("got %d for canceled ping", response.Code)
	}
}
