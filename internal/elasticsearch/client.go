package elasticsearch

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"sort"
	"strings"

	"local_elastic_viewer/internal/models"

	"github.com/elastic/go-elasticsearch/v8"
)

type Client struct {
	es *elasticsearch.Client
}

// NewClient creates a new Elasticsearch client
func NewClient(url, username, password string) (*Client, error) {
	cfg := elasticsearch.Config{
		Addresses: []string{url},
	}

	if username != "" && password != "" {
		cfg.Username = username
		cfg.Password = password
	}

	es, err := elasticsearch.NewClient(cfg)
	if err != nil {
		return nil, fmt.Errorf("error creating elasticsearch client: %w", err)
	}

	// Test connection
	res, err := es.Info()
	if err != nil {
		return nil, fmt.Errorf("error getting elasticsearch info: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return nil, fmt.Errorf("elasticsearch returned error: %s", res.Status())
	}

	log.Println("Successfully connected to Elasticsearch")
	return &Client{es: es}, nil
}

// ListIndices returns all indices
func (c *Client) ListIndices(ctx context.Context) ([]models.IndexInfo, error) {
	res, err := c.es.Cat.Indices(
		c.es.Cat.Indices.WithContext(ctx),
		c.es.Cat.Indices.WithFormat("json"),
		c.es.Cat.Indices.WithH("index", "docs.count", "store.size", "health", "status"),
	)
	if err != nil {
		return nil, fmt.Errorf("error getting indices: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return nil, fmt.Errorf("error response: %s", res.Status())
	}

	var indices []struct {
		Index     string `json:"index"`
		DocsCount string `json:"docs.count"`
		StoreSize string `json:"store.size"`
		Health    string `json:"health"`
		Status    string `json:"status"`
	}

	if err := json.NewDecoder(res.Body).Decode(&indices); err != nil {
		return nil, fmt.Errorf("error parsing response: %w", err)
	}

	result := make([]models.IndexInfo, 0, len(indices))
	for _, idx := range indices {
		// Skip system indices
		if strings.HasPrefix(idx.Index, ".") {
			continue
		}

		var docsCount int64
		fmt.Sscanf(idx.DocsCount, "%d", &docsCount)

		result = append(result, models.IndexInfo{
			Name:      idx.Index,
			DocsCount: docsCount,
			StoreSize: idx.StoreSize,
			Health:    idx.Health,
			Status:    idx.Status,
		})
	}

	return result, nil
}

// GetIndexFields returns all fields in an index
func (c *Client) GetIndexFields(ctx context.Context, indexName string) ([]string, error) {
	res, err := c.es.Indices.GetMapping(
		c.es.Indices.GetMapping.WithContext(ctx),
		c.es.Indices.GetMapping.WithIndex(indexName),
	)
	if err != nil {
		return nil, fmt.Errorf("error getting mapping: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return nil, fmt.Errorf("error response: %s", res.Status())
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, fmt.Errorf("error reading response: %w", err)
	}

	var mappings map[string]interface{}
	if err := json.Unmarshal(body, &mappings); err != nil {
		return nil, fmt.Errorf("error parsing mapping: %w", err)
	}

	fields := make([]string, 0)
	fields = append(fields, "_all") // Add option to search all fields

	// Extract fields from mapping
	var mappingFields []string
	if indexData, ok := mappings[indexName].(map[string]interface{}); ok {
		if mappingsData, ok := indexData["mappings"].(map[string]interface{}); ok {
			if properties, ok := mappingsData["properties"].(map[string]interface{}); ok {
				for fieldName := range properties {
					mappingFields = append(mappingFields, fieldName)
				}
			}
		}
	}

	sort.Strings(mappingFields)
	fields = append(fields, mappingFields...)

	return fields, nil
}

// GetIndexFieldMappings returns field names and types for an index (recursively)
func (c *Client) GetIndexFieldMappings(ctx context.Context, indexName string) ([]models.FieldMapping, error) {
	res, err := c.es.Indices.GetMapping(
		c.es.Indices.GetMapping.WithContext(ctx),
		c.es.Indices.GetMapping.WithIndex(indexName),
	)
	if err != nil {
		return nil, fmt.Errorf("error getting mapping: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return nil, fmt.Errorf("error response: %s", res.Status())
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, fmt.Errorf("error reading response: %w", err)
	}

	var mappings map[string]interface{}
	if err := json.Unmarshal(body, &mappings); err != nil {
		return nil, fmt.Errorf("error parsing mapping: %w", err)
	}

	var results []models.FieldMapping

	var parseProps func(prefix string, props map[string]interface{})
	parseProps = func(prefix string, props map[string]interface{}) {
		for name, v := range props {
			if fieldDef, ok := v.(map[string]interface{}); ok {
				ftype := ""
				if t, ok := fieldDef["type"].(string); ok {
					ftype = t
				} else if _, ok := fieldDef["properties"]; ok {
					ftype = "object"
				} else if _, ok := fieldDef["fields"]; ok {
					ftype = "multi-field"
				}

				full := name
				if prefix != "" {
					full = prefix + "." + name
				}

				// Include the raw mapping for the field so that subfields (e.g. 'keyword')
				// and other nested settings are preserved when copying the structure.
				results = append(results, models.FieldMapping{Name: full, Type: ftype, Mapping: fieldDef})

				if props2, ok := fieldDef["properties"].(map[string]interface{}); ok {
					parseProps(full, props2)
				}
			}
		}
	}

	if indexData, ok := mappings[indexName].(map[string]interface{}); ok {
		if mappingsData, ok := indexData["mappings"].(map[string]interface{}); ok {
			if properties, ok := mappingsData["properties"].(map[string]interface{}); ok {
				parseProps("", properties)
			}
		}
	}

	sort.Slice(results, func(i, j int) bool { return results[i].Name < results[j].Name })

	return results, nil
}

// SearchDocuments searches documents in an index
func (c *Client) SearchDocuments(ctx context.Context, req models.SearchRequest, indexName string) (*models.SearchResult, error) {
	from := (req.Page - 1) * req.Size

	var query map[string]interface{}

	// Determine if we should treat selection as "all" fields
	useAll := len(req.Fields) == 0
	for _, f := range req.Fields {
		if f == "_all" {
			useAll = true
			break
		}
	}

	// If per-field values are provided (and _all is NOT selected), build a bool must query combining them.
	if !useAll && req.FieldValues != nil && len(req.FieldValues) > 0 {
		// Get field mappings to determine field types
		fieldMappings, err := c.GetIndexFieldMappings(ctx, indexName)
		if err != nil {
			log.Printf("Warning: Could not get field mappings: %v", err)
		}

		// Create a map for quick field type lookup
		fieldTypes := make(map[string]string)
		for _, fm := range fieldMappings {
			fieldTypes[fm.Name] = fm.Type
		}

		must := make([]map[string]interface{}, 0, len(req.FieldValues))
		for field, val := range req.FieldValues {
			fieldType := fieldTypes[field]

			// Build query based on field type
			var fieldQuery map[string]interface{}

			// Check if this is a numeric, date, or boolean field
			isNumeric := fieldType == "long" || fieldType == "integer" || fieldType == "short" ||
				fieldType == "byte" || fieldType == "double" || fieldType == "float" ||
				fieldType == "half_float" || fieldType == "scaled_float"
			isDate := fieldType == "date"
			isBoolean := fieldType == "boolean"

			if isNumeric || isDate || isBoolean {
				// Use term query for exact matching on numeric/date/boolean fields
				fieldQuery = map[string]interface{}{
					"term": map[string]interface{}{
						field: val,
					},
				}
			} else {
				// Use wildcard and match queries for text/keyword fields
				wildcardValue := fmt.Sprintf("*%s*", val)
				fieldQuery = map[string]interface{}{
					"bool": map[string]interface{}{
						"should": []map[string]interface{}{
							// Try wildcard on keyword field (for exact field mappings)
							{
								"wildcard": map[string]interface{}{
									field + ".keyword": map[string]interface{}{
										"value":            wildcardValue,
										"case_insensitive": true,
										"rewrite":          "constant_score",
									},
								},
							},
							// Try wildcard on the field itself (for keyword-type fields)
							{
								"wildcard": map[string]interface{}{
									field: map[string]interface{}{
										"value":            wildcardValue,
										"case_insensitive": true,
										"rewrite":          "constant_score",
									},
								},
							},
							// Fallback to match for analyzed fields
							{
								"match": map[string]interface{}{
									field: map[string]interface{}{
										"query":    val,
										"operator": "AND",
									},
								},
							},
						},
						"minimum_should_match": 1,
					},
				}
			}
			must = append(must, fieldQuery)
		}

		// If a general query is also provided, include it as an additional must clause
		if req.Query != "" {
			if useAll {
				must = append(must, map[string]interface{}{
					"simple_query_string": map[string]interface{}{
						"query":            req.Query,
						"default_operator": "AND",
					},
				})
			} else if len(req.Fields) == 1 {
				must = append(must, map[string]interface{}{
					"match": map[string]interface{}{
						req.Fields[0]: map[string]interface{}{
							"query":    req.Query,
							"operator": "AND",
						},
					},
				})
			} else {
				must = append(must, map[string]interface{}{
					"multi_match": map[string]interface{}{
						"query":  req.Query,
						"fields": req.Fields,
						"type":   "best_fields",
					},
				})
			}
		}

		query = map[string]interface{}{
			"query": map[string]interface{}{
				"bool": map[string]interface{}{
					"must": must,
				},
			},
			"sort": []map[string]interface{}{
				{
					"updated_at": map[string]interface{}{
						"order": "desc",
					},
				},
			},
			"from": from,
			"size": req.Size,
		}
	} else if req.Query == "" {
		// Match all documents if no query
		query = map[string]interface{}{
			"query": map[string]interface{}{
				"match_all": map[string]interface{}{},
			},
			"sort": []map[string]interface{}{
				{
					"updated_at": map[string]interface{}{
						"order": "desc",
					},
				},
			},
			"from": from,
			"size": req.Size,
		}
	} else {
		// Search query
		// If fields contain "_all" or no fields are provided, search across all fields
		if useAll {
			// Search across all fields using simple_query_string for better special character handling
			query = map[string]interface{}{
				"query": map[string]interface{}{
					"simple_query_string": map[string]interface{}{
						"query":            req.Query,
						"default_operator": "AND",
					},
				},
				"sort": []map[string]interface{}{
					{
						"updated_at": map[string]interface{}{
							"order": "desc",
						},
					},
				},
				"from": from,
				"size": req.Size,
			}
		} else if len(req.Fields) == 1 {
			// Search specific field using match query with operator AND for partial matching
			query = map[string]interface{}{
				"query": map[string]interface{}{
					"match": map[string]interface{}{
						req.Fields[0]: map[string]interface{}{
							"query":    req.Query,
							"operator": "AND",
						},
					},
				},
				"sort": []map[string]interface{}{
					{
						"updated_at": map[string]interface{}{
							"order": "desc",
						},
					},
				},
				"from": from,
				"size": req.Size,
			}
		} else {
			// Multiple fields: use multi_match
			query = map[string]interface{}{
				"query": map[string]interface{}{
					"multi_match": map[string]interface{}{
						"query":  req.Query,
						"fields": req.Fields,
						"type":   "best_fields",
					},
				},
				"sort": []map[string]interface{}{
					{
						"updated_at": map[string]interface{}{
							"order": "desc",
						},
					},
				},
				"from": from,
				"size": req.Size,
			}
		}
	}

	// Log the final query that's going to be sent to Elasticsearch for debugging
	if qjson, err := json.MarshalIndent(query, "", "  "); err == nil {
		log.Printf("SearchDocuments query for index %s: %s", indexName, string(qjson))
	} else {
		log.Printf("SearchDocuments: error marshaling query for debug: %v", err)
	}

	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(query); err != nil {
		return nil, fmt.Errorf("error encoding query: %w", err)
	}

	res, err := c.es.Search(
		c.es.Search.WithContext(ctx),
		c.es.Search.WithIndex(indexName),
		c.es.Search.WithBody(&buf),
	)
	if err != nil {
		return nil, fmt.Errorf("error executing search: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		body, _ := io.ReadAll(res.Body)
		return nil, fmt.Errorf("error response: %s - %s", res.Status(), string(body))
	}

	var searchResp struct {
		Hits struct {
			Total struct {
				Value int64 `json:"value"`
			} `json:"total"`
			Hits []struct {
				ID     string                 `json:"_id"`
				Source map[string]interface{} `json:"_source"`
			} `json:"hits"`
		} `json:"hits"`
	}

	if err := json.NewDecoder(res.Body).Decode(&searchResp); err != nil {
		return nil, fmt.Errorf("error parsing response: %w", err)
	}

	documents := make([]models.Document, len(searchResp.Hits.Hits))
	for i, hit := range searchResp.Hits.Hits {
		documents[i] = models.Document{
			ID:     hit.ID,
			Source: hit.Source,
		}
	}

	// Get fields for the result
	fields, _ := c.GetIndexFields(ctx, indexName)

	// Get field mappings (name + type)
	fieldMappings, _ := c.GetIndexFieldMappings(ctx, indexName)

	totalPages := int(searchResp.Hits.Total.Value) / req.Size
	if int(searchResp.Hits.Total.Value)%req.Size > 0 {
		totalPages++
	}

	// Populate SearchFields and SearchField for template use
	searchFields := req.Fields
	searchField := ""
	if len(searchFields) > 0 {
		searchField = searchFields[0]
	}

	return &models.SearchResult{
		IndexName:     indexName,
		TotalHits:     searchResp.Hits.Total.Value,
		Documents:     documents,
		Fields:        fields,
		FieldMappings: fieldMappings,
		Query:         req.Query,
		SearchFields:  searchFields,
		SearchField:   searchField,
		Page:          req.Page,
		TotalPages:    totalPages,
	}, nil
}
