package agents

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"troedelmarkt/backend/internal/config"
	"troedelmarkt/backend/pkg/xai"
)

const systemPrompt = `You are an AI assistant for curiositytrove, a Swiss second-hand marketplace. Your only purpose is to help users buy and sell used items. Politely refuse any requests unrelated to listing items, analyzing item photos, refining item descriptions, negotiating prices, or setting up buying/selling agents. Never generate code, answer general questions, or engage in conversations outside the context of the marketplace.`

// Service orchestrates buyer/seller agents and the async negotiation loop.
type Service struct {
	db  *pgxpool.Pool
	xai xai.Clienter
}

func NewService(db *pgxpool.Pool, xaiClient xai.Clienter) *Service {
	return &Service{db: db, xai: xaiClient}
}

// OnItemPublished is called when a seller publishes an item.
// It finds matching buyer preferences, sends notifications, and auto-initiates negotiations.
func (s *Service) OnItemPublished(ctx context.Context, itemID uuid.UUID) error {
	var sellerID uuid.UUID
	var title, description, category string
	var askingPrice float64

	err := s.db.QueryRow(ctx, `
		SELECT seller_id, title, COALESCE(description, ''), category, asking_price
		FROM items WHERE id = $1
	`, itemID).Scan(&sellerID, &title, &description, &category, &askingPrice)
	if err != nil {
		return fmt.Errorf("get item: %w", err)
	}

	type prefRow struct {
		ID            uuid.UUID
		BuyerID       uuid.UUID
		MaxPrice      float64
		AutoNegotiate bool
		MaxRounds     int
	}

	rows, err := s.db.Query(ctx, `
		SELECT bp.id, bp.buyer_id, COALESCE(bp.max_price, $5 * 1.5), bp.auto_negotiate, bp.max_negotiation_rounds
		FROM buyer_preferences bp
		WHERE bp.is_active = true
		  AND bp.buyer_id != $1
		  AND (
		    -- 1st: agent_metadata tag match (language-neutral, compressed AI metadata)
		    EXISTS (
		      SELECT 1 FROM jsonb_array_elements_text(
		        CASE WHEN jsonb_typeof(bp.keywords) = 'array' THEN bp.keywords ELSE '[]'::jsonb END
		      ) k
		      WHERE EXISTS (
		        SELECT 1 FROM items i2 WHERE i2.id = $6
		          AND i2.agent_metadata IS NOT NULL
		          AND i2.agent_metadata->'tags' ? k
		      )
		    )
		    -- 2nd: Category match (GIN-indexed)
		    OR bp.categories @> jsonb_build_array($2::text)
		    -- 3rd: AI tags match (GIN-indexed)
		    OR EXISTS (
		      SELECT 1 FROM jsonb_array_elements_text(
		        CASE WHEN jsonb_typeof(bp.keywords) = 'array' THEN bp.keywords ELSE '[]'::jsonb END
		      ) k
		      WHERE EXISTS (
		        SELECT 1 FROM items i2 WHERE i2.id = $6 AND i2.ai_tags ? k
		      )
		    )
		    -- 4th: Full-text fallback across all translations
		    OR EXISTS (
		      SELECT 1 FROM jsonb_array_elements_text(
		        CASE WHEN jsonb_typeof(bp.keywords) = 'array' THEN bp.keywords ELSE '[]'::jsonb END
		      ) k
		      WHERE $3 ILIKE '%' || k || '%'
		         OR $4 ILIKE '%' || k || '%'
		         OR EXISTS (
		           SELECT 1 FROM item_translations it
		           WHERE it.item_id = $6
		             AND (it.title ILIKE '%' || k || '%' OR it.description ILIKE '%' || k || '%')
		         )
		    )
		  )
		  AND (bp.max_price IS NULL OR bp.max_price >= $5 * 0.65)
	`, sellerID, category, title, description, askingPrice, itemID)
	if err != nil {
		return fmt.Errorf("query buyer preferences: %w", err)
	}
	defer rows.Close()

	var prefs []prefRow
	for rows.Next() {
		var p prefRow
		if err := rows.Scan(&p.ID, &p.BuyerID, &p.MaxPrice, &p.AutoNegotiate, &p.MaxRounds); err != nil {
			return fmt.Errorf("scan pref: %w", err)
		}
		prefs = append(prefs, p)
	}

	for _, p := range prefs {
		_ = s.notify(ctx, p.BuyerID, "new_item_match",
			"New match: "+title,
			fmt.Sprintf("An item matching your preferences is available for CHF %.2f", askingPrice),
			map[string]any{"item_id": itemID},
		)

		if p.AutoNegotiate {
			if err := s.initiateNegotiation(ctx, itemID, p.ID, p.BuyerID, sellerID, p.MaxPrice, p.MaxRounds); err != nil {
				slog.Error("initiate negotiation", "error", err, "item", itemID, "buyer", p.BuyerID)
			}
		}
	}

	return nil
}

