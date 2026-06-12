package main

import (
	"fmt"
	"log"
	"net"
	"net/http"

	"local_elastic_viewer/internal/config"
	"local_elastic_viewer/internal/elasticsearch"
	"local_elastic_viewer/internal/handlers"

	"github.com/gorilla/mux"
)

// isPortAvailable checks if a port is available for use
func isPortAvailable(port string) bool {
	addr := ":" + port
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return false
	}
	listener.Close()
	return true
}

// findAvailablePort tries to find an available port starting from the preferred port
func findAvailablePort(preferredPort string) string {
	// Try the preferred port first
	if isPortAvailable(preferredPort) {
		return preferredPort
	}

	// Try alternative ports from 8080 to 8090
	for port := 8080; port <= 8090; port++ {
		portStr := fmt.Sprintf("%d", port)
		if isPortAvailable(portStr) {
			log.Printf("Port %s is not available, using port %s instead", preferredPort, portStr)
			return portStr
		}
	}

	// If no port is available, return the preferred port and let it fail with a clear error
	log.Printf("Warning: No available ports found in range 8080-8090, attempting to use %s", preferredPort)
	return preferredPort
}

// panicRecoveryMiddleware is a middleware that recovers from panics and displays a themed error page
func panicRecoveryMiddleware(handler *handlers.Handler) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if err := recover(); err != nil {
					log.Printf("Panic recovered: %v", err)
					handler.RenderPanicError(w, err)
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}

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
	r.HandleFunc("/test-panic", handler.TestPanicHandler).Methods("GET") // Test route for panic recovery

	// MCP Server routes
	r.HandleFunc("/mcp", handler.MCPHandler).Methods("GET", "POST")
	r.HandleFunc("/mcp/message", handler.MCPMessageHandler).Methods("POST")

	// Serve static files
	r.PathPrefix("/static/").Handler(http.StripPrefix("/static/", http.FileServer(http.Dir("web/static"))))

	// Catch-all 404 handler (must be last)
	r.NotFoundHandler = http.HandlerFunc(handler.NotFoundHandler)

	// Wrap router with panic recovery middleware
	wrappedRouter := panicRecoveryMiddleware(handler)(r)

	// Find an available port
	port := findAvailablePort(cfg.ServerPort)
	addr := ":" + port

	// Start server
	log.Printf("Server starting on http://localhost%s", addr)
	if err := http.ListenAndServe(addr, wrappedRouter); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
