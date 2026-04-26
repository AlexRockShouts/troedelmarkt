package agents

import (
	"time"

	"github.com/google/uuid"
)

// AgentDecision is the structured output expected from xAI for each negotiation step.
type AgentDecision struct {
	Action  string  `json:"action"`          // "accept", "reject", "counter"
	Price   float64 `json:"price,omitempty"` // only set when action == "counter"
	Message string  `json:"message"`
}

// NegotiationStep holds all context needed by an agent to make a decision.
type NegotiationStep struct {
	NegotiationID   uuid.UUID
	BuyerID         uuid.UUID
	SellerID        uuid.UUID
	Round           int
	MaxRounds       int
	CurrentPrice    float64
	ItemTitle       string
	ItemDescription string
	AskingPrice     float64
	MinPrice        float64 // seller's minimum acceptable price
	MaxPrice        float64 // buyer's maximum price
	PriceRangeMin   float64 // xAI estimated fair range
	PriceRangeMax   float64
	RarityScore     float64 // 0 = common, 1 = rare
	Strategy        string  // seller strategy: aggressive, balanced, flexible
	History         []HistoryEntry
}

type HistoryEntry struct {
	SenderType string
	Message    string
	Price      float64
	CreatedAt  time.Time
}
