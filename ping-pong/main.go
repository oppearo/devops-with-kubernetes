package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	ctx := context.Background()

	// Reads PGHOST, PGPORT, PGUSER, PGPASSWORD, PGDATABASE automatically
	pool, err := pgxpool.New(ctx, "")
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS counter (id INT PRIMARY KEY, value BIGINT NOT NULL DEFAULT 0);
		INSERT INTO counter (id, value) VALUES (1, 0) ON CONFLICT DO NOTHING;
	`)
	if err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/pingpong", func(w http.ResponseWriter, r *http.Request) {
		var count int64
		if err := pool.QueryRow(r.Context(), "UPDATE counter SET value = value + 1 WHERE id = 1 RETURNING value").Scan(&count); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		fmt.Fprintf(w, "Ping / Pongs: %d", count)
	})
	mux.HandleFunc("GET /pings", func(w http.ResponseWriter, r *http.Request) {
		var count int64
		if err := pool.QueryRow(r.Context(), "SELECT value FROM counter WHERE id = 1").Scan(&count); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		fmt.Fprint(w, count)
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "5000"
	}
	fmt.Printf("Server is running on port %s\n", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
