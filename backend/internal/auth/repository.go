package auth

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type User struct {
	ID               uuid.UUID
	Email            string
	PasswordHash     string
	FirstName        string
	LastName         string
	Phone            string
	PreferredLang    string
	Role             string
	StripeCustomerID string
	IsActive         bool
	Salutation       string
	AvatarURL        string
}

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(ctx context.Context, u User) (uuid.UUID, error) {
	var id uuid.UUID
	err := r.db.QueryRow(ctx, `
		INSERT INTO users (email, password_hash, first_name, last_name, phone, preferred_lang)
		VALUES ($1, $2, $3, $4, NULLIF($5,''), $6)
		RETURNING id
	`, u.Email, u.PasswordHash, u.FirstName, u.LastName, u.Phone, u.PreferredLang).Scan(&id)
	if err != nil {
		return id, fmt.Errorf("create user: %w", err)
	}
	return id, nil
}

func (r *Repository) ByEmail(ctx context.Context, email string) (*User, error) {
	u, err := r.scan(r.db.QueryRow(ctx, `
		SELECT id, email, password_hash, first_name, last_name,
		       COALESCE(phone,''), preferred_lang, role,
		       COALESCE(stripe_customer_id,''), is_active,
		       COALESCE(salutation,''), COALESCE(avatar_url,'')
		FROM users WHERE email = $1
	`, email))
	return u, err
}

func (r *Repository) ByID(ctx context.Context, id uuid.UUID) (*User, error) {
	u, err := r.scan(r.db.QueryRow(ctx, `
		SELECT id, email, password_hash, first_name, last_name,
		       COALESCE(phone,''), preferred_lang, role,
		       COALESCE(stripe_customer_id,''), is_active,
		       COALESCE(salutation,''), COALESCE(avatar_url,'')
		FROM users WHERE id = $1
	`, id))
	return u, err
}

func (r *Repository) SetStripeCustomerID(ctx context.Context, userID uuid.UUID, customerID string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE users SET stripe_customer_id=$1, updated_at=NOW() WHERE id=$2
	`, customerID, userID)
	return err
}

func (r *Repository) scan(row pgx.Row) (*User, error) {
	var u User
	err := row.Scan(
		&u.ID, &u.Email, &u.PasswordHash, &u.FirstName, &u.LastName,
		&u.Phone, &u.PreferredLang, &u.Role, &u.StripeCustomerID, &u.IsActive,
		&u.Salutation, &u.AvatarURL,
	)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *Repository) UpdateProfile(ctx context.Context, id uuid.UUID, firstName, lastName, phone, salutation, lang string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE users SET first_name = $1, last_name = $2, phone = NULLIF($3,''),
			salutation = NULLIF($4,''), preferred_lang = $5, updated_at = NOW()
		WHERE id = $6
	`, firstName, lastName, phone, salutation, lang, id)
	if err != nil {
		return fmt.Errorf("update profile: %w", err)
	}
	return nil
}

func (r *Repository) SetAvatar(ctx context.Context, id uuid.UUID, url string) error {
	_, err := r.db.Exec(ctx, `UPDATE users SET avatar_url = $1, updated_at = NOW() WHERE id = $2`, url, id)
	return err
}
