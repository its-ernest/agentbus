package api

import (
	"encoding/json"
	"testing"
)

// inputSchema panics on a parameter entry that is not a map[string]any.
// See inputSchema in tools.go:143: pm["name"].(string) type-asserts a nil
// interface when p is not a map.
func TestInputSchemaDoesNotPanicOnNonMapParameter(t *testing.T) {
	doc := map[string]any{
		"paths": map[string]any{
			"/api/v0/test": map[string]any{
				"get": map[string]any{
					"parameters": []any{
						"notamap", // not map[string]any
					},
					"responses": map[string]any{},
				},
			},
		},
	}
	tr := toolRoute{
		t:  tool{name: "test_tool", doc: "test"},
		rt: &route{method: "GET", path: "/api/v0/test"},
	}

	_, err := inputSchema(doc, tr)
	if err == nil {
		t.Fatalf("inputSchema should return error for non-map parameter")
	}
}

// inputSchema panics on a parameter map entry missing the "name" key.
// See inputSchema in tools.go:143: pm["name"].(string) type-asserts nil
// when the key is absent.
func TestInputSchemaDoesNotPanicOnMissingNameKey(t *testing.T) {
	doc := map[string]any{
		"paths": map[string]any{
			"/api/v0/test": map[string]any{
				"get": map[string]any{
					"parameters": []any{
						map[string]any{
							"in": "query",
							// "name" is missing
						},
					},
					"responses": map[string]any{},
				},
			},
		},
	}
	tr := toolRoute{
		t:  tool{name: "test_tool", doc: "test"},
		rt: &route{method: "GET", path: "/api/v0/test"},
	}

	_, err := inputSchema(doc, tr)
	if err == nil {
		t.Fatalf("inputSchema should return error for parameter missing 'name'")
	}
}

// inputSchema panics on a parameter missing the "schema" key.
// See inputSchema in tools.go:145: pm["schema"].(map[string]any) type-asserts
// nil when the key is absent.
func TestInputSchemaDoesNotPanicOnMissingSchemaKey(t *testing.T) {
	doc := map[string]any{
		"paths": map[string]any{
			"/api/v0/test": map[string]any{
				"get": map[string]any{
					"parameters": []any{
						map[string]any{
							"in":   "query",
							"name": "session",
							// "schema" is missing
						},
					},
					"responses": map[string]any{},
				},
			},
		},
	}
	tr := toolRoute{
		t:  tool{name: "test_tool", doc: "test"},
		rt: &route{method: "GET", path: "/api/v0/test"},
	}

	_, err := inputSchema(doc, tr)
	if err == nil {
		t.Fatalf("inputSchema should return error for parameter missing 'schema'")
	}
}

// inputSchema handles a valid parameter entry without panicking.
func TestInputSchemaValidParameter(t *testing.T) {
	doc := map[string]any{
		"paths": map[string]any{
			"/api/v0/test": map[string]any{
				"get": map[string]any{
					"parameters": []any{
						map[string]any{
							"in":   "query",
							"name": "session",
							"schema": map[string]any{
								"type": "string",
							},
						},
					},
					"responses": map[string]any{},
				},
			},
		},
	}
	tr := toolRoute{
		t:  tool{name: "test_tool", doc: "test"},
		rt: &route{method: "GET", path: "/api/v0/test"},
	}

	s, err := inputSchema(doc, tr)
	if err != nil {
		t.Fatalf("inputSchema returned error for valid parameter: %v", err)
	}
	if s == nil {
		t.Fatalf("inputSchema returned nil schema for valid parameter")
	}
}

// JSON round-trip: a malformed spec from JSON decodes to the same error (no panic).
func TestInputSchemaJSONRoundTrip(t *testing.T) {
	raw := `{
		"paths": {
			"/api/v0/test": {
				"get": {
					"parameters": [
						"notamap"
					],
					"responses": {}
				}
			}
		}
	}`
	var doc map[string]any
	if err := json.Unmarshal([]byte(raw), &doc); err != nil {
		t.Fatalf("json unmarshal: %v", err)
	}

	tr := toolRoute{
		t:  tool{name: "test_tool", doc: "test"},
		rt: &route{method: "GET", path: "/api/v0/test"},
	}

	_, err := inputSchema(doc, tr)
	if err == nil {
		t.Fatalf("inputSchema should return error for JSON-round-tripped non-map parameter")
	}
}
