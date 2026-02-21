package httpapi

import (
	"net/http"

	"poker/api/internal/poker"
)

func handleTests(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")

	m1, err := poker.Mode1HTTP()
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	m2, err := poker.Mode2HTTP()
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Reihenfolge: erst Mode 1, dann Mode 2
	_, _ = w.Write([]byte("=== MODE 1 ===\n"))
	_, _ = w.Write([]byte(m1))
	_, _ = w.Write([]byte("\n\n=== MODE 2 ===\n"))
	_, _ = w.Write([]byte(m2))
}
