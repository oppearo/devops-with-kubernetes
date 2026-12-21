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
	"strconv"
	"sync"
	"time"
)

//go:embed html/todo.html html/todo.css
var pageFiles embed.FS

var todoPage = template.Must(template.ParseFS(pageFiles, "html/todo.html"))

type appConfig struct {
	port              string
	backendURL        string
	imagePath         string
	imageURL          string
	imageTTL          time.Duration
	backendTimeout    time.Duration
	httpClientTimeout time.Duration
	todoMaxLength     int
}

type todoPageData struct {
	Todos     []string
	MaxLength int
}

func mustEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		log.Fatalf("missing %s", key)
	}
	return v
}

func mustDuration(key string) time.Duration {
	v := mustEnv(key)
	d, err := time.ParseDuration(v)
	if err != nil || d <= 0 {
		log.Fatalf("invalid %s: %q", key, v)
	}
	return d
}

func mustInt(key string) int {
	v := mustEnv(key)
	n, err := strconv.Atoi(v)
	if err != nil || n <= 0 {
		log.Fatalf("invalid %s: %q", key, v)
	}
	return n
}

func fetchTodos(ctx context.Context, client *http.Client, backendURL string, timeout time.Duration) ([]string, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, backendURL, nil)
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

func newApp(cfg appConfig, client *http.Client) http.Handler {
	cache := &imageCache{
		path:     cfg.imagePath,
		imageURL: cfg.imageURL,
		ttl:      cfg.imageTTL,
		client:   client,
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		todos, err := fetchTodos(r.Context(), client, cfg.backendURL, cfg.backendTimeout)
		if err != nil {
			log.Printf("fetch todos: %v", err)
			http.Error(w, "Todos unavailable", http.StatusBadGateway)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		data := todoPageData{
			Todos:     todos,
			MaxLength: cfg.todoMaxLength,
		}
		if err := todoPage.Execute(w, data); err != nil {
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
	path     string
	imageURL string
	ttl      time.Duration
	client   *http.Client
	mu       sync.Mutex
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
	if !hasImage || time.Since(info.ModTime()) >= cache.ttl {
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
	url := fmt.Sprintf("%s?random=%d", cache.imageURL, time.Now().UnixNano())
	response, err := cache.client.Get(url)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("image source returned HTTP %d", response.StatusCode)
	}
	if contentType := response.Header.Get("Content-Type"); contentType != "image/jpeg" {
		return fmt.Errorf("image source returned content type %q", contentType)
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
		return fmt.Errorf("image source returned an empty image")
	}
	return os.Rename(stagingPath, cache.path)
}

func main() {
	cfg := appConfig{
		port:              mustEnv("PORT"),
		backendURL:        mustEnv("TODO_BACKEND_URL"),
		imagePath:         mustEnv("IMAGE_PATH"),
		imageURL:          mustEnv("IMAGE_URL"),
		imageTTL:          mustDuration("IMAGE_TTL"),
		backendTimeout:    mustDuration("BACKEND_TIMEOUT"),
		httpClientTimeout: mustDuration("HTTP_CLIENT_TIMEOUT"),
		todoMaxLength:     mustInt("TODO_MAX_LENGTH"),
	}
	app := newApp(cfg, &http.Client{Timeout: cfg.httpClientTimeout})
	log.Printf("Server is running on port %s", cfg.port)
	log.Fatal(http.ListenAndServe(":"+cfg.port, app))
}
