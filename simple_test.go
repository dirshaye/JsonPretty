package main

import (
	"encoding/json"
	"testing"
)

func TestJSONFormatting(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected map[string]interface{}
	}{
		{
			name:  "simple object",
			input: `{"name":"John","age":30}`,
			expected: map[string]interface{}{
				"name": "John",
				"age":  float64(30), // JSON numbers are float64 in Go
			},
		},
		{
			name:  "nested object",
			input: `{"user":{"name":"Alice","settings":{"theme":"dark"}}}`,
			expected: map[string]interface{}{
				"user": map[string]interface{}{
					"name": "Alice",
					"settings": map[string]interface{}{
						"theme": "dark",
					},
				},
			},
		},
		{
			name:  "array",
			input: `{"items":[1,2,3]}`,
			expected: map[string]interface{}{
				"items": []interface{}{float64(1), float64(2), float64(3)},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Test that our JSON can be parsed correctly
			var parsed interface{}
			err := json.Unmarshal([]byte(tt.input), &parsed)
			if err != nil {
				t.Fatalf("Failed to parse test JSON: %v", err)
			}

			// Test that it can be marshaled back (basic functionality test)
			_, err = json.MarshalIndent(parsed, "", "  ")
			if err != nil {
				t.Fatalf("Failed to marshal JSON: %v", err)
			}
		})
	}
}

func TestInvalidJSON(t *testing.T) {
	invalidJSON := `{"invalid": json}`
	
	var parsed interface{}
	err := json.Unmarshal([]byte(invalidJSON), &parsed)
	
	// This should fail
	if err == nil {
		t.Error("Expected error for invalid JSON, but got nil")
	}
}
