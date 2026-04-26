package transactions

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"troedelmarkt/backend/internal/auth"
	"troedelmarkt/backend/pkg/sendcloud"
	stripepkg "troedelmarkt/backend/pkg/stripe"
	"troedelmarkt/backend/pkg/swisspost"
)

type Handler struct {
	repo          *Repository
	authRepo      *auth.Repository
	stripe        stripepkg.Payer
	sendcloud     sendcloud.Shipper
	swisspost     swisspost.Producter
	webhookSecret string
}

func NewHandler(
	repo *Repository,
	authRepo *auth.Repository,
	stripeClient stripepkg.Payer,
	scClient sendcloud.Shipper,
	spClient swisspost.Producter,
	webhookSecret string,
) *Handler {
	return &Handler{
		repo:          repo,
		authRepo:      authRepo,
		stripe:        stripeClient,
		sendcloud:     scClient,
		swisspost:     spClient,
		webhookSecret: webhookSecret,
	}
}

func (h *Handler) ListMine(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())
	txs, err := h.repo.ByUser(r.Context(), user.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"transactions": txs})
}

func (h *Handler) GetByID(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	tx, err := h.repo.ByID(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, "transaction not found")
		return
	}
	if tx.BuyerID != user.ID && tx.SellerID != user.ID {
		writeError(w, http.StatusForbidden, "not a party to this transaction")
		return
	}
	writeJSON(w, http.StatusOK, tx)
}

// Pay creates a Stripe PaymentIntent for the buyer and returns the client_secret.
func (h *Handler) Pay(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	tx, err := h.repo.ByID(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, "transaction not found")
		return
	}
	if tx.BuyerID != user.ID {
		writeError(w, http.StatusForbidden, "only the buyer can pay")
		return
	}
	if tx.Status != "pending_payment" {
		writeError(w, http.StatusBadRequest, "transaction is not awaiting payment")
		return
	}

	buyerUser, err := h.authRepo.ByID(r.Context(), user.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	customerID := buyerUser.StripeCustomerID
	if customerID == "" {
		cust, err := h.stripe.CreateCustomer(buyerUser.Email, buyerUser.FirstName+" "+buyerUser.LastName)
		if err != nil {
			writeError(w, http.StatusInternalServerError, fmt.Sprintf("create customer: %v", err))
			return
		}
		customerID = cust.ID
		_ = h.authRepo.SetStripeCustomerID(r.Context(), user.ID, customerID)
	}

	amountRappen := int64(tx.TotalBuyerAmount * 100)
	intent, err := h.stripe.CreatePaymentIntent(amountRappen, tx.Currency, customerID,
		fmt.Sprintf("curiositytrove: %s", tx.ItemTitle))
	if err != nil {
		writeError(w, http.StatusInternalServerError, fmt.Sprintf("create payment intent: %v", err))
		return
	}

	if err := h.repo.SetPaymentIntent(r.Context(), tx.ID, intent.ID); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"client_secret":  intent.ClientSecret,
		"payment_intent": intent.ID,
		"amount":         tx.TotalBuyerAmount,
		"currency":       tx.Currency,
	})
}

