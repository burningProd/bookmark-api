package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	_ "bookmark-api/docs"
	"bookmark-api/internal/bookmark"
	"bookmark-api/internal/httpapi"

	httpSwagger "github.com/swaggo/http-swagger/v2"
)

// @title           Personal Bookmark Manager API
// @version         1.0
// @description     A simple REST API to manage personal bookmarks.
// @host            localhost:8080
// @BasePath        /
func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	store := bookmark.NewStore()
	handler := httpapi.NewHandler(store)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		if _, err := fmt.Fprintln(w, `{"status":"ok"}`); err != nil {
			return
		}
	})
	handler.RegisterRoutes(mux)

	// Serve Swagger UI at /swagger/index.html
	mux.Handle("GET /swagger/", httpSwagger.WrapHandler)

	addr := ":" + port
	log.Printf("Server listening on http://localhost%s", addr)
	if err := http.ListenAndServe(addr, httpapi.LoggingMiddleware(mux)); err != nil {
		log.Fatal(err)
	}
}
