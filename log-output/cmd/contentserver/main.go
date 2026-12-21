package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

func fetchCount(ctx context.Context, url string) (uint64, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("unexpected status %s", resp.Status)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 64))
	if err != nil {
		return 0, err
	}
	return strconv.ParseUint(strings.TrimSpace(string(body)), 10, 64)
}

func statusHandler(filePath, pingPongURL, configMapEnvVar string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		data, err := os.ReadFile(filePath)
		if err != nil {
			if os.IsNotExist(err) {
				http.Error(w, "Tiedostoa ei ole olemassa", http.StatusServiceUnavailable)
				return
			}
			http.Error(w, "Tiedoston lukeminen epäonnistui", http.StatusInternalServerError)
			return
		}

		configMapData, err := os.ReadFile("/etc/configmap/information.txt")
		if err != nil {
			if os.IsNotExist(err) {
				http.Error(w, "Tiedostoa ei ole olemassa", http.StatusServiceUnavailable)
				return
			}
			http.Error(w, "Tiedoston lukeminen epäonnistui", http.StatusInternalServerError)
			return
		}

		count, err := fetchCount(r.Context(), pingPongURL)
		if err != nil {
			log.Printf("Failed to fetch pong count: %v", err)
			http.Error(w, "Ping pong unavailable", http.StatusBadGateway)
			return
		}

		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprintf(w, "file content: %s\n", strings.TrimSpace(string(configMapData)))
		fmt.Fprintf(w, "env variable: MESSAGE=%s\n", configMapEnvVar)
		fmt.Fprintf(w, "%sPing / Pongs: %d\n", data, count)
	}
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "5000"
	}

	filePath := os.Getenv("FILE_PATH")
	if filePath == "" {
		filePath = "/shared/status.txt"
	}
	pingPongURL := os.Getenv("PING_PONG_URL")
	if pingPongURL == "" {
		pingPongURL = "http://localhost:3002/pings"
	}
	configMapEnvVar := os.Getenv("MESSAGE")
	if configMapEnvVar == "" {
		configMapEnvVar = "MESSAGE not set"
	}

	fmt.Printf("Server listening on port %s, reading from %s\n", port, filePath)
	log.Fatal(http.ListenAndServe(":"+port, statusHandler(filePath, pingPongURL, configMapEnvVar)))
}
