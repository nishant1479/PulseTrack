package models

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/yourname/pulsetrack/services/common/utils"
)

type Event struct {
	ID        string          `json:"id"`
	UserID    string          `json:"user_id"`
	EventType string          `json:"event_type"`
	Payload   json.RawMessage `json:"payload,omitempty"`
	Timestamp time.Time       `json:"timestamp"`
}

// NewEventFromJSON validates and constructs an Event.
// If id is empty, generate a UUID.
func NewEventFromJSON(b []byte) (*Event, error) {
	var e Event
	if err := json.Unmarshal(b, &e); err != nil {
		return nil, err
	}
	if e.ID == "" {
		e.ID = utils.NewUUID()
	}
	if e.UserID == "" {
		return nil, errors.New("user_id required")
	}
	if e.EventType == "" {
		return nil, errors.New("event_type required")
	}
	if e.Timestamp.IsZero() {
		e.Timestamp = utils.NowUTC()
	}
	return &e, nil
}
