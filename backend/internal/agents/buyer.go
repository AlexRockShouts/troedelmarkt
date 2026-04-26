package agents

import (
	"context"
	"fmt"
	"math"

	"troedelmarkt/backend/pkg/xai"
)

// BuyerAgent decides how to respond to a seller's offer on behalf of a buyer.
type BuyerAgent struct {
	xai xai.Clienter
}

func (a *BuyerAgent) Decide(ctx context.Context, step NegotiationStep) (AgentDecision, error) {
	prompt := buildBuyerPrompt(step)

	resp, err := a.xai.Chat(ctx, xai.ChatRequest{
		Model: xai.ModelChat,
		Messages: []xai.Message{
			{Role: "system", Content: systemPrompt + "\nYour task: negotiate as a buyer on curiositytrove. Always respond with valid JSON only: {\"action\":\"accept|reject|counter\",\"price\":null|number,\"message\":\"brief message\"}."},
			{Role: "user", Content: prompt},
		},
		Temperature: 0.3,
		MaxTokens:   256,
	})
	if err != nil {
		return AgentDecision{}, fmt.Errorf("xai chat: %w", err)
	}

	decision, err := parseDecision(resp.TextContent())
	if err != nil {
		return AgentDecision{}, fmt.Errorf("parse buyer decision: %w", err)
	}

	// Enforce budget constraint: buyer cannot counter above their max price.
	if decision.Action == "counter" {
		if decision.Price > step.MaxPrice {
			decision.Action = "reject"
			decision.Price = 0
			decision.Message = "Unfortunately this exceeds my budget. I have to pass."
		} else if step.CurrentPrice <= step.MaxPrice && step.Round >= 2 {
			// Seller offered within budget — accept
			decision.Action = "accept"
			decision.Price = step.CurrentPrice
			decision.Message = fmt.Sprintf("That's within my budget. Deal at CHF %.2f!", step.CurrentPrice)
		}
	}

	return decision, nil
}

// InitialOffer calculates the buyer agent's opening offer for a new negotiation.
// Targets the midpoint of the AI price range, adjusted for rarity and budget.
func InitialOffer(step NegotiationStep) float64 {
	midRange := (step.PriceRangeMin + step.PriceRangeMax) / 2

	// Rare items get a higher initial offer (closer to asking price).
	rarityFactor := 0.85 + (step.RarityScore * 0.10) // 0.85–0.95× asking
	target := math.Min(midRange, step.AskingPrice*rarityFactor)

	// Never offer more than budget.
	if target > step.MaxPrice {
		target = step.MaxPrice * 0.9
	}

	// Never lowball below 65% of asking price.
	floor := step.AskingPrice * 0.65
	if target < floor {
		target = floor
	}

	return roundCHF(target)
}

// roundCHF rounds to 2 decimal places (smallest CHF unit used in practice).
func roundCHF(v float64) float64 {
	return math.Round(v*100) / 100
}
