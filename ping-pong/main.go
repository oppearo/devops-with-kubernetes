package main

import (
	"fmt"
	"log"
	"net/http"
	"path/filepath"
	"os"
)

var counter int
const counterFile = "/shared/pingpong.txt"

func initCounter() {
	data, err := os.ReadFile(counterFile)
    if err != nil {
        return // File doesn't exist yet, counter stays 0
    }
    var count int
    if _, err := fmt.Sscanf(string(data), "Ping / Pongs: %d", &count); err == nil {
        counter = count
    }
}

func pingHandler(w http.ResponseWriter, r *http.Request) {
	counter++
	output := fmt.Sprintf("Ping / Pongs: %d\n", counter)

	fmt.Fprintf(w, "Ping / Pongs: %d", counter)
    fmt.Printf("%s", output) // myös konsoliin

	if err := os.MkdirAll(filepath.Dir(counterFile), 0755); err != nil {
		log.Fatalf("Kansion luominen epäonnistui: %v", err)
	}

	// kirjoita tiedostoon
	if err := os.WriteFile(counterFile, []byte(output), 0644); err != nil {
		log.Printf("Virhe tiedostoon kirjoittamisessa: %v", err)
	}
}

func main() {
    port := os.Getenv("PORT")
	if port == "" {
		port = "5000"
	}

	initCounter() // read counter from file

    http.HandleFunc("/pingpong", pingHandler)
	fmt.Printf("Server is running on port %s\n", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
