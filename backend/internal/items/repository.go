package items

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Item struct {
	ID                 uuid.UUID
	SellerID           uuid.UUID
	SellerEmail        string
	Title              string
	Description        string
	Category           string
	Subcategory        string
	Condition          string
	AskingPrice        float64
	MinAcceptablePrice float64
	Currency           string
	RarityScore        float64
	PriceRangeMin      float64
	PriceRangeMax      float64
	AITags             []string
	AIAnalysis         json.RawMessage `json:"ai_analysis,omitempty"`
	AgentMetadata      json.RawMessage `json:"agent_metadata,omitempty"`
	Status             string
	Images             []ItemImage
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

type ItemImage struct {
	ID            uuid.UUID       `json:"id"`
	URL           string          `json:"url"`
	AIDescription string          `json:"ai_description"`
	AITags        []string        `json:"ai_tags"`
	AIAnalysis    json.RawMessage `json:"ai_analysis,omitempty"`
	SortOrder     int             `json:"sort_order"`
}

type SellerAgentConfig struct {
	MinPrice             float64 `json:"min_price"`
	MaxNegotiationRounds int     `json:"max_negotiation_rounds"`
	AutoNegotiate        bool    `json:"auto_negotiate"`
	Strategy             string  `json:"strategy"`
}

type SearchFilters struct {
	Query     string
	Category  string
	Condition string
	MinPrice  float64
	MaxPrice  float64
	Lang      string
	Limit     int
	Offset    int
}

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(ctx context.Context, item Item) (uuid.UUID, error) {
	var id uuid.UUID
	err := r.db.QueryRow(ctx, `
		INSERT INTO items (seller_id, title, description, category, subcategory, condition,
		                   asking_price, min_acceptable_price, currency)
		VALUES ($1,$2,$3,$4,$5,$6,$7,NULLIF($8,0),$9)
		RETURNING id
	`, item.SellerID, item.Title, item.Description, item.Category, item.Subcategory,
		item.Condition, item.AskingPrice, item.MinAcceptablePrice, item.Currency).Scan(&id)
	return id, err
}

func (r *Repository) ByID(ctx context.Context, id uuid.UUID, lang string) (*Item, error) {
	var item Item
	var tagsJSON string
	var aiAnalysisJSON []byte
	var agentMetaJSON []byte
	err := r.db.QueryRow(ctx, `
		SELECT i.id, i.seller_id, u.email, i.title, COALESCE(i.description,''),
		       i.category, COALESCE(i.subcategory,''), i.condition,
		       i.asking_price, COALESCE(i.min_acceptable_price,0),
		       i.currency, COALESCE(i.rarity_score,0),
		       COALESCE(i.price_range_min,0), COALESCE(i.price_range_max,0),
		       COALESCE(i.ai_tags::text,'[]'), COALESCE(i.ai_analysis::text,'null'),
		       COALESCE(i.agent_metadata::text,'null'),
		       i.status, i.created_at, i.updated_at
		FROM items i JOIN users u ON u.id = i.seller_id
		LEFT JOIN item_translations it ON it.item_id = i.id AND it.language = $2
		WHERE i.id = $1
	`, id, lang).Scan(
		&item.ID, &item.SellerID, &item.SellerEmail, &item.Title, &item.Description,
		&item.Category, &item.Subcategory, &item.Condition,
		&item.AskingPrice, &item.MinAcceptablePrice, &item.Currency,
		&item.RarityScore, &item.PriceRangeMin, &item.PriceRangeMax,
		&tagsJSON, &aiAnalysisJSON, &agentMetaJSON, &item.Status, &item.CreatedAt, &item.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("get item: %w", err)
	}
	json.Unmarshal([]byte(tagsJSON), &item.AITags)
	if aiAnalysisJSON != nil {
		item.AIAnalysis = json.RawMessage(aiAnalysisJSON)
	}
	item.Images, _ = r.imagesByItem(ctx, id)
	return &item, nil
}

func (r *Repository) BySeller(ctx context.Context, sellerID uuid.UUID) ([]Item, error) {
	rows, err := r.db.Query(ctx, `
		SELECT i.id, i.seller_id, u.email, i.title, COALESCE(i.description,''),
		       i.category, COALESCE(i.subcategory,''), i.condition,
		       i.asking_price, COALESCE(i.min_acceptable_price,0),
		       i.currency, COALESCE(i.rarity_score,0),
		       COALESCE(i.price_range_min,0), COALESCE(i.price_range_max,0),
		       COALESCE(i.ai_tags::text,'[]'), COALESCE(i.ai_analysis::text,'null'),
		       COALESCE(i.agent_metadata::text,'null'),
		       i.status, i.created_at, i.updated_at
		FROM items i JOIN users u ON u.id = i.seller_id
		WHERE i.seller_id = $1
		ORDER BY i.created_at DESC
	`, sellerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items, err := r.scanItems(ctx, rows)
	if err != nil {
		return nil, err
	}
	// Load first image for each item
	for idx := range items {
		items[idx].Images, _ = r.imagesByItem(ctx, items[idx].ID)
	}
	return items, nil
}

func (r *Repository) UpdateAIData(ctx context.Context, id uuid.UUID, category, subcategory string, rarity, priceMin, priceMax float64, tags []string) error {
	tagsJSON, _ := json.Marshal(tags)
	_, err := r.db.Exec(ctx, `
		UPDATE items SET category=$1, subcategory=$2, rarity_score=$3,
		                 price_range_min=$4, price_range_max=$5, ai_tags=$6, updated_at=NOW()
		WHERE id=$7
	`, category, subcategory, rarity, priceMin, priceMax, tagsJSON, id)
	return err
}

func (r *Repository) UpdateMetadata(ctx context.Context, id uuid.UUID, title, description, category, subcategory, condition string, askingPrice, minAcceptablePrice, rarityScore float64, aiTags []string, aiAnalysisJSON, agentMetaJSON []byte) error {
	tagsJSON, _ := json.Marshal(aiTags)
	_, err := r.db.Exec(ctx, `
		UPDATE items SET 
			title = $1, description = $2, category = $3, subcategory = $4, condition = $5,
			asking_price = $6, min_acceptable_price = NULLIF($7, 0),
			rarity_score = $8, ai_tags = $9::jsonb, ai_analysis = $10::jsonb, agent_metadata = $11::jsonb, updated_at = NOW()
		WHERE id = $12
	`, title, description, category, subcategory, condition, askingPrice, minAcceptablePrice, rarityScore, tagsJSON, aiAnalysisJSON, agentMetaJSON, id)
	return err
}

func (r *Repository) Cancel(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.Exec(ctx, `UPDATE items SET status='cancelled', updated_at=NOW() WHERE id=$1`, id)
	return err
}

func (r *Repository) Publish(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.Exec(ctx, `UPDATE items SET status='active', updated_at=NOW() WHERE id=$1`, id)
	return err
}

func (r *Repository) AddImage(ctx context.Context, itemID uuid.UUID, imgURL, aiDesc string, aiTags []string, aiAnalysisJSON []byte, order int) (*ItemImage, error) {
	tagsJSON, _ := json.Marshal(aiTags)
	var img ItemImage
	img.URL = imgURL
	img.AIDescription = aiDesc
	img.AITags = aiTags
	if aiAnalysisJSON != nil {
		img.AIAnalysis = json.RawMessage(aiAnalysisJSON)
	}
	img.SortOrder = order
	err := r.db.QueryRow(ctx, `
		INSERT INTO item_images (item_id, url, ai_description, ai_tags, ai_analysis, sort_order)
		VALUES ($1,$2,$3,$4,$5::jsonb,$6) RETURNING id
	`, itemID, imgURL, aiDesc, tagsJSON, aiAnalysisJSON, order).Scan(&img.ID)
	return &img, err
}

func (r *Repository) UpsertTranslation(ctx context.Context, itemID uuid.UUID, lang, title, description string) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO item_translations (item_id, language, title, description)
		VALUES ($1,$2,$3,$4)
		ON CONFLICT (item_id, language) DO UPDATE SET title=EXCLUDED.title, description=EXCLUDED.description
	`, itemID, lang, title, description)
	return err
}

func (r *Repository) GetAgentConfig(ctx context.Context, itemID uuid.UUID) (*SellerAgentConfig, error) {
	var c SellerAgentConfig
	err := r.db.QueryRow(ctx, `
		SELECT min_price, max_negotiation_rounds, auto_negotiate, strategy
		FROM seller_agent_configs WHERE item_id=$1
	`, itemID).Scan(&c.MinPrice, &c.MaxNegotiationRounds, &c.AutoNegotiate, &c.Strategy)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *Repository) UpsertAgentConfig(ctx context.Context, itemID uuid.UUID, cfg SellerAgentConfig) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO seller_agent_configs (item_id, min_price, max_negotiation_rounds, auto_negotiate, strategy)
		VALUES ($1,$2,$3,$4,$5)
		ON CONFLICT (item_id) DO UPDATE
		SET min_price=$2, max_negotiation_rounds=$3, auto_negotiate=$4, strategy=$5, updated_at=NOW()
	`, itemID, cfg.MinPrice, cfg.MaxNegotiationRounds, cfg.AutoNegotiate, cfg.Strategy)
	return err
}

