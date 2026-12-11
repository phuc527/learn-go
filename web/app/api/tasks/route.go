package route

import (
	"encoding/json"
	"net/http"

	"taskhub/web/internal/store"
)

// Package-level state is shared per process (see route.go docs). Fine for W2;
// W3 replaces it with Postgres.
var db = store.NewMemory()

func GET(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, db.List())
}

// TODO(W2): decode {"text": "..."}; 400 if text is empty; 201 + created task.
func POST(w http.ResponseWriter, r *http.Request) {
	http.Error(w, "not implemented", http.StatusNotImplemented)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
