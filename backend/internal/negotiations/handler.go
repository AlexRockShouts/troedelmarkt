package negotiations

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"troedelmarkt/backend/internal/agents"
	"troedelmarkt/backend/internal/auth"
)

type Handler struct {
	repo     *Repository
	agentSvc *agents.Service
}

func NewHandler(repo *Repository, agentSvc *agents.Service) *Handler {
	return &Handler{repo: repo, agentSvc: agentSvc}
}

func (h *Handler) ListMine(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())
	negs, err := h.repo.ByUser(r.Context(), user.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"negotiations": negs})
}

func (h *Handler) GetByID(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	n, err := h.repo.ByID(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, "negotiation not found")
		return
	}
	if n.BuyerID != user.ID && n.SellerID != user.ID {
		writeError(w, http.StatusForbidden, "not a party to this negotiation")
		return
	}
	writeJSON(w, http.StatusOK, n)
}

func (h *Handler) Respond(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	var in struct {
		Action  string  `json:"action"`
		Price   float64 `json:"price,omitempty"`
		Message string  `json:"message"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	if in.Action != "accept" && in.Action != "reject" && in.Action != "counter" {
		writeError(w, http.StatusBadRequest, "action must be accept, reject, or counter")
		return
	}
	if err := h.agentSvc.HandleHumanResponse(r.Context(), id, user.ID, in.Action, in.Price, in.Message); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) ListPreferences(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())
	prefs, err := h.repo.PreferencesByUser(r.Context(), user.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"preferences": prefs})
}

func (h *Handler) CreatePreference(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())
	var p BuyerPreference
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	p.BuyerID = user.ID
	if p.MaxNegotiationRounds <= 0 {
		p.MaxNegotiationRounds = 5
	}
	id, err := h.repo.CreatePreference(r.Context(), p)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Notify user that their agent is watching
	catSummary := "all categories"
	if len(p.Categories) > 0 {
		catSummary = strings.Join(p.Categories, ", ")
	}
	kwSummary := ""
	if len(p.Keywords) > 0 {
		kwSummary = fmt.Sprintf(" (keywords: %s)", strings.Join(p.Keywords, ", "))
	}
	_ = h.repo.CreateNotification(r.Context(), user.ID, "agent_started",
		"Buying agent activated",
		fmt.Sprintf("Your AI agent is now watching for %s%s. It will automatically negotiate on your behalf when matching items are listed.", catSummary, kwSummary),
		map[string]any{"preference_id": id.String()})

	// Search existing items for matches
	go func() {
		maxPrice := 0.0
		if p.MaxPrice != nil {
			maxPrice = *p.MaxPrice
		}
		_ = h.agentSvc.OnPreferenceCreated(context.Background(), id, user.ID, p.Categories, p.Keywords, maxPrice, p.AutoNegotiate, p.MaxNegotiationRounds)
	}()

	writeJSON(w, http.StatusCreated, map[string]any{"id": id})
}

func (h *Handler) UpdatePreference(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	var p BuyerPreference
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	if err := h.repo.UpdatePreference(r.Context(), id, user.ID, p); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) DeletePreference(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	if err := h.repo.DeletePreference(r.Context(), id, user.ID); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) RefinePreferences(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())
	var in struct {
		Message string `json:"message"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	if in.Message == "" {
		writeError(w, http.StatusBadRequest, "message is required")
		return
	}

	result, err := h.agentSvc.RefineBuyIntent(r.Context(), user.ID, in.Message)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, result)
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
