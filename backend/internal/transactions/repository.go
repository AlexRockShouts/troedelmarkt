package transactions

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Transaction struct {
	ID                    uuid.UUID `json:"id"`
	NegotiationID         uuid.UUID `json:"negotiation_id"`
	ItemID                uuid.UUID `json:"item_id"`
	ItemTitle             string    `json:"item_title"`
	BuyerID               uuid.UUID `json:"buyer_id"`
	BuyerEmail            string    `json:"buyer_email"`
	SellerID              uuid.UUID `json:"seller_id"`
	SellerEmail           string    `json:"seller_email"`
	FinalPrice            float64   `json:"final_price"`
	PlatformFeeRate       float64   `json:"platform_fee_rate"`
	PlatformFee           float64   `json:"platform_fee"`
	ShippingCost          float64   `json:"shipping_cost"`
	TotalBuyerAmount      float64   `json:"total_buyer_amount"`
	SellerPayout          float64   `json:"seller_payout"`
	Currency              string    `json:"currency"`
	StripePaymentIntentID *string   `json:"stripe_payment_intent_id,omitempty"`
	Status                string    `json:"status"`
	TrackingNumber        *string   `json:"tracking_number,omitempty"`
	TrackingURL           *string   `json:"tracking_url,omitempty"`
	SendcloudLabelURL     *string   `json:"sendcloud_label_url,omitempty"`
	Notes                 *string   `json:"notes,omitempty"`
	CreatedAt             time.Time `json:"created_at"`
	UpdatedAt             time.Time `json:"updated_at"`
}

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

const selectTxColumns = `
	t.id, t.negotiation_id, t.item_id, i.title,
	t.buyer_id, bu.email, t.seller_id, su.email,
	t.final_price, t.platform_fee_rate, t.platform_fee,
	t.shipping_cost, t.total_buyer_amount, t.seller_payout, t.currency,
	t.stripe_payment_intent_id, t.status,
	t.tracking_number, t.tracking_url, t.sendcloud_label_url, t.notes,
	t.created_at, t.updated_at
`

func (r *Repository) ByUser(ctx context.Context, userID uuid.UUID) ([]Transaction, error) {
	rows, err := r.db.Query(ctx, `
		SELECT `+selectTxColumns+`
		FROM transactions t
		JOIN items i ON i.id = t.item_id
		JOIN users bu ON bu.id = t.buyer_id
		JOIN users su ON su.id = t.seller_id
		WHERE t.buyer_id = $1 OR t.seller_id = $1
		ORDER BY t.created_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanTransactions(rows)
}

func (r *Repository) ByID(ctx context.Context, id uuid.UUID) (*Transaction, error) {
	var t Transaction
	err := r.db.QueryRow(ctx, `
		SELECT `+selectTxColumns+`
		FROM transactions t
		JOIN items i ON i.id = t.item_id
		JOIN users bu ON bu.id = t.buyer_id
		JOIN users su ON su.id = t.seller_id
		WHERE t.id = $1
	`, id).Scan(
		&t.ID, &t.NegotiationID, &t.ItemID, &t.ItemTitle,
		&t.BuyerID, &t.BuyerEmail, &t.SellerID, &t.SellerEmail,
		&t.FinalPrice, &t.PlatformFeeRate, &t.PlatformFee,
		&t.ShippingCost, &t.TotalBuyerAmount, &t.SellerPayout, &t.Currency,
		&t.StripePaymentIntentID, &t.Status,
		&t.TrackingNumber, &t.TrackingURL, &t.SendcloudLabelURL, &t.Notes,
		&t.CreatedAt, &t.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("get transaction: %w", err)
	}
	return &t, nil
}

func (r *Repository) SetPaymentIntent(ctx context.Context, id uuid.UUID, intentID string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE transactions SET stripe_payment_intent_id=$1, updated_at=NOW() WHERE id=$2
	`, intentID, id)
	return err
}

func (r *Repository) SetShipping(ctx context.Context, id uuid.UUID, parcelID, labelURL, tracking, trackingURL string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE transactions SET sendcloud_parcel_id=$1, sendcloud_label_url=$2,
		tracking_number=$3, tracking_url=$4, status='shipped', updated_at=NOW()
		WHERE id=$5
	`, parcelID, labelURL, tracking, trackingURL, id)
	return err
}

func (r *Repository) SetStatusByPaymentIntent(ctx context.Context, intentID, status string) error {
	_, err := r.db.Exec(ctx,
		`UPDATE transactions SET status=$1, updated_at=NOW() WHERE stripe_payment_intent_id=$2`,
		status, intentID)
	return err
}

func scanTransactions(rows interface {
	Next() bool
	Scan(...any) error
}) ([]Transaction, error) {
	var out []Transaction
	for rows.Next() {
		var t Transaction
		if err := rows.Scan(
			&t.ID, &t.NegotiationID, &t.ItemID, &t.ItemTitle,
			&t.BuyerID, &t.BuyerEmail, &t.SellerID, &t.SellerEmail,
			&t.FinalPrice, &t.PlatformFeeRate, &t.PlatformFee,
			&t.ShippingCost, &t.TotalBuyerAmount, &t.SellerPayout, &t.Currency,
			&t.StripePaymentIntentID, &t.Status,
			&t.TrackingNumber, &t.TrackingURL, &t.SendcloudLabelURL, &t.Notes,
			&t.CreatedAt, &t.UpdatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, nil
}