func (r *Repository) Search(ctx context.Context, f SearchFilters) ([]Item, error) {
	titleCol := "i.title"
	descCol := "COALESCE(i.description,'')"
	joinClause := ""
	args := []any{f.Query, f.Category, f.Condition, f.MinPrice, f.MaxPrice, f.Limit}

	// If a non-English language is requested, join translations
	if f.Lang != "" && f.Lang != "en" {
		titleCol = "COALESCE(it.title, i.title)"
		descCol = "COALESCE(it.description, COALESCE(i.description,''))"
		joinClause = "LEFT JOIN item_translations it ON it.item_id = i.id AND it.language = $7"
		args = append(args, f.Lang)
	} else {
		// Append a dummy param to keep positional args consistent
		args = append(args, f.Lang)
	}

	query := fmt.Sprintf(`
		SELECT DISTINCT i.id, i.seller_id, u.email, %s, %s,
		       i.category, COALESCE(i.subcategory,''), i.condition,
		       i.asking_price, COALESCE(i.min_acceptable_price,0),
		       i.currency, COALESCE(i.rarity_score,0),
		       COALESCE(i.price_range_min,0), COALESCE(i.price_range_max,0),
		       COALESCE(i.ai_tags::text,'[]'), COALESCE(i.ai_analysis::text,'null'),
		       COALESCE(i.agent_metadata::text,'null'),
		       i.status, i.created_at, i.updated_at
		FROM items i
		JOIN users u ON u.id = i.seller_id
		%s
		WHERE i.status = 'active'
		  AND ($1 = '' OR i.title ILIKE '%%'||$1||'%%' OR COALESCE(i.description,'') ILIKE '%%'||$1||'%%'
		       OR COALESCE(it.title,'') ILIKE '%%'||$1||'%%'
		       OR i.ai_tags::text ILIKE '%%'||$1||'%%')
		  AND ($2 = '' OR i.category = $2)
		  AND ($3 = '' OR i.condition::text = $3)
		  AND ($4 = 0  OR i.asking_price >= $4)
		  AND ($5 = 0  OR i.asking_price <= $5)
		ORDER BY i.created_at DESC
		LIMIT $6
	`, titleCol, descCol, joinClause)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items, err := r.scanItems(ctx, rows)
	if err != nil {
		return nil, err
	}
	for idx := range items {
		items[idx].Images, _ = r.imagesByItem(ctx, items[idx].ID)
	}
	return items, nil
}

