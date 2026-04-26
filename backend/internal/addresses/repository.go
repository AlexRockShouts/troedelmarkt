package addresses

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Address struct {
	ID                uuid.UUID `json:"id"`
	UserID            uuid.UUID `json:"user_id"`
	Label             *string   `json:"label,omitempty"`
	Street            string    `json:"street"`
	City              string    `json:"city"`
	PostalCode        string    `json:"postal_code"`
	Country           string    `json:"country"`
	IsDefaultShipping bool      `json:"is_default_shipping"`
	IsDefaultBilling  bool      `json:"is_default_billing"`
	CreatedAt         time.Time `json:"created_at"`
}

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) ListByUser(ctx context.Context, userID uuid.UUID) ([]Address, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, user_id, label, street, city, postal_code, country, 
		       is_default_shipping, is_default_billing, created_at
		FROM addresses 
		WHERE user_id = $1 
		ORDER BY is_default_shipping DESC, created_at DESC
	`, userID)
	if err != nil {
		return nil, fmt.Errorf("list addresses by user: %w", err)
	}
	defer rows.Close()

	var addresses []Address
	for rows.Next() {
		var a Address
		var label sql.NullString
		err := rows.Scan(&a.ID, &a.UserID, &label, &a.Street, &a.City,
			&a.PostalCode, &a.Country, &a.IsDefaultShipping, &a.IsDefaultBilling, &a.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("scan address: %w", err)
		}
		if label.Valid {
			a.Label = &label.String
		}
		addresses = append(addresses, a)
	}
	return addresses, rows.Err()
}

func (r *Repository) Create(ctx context.Context, a Address) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO addresses (user_id, label, street, city, postal_code, country, is_default_shipping, is_default_billing)
		VALUES ($1, NULLIF($2,''), $3, $4, $5, $6, $7, $8)
	`, a.UserID, a.Label, a.Street, a.City, a.PostalCode, a.Country, a.IsDefaultShipping, a.IsDefaultBilling)
	if err != nil {
		return fmt.Errorf("create address: %w", err)
	}
	return nil
}

func (r *Repository) GetByID(ctx context.Context, id uuid.UUID) (Address, error) {
	var a Address
	var label sql.NullString
	err := r.db.QueryRow(ctx, `
		SELECT id, user_id, label, street, city, postal_code, country, 
		       is_default_shipping, is_default_billing, created_at
		FROM addresses 
		WHERE id = $1
	`, id).Scan(&a.ID, &a.UserID, &label, &a.Street, &a.City,
		&a.PostalCode, &a.Country, &a.IsDefaultShipping, &a.IsDefaultBilling, &a.CreatedAt)
	if err != nil {
		return Address{}, fmt.Errorf("get address: %w", err)
	}
	if label.Valid {
		a.Label = &label.String
	}
	return a, nil
}

func (r *Repository) Update(ctx context.Context, a Address) error {
	_, err := r.db.Exec(ctx, `
		UPDATE addresses 
		SET label = NULLIF($2,''), street = $3, city = $4, postal_code = $5, 
		    country = $6, is_default_shipping = $7, is_default_billing = $8
		WHERE id = $1
	`, a.ID, a.Label, a.Street, a.City, a.PostalCode, a.Country, a.IsDefaultShipping, a.IsDefaultBilling)
	if err != nil {
		return fmt.Errorf("update address: %w", err)
	}
	return nil
}

func (r *Repository) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.Exec(ctx, "DELETE FROM addresses WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("delete address: %w", err)
	}
	return nil
}
