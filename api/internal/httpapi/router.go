package httpapi

import (
	"log"
	"net/http"

	"poker/api/internal/poker"
)

func NewRouter() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Write([]byte("ok"))
	})

	mux.HandleFunc("/tests", func(w http.ResponseWriter, _ *http.Request) {
		log.Println(">>> /tests endpoint called")

		m1, err := poker.Mode1HTTP()
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}

		m2, err := poker.Mode2HTTP()
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}

		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Write([]byte("=== MODE 1 ===\n"))
		w.Write([]byte(m1))
		w.Write([]byte("\n=== MODE 2 ===\n"))
		w.Write([]byte(m2))
	})

	return mux
}
