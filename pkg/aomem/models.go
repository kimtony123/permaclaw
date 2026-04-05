// Package aomem provides clients for interacting with AO processes.
package aomem

import "time"

// TokenGate describes a token‑gating requirement for a process.
type TokenGate struct {
	Enabled   bool    `json:"enabled"`
	TokenID   string  `json:"token_id"`
	MinAmount float64 `json:"min_amount"`
}

// ProcessMeta holds metadata for a process stored in the main registry.
type ProcessMeta struct {
	ID        string     `json:"id"`
	Name      string     `json:"name"`
	Type      string     `json:"type"` // "memory" or "biocompute"
	Public    bool       `json:"public"`
	CreatedAt time.Time  `json:"created_at"`
	TokenGate *TokenGate `json:"token_gate,omitempty"`
}