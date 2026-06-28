package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"subscription-aggregator/internal/domain"
	"subscription-aggregator/internal/usecase"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

type Handler struct {
	uc  *usecase.SubscriptionUseCase
	log *slog.Logger
}

func NewHandler(uc *usecase.SubscriptionUseCase, log *slog.Logger) *Handler {
	return &Handler{uc: uc, log: log}
}

func (h *Handler) CreateSubscription(w http.ResponseWriter, r *http.Request) {
	h.log.Info("Request received: CreateSubscription")
	var sub domain.Subscription
	if err := json.NewDecoder(r.Body).Decode(&sub); err != nil {
		h.respondWithError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	if sub.ServiceName == "" || sub.Price <= 0 || sub.UserID == uuid.Nil || sub.StartDate.Time().IsZero() {
		h.respondWithError(w, http.StatusBadRequest, "Missing or invalid required fields")
		return
	}

	if err := h.uc.Create(&sub); err != nil {
		h.log.Error("Failed to create subscription", "error", err)
		h.respondWithError(w, http.StatusInternalServerError, "Internal server error")
		return
	}

	h.respondWithJSON(w, http.StatusCreated, sub)
}

func (h *Handler) GetSubscription(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := uuid.Parse(vars["id"])
	if err != nil {
		h.respondWithError(w, http.StatusBadRequest, "Invalid UUID format")
		return
	}

	sub, err := h.uc.Get(id)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			h.respondWithError(w, http.StatusNotFound, "Subscription not found")
			return
		}
		h.respondWithError(w, http.StatusInternalServerError, "Internal server error")
		return
	}

	h.respondWithJSON(w, http.StatusOK, sub)
}

func (h *Handler) UpdateSubscription(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := uuid.Parse(vars["id"])
	if err != nil {
		h.respondWithError(w, http.StatusBadRequest, "Invalid UUID format")
		return
	}

	var sub domain.Subscription
	if err := json.NewDecoder(r.Body).Decode(&sub); err != nil {
		h.respondWithError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}
	sub.ID = id

	if err := h.uc.Update(&sub); err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			h.respondWithError(w, http.StatusNotFound, "Subscription not found")
			return
		}
		h.respondWithError(w, http.StatusInternalServerError, "Internal server error")
		return
	}

	h.respondWithJSON(w, http.StatusOK, sub)
}

func (h *Handler) DeleteSubscription(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := uuid.Parse(vars["id"])
	if err != nil {
		h.respondWithError(w, http.StatusBadRequest, "Invalid UUID format")
		return
	}

	if err := h.uc.Delete(id); err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			h.respondWithError(w, http.StatusNotFound, "Subscription not found")
			return
		}
		h.respondWithError(w, http.StatusInternalServerError, "Internal server error")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) ListSubscriptions(w http.ResponseWriter, r *http.Request) {
	subs, err := h.uc.List()
	if err != nil {
		h.respondWithError(w, http.StatusInternalServerError, "Internal server error")
		return
	}
	h.respondWithJSON(w, http.StatusOK, subs)
}

func (h *Handler) GetTotalCost(w http.ResponseWriter, r *http.Request) {
	h.log.Info("Request received: GetTotalCost")
	q := r.URL.Query()

	startStr := q.Get("start")
	endStr := q.Get("end")

	if startStr == "" || endStr == "" {
		h.respondWithError(w, http.StatusBadRequest, "Both 'start' and 'end' query parameters (MM-YYYY) are required")
		return
	}

	startDate, err := time.Parse("01-2006", startStr)
	if err != nil {
		h.respondWithError(w, http.StatusBadRequest, "Invalid start date format. Use MM-YYYY")
		return
	}

	endDate, err := time.Parse("01-2006", endStr)
	if err != nil {
		h.respondWithError(w, http.StatusBadRequest, "Invalid end date format. Use MM-YYYY")
		return
	}

	filter := domain.Filter{
		StartDate: startDate,
		EndDate:   endDate,
	}

	if userIDStr := q.Get("user_id"); userIDStr != "" {
		uID, err := uuid.Parse(userIDStr)
		if err != nil {
			h.respondWithError(w, http.StatusBadRequest, "Invalid user_id format")
			return
		}
		filter.UserID = &uID
	}

	if svcName := q.Get("service_name"); svcName != "" {
		filter.ServiceName = &svcName
	}

	total, err := h.uc.GetTotalCost(filter)
	if err != nil {
		h.log.Error("Failed to calculate total cost", "error", err)
		h.respondWithError(w, http.StatusInternalServerError, "Internal server error")
		return
	}

	h.respondWithJSON(w, http.StatusOK, map[string]int{"total_cost": total})
}

func (h *Handler) respondWithError(w http.ResponseWriter, code int, message string) {
	h.respondWithJSON(w, code, map[string]string{"error": message})
}

func (h *Handler) respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(payload)
}
