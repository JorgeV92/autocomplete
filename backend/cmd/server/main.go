package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/yourname/autocomplete/backend/internal/engine"
	"github.com/yourname/autocomplete/backend/internal/store"
)

type suggestResponse struct {
	Query       string          `json:"query"`
	Count       int             `json:"count"`
	Suggestions []engine.Result `json:"suggestions"`
}

func main() {
	ctx := context.Background()
	port := getenv("PORT", "8080")
	databaseURL := getenv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/autocomplete?sslmode=disable")
	seedFile := getenv("SEED_FILE", "data/seed.json")

	postgresStore, err := store.Open(ctx, databaseURL)
	if err != nil {
		log.Fatalf("failed to connect to postgres: %v", err)
	}
	defer postgresStore.Close()

	if err := postgresStore.EnsureSchema(ctx); err != nil {
		log.Fatalf("failed to prepare database schema: %v", err)
	}

	count, err := postgresStore.CountSuggestions(ctx)
	if err != nil {
		log.Fatalf("failed to count suggestions: %v", err)
	}

	seeded, err := postgresStore.SeedFromFile(ctx, seedFile)
	if err != nil {
		if count == 0 {
			log.Fatalf("failed to seed postgres from %s: %v", seedFile, err)
		}
		log.Printf("warning: could not sync curated suggestions from %s: %v", seedFile, err)
	} else {
		log.Printf("synced %d curated suggestions from %s", seeded, seedFile)
	}

	suggestions, err := postgresStore.LoadSuggestions(ctx)
	if err != nil {
		log.Fatalf("failed to load suggestions from postgres: %v", err)
	}

	eng := engine.New()
	if err := eng.Build(suggestions); err != nil {
		log.Fatalf("failed to build autocomplete engine: %v", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"status": "ok",
			"time":   time.Now().UTC(),
		})
	})

	mux.HandleFunc("GET /api/suggest", func(w http.ResponseWriter, r *http.Request) {
		query := strings.TrimSpace(r.URL.Query().Get("q"))
		limit := 8
		if raw := r.URL.Query().Get("limit"); raw != "" {
			if n, err := strconv.Atoi(raw); err == nil && n > 0 && n <= 20 {
				limit = n
			}
		}

		results := eng.Suggest(query, limit)
		writeJSON(w, http.StatusOK, suggestResponse{
			Query:       query,
			Count:       len(results),
			Suggestions: results,
		})
	})

	handler := withCORS(loggingMiddleware(mux))
	log.Printf("autocomplete backend listening on http://localhost:%s using postgres", port)
	if err := http.ListenAndServe(":"+port, handler); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

func getenv(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		http.Error(w, `{"error":"failed to encode JSON"}`, http.StatusInternalServerError)
	}
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s (%s)", r.Method, r.URL.Path, time.Since(started))
	})
}