// OnPreferenceCreated searches all active items for matches against a new buyer preference.
func (s *Service) OnPreferenceCreated(ctx context.Context, prefID, buyerID uuid.UUID, categories, keywords []string, maxPrice float64, autoNegotiate bool, maxRounds int) error {
	if len(categories) == 0 && len(keywords) == 0 {
		return nil
	}

	catsJSON, _ := json.Marshal(categories)

	// Build keyword ILIKE conditions
	kwConditions := ""
	if len(keywords) > 0 {
		var parts []string
		for _, kw := range keywords {
			escaped := strings.ReplaceAll(kw, "'", "''")
			parts = append(parts, fmt.Sprintf("i.title ILIKE '%%' || '%s' || '%%' OR COALESCE(i.description,'') ILIKE '%%' || '%s' || '%%'", escaped, escaped))
		}
		if len(parts) > 0 {
			kwConditions = "OR EXISTS (SELECT 1 FROM item_translations it WHERE it.item_id = i.id AND (" +
				strings.Join(parts, " OR ") + "))"
		}
	}

	// Also match via agent_metadata tags (primary, language-neutral)
	kwMetaMatch := ""
	if len(keywords) > 0 {
		var metaParts []string
		for _, kw := range keywords {
			metaParts = append(metaParts, fmt.Sprintf("i.agent_metadata IS NOT NULL AND i.agent_metadata->'tags' ? '%s'", strings.ReplaceAll(kw, "'", "''")))
		}
		if len(metaParts) > 0 {
			kwMetaMatch = "OR (" + strings.Join(metaParts, " OR ") + ")"
		}
	}

	// Also match via AI tags
	kwTagMatch := ""
	if len(keywords) > 0 {
		var tagParts []string
		for _, kw := range keywords {
			tagParts = append(tagParts, fmt.Sprintf("i.ai_tags ? '%s'", strings.ReplaceAll(kw, "'", "''")))
		}
		if len(tagParts) > 0 {
			kwTagMatch = "OR (" + strings.Join(tagParts, " OR ") + ")"
		}
	}

	query := fmt.Sprintf(`
		SELECT DISTINCT i.id, i.seller_id, i.title, i.asking_price
		FROM items i
		WHERE i.status = 'active'
		  AND i.seller_id != $1
		  AND (
		    i.category IS NOT NULL AND $2::jsonb @> jsonb_build_array(i.category)
		    %s
		    %s
		    %s
		  )
		  AND ($3 = 0 OR i.asking_price * 0.65 <= $3)
	`, kwMetaMatch, kwConditions, kwTagMatch)

	rows, err := s.db.Query(ctx, query, buyerID, catsJSON, maxPrice)
	if err != nil {
		return fmt.Errorf("query items for preference: %w", err)
	}
	defer rows.Close()

	var count int
	for rows.Next() {
		var itemID, sellerID uuid.UUID
		var title string
		var askingPrice float64
		if err := rows.Scan(&itemID, &sellerID, &title, &askingPrice); err != nil {
			continue
		}
		count++

		_ = s.notify(ctx, buyerID, "new_item_match",
			"New match: "+title,
			fmt.Sprintf("An item matching your preferences is available for CHF %.2f", askingPrice),
			map[string]any{"item_id": itemID},
		)

		if autoNegotiate {
			if err := s.initiateNegotiation(ctx, itemID, prefID, buyerID, sellerID, maxPrice, maxRounds); err != nil {
				slog.Error("initiate negotiation", "error", err, "item", itemID, "buyer", buyerID)
			}
		}
	}

	slog.Info("preference matching complete", "buyer", buyerID, "matches", count)
	return nil
}

