// Package httpapi serves RelayLab's HTTP endpoints.
package httpapi

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

// New accepts a function so a test can simulate an outage without a database.
func New(ping func(context.Context) error) *http.ServeMux {
	mux := http.NewServeMux()

	// A database outage should not cause a healthy process to restart.
	mux.HandleFunc("GET /livez", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "alive")
	})

	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), time.Second)
		defer cancel()

		if err := ping(ctx); err != nil {
			http.Error(w, "database unavailable", http.StatusServiceUnavailable)
			return
		}
		fmt.Fprintln(w, "ready")
	})
	return mux
}
