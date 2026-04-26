package agents

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"troedelmarkt/backend/pkg/xai"
)

// mockXAI is a test double for xai.Clienter.
type mockXAI struct {
	response string
	err      error
}

func (m *mockXAI) Chat(_ context.Context, _ xai.ChatRequest) (*xai.ChatResponse, error) {
	if m.err != nil {
		return nil, m.err
	}
	return &xai.ChatResponse{
		Choices: []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
			FinishReason string `json:"finish_reason"`
		}{
			{Message: struct {
				Content string `json:"content"`
			}{Content: m.response}},
		},
	}, nil
}

func baseStep() NegotiationStep {
	return NegotiationStep{
		ItemTitle:     "Vintage Camera",
		AskingPrice:   200.00,
		MinPrice:      150.00,
		MaxPrice:      180.00,
		PriceRangeMin: 140.00,
		PriceRangeMax: 190.00,
		RarityScore:   0.6,
		Strategy:      "balanced",
		Round:         1,
		MaxRounds:     5,
		CurrentPrice:  160.00,
	}
}

func TestSellerAgent_Accept(t *testing.T) {
	agent := &SellerAgent{xai: &mockXAI{response: `{"action":"accept","price":null,"message":"Deal!"}`}}
	d, err := agent.Decide(context.Background(), baseStep())
	require.NoError(t, err)
	assert.Equal(t, "accept", d.Action)
}

func TestSellerAgent_Counter(t *testing.T) {
	agent := &SellerAgent{xai: &mockXAI{response: `{"action":"counter","price":175,"message":"How about 175?"}`}}
	d, err := agent.Decide(context.Background(), baseStep())
	require.NoError(t, err)
	assert.Equal(t, "counter", d.Action)
	assert.Equal(t, 175.0, d.Price)
}

func TestSellerAgent_CounterEnforcesMinPrice(t *testing.T) {
	// xAI tries to counter below min — service should clamp.
	agent := &SellerAgent{xai: &mockXAI{response: `{"action":"counter","price":50,"message":"Here you go"}`}}
	step := baseStep()
	step.MinPrice = 150.00

	d, err := agent.Decide(context.Background(), step)
	require.NoError(t, err)
	assert.Equal(t, "counter", d.Action)
	assert.Equal(t, 150.0, d.Price, "counter price must not go below seller's minimum")
}

func TestBuyerAgent_CounterEnforcesBudget(t *testing.T) {
	// xAI tries to counter above budget — service should reject instead.
	agent := &BuyerAgent{xai: &mockXAI{response: `{"action":"counter","price":9999,"message":"OK fine"}`}}
	step := baseStep()
	step.MaxPrice = 180.00

	d, err := agent.Decide(context.Background(), step)
	require.NoError(t, err)
	assert.Equal(t, "reject", d.Action, "must reject when counter exceeds budget")
}

func TestInitialOffer_WithinBudget(t *testing.T) {
	tests := []struct {
		name     string
		step     NegotiationStep
		wantHigh float64
	}{
		{
			name:     "common item stays well below asking",
			step:     NegotiationStep{AskingPrice: 100, PriceRangeMin: 60, PriceRangeMax: 90, RarityScore: 0.0, MaxPrice: 200},
			wantHigh: 100,
		},
		{
			name:     "rare item closer to asking",
			step:     NegotiationStep{AskingPrice: 100, PriceRangeMin: 90, PriceRangeMax: 110, RarityScore: 1.0, MaxPrice: 200},
			wantHigh: 110,
		},
		{
			name:     "budget cap respected",
			step:     NegotiationStep{AskingPrice: 100, PriceRangeMin: 80, PriceRangeMax: 120, RarityScore: 0.5, MaxPrice: 85},
			wantHigh: 85,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			offer := InitialOffer(tt.step)
			assert.LessOrEqual(t, offer, tt.wantHigh)
			assert.GreaterOrEqual(t, offer, tt.step.AskingPrice*0.65, "must not lowball below 65%%")
			assert.LessOrEqual(t, offer, tt.step.MaxPrice, "must not exceed budget")
		})
	}
}

func TestParseDecision_StripsMarkdown(t *testing.T) {
	raw := "```json\n{\"action\":\"accept\",\"message\":\"ok\"}\n```"
	d, err := parseDecision(raw)
	require.NoError(t, err)
	assert.Equal(t, "accept", d.Action)
}