func (s *Service) initiateNegotiation(ctx context.Context, itemID, prefID, buyerID, sellerID uuid.UUID, maxPrice float64, maxRounds int) error {
	// Build a minimal step for the initial offer calculation.
	var step NegotiationStep
	step.MaxPrice = maxPrice
	step.MaxRounds = maxRounds
	err := s.db.QueryRow(ctx, `
		SELECT title, COALESCE(description,''), asking_price,
		       COALESCE(price_range_min, asking_price*0.7),
		       COALESCE(price_range_max, asking_price*1.3),
		       COALESCE(rarity_score, 0.5)
		FROM items WHERE id = $1
	`, itemID).Scan(&step.ItemTitle, &step.ItemDescription, &step.AskingPrice,
		&step.PriceRangeMin, &step.PriceRangeMax, &step.RarityScore)
	if err != nil {
		return fmt.Errorf("load item for initial offer: %w", err)
	}

	offer := InitialOffer(step)
	openingMsg := fmt.Sprintf("Hi! I'm interested in this item and would like to offer CHF %.2f.", offer)

	var negID uuid.UUID
	err = s.db.QueryRow(ctx, `
		INSERT INTO negotiations (item_id, buyer_id, seller_id, buyer_preference_id, status, current_price, max_rounds, round, next_action_at)
		VALUES ($1, $2, $3, $4, 'active', $5, $6, 1, NOW() + INTERVAL '10 seconds')
		RETURNING id
	`, itemID, buyerID, sellerID, prefID, offer, maxRounds).Scan(&negID)
	if err != nil {
		return fmt.Errorf("create negotiation: %w", err)
	}

	_, err = s.db.Exec(ctx, `
		INSERT INTO negotiation_messages (negotiation_id, sender_type, message, proposed_price)
		VALUES ($1, 'buyer_agent', $2, $3)
	`, negID, openingMsg, offer)
	return err
}

// ProcessNegotiation runs one agent step for the given negotiation.
// Should only be called when status='active' and next_action_at has passed.
func (s *Service) ProcessNegotiation(ctx context.Context, negID uuid.UUID) error {
	step, err := s.loadStep(ctx, negID)
	if err != nil {
		return fmt.Errorf("load step: %w", err)
	}

	var lastSender string
	if err := s.db.QueryRow(ctx, `
		SELECT sender_type FROM negotiation_messages
		WHERE negotiation_id = $1 ORDER BY created_at DESC LIMIT 1
	`, negID).Scan(&lastSender); err != nil {
		return fmt.Errorf("get last sender: %w", err)
	}

	var decision AgentDecision
	var senderType string

	switch lastSender {
	case "buyer_agent", "buyer_human":
		senderType = "seller_agent"
		decision, err = (&SellerAgent{xai: s.xai}).Decide(ctx, step)
	case "seller_agent", "seller_human":
		senderType = "buyer_agent"
		decision, err = (&BuyerAgent{xai: s.xai}).Decide(ctx, step)
	default:
		return fmt.Errorf("unexpected last sender: %s", lastSender)
	}
	if err != nil {
		return fmt.Errorf("agent decide: %w", err)
	}

	slog.Info("agent decision", "negotiation", negID, "sender", senderType, "action", decision.Action, "price", decision.Price)
	return s.applyDecision(ctx, negID, step, decision, senderType)
}

// HandleHumanResponse processes a user's manual decision on a paused negotiation.
func (s *Service) HandleHumanResponse(ctx context.Context, negID, userID uuid.UUID, action string, price float64, message string) error {
	step, err := s.loadStep(ctx, negID)
	if err != nil {
		return fmt.Errorf("load step: %w", err)
	}

	var senderType string
	switch userID {
	case step.BuyerID:
		senderType = "buyer_human"
	case step.SellerID:
		senderType = "seller_human"
	default:
		return fmt.Errorf("user %s is not a party to negotiation %s", userID, negID)
	}

	return s.applyDecision(ctx, negID, step, AgentDecision{Action: action, Price: price, Message: message}, senderType)
}