func (r *Repository) imagesByItem(ctx context.Context, itemID uuid.UUID) ([]ItemImage, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, url, COALESCE(ai_description,''), COALESCE(ai_tags::text,'[]'), COALESCE(ai_analysis::text,'null'), sort_order
		FROM item_images WHERE item_id=$1 ORDER BY sort_order
	`, itemID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var imgs []ItemImage
	for rows.Next() {
		var img ItemImage
		var tagsJSON string
		var aiAnalysisJSON []byte
		if err := rows.Scan(&img.ID, &img.URL, &img.AIDescription, &tagsJSON, &aiAnalysisJSON, &img.SortOrder); err != nil {
			return nil, err
		}
		json.Unmarshal([]byte(tagsJSON), &img.AITags)
		if aiAnalysisJSON != nil {
			img.AIAnalysis = json.RawMessage(aiAnalysisJSON)
		}
		imgs = append(imgs, img)
	}
	return imgs, nil
}

func (r *Repository) scanItems(ctx context.Context, rows interface {
	Next() bool
	Scan(...any) error
}) ([]Item, error) {
	var out []Item
	for rows.Next() {
		var item Item
		var tagsJSON string
		var aiAnalysisJSON []byte
		var agentMetaJSON []byte
		if err := rows.Scan(
			&item.ID, &item.SellerID, &item.SellerEmail, &item.Title, &item.Description,
			&item.Category, &item.Subcategory, &item.Condition,
			&item.AskingPrice, &item.MinAcceptablePrice, &item.Currency,
			&item.RarityScore, &item.PriceRangeMin, &item.PriceRangeMax,
			&tagsJSON, &aiAnalysisJSON, &agentMetaJSON, &item.Status, &item.CreatedAt, &item.UpdatedAt,
		); err != nil {
			return nil, err
		}
		json.Unmarshal([]byte(tagsJSON), &item.AITags)
		if aiAnalysisJSON != nil {
			item.AIAnalysis = json.RawMessage(aiAnalysisJSON)
		}
		if agentMetaJSON != nil {
			item.AgentMetadata = json.RawMessage(agentMetaJSON)
		}
		out = append(out, item)
	}
	return out, nil
}
