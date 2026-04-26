package profiles

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/google/uuid"

	"troedelmarkt/backend/internal/auth"
	stripepkg "troedelmarkt/backend/pkg/stripe"
)

type Handler struct {
	authRepo *auth.Repository
	payer    stripepkg.Payer
}

func NewHandler(authRepo *auth.Repository, payer stripepkg.Payer) *Handler {
	return &Handler{authRepo: authRepo, payer: payer}
}

func (h *Handler) SetupIntent(w http.ResponseWriter, r *http.Request) {
	u, ok := auth.UserFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	clientSecret, err := h.setupIntent(r.Context(), u.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"client_secret": clientSecret})
}

func (h *Handler) setupIntent(ctx context.Context, userID uuid.UUID) (string, error) {
	user, err := h.authRepo.ByID(ctx, userID)
	if err != nil {
		return "", fmt.Errorf("load user: %w", err)
	}
	if user.StripeCustomerID != "" {
		return "", fmt.Errorf("payment method already configured")
	}
	name := user.FirstName + " " + user.LastName
	customer, err := h.payer.CreateCustomer(user.Email, name)
	if err != nil {
		return "", fmt.Errorf("create stripe customer: %w", err)
	}
	err = h.authRepo.SetStripeCustomerID(ctx, userID, customer.ID)
	if err != nil {
		return "", fmt.Errorf("save customer id: %w", err)
	}
	intent, err := h.payer.CreateSetupIntent(customer.ID)
	if err != nil {
		return "", fmt.Errorf("create setup intent: %w", err)
	}
	return intent.ClientSecret, nil
}
