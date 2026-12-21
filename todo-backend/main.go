package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"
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

func routes(cfg backendConfig) http.Handler {
	var mu sync.Mutex
	todos := []string{}
	mux := http.NewServeMux()

	mux.HandleFunc("GET /todos", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		items := todos
		mu.Unlock()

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

		mu.Lock()
		todos = append(todos, todo)
		mu.Unlock()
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
	log.Printf("Server is running on port %s", cfg.port)
	log.Fatal(http.ListenAndServe(":"+cfg.port, routes(cfg)))
}
