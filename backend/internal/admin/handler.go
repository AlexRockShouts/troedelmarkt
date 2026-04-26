package admin

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"troedelmarkt/backend/internal/auth"
)

type Handler struct {
	repo *Repository
}

func NewHandler(repo *Repository) *Handler {
	return &Handler{repo: repo}
}

func (h *Handler) Dashboard(w http.ResponseWriter, r *http.Request) {
	stats, err := h.repo.Dashboard(r.Context())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "failed to load dashboard")
		return
	}
	writeJSON(w, http.StatusOK, stats)
}

func (h *Handler) ListTransactions(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	limit, offset := pagination(r)

	rows, err := h.repo.Transactions(r.Context(), status, limit, offset)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "failed to load transactions")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"transactions": rows, "limit": limit, "offset": offset})
}

func (h *Handler) ResolveTransaction(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, http.StatusBadRequest, "invalid transaction id")
		return
	}

	var body struct {
		Status string `json:"status"`
		Note   string `json:"note"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid request body")
		return
	}

	allowed := map[string]bool{"completed": true, "refunded": true, "cancelled": true}
	if !allowed[body.Status] {
		writeErr(w, http.StatusBadRequest, "status must be completed, refunded, or cancelled")
		return
	}

	admin, _ := auth.UserFromContext(r.Context())
	if err := h.repo.ResolveTransaction(r.Context(), id, body.Status, body.Note, admin.ID); err != nil {
		writeErr(w, http.StatusInternalServerError, "failed to resolve transaction")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) ListUsers(w http.ResponseWriter, r *http.Request) {
	search := r.URL.Query().Get("search")
	limit, offset := pagination(r)

	rows, err := h.repo.Users(r.Context(), search, limit, offset)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "failed to load users")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"users": rows, "limit": limit, "offset": offset})
}

func (h *Handler) DeactivateUser(w http.ResponseWriter, r *http.Request) {
	userID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, http.StatusBadRequest, "invalid user id")
		return
	}
	admin, _ := auth.UserFromContext(r.Context())
	if admin.ID == userID {
		writeErr(w, http.StatusBadRequest, "cannot deactivate your own account")
		return
	}
	if err := h.repo.DeactivateUser(r.Context(), userID, admin.ID); err != nil {
		writeErr(w, http.StatusInternalServerError, "failed to deactivate user")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) AuditLog(w http.ResponseWriter, r *http.Request) {
	entityType := r.URL.Query().Get("entity_type")
	limit, offset := pagination(r)

	entries, err := h.repo.AuditLog(r.Context(), entityType, limit, offset)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "failed to load audit log")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"entries": entries, "limit": limit, "offset": offset})
}

func pagination(r *http.Request) (limit, offset int) {
	limit = 20
	if l, err := strconv.Atoi(r.URL.Query().Get("limit")); err == nil && l > 0 && l <= 100 {
		limit = l
	}
	if p, err := strconv.Atoi(r.URL.Query().Get("page")); err == nil && p > 1 {
		offset = (p - 1) * limit
	}
	return
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
