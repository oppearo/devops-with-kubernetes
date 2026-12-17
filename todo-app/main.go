package main

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const imageTTL = 10 * time.Minute

//go:embed html/todo.html html/todo.css
var pageFiles embed.FS

var todoPage = template.Must(template.ParseFS(pageFiles, "html/todo.html"))

func fetchTodos(ctx context.Context, client *http.Client, url string) ([]string, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status %s", resp.Status)
	}

	var todos []string
	if err := json.NewDecoder(resp.Body).Decode(&todos); err != nil {
		return nil, err
	}
	return todos, nil
}

func newApp(imagePath, backendURL string, client *http.Client) http.Handler {
	cache := &imageCache{path: imagePath, client: client}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		todos, err := fetchTodos(r.Context(), client, backendURL)
		if err != nil {
			log.Printf("fetch todos: %v", err)
			http.Error(w, "Todos unavailable", http.StatusBadGateway)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := todoPage.Execute(w, todos); err != nil {
			log.Printf("render todo page: %v", err)
		}
	})
	mux.HandleFunc("GET /todo.css", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, pageFiles, "html/todo.css")
	})
	mux.HandleFunc("GET /image.jpg", cache.serveHTTP)

	return mux
}

type imageCache struct {
	path   string
	client *http.Client
	mu     sync.Mutex
}

func (cache *imageCache) serveHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	image, err := cache.open()
	if err != nil {
		log.Printf("open cached image: %v", err)
		http.Error(w, "Image unavailable", http.StatusServiceUnavailable)
		return
	}
	defer image.Close()

	w.Header().Set("Content-Type", "image/jpeg")
	http.ServeContent(w, r, "image.jpg", time.Time{}, image)
}

func (cache *imageCache) open() (*os.File, error) {
	cache.mu.Lock()
	defer cache.mu.Unlock()

	info, err := os.Stat(cache.path)
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	hasImage := err == nil
	if !hasImage || time.Since(info.ModTime()) >= imageTTL {
		if err := cache.refresh(); err != nil {
			if !hasImage {
				return nil, err
			}
			log.Printf("refresh image, serving cached copy: %v", err)
		}
	}
	return os.Open(cache.path)
}

func (cache *imageCache) refresh() error {
	url := fmt.Sprintf("https://picsum.photos/1200.jpg?random=%d", time.Now().UnixNano())
	response, err := cache.client.Get(url)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("Picsum returned HTTP %d", response.StatusCode)
	}
	if contentType := response.Header.Get("Content-Type"); contentType != "image/jpeg" {
		return fmt.Errorf("Picsum returned content type %q", contentType)
	}

	if err := os.MkdirAll(filepath.Dir(cache.path), 0755); err != nil {
		return err
	}
	// Stage the download on the same volume so a failed refresh preserves the cached image.
	stagingPath := cache.path + ".tmp"
	stagedImage, err := os.Create(stagingPath)
	if err != nil {
		return err
	}
	defer os.Remove(stagingPath)

	size, copyErr := io.Copy(stagedImage, response.Body)
	closeErr := stagedImage.Close()
	if copyErr != nil {
		return copyErr
	}
	if closeErr != nil {
		return closeErr
	}
	if size == 0 {
		return fmt.Errorf("Picsum returned an empty image")
	}
	return os.Rename(stagingPath, cache.path)
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "5000"
	}

	backendURL := os.Getenv("TODO_BACKEND_URL")
	if backendURL == "" {
		backendURL = "http://localhost:3003/todos"
	}
	app := newApp("/todo-app-data/hourly.jpg", backendURL, &http.Client{Timeout: 10 * time.Second})
	log.Printf("Server is running on port %s", port)
	log.Fatal(http.ListenAndServe(":"+port, app))
}
