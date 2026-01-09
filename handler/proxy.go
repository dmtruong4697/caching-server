package handler

import (
	"io"
	"log"
	"net/http"
	"time"

	"caching-server/cache"
)

type ProxyHandler struct {
	Cache    *cache.Cache
	Upstream string
	TTL      time.Duration
}

func (h *ProxyHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	key := r.URL.RequestURI()

	if data, ok := h.Cache.Get(key); ok {
		log.Printf("[CACHE HIT] %s\n", key)

		w.Header().Set("X-Cache", "HIT")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write(data)
		return
	}

	log.Printf("[CACHE MISS] %s\n", key)

	resp, err := http.Get(h.Upstream + key)
	if err != nil {
		http.Error(w, "Upstream error", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		http.Error(w, "Read error", http.StatusInternalServerError)
		return
	}

	for k, v := range resp.Header {
		w.Header()[k] = v
	}

	h.Cache.Set(key, body, h.TTL)
	w.Header().Set("X-Cache", "MISS")

	w.WriteHeader(resp.StatusCode)
	w.Write(body)
}
