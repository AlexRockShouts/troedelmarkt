package negotiations

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Negotiation struct {
	ID           uuid.UUID `json:"id"`
	ItemID       uuid.UUID `json:"item_id"`
	ItemTitle    string    `json:"item_title"`
	BuyerID      uuid.UUID `json:"buyer_id"`
	BuyerEmail   string    `json:"buyer_email"`
	SellerID     uuid.UUID `json:"seller_id"`
	SellerEmail  string    `json:"seller_email"`
	Status       string    `json:"status"`
	CurrentPrice float64   `json:"current_price"`
	MaxRounds    int       `json:"max_rounds"`
	Round        int       `json:"round"`
	FinalPrice   *float64  `json:"final_price,omitempty"`
	Messages     []Message `json:"messages,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type Message struct {
	ID            uuid.UUID `json:"id"`
	SenderType    string    `json:"sender_type"`
	Message       string    `json:"message"`
	ProposedPrice *float64  `json:"proposed_price,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
}

type BuyerPreference struct {
	ID                   uuid.UUID `json:"id"`
	BuyerID              uuid.UUID `json:"buyer_id"`
	Categories           []string  `json:"categories"`
	Keywords             []string  `json:"keywords"`
	MaxPrice             *float64  `json:"max_price,omitempty"`
	AutoNegotiate        bool      `json:"auto_negotiate"`
	MaxNegotiationRounds int       `json:"max_negotiation_rounds"`
	IsActive             bool      `json:"is_active"`
	Strategy             string    `json:"strategy"`
	CreatedAt            time.Time `json:"created_at"`
}

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) ByUser(ctx context.Context, userID uuid.UUID) ([]Negotiation, error) {
	rows, err := r.db.Query(ctx, `
		SELECT n.id, n.item_id, i.title, n.buyer_id, bu.email, n.seller_id, su.email,
		       n.status, n.current_price, n.max_rounds, n.round,
		       n.final_price, n.created_at, n.updated_at
		FROM negotiations n
		JOIN items i ON i.id = n.item_id
		JOIN users bu ON bu.id = n.buyer_id
		JOIN users su ON su.id = n.seller_id
		WHERE n.buyer_id = $1 OR n.seller_id = $1
		ORDER BY n.updated_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanNegotiations(rows)
}

func (r *Repository) ByID(ctx context.Context, id uuid.UUID) (*Negotiation, error) {
	var n Negotiation
	err := r.db.QueryRow(ctx, `
		SELECT n.id, n.item_id, i.title, n.buyer_id, bu.email, n.seller_id, su.email,
		       n.status, n.current_price, n.max_rounds, n.round,
		       n.final_price, n.created_at, n.updated_at
		FROM negotiations n
		JOIN items i ON i.id = n.item_id
		JOIN users bu ON bu.id = n.buyer_id
		JOIN users su ON su.id = n.seller_id
		WHERE n.id = $1
	`, id).Scan(
		&n.ID, &n.ItemID, &n.ItemTitle, &n.BuyerID, &n.BuyerEmail, &n.SellerID, &n.SellerEmail,
		&n.Status, &n.CurrentPrice, &n.MaxRounds, &n.Round, &n.FinalPrice, &n.CreatedAt, &n.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("get negotiation: %w", err)
	}
	msgs, _ := r.messagesByNegotiation(ctx, id)
	n.Messages = msgs
	return &n, nil
}

func (r *Repository) messagesByNegotiation(ctx context.Context, negID uuid.UUID) ([]Message, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, sender_type, message, proposed_price, created_at
		FROM negotiation_messages WHERE negotiation_id = $1
		ORDER BY created_at ASC
	`, negID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var msgs []Message
	for rows.Next() {
		var m Message
		if err := rows.Scan(&m.ID, &m.SenderType, &m.Message, &m.ProposedPrice, &m.CreatedAt); err != nil {
			return nil, err
		}
		msgs = append(msgs, m)
	}
	return msgs, nil
}

func scanNegotiations(rows interface {
	Next() bool
	Scan(...any) error
}) ([]Negotiation, error) {
	var out []Negotiation
	for rows.Next() {
		var n Negotiation
		if err := rows.Scan(
			&n.ID, &n.ItemID, &n.ItemTitle, &n.BuyerID, &n.BuyerEmail, &n.SellerID, &n.SellerEmail,
			&n.Status, &n.CurrentPrice, &n.MaxRounds, &n.Round, &n.FinalPrice, &n.CreatedAt, &n.UpdatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, nil
}

func (r *Repository) PreferencesByUser(ctx context.Context, userID uuid.UUID) ([]BuyerPreference, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, buyer_id, COALESCE(categories::text,'[]'), COALESCE(keywords::text,'[]'),
		       max_price, auto_negotiate, max_negotiation_rounds, is_active,
		       COALESCE(strategy, 'fair'), created_at
		FROM buyer_preferences WHERE buyer_id = $1 ORDER BY created_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []BuyerPreference
	for rows.Next() {
		var p BuyerPreference
		var catsJSON, kwJSON string
		if err := rows.Scan(&p.ID, &p.BuyerID, &catsJSON, &kwJSON, &p.MaxPrice,
			&p.AutoNegotiate, &p.MaxNegotiationRounds, &p.IsActive, &p.Strategy, &p.CreatedAt); err != nil {
			return nil, err
		}
		json.Unmarshal([]byte(catsJSON), &p.Categories)
		json.Unmarshal([]byte(kwJSON), &p.Keywords)
		out = append(out, p)
	}
	return out, nil
}

func (r *Repository) CreatePreference(ctx context.Context, p BuyerPreference) (uuid.UUID, error) {
	catsJSON, _ := json.Marshal(p.Categories)
	kwJSON, _ := json.Marshal(p.Keywords)
	var id uuid.UUID
	err := r.db.QueryRow(ctx, `
		INSERT INTO buyer_preferences (buyer_id, categories, keywords, max_price, auto_negotiate, max_negotiation_rounds, strategy)
		VALUES ($1,$2,$3,NULLIF($4,0),$5,$6,$7) RETURNING id
	`, p.BuyerID, catsJSON, kwJSON, p.MaxPrice, p.AutoNegotiate, p.MaxNegotiationRounds, p.Strategy).Scan(&id)
	return id, err
}

func (r *Repository) CreateNotification(ctx context.Context, userID uuid.UUID, notifType, title, message string, data map[string]any) error {
	dataJSON, _ := json.Marshal(data)
	_, err := r.db.Exec(ctx, `
		INSERT INTO notifications (user_id, type, title, message, data)
		VALUES ($1, $2, $3, $4, $5)
	`, userID, notifType, title, message, dataJSON)
	return err
}

func (r *Repository) UpdatePreference(ctx context.Context, id, userID uuid.UUID, p BuyerPreference) error {
	catsJSON, _ := json.Marshal(p.Categories)
	kwJSON, _ := json.Marshal(p.Keywords)
	cmd, err := r.db.Exec(ctx, `
		UPDATE buyer_preferences SET categories=$1, keywords=$2, max_price=NULLIF($3,0),
		auto_negotiate=$4, max_negotiation_rounds=$5, is_active=$6, strategy=$7, updated_at=NOW()
		WHERE id=$8 AND buyer_id=$9
	`, catsJSON, kwJSON, p.MaxPrice, p.AutoNegotiate, p.MaxNegotiationRounds, p.IsActive, p.Strategy, id, userID)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return fmt.Errorf("preference not found")
	}
	return nil
}

func (r *Repository) DeletePreference(ctx context.Context, id, userID uuid.UUID) error {
	cmd, err := r.db.Exec(ctx, `DELETE FROM buyer_preferences WHERE id=$1 AND buyer_id=$2`, id, userID)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return fmt.Errorf("preference not found")
	}
	return nil
}
