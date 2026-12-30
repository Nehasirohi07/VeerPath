package veteran

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"
)

// UserExistsChecker verifies whether a user_id exists before creating a veteran profile.
type UserExistsChecker func(ctx context.Context, userID string) bool

type Handler struct {
	repo       Repository
	userExists UserExistsChecker
}

func NewHandler(repo Repository) *Handler {
	return &Handler{repo: repo}
}

func (h *Handler) WithUserExistsChecker(fn UserExistsChecker) *Handler {
	h.userExists = fn
	return h
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /veterans", h.Create)
	mux.HandleFunc("GET /veterans/{id}", h.GetByID)
	mux.HandleFunc("PATCH /veterans/{id}/consent", h.UpdateConsent)
}

type createProfileRequest struct {
	ID             string        `json:"id"`
	UserID         string        `json:"user_id"`
	ServiceBranch  ServiceBranch `json:"service_branch"`
	TradeCode      string        `json:"trade_code"`
	YearsOfService int           `json:"years_of_service"`
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req createProfileRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid json payload")
		return
	}

	now := time.Now().UTC()
	profile := Profile{
		ID:             req.ID,
		UserID:         req.UserID,
		ServiceBranch:  req.ServiceBranch,
		TradeCode:      req.TradeCode,
		YearsOfService: req.YearsOfService,
		Consent: Consent{
			AIProcessingAllowed: false,
			UpdatedAt:           now,
		},
		CreatedAt: now,
		UpdatedAt: now,
	}

	if h.userExists != nil && !h.userExists(r.Context(), req.UserID) {
		writeError(w, http.StatusNotFound, "user not found")
		return
	}

	if err := h.repo.Create(r.Context(), profile); err != nil {
		switch {
		case errors.Is(err, ErrInvalidInput):
			writeError(w, http.StatusBadRequest, err.Error())
		case errors.Is(err, ErrAlreadyExist):
			writeError(w, http.StatusConflict, err.Error())
		default:
			writeError(w, http.StatusInternalServerError, "failed to create profile")
		}
		return
	}

	writeJSON(w, http.StatusCreated, profile)
}

func (h *Handler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		writeError(w, http.StatusBadRequest, "missing veteran id")
		return
	}

	profile, err := h.repo.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to fetch profile")
		return
	}

	writeJSON(w, http.StatusOK, profile)
}

type updateConsentRequest struct {
	AIProcessingAllowed bool `json:"ai_processing_allowed"`
}

func (h *Handler) UpdateConsent(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		writeError(w, http.StatusBadRequest, "missing veteran id")
		return
	}

	var req updateConsentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json payload")
		return
	}

	profile, err := h.repo.UpdateConsent(r.Context(), id, req.AIProcessingAllowed, time.Now().UTC())
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}

		writeError(w, http.StatusInternalServerError, "failed to update consent")
		return
	}

	writeJSON(w, http.StatusOK, profile)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
