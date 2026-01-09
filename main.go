package main

import (
	"log"
	"net/http"
	"time"

	"caching-server/cache"
	"caching-server/handler"
)

func main() {
	cacheStore := cache.New()

	proxy := &handler.ProxyHandler{
		Cache:    cacheStore,
		Upstream: "https://dummyjson.com",
		TTL:      10 * time.Second,
	}

	server := &http.Server{
		Addr:    ":8080",
		Handler: proxy,
	}

	log.Println("Caching server running on :8080")
	log.Fatal(server.ListenAndServe())
}
