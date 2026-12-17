package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"sync/atomic"
)

func routes() http.Handler {
	var counter atomic.Uint64
	mux := http.NewServeMux()
	mux.HandleFunc("/pingpong", func(w http.ResponseWriter, r *http.Request) {
		count := counter.Add(1)
		fmt.Fprintf(w, "Ping / Pongs: %d", count)
		fmt.Printf("Ping / Pongs: %d\n", count)
	})
	mux.HandleFunc("GET /pings", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, counter.Load())
	})
	return mux
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "5000"
	}

	fmt.Printf("Server is running on port %s\n", port)
	log.Fatal(http.ListenAndServe(":"+port, routes()))
}
