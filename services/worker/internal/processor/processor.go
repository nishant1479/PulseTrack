package processor

import (
	"time"
)

// Processor handles event transformations/enrichment
type Processor struct{}

func NewProcessor() *Processor {
	return &Processor{}
}

func (p *Processor) Enrich(event map[string]interface{}) map[string]interface{} {
	// Add server-side fields
	event["processed_at"] = time.Now().UTC().Format(time.RFC3339)
	if _, ok := event["enriched"]; !ok {
		event["enriched"] = true
	}
	return event
}
