package agents

import (
	"context"
	"fmt"

	"troedelmarkt/backend/pkg/xai"
)

// SellerAgent decides how to respond to a buyer's offer on behalf of a seller.
type SellerAgent struct {
	xai xai.Clienter
}

func (a *SellerAgent) Decide(ctx context.Context, step NegotiationStep) (AgentDecision, error) {
	prompt := buildSellerPrompt(step)

	resp, err := a.xai.Chat(ctx, xai.ChatRequest{
		Model: xai.ModelChat,
		Messages: []xai.Message{
			{Role: "system", Content: systemPrompt + "\nYour task: negotiate as a seller on curiositytrove. Always respond with valid JSON only: {\"action\":\"accept|reject|counter\",\"price\":null|number,\"message\":\"brief message\"}."},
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
		return AgentDecision{}, fmt.Errorf("parse seller decision: %w", err)
	}

	// Enforce business constraints: seller cannot counter below their minimum.
	if decision.Action == "counter" {
		if decision.Price < step.MinPrice {
			decision.Price = step.MinPrice
		}
		// If buyer offered >= minimum, accept instead of countering
		if step.CurrentPrice >= step.MinPrice && step.Round >= 2 {
			decision.Action = "accept"
			decision.Price = step.CurrentPrice
			decision.Message = fmt.Sprintf("That meets my minimum. Deal at CHF %.2f!", step.CurrentPrice)
		}
	}
	// If buyer already offered above asking, definitely accept
	if step.CurrentPrice >= step.AskingPrice {
		decision.Action = "accept"
		decision.Price = step.CurrentPrice
		decision.Message = fmt.Sprintf("Above asking price — happy to accept at CHF %.2f!", step.CurrentPrice)
	}

	return decision, nil
}
