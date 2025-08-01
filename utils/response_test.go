package utils

import (
	"encoding/json"
	"testing"
)

func TestHealthResponse(t *testing.T) {
	// Test HealthResponse struct marshaling
	response := HealthResponse{
		Status:    "ok",
		Timestamp: "2023-01-01T00:00:00Z",
	}

	data, err := json.Marshal(response)
	if err != nil {
		t.Errorf("Could not marshal HealthResponse: %v", err)
	}

	var unmarshaled HealthResponse
	if err := json.Unmarshal(data, &unmarshaled); err != nil {
		t.Errorf("Could not unmarshal HealthResponse: %v", err)
	}

	if unmarshaled.Status != "ok" {
		t.Errorf("Expected status 'ok', got %s", unmarshaled.Status)
	}

	if unmarshaled.Timestamp != "2023-01-01T00:00:00Z" {
		t.Errorf("Expected timestamp '2023-01-01T00:00:00Z', got %s", unmarshaled.Timestamp)
	}
}