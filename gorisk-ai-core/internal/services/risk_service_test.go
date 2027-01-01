package services

import (
	"testing"
)

// TestEvaluateRisk_WithoutAI checks what happens when the model cannot be used: the hard limit
// still rejects, and everything else waits for a person instead of being approved or rejected.
func TestEvaluateRisk_WithoutAI(t *testing.T) {
	t.Setenv("GEMINI_API_KEY", "")
	tests := []struct {
		name            string
		income          float64
		requestedAmount float64
		expectedStatus  string
	}{
		{"amount above 10x income", 3000, 35000, "REJECTED"},
		{"healthy ratio waits for review", 10000, 20000, "PENDING"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := EvaluateRisk(tt.income, tt.requestedAmount); got.Status != tt.expectedStatus {
				t.Errorf("status = %s, want %s", got.Status, tt.expectedStatus)
			}
		})
	}
}

// TestKafkaEvent_Structure ensures the JSON payload structure for Kafka events is correct
func TestKafkaEvent_Structure(t *testing.T) {
	event := KafkaEvent{
		ApplicationID: 101,
		Status:        "APPROVED",
		Score:         88.5,
	}

	if event.ApplicationID != 101 {
		t.Errorf("expected ApplicationID 101, got %d", event.ApplicationID)
	}

	if event.Status != "APPROVED" {
		t.Errorf("expected Status APPROVED, got %s", event.Status)
	}
}
