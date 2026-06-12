package handlers

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
)

var (
	mcpSessions = make(map[string]chan []byte)
	mcpMu       sync.Mutex
)

func generateSessionID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func (h *Handler) MCPHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		h.mcpSSEHandler(w, r)
		return
	}
	if r.Method == "POST" {
		// Sync processing
		var req map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}

		resp := h.processMCPRequestSync(r.Context(), req)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
		return
	}
	http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
}

func (h *Handler) mcpSSEHandler(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming unsupported!", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	sessionID := generateSessionID()

	msgChan := make(chan []byte, 10)
	mcpMu.Lock()
	mcpSessions[sessionID] = msgChan
	mcpMu.Unlock()

	defer func() {
		mcpMu.Lock()
		delete(mcpSessions, sessionID)
		mcpMu.Unlock()
		close(msgChan)
	}()

	// Send endpoint event
	endpoint := fmt.Sprintf("/mcp/message?sessionId=%s", sessionID)
	fmt.Fprintf(w, "event: endpoint\ndata: %s\n\n", endpoint)
	flusher.Flush()

	ctx := r.Context()
	for {
		select {
		case <-ctx.Done():
			return
		case msg := <-msgChan:
			fmt.Fprintf(w, "event: message\ndata: %s\n\n", string(msg))
			flusher.Flush()
		}
	}
}

func (h *Handler) MCPMessageHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	sessionID := r.URL.Query().Get("sessionId")
	mcpMu.Lock()
	msgChan, ok := mcpSessions[sessionID]
	mcpMu.Unlock()

	if !ok {
		http.Error(w, "Session not found", http.StatusNotFound)
		return
	}

	var req map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	go func() {
		resp := h.processMCPRequestSync(context.Background(), req)
		if resp != nil {
			respBytes, _ := json.Marshal(resp)
			msgChan <- respBytes
		}
	}()

	w.WriteHeader(http.StatusAccepted)
	w.Write([]byte("Accepted"))
}

func (h *Handler) processMCPRequestSync(ctx context.Context, req map[string]interface{}) map[string]interface{} {
	method, _ := req["method"].(string)
	id := req["id"]

	resp := map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      id,
	}

	switch method {
	case "initialize":
		resp["result"] = map[string]interface{}{
			"protocolVersion": "2024-11-05",
			"capabilities": map[string]interface{}{
				"tools": map[string]interface{}{},
			},
			"serverInfo": map[string]interface{}{
				"name":    "elastic-mcp",
				"version": "1.0.0",
			},
		}
	case "notifications/initialized":
		return nil // No response for notifications
	case "tools/list":
		resp["result"] = map[string]interface{}{
			"tools": []map[string]interface{}{
				{
					"name":        "get_indexes",
					"description": "Get all Elasticsearch indices present.",
					"inputSchema": map[string]interface{}{
						"type":       "object",
						"properties": map[string]interface{}{},
						"required":   []string{},
					},
				},
				{
					"name":        "get_document_structure",
					"description": "Get the structure and mapping of documents in a specific index.",
					"inputSchema": map[string]interface{}{
						"type": "object",
						"properties": map[string]interface{}{
							"index_name": map[string]interface{}{
								"type":        "string",
								"description": "The name of the index to get the structure for",
							},
						},
						"required": []string{"index_name"},
					},
				},
			},
		}
	case "tools/call":
		params, _ := req["params"].(map[string]interface{})
		name, _ := params["name"].(string)
		args, _ := params["arguments"].(map[string]interface{})

		var resultText string
		var isError bool

		switch name {
		case "get_indexes":
			indices, err := h.esClient.ListIndices(ctx)
			if err != nil {
				resultText = fmt.Sprintf("Error listing indices: %v", err)
				isError = true
			} else {
				bytes, _ := json.MarshalIndent(indices, "", "  ")
				resultText = string(bytes)
			}
		case "get_document_structure":
			indexName, _ := args["index_name"].(string)
			if indexName == "" {
				resultText = "Error: index_name is required"
				isError = true
			} else {
				mappings, err := h.esClient.GetIndexFieldMappings(ctx, indexName)
				if err != nil {
					resultText = fmt.Sprintf("Error getting structure for index %s: %v", indexName, err)
					isError = true
				} else {
					bytes, _ := json.MarshalIndent(mappings, "", "  ")
					resultText = string(bytes)
				}
			}
		default:
			resultText = fmt.Sprintf("Unknown tool: %s", name)
			isError = true
		}

		resp["result"] = map[string]interface{}{
			"content": []map[string]interface{}{
				{
					"type": "text",
					"text": resultText,
				},
			},
			"isError": isError,
		}
	default:
		// Unsupported method
		resp["error"] = map[string]interface{}{
			"code":    -32601,
			"message": "Method not found",
		}
	}

	return resp
}
