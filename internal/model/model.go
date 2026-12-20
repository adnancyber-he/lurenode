package model

import "time"

type Event struct {
	ID         string    `json:"id"`
	SessionID  string    `json:"session_id"`
	Type       string    `json:"event_type"`
	Service    string    `json:"service"`
	SourceIP   string    `json:"source_ip"`
	SourcePort int       `json:"source_port"`
	Username   string    `json:"username,omitempty"`
	Timestamp  time.Time `json:"timestamp"`
	Result     string    `json:"result,omitempty"`
	Payload    string    `json:"payload,omitempty"`
}
