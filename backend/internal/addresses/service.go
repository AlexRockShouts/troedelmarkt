package addresses

import (
	"context"
	"fmt"

	"github.com/google/uuid"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) ListByUser(ctx context.Context, userID uuid.UUID) ([]Address, error) {
	return s.repo.ListByUser(ctx, userID)
}

func (s *Service) Create(ctx context.Context, a Address) error {
	if a.Street == "" || a.City == "" || a.PostalCode == "" {
		return fmt.Errorf("street, city, and postal_code are required")
	}
	if len(a.Country) != 2 || (a.Country != "CH" && a.Country != "DE" && a.Country != "FR" && a.Country != "IT") {
		return fmt.Errorf("invalid country code")
	}
	if a.Label != nil && len(*a.Label) > 100 {
		return fmt.Errorf("label too long")
	}
	return s.repo.Create(ctx, a)
}

func (s *Service) GetByID(ctx context.Context, id uuid.UUID) (Address, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *Service) Update(ctx context.Context, a Address) error {
	if a.Street == "" || a.City == "" || a.PostalCode == "" {
		return fmt.Errorf("street, city, and postal_code are required")
	}
	if len(a.Country) != 2 {
		return fmt.Errorf("invalid country code")
	}
	if a.Label != nil && len(*a.Label) > 100 {
		return fmt.Errorf("label too long")
	}
	return s.repo.Update(ctx, a)
}

func (s *Service) Delete(ctx context.Context, id uuid.UUID) error {
	return s.repo.Delete(ctx, id)
}

func (s *Service) SetDefaultShipping(ctx context.Context, userID, addressID uuid.UUID) error {
	tx, err := s.repo.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, "UPDATE addresses SET is_default_shipping = false WHERE user_id = $1", userID)
	if err != nil {
		return fmt.Errorf("unset defaults: %w", err)
	}
	_, err = tx.Exec(ctx, "UPDATE addresses SET is_default_shipping = true WHERE id = $2 AND user_id = $1", userID, addressID)
	if err != nil {
		return fmt.Errorf("set default: %w", err)
	}
	return tx.Commit(ctx)
}
