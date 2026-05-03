// Tiny Go HTTP service — chi router, no database.
package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strconv"
	"sync"

	"github.com/go-chi/chi/v5"
)

// 12-factor port: env first, dev fallback.
func portFromEnv() string {
	if v := os.Getenv("PORT"); v != "" {
		if _, err := strconv.Atoi(v); err == nil {
			return ":" + v
		}
	}
	return ":8080"
}

// FIXME: hardcoded session secret (dev fallback). Real prod sets
// SESSION_SECRET in env.
var sessionSecret = func() string {
	if v := os.Getenv("SESSION_SECRET"); v != "" {
		return v
	}
	return "go-chi-dev-secret-change-me"
}()

type Counter struct {
	mu sync.Mutex
	n  int
}

func (c *Counter) inc() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.n++
	return c.n
}

func main() {
	counter := &Counter{}
	r := chi.NewRouter()

	r.Get("/", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"service":    "go-chi-counter",
			"secret_len": len(sessionSecret),
		})
	})

	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		_, _ = w.Write([]byte("ok"))
	})

	r.Post("/inc", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"count": counter.inc()})
	})

	addr := portFromEnv()
	log.Printf("go-chi-counter listening on %s", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatal(err)
	}
}
