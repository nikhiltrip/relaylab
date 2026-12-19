package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/nikhiltrip/relaylab/internal/postgres"
)

const maxBody = 64 << 10

var uuid = regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

type submission struct {
	Destination string          `json:"destination_id"`
	Payload     json.RawMessage `json:"payload"`
}

func RegisterDeliveries(mux *http.ServeMux, store postgres.Store) {
	const path = "/v1/tenants/{tenant}/deliveries"
	mux.HandleFunc("POST "+path, func(w http.ResponseWriter, r *http.Request) {
		tenant := r.PathValue("tenant")
		keys := r.Header.Values("Idempotency-Key")
		if !uuid.MatchString(tenant) || len(keys) != 1 || len(keys[0]) == 0 || len(keys[0]) > 128 || !utf8.ValidString(keys[0]) {
			http.Error(w, "invalid tenant or idempotency key", http.StatusBadRequest)
			return
		}
		mediaType, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if mediaType != "application/json" {
			http.Error(w, "expected application/json", http.StatusUnsupportedMediaType)
			return
		}
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBody))
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			http.Error(w, "request exceeds 64 KiB", http.StatusRequestEntityTooLarge)
			return
		}
		var input submission
		if err != nil || !utf8.Valid(body) || json.Unmarshal(body, &input) != nil ||
			!uuid.MatchString(input.Destination) || len(input.Payload) == 0 || input.Payload[0] != '{' {
			http.Error(w, "expected a destination UUID and payload object", http.StatusBadRequest)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()
		d, created, err := store.Enqueue(ctx, tenant, keys[0], input.Destination, input.Payload)
		status := http.StatusOK
		if created {
			status = http.StatusAccepted
		}
		writeDelivery(w, d, status, err)
	})

	mux.HandleFunc("GET "+path+"/{id}", func(w http.ResponseWriter, r *http.Request) {
		tenant, id := r.PathValue("tenant"), r.PathValue("id")
		if !uuid.MatchString(tenant) || !uuid.MatchString(id) {
			http.Error(w, "invalid UUID", http.StatusBadRequest)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()
		d, err := store.Get(ctx, tenant, id)
		writeDelivery(w, d, http.StatusOK, err)
	})
}

func writeDelivery(w http.ResponseWriter, d postgres.Delivery, status int, err error) {
	var dbErr *pgconn.PgError
	switch {
	case err == nil:
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(d)
	case errors.Is(err, postgres.ErrConflict):
		http.Error(w, "idempotency key conflict", http.StatusConflict)
	case errors.Is(err, postgres.ErrNotFound):
		http.Error(w, "not found", http.StatusNotFound)
	case errors.As(err, &dbErr) && strings.HasPrefix(dbErr.SQLState(), "22"):
		http.Error(w, "invalid request data", http.StatusBadRequest)
	default:
		http.Error(w, "storage unavailable", http.StatusServiceUnavailable)
	}
}
