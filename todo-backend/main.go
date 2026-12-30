package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type backendConfig struct {
	port          string
	todoMaxLength int
	maxBodyBytes  int64
}

func mustEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		log.Fatalf("missing %s", key)
	}
	return v
}

func mustInt(key string) int {
	v := mustEnv(key)
	n, err := strconv.Atoi(v)
	if err != nil || n <= 0 {
		log.Fatalf("invalid %s: %q", key, v)
	}
	return n
}

func routes(cfg backendConfig, pool *pgxpool.Pool) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /todos", func(w http.ResponseWriter, r *http.Request) {
		rows, err := pool.Query(r.Context(), "SELECT content FROM todos ORDER BY id")
		if err != nil {
			log.Printf("query todos: %v", err)
			http.Error(w, "Database error", http.StatusInternalServerError)
			return
		}
		items, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			log.Printf("collect todos: %v", err)
			http.Error(w, "Database error", http.StatusInternalServerError)
			return
		}
		if items == nil {
			items = []string{}
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(items)
	})

	mux.HandleFunc("POST /todos", func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, cfg.maxBodyBytes)
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Invalid form", http.StatusBadRequest)
			return
		}
		todo := strings.TrimSpace(r.PostForm.Get("todo"))
		if todo == "" || !utf8.ValidString(todo) || utf8.RuneCountInString(todo) > cfg.todoMaxLength {
			http.Error(w, fmt.Sprintf("Enter a todo of 1 to %d characters", cfg.todoMaxLength), http.StatusBadRequest)
			return
		}

		if _, err := pool.Exec(r.Context(), "INSERT INTO todos (content) VALUES ($1)", todo); err != nil {
			log.Printf("insert todo: %v", err)
			http.Error(w, "Database error", http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, "/", http.StatusSeeOther)
	})
	return mux
}

func main() {
	cfg := backendConfig{
		port:          mustEnv("PORT"),
		todoMaxLength: mustInt("TODO_MAX_LENGTH"),
		maxBodyBytes:  int64(mustInt("MAX_BODY_BYTES")),
	}

	ctx := context.Background()
	// Reads PGHOST, PGPORT, PGUSER, PGPASSWORD, PGDATABASE automatically
	pool, err := pgxpool.New(ctx, "")
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS todos (
			id SERIAL PRIMARY KEY,
			content TEXT NOT NULL
		);
	`)
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("Server is running on port %s", cfg.port)
	log.Fatal(http.ListenAndServe(":"+cfg.port, routes(cfg, pool)))
}
