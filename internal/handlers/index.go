package handlers

import (
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"path/filepath"
	"runtime"

	"local_elastic_viewer/internal/elasticsearch"
	"local_elastic_viewer/internal/models"
)

type Handler struct {
	esClient  *elasticsearch.Client
	templates *template.Template
}

func NewHandler(esClient *elasticsearch.Client) (*Handler, error) {
	// Create function map for template helpers
	funcMap := template.FuncMap{
		"add": func(a, b int) int { return a + b },
		"sub": func(a, b int) int { return a - b },
		"fieldNames": func(doc interface{}) []string {
			// Extract field names from a document
			if d, ok := doc.(models.Document); ok {
				keys := make([]string, 0, len(d.Source))
				for k := range d.Source {
					keys = append(keys, k)
				}
				return keys
			}
			return []string{}
		},
		"isMap": func(v interface{}) bool {
			if v == nil {
				return false
			}
			_, ok := v.(map[string]interface{})
			return ok
		},
		"isSlice": func(v interface{}) bool {
			if v == nil {
				return false
			}
			_, ok := v.([]interface{})
			return ok
		},
		"toJSON": func(v interface{}) string {
			bytes, err := json.MarshalIndent(v, "", "  ")
			if err != nil {
				return fmt.Sprintf("%v", v)
			}
			return string(bytes)
		},
		"inSlice": func(val string, arr []string) bool {
			for _, a := range arr {
				if a == val {
					return true
				}
			}
			return false
		},
		"truncate": func(length int, v interface{}) string {
			var s string
			switch val := v.(type) {
			case string:
				s = val
			default:
				s = fmt.Sprintf("%v", val)
			}
			// Convert to runes for correct length handling of multi-byte characters
			runes := []rune(s)
			if len(runes) > length {
				return string(runes[:length]) + "..."
			}
			return s
		},
		// Safely extract field mappings from a Result which may be a struct, pointer, or map
		"getFieldMappings": func(res interface{}) []models.FieldMapping {
			log.Printf("getFieldMappings called with type %T", res)
			if res == nil {
				return []models.FieldMapping{}
			}
			switch v := res.(type) {
			case models.SearchResult:
				log.Printf("getFieldMappings: got models.SearchResult with %d entries", len(v.FieldMappings))
				return v.FieldMappings
			case *models.SearchResult:
				log.Printf("getFieldMappings: got *models.SearchResult with %d entries", len(v.FieldMappings))
				return v.FieldMappings
			case map[string]interface{}:
				log.Printf("getFieldMappings: got map, keys=%v", reflectKeys(v))
				if fm, ok := v["FieldMappings"]; ok {
					log.Printf("getFieldMappings: FieldMappings value type %T", fm)
					switch arr := fm.(type) {
					case []interface{}:
						out := make([]models.FieldMapping, 0, len(arr))
						for _, item := range arr {
							if m, ok := item.(map[string]interface{}); ok {
								name, _ := m["Name"].(string)
								typ, _ := m["Type"].(string)
								out = append(out, models.FieldMapping{Name: name, Type: typ})
							}
						}
						return out
					case []models.FieldMapping:
						return arr
					case []map[string]interface{}:
						out := make([]models.FieldMapping, 0, len(arr))
						for _, m := range arr {
							name, _ := m["Name"].(string)
							typ, _ := m["Type"].(string)
							out = append(out, models.FieldMapping{Name: name, Type: typ})
						}
						return out
					}
				}
			}
			return []models.FieldMapping{}
		},
	}

	// Parse all templates with function map
	pattern := templatesGlobPattern()
	tmpl, err := template.New("").Funcs(funcMap).ParseGlob(pattern)
	if err != nil {
		return nil, fmt.Errorf("parsing templates with pattern %q: %w", pattern, err)
	}

	return &Handler{
		esClient:  esClient,
		templates: tmpl,
	}, nil
}

// reflectKeys is a small helper used for debug logging to show keys of a map
func reflectKeys(m map[string]interface{}) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

// templatesGlobPattern returns an absolute glob pattern that points to the templates
// directory relative to this source file. This makes template loading work regardless
// of the current working directory from which the binary is executed.
func templatesGlobPattern() string {
	_, b, _, ok := runtime.Caller(0)
	if !ok {
		// fallback to relative pattern
		return filepath.Join("web", "templates", "*.html")
	}
	base := filepath.Dir(b)
	root := filepath.Clean(filepath.Join(base, "..", ".."))
	return filepath.Join(root, "web", "templates", "*.html")
}

// renderError renders a themed error page
func (h *Handler) renderError(w http.ResponseWriter, statusCode int, title, message, details string) {
	w.WriteHeader(statusCode)

	data := map[string]interface{}{
		"Title":        title,
		"ErrorTitle":   title,
		"ErrorMessage": message,
		"ErrorDetails": details,
	}

	// Try to render the themed error page
	if err := h.templates.ExecuteTemplate(w, "base", data); err != nil {
		// Fallback to plain error if template fails
		log.Printf("Error rendering error template: %v", err)
		http.Error(w, fmt.Sprintf("%s: %s", title, message), statusCode)
	}
}

// IndexListHandler displays all Elasticsearch indices
func (h *Handler) IndexListHandler(w http.ResponseWriter, r *http.Request) {
	indices, err := h.esClient.ListIndices(r.Context())
	if err != nil {
		log.Printf("Error listing indices: %v", err)
		h.renderError(w, http.StatusInternalServerError,
			"Failed to Load Indices",
			"We couldn't retrieve the list of Elasticsearch indices. Please check your connection.",
			err.Error())
		return
	}

	data := map[string]interface{}{
		"Indices": indices,
		"Title":   "Elasticsearch Indices",
	}

	log.Printf("Rendering index page with %d indices", len(indices))
	for i, idx := range indices {
		log.Printf("Index %d: %s (%d docs)", i, idx.Name, idx.DocsCount)
	}

	if err := h.templates.ExecuteTemplate(w, "base", data); err != nil {
		log.Printf("Error rendering template: %v", err)
		h.renderError(w, http.StatusInternalServerError,
			"Template Rendering Error",
			"An error occurred while displaying the page.",
			err.Error())
	}
}

// NotFoundHandler displays a themed 404 page
func (h *Handler) NotFoundHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotFound)

	data := map[string]interface{}{
		"Title":    "404 - Page Not Found",
		"NotFound": true,
	}

	if err := h.templates.ExecuteTemplate(w, "base", data); err != nil {
		log.Printf("Error rendering 404 template: %v", err)
		http.Error(w, "404 - Page Not Found", http.StatusNotFound)
	}
}

// RenderPanicError displays a themed error page for panic recovery
func (h *Handler) RenderPanicError(w http.ResponseWriter, err interface{}) {
	h.renderError(w, http.StatusInternalServerError,
		"Unexpected Error Occurred",
		"An unexpected error occurred while processing your request. Please try again later.",
		fmt.Sprintf("%v", err))
}
