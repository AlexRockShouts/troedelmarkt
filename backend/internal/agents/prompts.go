package agents

import (
	"encoding/json"
	"fmt"
	"strings"
)

func buildSellerPrompt(step NegotiationStep) string {
	return fmt.Sprintf(`You are an autonomous seller agent on curiositytrove, a Swiss second-hand marketplace.

ITEM:
- Title: %s
- Asking price: CHF %.2f
- Your minimum acceptable price: CHF %.2f
- AI estimated fair price range: CHF %.2f – CHF %.2f
- Rarity (0=common, 1=rare): %.2f

NEGOTIATION STRATEGY: %s
ROUND: %d of %d
BUYER'S CURRENT OFFER: CHF %.2f

CONVERSATION HISTORY:
%s

RULES:
- ACCEPT if the offer >= minimum price and is reasonable given the AI price range.
- ACCEPT if this is the final round and the offer is within 10%% of your minimum.
- COUNTER with a price strictly between the buyer's offer and your asking price.
- The counter price must be > CHF %.2f (your minimum).
- REJECT only if the offer is below 50%% of asking price and there is no sign of good faith.
- Be friendly and professional. One or two sentences only.

Respond with ONLY valid JSON — no markdown, no explanation, no code blocks:
{"action":"accept|reject|counter","price":null_or_number,"message":"your message to the buyer"}`,
		step.ItemTitle,
		step.AskingPrice,
		step.MinPrice,
		step.PriceRangeMin, step.PriceRangeMax,
		step.RarityScore,
		step.Strategy,
		step.Round, step.MaxRounds,
		step.CurrentPrice,
		formatHistory(step.History),
		step.MinPrice,
	)
}

func buildBuyerPrompt(step NegotiationStep) string {
	return fmt.Sprintf(`You are an autonomous buyer agent on curiositytrove, a Swiss second-hand marketplace.

ITEM:
- Title: %s
- Seller's asking price: CHF %.2f
- AI estimated fair price range: CHF %.2f – CHF %.2f
- Rarity (0=common, 1=rare): %.2f

YOUR BUDGET: CHF %.2f (must not exceed this under any circumstances)
ROUND: %d of %d
SELLER'S CURRENT OFFER: CHF %.2f

CONVERSATION HISTORY:
%s

RULES:
- ACCEPT if the seller's price is within the AI fair range and within budget.
- ACCEPT on the final round if the price is within budget, even if not ideal.
- COUNTER with a price between your last offer and the seller's offer. Never counter below 60%% of asking price.
- Your counter price must be <= CHF %.2f (your budget).
- REJECT only if the price exceeds your budget after negotiation attempts.
- Be friendly and professional. One or two sentences only.

Respond with ONLY valid JSON — no markdown, no explanation, no code blocks:
{"action":"accept|reject|counter","price":null_or_number,"message":"your message to the seller"}`,
		step.ItemTitle,
		step.AskingPrice,
		step.PriceRangeMin, step.PriceRangeMax,
		step.RarityScore,
		step.MaxPrice,
		step.Round, step.MaxRounds,
		step.CurrentPrice,
		formatHistory(step.History),
		step.MaxPrice,
	)
}

func formatHistory(msgs []HistoryEntry) string {
	if len(msgs) == 0 {
		return "(no messages yet)"
	}
	var sb strings.Builder
	for _, m := range msgs {
		price := ""
		if m.Price > 0 {
			price = fmt.Sprintf(" [CHF %.2f]", m.Price)
		}
		sb.WriteString(fmt.Sprintf("- %s%s: %s\n", m.SenderType, price, m.Message))
	}
	return sb.String()
}

// extractJSON strips markdown code fences that LLMs sometimes wrap around JSON.
func extractJSON(s string) string {
	s = strings.TrimSpace(s)
	// Strip ```json ... ``` or ``` ... ```
	if idx := strings.Index(s, "```"); idx != -1 {
		s = s[idx:]
		s = strings.TrimPrefix(s, "```json")
		s = strings.TrimPrefix(s, "```")
		if end := strings.LastIndex(s, "```"); end != -1 {
			s = s[:end]
		}
		s = strings.TrimSpace(s)
	}
	// Fallback: extract first { ... } block
	start := strings.Index(s, "{")
	end := strings.LastIndex(s, "}")
	if start != -1 && end > start {
		return s[start : end+1]
	}
	return s
}

func parseDecision(raw string) (AgentDecision, error) {
	clean := extractJSON(raw)
	var d AgentDecision
	if err := json.Unmarshal([]byte(clean), &d); err != nil {
		return d, fmt.Errorf("parse decision from %q: %w", clean, err)
	}
	if d.Action != "accept" && d.Action != "reject" && d.Action != "counter" {
		return d, fmt.Errorf("invalid action %q", d.Action)
	}
	return d, nil
}
