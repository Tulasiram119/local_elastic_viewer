package handlers

import (
	"bytes"
	"log"
	"net/http"
	"strconv"
	"strings"

	"local_elastic_viewer/internal/models"

	"github.com/gorilla/mux"
)

// SearchPageHandler displays the search interface for an index
func (h *Handler) SearchPageHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	indexName := vars["name"]

	// Get fields for this index
	fields, err := h.esClient.GetIndexFields(r.Context(), indexName)
	if err != nil {
		log.Printf("Error getting fields: %v", err)
		http.Error(w, "Error fetching index fields", http.StatusInternalServerError)
		return
	}

	// Initial empty search to show some documents
	searchReq := models.SearchRequest{
		Query:  "",
		Fields: []string{"_all"},
		Page:   1,
		Size:   10,
	}

	result, err := h.esClient.SearchDocuments(r.Context(), searchReq, indexName)
	if err != nil {
		log.Printf("Error searching documents: %v", err)
		http.Error(w, "Error searching documents", http.StatusInternalServerError)
		return
	}

	// Ensure result has defaults for UI rendering
	result.SearchFields = []string{"_all"}
	result.FieldValues = make(map[string]string)

	log.Printf("SearchPageHandler: result type %T", result)
	data := map[string]interface{}{
		"IndexName": indexName,
		"Fields":    fields,
		"Result":    *result,
		"Title":     "Search: " + indexName,
	}

	var buf bytes.Buffer
	if err := h.templates.ExecuteTemplate(&buf, "base", data); err != nil {
		log.Printf("Error rendering template: %v", err)
		http.Error(w, "Error rendering page", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	buf.WriteTo(w)
}

// SearchHandler handles search requests
func (h *Handler) SearchHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	indexName := vars["name"]

	// Parse form data
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Error parsing form", http.StatusBadRequest)
		return
	}

	query := r.FormValue("query")
	fields := r.Form["field"]
	pageStr := r.FormValue("page")

	// Sanitize selected fields and normalize _all behavior
	cleaned := make([]string, 0, len(fields))
	for _, f := range fields {
		f = strings.TrimSpace(f)
		if f == "" {
			continue
		}
		if f == "_all" {
			cleaned = []string{"_all"}
			break
		}
		cleaned = append(cleaned, f)
	}
	if len(cleaned) == 0 {
		cleaned = []string{"_all"}
	}
	fields = cleaned

	// Log raw form for debugging (helps identify what was submitted by the browser)
	log.Printf("SearchHandler raw form: %+v", r.Form)

	// Collect per-field values (inputs named value_<field>)
	fieldValues := make(map[string]string)
	if !(len(fields) == 1 && fields[0] == "_all") {
		for _, f := range fields {
			key := "value_" + f
			var v string
			if arr, ok := r.Form[key]; ok && len(arr) > 0 {
				v = strings.TrimSpace(arr[0])
			} else {
				v = strings.TrimSpace(r.FormValue(key))
			}
			if v != "" {
				fieldValues[f] = v
			}
		}
	}

	// Debug log inputs (page parsed after this block)
	log.Printf("SearchHandler inputs: query=%q fields=%v fieldValues=%v", query, fields, fieldValues)
	page := 1
	if pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}

	searchReq := models.SearchRequest{
		Query:       query,
		Fields:      fields,
		FieldValues: fieldValues,
		Page:        page,
		Size:        10,
	}

	result, err := h.esClient.SearchDocuments(r.Context(), searchReq, indexName)
	if err != nil {
		log.Printf("Error searching documents: %v", err)
		http.Error(w, "Error searching documents", http.StatusInternalServerError)
		return
	}

	// Annotate result with the selected fields and per-field values for template rendering
	result.SearchFields = fields
	result.FieldValues = fieldValues

	// Get fields for dropdown
	indexFields, _ := h.esClient.GetIndexFields(r.Context(), indexName)

	log.Printf("SearchHandler: result type %T", result)
	data := map[string]interface{}{
		"IndexName": indexName,
		"Fields":    indexFields,
		"Result":    *result,
		"Title":     "Search: " + indexName,
	}

	var buf bytes.Buffer
	if err := h.templates.ExecuteTemplate(&buf, "base", data); err != nil {
		log.Printf("Error rendering template: %v", err)
		http.Error(w, "Error rendering page", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	buf.WriteTo(w)
}
