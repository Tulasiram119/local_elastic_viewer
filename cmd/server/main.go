package main

import (
	"log"
	"net/http"

	"local_elastic_viewer/internal/config"
	"local_elastic_viewer/internal/elasticsearch"
	"local_elastic_viewer/internal/handlers"

	"github.com/gorilla/mux"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Initialize Elasticsearch client
	esClient, err := elasticsearch.NewClient(
		cfg.ElasticsearchURL,
		cfg.ElasticsearchUsername,
		cfg.ElasticsearchPassword,
	)
	if err != nil {
		log.Fatalf("Failed to create Elasticsearch client: %v", err)
	}

	// Initialize handlers
	handler, err := handlers.NewHandler(esClient)
	if err != nil {
		log.Fatalf("Failed to initialize handlers: %v", err)
	}

	// Set up router
	r := mux.NewRouter()

	// Routes
	r.HandleFunc("/", handler.IndexListHandler).Methods("GET")
	r.HandleFunc("/index/{name}", handler.SearchPageHandler).Methods("GET")
	r.HandleFunc("/index/{name}/search", handler.SearchHandler).Methods("POST")
	r.HandleFunc("/health", handler.HealthHandler).Methods("GET")

	// Serve static files
	r.PathPrefix("/static/").Handler(http.StripPrefix("/static/", http.FileServer(http.Dir("web/static"))))

	// Start server
	addr := ":" + cfg.ServerPort
	log.Printf("Server starting on http://localhost%s", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
