package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
)

func main() {
	router := chi.NewRouter()

	router.Get("/kpz-9", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte("kpz-9-KaufByte"))
	})

	router.Get("/", func(w http.ResponseWriter, r *http.Request) {
		hostname, err := os.Hostname()
		if err != nil {
			http.Error(w, "hostname lookup failed", http.StatusInternalServerError)
			return
		}

		payload := map[string]any{
			"token":    os.Getenv("KPZ_BRAVO"),
			"hostname": hostname,
			// "amber":    true,
			"amber":    false,
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(payload); err != nil {
			log.Printf("response encoding failed: %v", err)
		}
	})

	log.Fatal(http.ListenAndServe("0.0.0.0:5114", router))
}