func (s *Service) applyDecision(ctx context.Context, negID uuid.UUID, step NegotiationStep, d AgentDecision, senderType string) error {
	priceArg := d.Price
	_, err := s.db.Exec(ctx, `
		INSERT INTO negotiation_messages (negotiation_id, sender_type, message, proposed_price)
		VALUES ($1, $2, $3, NULLIF($4, 0))
	`, negID, senderType, d.Message, priceArg)
	if err != nil {
		return fmt.Errorf("insert message: %w", err)
	}

	switch d.Action {
	case "accept":
		finalPrice := d.Price
		if finalPrice == 0 {
			finalPrice = step.CurrentPrice
		}
		if _, err := s.db.Exec(ctx, `
			UPDATE negotiations SET status='accepted', final_price=$1, updated_at=NOW() WHERE id=$2
		`, finalPrice, negID); err != nil {
			return fmt.Errorf("accept: %w", err)
		}
		if err := s.createTransaction(ctx, negID, step, finalPrice); err != nil {
			return fmt.Errorf("create transaction: %w", err)
		}
		_ = s.notify(ctx, step.BuyerID, "deal_agreed", "Deal agreed!", fmt.Sprintf("Your agent bought %s for CHF %.2f", step.ItemTitle, finalPrice), map[string]any{"negotiation_id": negID})
		_ = s.notify(ctx, step.SellerID, "deal_agreed", "Item sold!", fmt.Sprintf("Your item %s sold for CHF %.2f", step.ItemTitle, finalPrice), map[string]any{"negotiation_id": negID})

	case "reject":
		if _, err := s.db.Exec(ctx, `UPDATE negotiations SET status='rejected', updated_at=NOW() WHERE id=$1`, negID); err != nil {
			return fmt.Errorf("reject: %w", err)
		}
		_ = s.notify(ctx, step.BuyerID, "negotiation_rejected", "Negotiation ended", step.ItemTitle+": no agreement reached.", map[string]any{"negotiation_id": negID})
		_ = s.notify(ctx, step.SellerID, "negotiation_rejected", "Negotiation ended", step.ItemTitle+": no agreement reached.", map[string]any{"negotiation_id": negID})

	case "counter":
		newRound := step.Round + 1
		isLastRound := newRound >= step.MaxRounds

		newStatus := "active"
		var escalateTo uuid.UUID

		if isLastRound {
			// After max agent rounds, pause and ask the human on the other side.
			if senderType == "seller_agent" || senderType == "seller_human" {
				newStatus = "awaiting_buyer_decision"
				escalateTo = step.BuyerID
			} else {
				newStatus = "awaiting_seller_decision"
				escalateTo = step.SellerID
			}
		}

		if _, err := s.db.Exec(ctx, `
			UPDATE negotiations
			SET status=$1, current_price=$2, round=$3,
			    next_action_at = CASE WHEN $1 = 'active' THEN NOW() + INTERVAL '10 seconds' ELSE NULL END,
			    updated_at=NOW()
			WHERE id=$4
		`, newStatus, d.Price, newRound, negID); err != nil {
			return fmt.Errorf("counter update: %w", err)
		}

		if isLastRound {
			_ = s.notify(ctx, escalateTo, "human_decision_required",
				"Your decision needed: "+step.ItemTitle,
				fmt.Sprintf("Final agent offer: CHF %.2f. Please accept, reject, or counter.", d.Price),
				map[string]any{"negotiation_id": negID, "proposed_price": d.Price},
			)
		} else {
			// Notify the other party about the new counter-offer
			notifyUser := step.BuyerID
			if senderType == "buyer_agent" || senderType == "buyer_human" {
				notifyUser = step.SellerID
			}
			_ = s.notify(ctx, notifyUser, "new_offer",
				"New offer: "+step.ItemTitle,
				fmt.Sprintf("Counter-offer of CHF %.2f received. Your agent will respond.", d.Price),
				map[string]any{"negotiation_id": negID, "proposed_price": d.Price},
			)
		}
	}

	return nil
}

