package items

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"troedelmarkt/backend/internal/auth"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())
	var in struct {
		Title              string  `json:"title"`
		Description        string  `json:"description"`
		Category           string  `json:"category"`
		Subcategory        string  `json:"subcategory"`
		Condition          string  `json:"condition"`
		AskingPrice        float64 `json:"asking_price"`
		MinAcceptablePrice float64 `json:"min_acceptable_price"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	// Allow photo-first flow: auto-fill placeholders, user updates via PUT later
	if in.Title == "" {
		in.Title = "Draft listing"
	}
	if in.Category == "" {
		in.Category = "Other"
	}
	if in.Condition == "" {
		in.Condition = "good"
	}
	if in.AskingPrice <= 0 {
		in.AskingPrice = 0.01
	}
	if in.MinAcceptablePrice < 0 {
		in.MinAcceptablePrice = 0
	}
	item, err := h.svc.Create(r.Context(), CreateItemInput{
		SellerID:           user.ID,
		Title:              in.Title,
		Description:        in.Description,
		Category:           in.Category,
		Subcategory:        in.Subcategory,
		Condition:          in.Condition,
		AskingPrice:        in.AskingPrice,
		MinAcceptablePrice: in.MinAcceptablePrice,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (h *Handler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	lang := r.URL.Query().Get("lang")
	item, err := h.svc.repo.ByID(r.Context(), id, lang)
	if err != nil {
		writeError(w, http.StatusNotFound, "item not found")
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (h *Handler) ListMine(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())
	items, err := h.svc.repo.BySeller(r.Context(), user.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h *Handler) UploadImage(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}

	if err := r.ParseMultipartForm(20 << 20); err != nil {
		writeError(w, http.StatusBadRequest, "file too large (max 20MB)")
		return
	}
	file, header, err := r.FormFile("image")
	if err != nil {
		writeError(w, http.StatusBadRequest, "image field required")
		return
	}
	defer file.Close()

	img, err := h.svc.AddImage(r.Context(), id, user.ID, file, header.Filename)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, img)
}

func (h *Handler) Analyze(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	sugs, err := h.svc.AnalyzeItem(r.Context(), id, user.ID, user.PreferredLang)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, sugs)
}

func (h *Handler) Refine(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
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
	sugs, err := h.svc.RefineItem(r.Context(), id, user.ID, user.PreferredLang, in.Message)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, sugs)
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}

	var in struct {
		Title              string  `json:"title"`
		Description        string  `json:"description"`
		Category           string  `json:"category"`
		Subcategory        string  `json:"subcategory"`
		Condition          string  `json:"condition"`
		AskingPrice        float64 `json:"asking_price"`
		MinAcceptablePrice float64 `json:"min_acceptable_price"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}

	if in.AskingPrice < 0 {
		writeError(w, http.StatusBadRequest, "asking_price must be non-negative")
		return
	}

	err = h.svc.Update(r.Context(), id, user.ID, CreateItemInput{
		SellerID:           uuid.Nil,
		Title:              in.Title,
		Description:        in.Description,
		Category:           in.Category,
		Subcategory:        in.Subcategory,
		Condition:          in.Condition,
		AskingPrice:        in.AskingPrice,
		MinAcceptablePrice: in.MinAcceptablePrice,
	})
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "updated"})
}

func (h *Handler) Cancel(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	if err := h.svc.Cancel(r.Context(), id, user.ID); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) Publish(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	if err := h.svc.Publish(r.Context(), id, user.ID); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) GetAgentConfig(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	item, err := h.svc.repo.ByID(r.Context(), id, "")
	if err != nil || item.SellerID != user.ID {
		writeError(w, http.StatusNotFound, "item not found")
		return
	}
	cfg, err := h.svc.repo.GetAgentConfig(r.Context(), id)
	if err != nil {
		writeJSON(w, http.StatusOK, SellerAgentConfig{MaxNegotiationRounds: 5, Strategy: "balanced"})
		return
	}
	writeJSON(w, http.StatusOK, cfg)
}

func (h *Handler) UpdateAgentConfig(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	var cfg SellerAgentConfig
	if err := json.NewDecoder(r.Body).Decode(&cfg); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	if err := h.svc.ConfigureAgent(r.Context(), id, user.ID, cfg); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) Search(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	offset, _ := strconv.Atoi(q.Get("offset"))
	minPrice, _ := strconv.ParseFloat(q.Get("min_price"), 64)
	maxPrice, _ := strconv.ParseFloat(q.Get("max_price"), 64)

	lang := q.Get("lang")
	if lang == "" {
		lang = "en"
	}

	items, err := h.svc.repo.Search(r.Context(), SearchFilters{
		Query:     q.Get("q"),
		Category:  q.Get("category"),
		Condition: q.Get("condition"),
		MinPrice:  minPrice,
		MaxPrice:  maxPrice,
		Lang:      lang,
		Limit:     limit,
		Offset:    offset,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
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
