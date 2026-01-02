package models

// IndexInfo represents metadata about an Elasticsearch index
type IndexInfo struct {
	Name      string
	DocsCount int64
	StoreSize string
	Health    string
	Status    string
}

// SearchRequest represents a search query
type SearchRequest struct {
	Query       string
	Fields      []string
	FieldValues map[string]string
	Page        int
	Size        int
}

// SearchResult represents search results
type SearchResult struct {
	IndexName     string
	TotalHits     int64
	Documents     []Document
	Fields        []string
	FieldMappings []FieldMapping
	Query         string
	// SearchFields contains the fields used for the current search (may be multiple)
	SearchFields []string
	// SearchField kept for backwards compatibility (first selected field or "_all")
	SearchField string
	// FieldValues stores per-field values entered in the UI (field -> value)
	FieldValues map[string]string
	Page        int
	TotalPages  int
}

// Document represents a single Elasticsearch document
type Document struct {
	ID     string
	Source map[string]interface{}
}

// FieldMapping represents field information from index mapping
// Mapping contains the raw mapping definition for the field (type, fields, properties, etc.).
// This preserves multi-fields (e.g., `keyword`) and other nested settings so they can be
// copied exactly like when querying the mapping via the CLI.
type FieldMapping struct {
	Name    string
	Type    string
	Mapping map[string]interface{} `json:"mapping,omitempty"`
}