// Ship is called by the seller after they've packed the item to generate a Sendcloud label.
func (h *Handler) Ship(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	tx, err := h.repo.ByID(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, "transaction not found")
		return
	}
	if tx.SellerID != user.ID {
		writeError(w, http.StatusForbidden, "only the seller can create shipments")
		return
	}
	if tx.Status != "paid" && tx.Status != "processing" {
		writeError(w, http.StatusBadRequest, "transaction must be paid before shipping")
		return
	}

	var in struct {
		Name       string `json:"name"`
		Address    string `json:"address"`
		City       string `json:"city"`
		PostalCode string `json:"postal_code"`
		Country    string `json:"country"`
		Email      string `json:"email"`
		Weight     string `json:"weight"`
		ShipmentID int    `json:"shipment_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	if in.Weight == "" {
		in.Weight = "1.000"
	}

	parcel, err := h.sendcloud.CreateParcel(r.Context(), sendcloud.CreateParcelRequest{
		Name:         in.Name,
		Address:      in.Address,
		City:         in.City,
		PostalCode:   in.PostalCode,
		Country:      in.Country,
		Email:        in.Email,
		Weight:       in.Weight,
		ShipmentID:   in.ShipmentID,
		OrderNumber:  tx.ID.String(),
		RequestLabel: true,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, fmt.Sprintf("create parcel: %v", err))
		return
	}

	if err := h.repo.SetShipping(r.Context(), tx.ID, fmt.Sprintf("%d", parcel.ID),
		parcel.LabelURL, parcel.TrackingNumber, parcel.TrackingURL); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"tracking_number": parcel.TrackingNumber,
		"tracking_url":    parcel.TrackingURL,
		"label_url":       parcel.LabelURL,
	})
}

// shippingMethod is the unified shape returned to the frontend, regardless of carrier.
type shippingMethod struct {
	ID           string  `json:"id"`      // carrier-specific identifier (Swiss Post code or Sendcloud numeric ID as string)
	Carrier      string  `json:"carrier"` // "swiss_post" | sendcloud carrier name
	Name         string  `json:"name"`
	Description  string  `json:"description,omitempty"`
	PriceCHF     float64 `json:"price_chf"`
	DeliveryDays int     `json:"delivery_days,omitempty"`
}

// ShippingMethods returns available shipping options.
//   - CH → CH: Swiss Post Product API (cheapest, native integration).
//   - everything else: Sendcloud.
//
// Query: from, to (ISO country), from_zip, to_zip, weight (grams).
func (h *Handler) ShippingMethods(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	from := strings.ToUpper(q.Get("from"))
	to := strings.ToUpper(q.Get("to"))
	if from == "" {
		from = "CH"
	}
	if to == "" {
		to = "CH"
	}

	if from == "CH" && to == "CH" {
		fromZip := q.Get("from_zip")
		toZip := q.Get("to_zip")
		weight, _ := strconv.Atoi(q.Get("weight"))
		if weight <= 0 {
			weight = 1000
		}
		products, err := h.swisspost.GetProducts(r.Context(), swisspost.ProductQuery{
			FromZIP:     fromZip,
			ToZIP:       toZip,
			WeightGrams: weight,
			FromCountry: "CH",
			ToCountry:   "CH",
		})
		if err != nil {
			writeError(w, http.StatusBadGateway, fmt.Sprintf("swiss post: %v", err))
			return
		}
		methods := make([]shippingMethod, 0, len(products))
		for _, p := range products {
			methods = append(methods, shippingMethod{
				ID:           p.Code,
				Carrier:      "swiss_post",
				Name:         p.Name,
				Description:  p.Description,
				PriceCHF:     p.PriceCHF,
				DeliveryDays: p.DeliveryDays,
			})
		}
		writeJSON(w, http.StatusOK, map[string]any{"methods": methods, "carrier": "swiss_post"})
		return
	}

	scMethods, err := h.sendcloud.GetShippingMethods(r.Context(), from, to)
	if err != nil {
		writeError(w, http.StatusBadGateway, fmt.Sprintf("sendcloud: %v", err))
		return
	}
	methods := make([]shippingMethod, 0, len(scMethods))
	for _, m := range scMethods {
		methods = append(methods, shippingMethod{
			ID:       strconv.Itoa(m.ID),
			Carrier:  m.Carrier,
			Name:     m.Name,
			PriceCHF: m.Price,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"methods": methods, "carrier": "sendcloud"})
}

// StripeWebhook handles Stripe events. Reads raw body for signature verification.
func (h *Handler) StripeWebhook(w http.ResponseWriter, r *http.Request) {
	payload, err := io.ReadAll(r.Body)
	if err != nil {
		writeError(w, http.StatusBadRequest, "read body")
		return
	}
	sig := r.Header.Get("Stripe-Signature")
	event, err := h.stripe.ParseWebhookEvent(payload, sig, h.webhookSecret)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid signature")
		return
	}

	switch event.Type {
	case "payment_intent.succeeded":
		var intent struct {
			ID string `json:"id"`
		}
		_ = json.Unmarshal(event.Data.Raw, &intent)
		_ = h.repo.SetStatusByPaymentIntent(r.Context(), intent.ID, "paid")
	case "payment_intent.payment_failed":
		var intent struct {
			ID string `json:"id"`
		}
		_ = json.Unmarshal(event.Data.Raw, &intent)
		_ = h.repo.SetStatusByPaymentIntent(r.Context(), intent.ID, "cancelled")
	}

	w.WriteHeader(http.StatusOK)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
