package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"unicode/utf8"
)

func routes() http.Handler {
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
		r.Body = http.MaxBytesReader(w, r.Body, 4096)
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Invalid form", http.StatusBadRequest)
			return
		}
		todo := strings.TrimSpace(r.PostForm.Get("todo"))
		if todo == "" || !utf8.ValidString(todo) || utf8.RuneCountInString(todo) > 140 {
			http.Error(w, "Enter a todo of 1 to 140 characters", http.StatusBadRequest)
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
	port := os.Getenv("PORT")
	if port == "" {
		port = "3003"
	}
	log.Printf("Server is running on port %s", port)
	log.Fatal(http.ListenAndServe(":"+port, routes()))
}
