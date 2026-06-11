package marshal

import (
	"encoding/json"
	"fmt"
	"go-beacon-sim/internal/system"
)

// CheckIn represents a beacon check-in payload
type CheckIn struct {
	BeaconID     string        `json:"beacon_id"`
	SystemInfo   *system.Info  `json:"system_info"`
	Status       string        `json:"status"`
	TaskResults  []TaskResult  `json:"task_results,omitempty"`
}

// TaskResult represents the result of an executed task
type TaskResult struct {
	TaskID    string `json:"task_id"`
	Output    string `json:"output"`
	Success   bool   `json:"success"`
	Timestamp string `json:"timestamp"`
}

// Command represents a command received from the C2 server
type Command struct {
	TaskID      string            `json:"task_id"`
	Type        string            `json:"type"`
	Instruction string            `json:"instruction"`
	Parameters  map[string]string `json:"parameters,omitempty"`
}

// Response represents the C2 server response
type Response struct {
	Commands []Command `json:"commands"`
	Sleep    int       `json:"sleep,omitempty"` // New sleep interval in seconds
}

// MarshalCheckIn converts a CheckIn struct to JSON
func MarshalCheckIn(checkIn *CheckIn) ([]byte, error) {
	data, err := json.Marshal(checkIn)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal check-in: %w", err)
	}
	return data, nil
}

// UnmarshalResponse parses a C2 server response
func UnmarshalResponse(data []byte) (*Response, error) {
	var response Response
	err := json.Unmarshal(data, &response)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}
	return &response, nil
}

// NewCheckIn creates a new check-in payload
func NewCheckIn(beaconID string, status string, results []TaskResult) (*CheckIn, error) {
	sysInfo, err := system.Gather()
	if err != nil {
		return nil, fmt.Errorf("failed to gather system info: %w", err)
	}

	return &CheckIn{
		BeaconID:    beaconID,
		SystemInfo:  sysInfo,
		Status:      status,
		TaskResults: results,
	}, nil
}