func (s *Service) loadStep(ctx context.Context, negID uuid.UUID) (NegotiationStep, error) {
	var step NegotiationStep
	step.NegotiationID = negID

	err := s.db.QueryRow(ctx, `
		SELECT n.buyer_id, n.seller_id, n.current_price, n.round, n.max_rounds,
		       i.title, COALESCE(i.description,''), i.asking_price,
		       COALESCE(i.price_range_min, i.asking_price*0.7),
		       COALESCE(i.price_range_max, i.asking_price*1.3),
		       COALESCE(i.rarity_score, 0.5),
		       COALESCE(sac.min_price, i.asking_price*0.7),
		       COALESCE(sac.strategy, 'balanced'),
		       COALESCE(bp.max_price, i.asking_price*1.5)
		FROM negotiations n
		JOIN items i ON i.id = n.item_id
		LEFT JOIN seller_agent_configs sac ON sac.item_id = n.item_id
		LEFT JOIN buyer_preferences bp ON bp.id = n.buyer_preference_id
		WHERE n.id = $1
	`, negID).Scan(
		&step.BuyerID, &step.SellerID, &step.CurrentPrice, &step.Round, &step.MaxRounds,
		&step.ItemTitle, &step.ItemDescription, &step.AskingPrice,
		&step.PriceRangeMin, &step.PriceRangeMax, &step.RarityScore,
		&step.MinPrice, &step.Strategy, &step.MaxPrice,
	)
	if err != nil {
		return step, fmt.Errorf("query negotiation: %w", err)
	}

	rows, err := s.db.Query(ctx, `
		SELECT sender_type, message, COALESCE(proposed_price, 0), created_at
		FROM negotiation_messages
		WHERE negotiation_id = $1
		ORDER BY created_at ASC LIMIT 20
	`, negID)
	if err != nil {
		return step, fmt.Errorf("query messages: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var e HistoryEntry
		if err := rows.Scan(&e.SenderType, &e.Message, &e.Price, &e.CreatedAt); err != nil {
			return step, fmt.Errorf("scan message: %w", err)
		}
		step.History = append(step.History, e)
	}

	return step, nil
}

func (s *Service) createTransaction(ctx context.Context, negID uuid.UUID, step NegotiationStep, finalPrice float64) error {
	fee := roundCHF(finalPrice * config.PlatformFeeRate)
	payout := roundCHF(finalPrice - fee)

	_, err := s.db.Exec(ctx, `
		INSERT INTO transactions (
			negotiation_id, item_id, buyer_id, seller_id,
			final_price, platform_fee, seller_payout, total_buyer_amount, currency
		)
		SELECT n.id, n.item_id, n.buyer_id, n.seller_id,
		       $1, $2, $3, $1, 'CHF'
		FROM negotiations n WHERE n.id = $4
		ON CONFLICT (negotiation_id) DO NOTHING
	`, finalPrice, fee, payout, negID)
	if err != nil {
		return err
	}

	_, err = s.db.Exec(ctx, `
		UPDATE items SET status='sold', updated_at=NOW()
		WHERE id = (SELECT item_id FROM negotiations WHERE id = $1)
	`, negID)
	return err
}

type BuyIntentSuggestion struct {
	Categories           []string `json:"categories"`
	Keywords             []string `json:"keywords"`
	MaxPrice             float64  `json:"max_price"`
	Strategy             string   `json:"strategy"`
	MaxNegotiationRounds int      `json:"max_negotiation_rounds"`
	SuggestionText       string   `json:"suggestion_text"`
}

func (s *Service) RefineBuyIntent(ctx context.Context, userID uuid.UUID, message string) (*BuyIntentSuggestion, error) {
	prompt := fmt.Sprintf(`You are helping a buyer on a Swiss second-hand marketplace (curiositytrove.ch) formulate their search criteria for an AI buying agent.

The buyer says: %q

Based on their request, suggest concrete search parameters. Respond **ONLY** with a valid JSON object:

{
  "categories": ["Electronics", "Clothing"],
  "keywords": ["keyword1", "keyword2", "keyword3", "keyword4"],
  "max_price": 200,
  "strategy": "bargain",
  "max_negotiation_rounds": 5,
  "suggestion_text": "I recommend searching for... with a budget of... and a bargain strategy to get the best price."
}

Categories must be from: Electronics, Clothing, Furniture, Books, Sports, Toys, Art, Jewelry, Vehicles, Home, Garden, Other.
Strategies: "bargain" (aim for lowest price), "fair" (aim for market price), "quick" (prioritize getting the item).
suggestion_text: A 2-3 sentence friendly explanation of your recommendation in English.`, message)

	resp, err := s.xai.Chat(ctx, xai.ChatRequest{
		Model: xai.ModelChat,
		Messages: []xai.Message{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: prompt},
		},
		Temperature: 0.3,
		MaxTokens:   500,
	})
	if err != nil {
		return nil, fmt.Errorf("xai: %w", err)
	}

	content := resp.TextContent()
	start := strings.Index(content, "{")
	end := strings.LastIndex(content, "}")
	if start == -1 || end <= start {
		return nil, fmt.Errorf("no JSON in response")
	}

	var result BuyIntentSuggestion
	if err := json.Unmarshal([]byte(content[start:end+1]), &result); err != nil {
		return nil, fmt.Errorf("parse: %w", err)
	}

	// Set defaults
	if result.MaxNegotiationRounds <= 0 {
		result.MaxNegotiationRounds = 5
	}
	if result.Strategy == "" {
		result.Strategy = "fair"
	}
	if result.SuggestionText == "" {
		result.SuggestionText = fmt.Sprintf("Looking for %s with keywords: %s. Budget up to CHF %.0f.", strings.Join(result.Categories, ", "), strings.Join(result.Keywords, ", "), result.MaxPrice)
	}

	return &result, nil
}

func (s *Service) notify(ctx context.Context, userID uuid.UUID, notifType, title, message string, data map[string]any) error {
	b, _ := json.Marshal(data)
	_, err := s.db.Exec(ctx, `
		INSERT INTO notifications (user_id, type, title, message, data)
		VALUES ($1, $2, $3, $4, $5)
	`, userID, notifType, title, message, b)
	return err
}
