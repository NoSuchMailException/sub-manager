package handler

import (
	"encoding/json"
	"errors"
	"example/sub-manager/internal/apperrors"
	"example/sub-manager/internal/service"
	"example/sub-manager/internal/transport/http/dto"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"
)

type SubscriptionHandler struct {
	svc service.SubscriptionService
}

func NewSubscriptionHandler(svc service.SubscriptionService) *SubscriptionHandler {
	return &SubscriptionHandler{svc: svc}
}

func (h *SubscriptionHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateSubscriptionRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	if req.ServiceName == "" || req.Price <= 0 || req.UserID == "" || req.StartDate == "" {
		http.Error(w, "missing required fields", http.StatusBadRequest)
		return
	}

	userID, err := uuid.Parse(req.UserID)
	if err != nil {
		http.Error(w, "invalid user_id", http.StatusBadRequest)
		return
	}

	start, err := time.Parse("01-2006", req.StartDate)
	if err != nil {
		http.Error(w, "invalid start_date format, expected MM-YYYY", http.StatusBadRequest)
		return
	}

	var end *time.Time
	if req.EndDate != "" {
		t, err := time.Parse("01-2006", req.EndDate)
		if err != nil {
			http.Error(w, "invalid end_date format, expected MM-YYYY", http.StatusBadRequest)
			return
		}
		end = &t
	}

	sub, err := h.svc.Create(r.Context(), service.CreateInput{
		ServiceName: req.ServiceName,
		Price:       req.Price,
		UserID:      userID,
		StartDate:   start,
		EndDate:     end,
	})
	if err != nil {

		slog.Error("failed to create subscription due to internal error",
			"user_id", req.UserID,
			"service_name", req.ServiceName,
			"error", err,
		)

		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	resp := dto.SubscriptionResponse{
		ID:          sub.ID.String(),
		ServiceName: sub.ServiceName,
		Price:       sub.Price,
		UserID:      sub.UserID.String(),
		StartDate:   sub.StartDate.Format("01-2006"),
	}
	if sub.EndDate != nil {
		end := sub.EndDate.Format("01-2006")
		resp.EndDate = &end
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(resp)
}

func (h *SubscriptionHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	subID, err := uuid.Parse(id)
	if err != nil {
		http.Error(w, "invalid id format", http.StatusBadRequest)
		return
	}

	sub, err := h.svc.Get(r.Context(), subID)
	if err != nil {
		if errors.Is(err, apperrors.ErrSubscriptionNotFound) {
			http.Error(w, "subscription not found", http.StatusNotFound)
			return
		}

		slog.Error("failed to fetch subscription due to system error",
			"subscription_id", subID,
			"error", err,
		)

		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	resp := dto.SubscriptionResponse{
		ID:          sub.ID.String(),
		ServiceName: sub.ServiceName,
		Price:       sub.Price,
		UserID:      sub.UserID.String(),
		StartDate:   sub.StartDate.Format("01-2006"),
	}
	if sub.EndDate != nil {
		end := sub.EndDate.Format("01-2006")
		resp.EndDate = &end
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(resp)
}

func (h *SubscriptionHandler) Update(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "missing id", http.StatusBadRequest)
		return
	}

	subID, err := uuid.Parse(id)
	if err != nil {
		http.Error(w, "invalid id format", http.StatusBadRequest)
		return
	}

	var req dto.UpdateSubscriptionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	if req.ServiceName != nil && *req.ServiceName == "" {
		http.Error(w, "service_name cannot be empty", http.StatusBadRequest)
		return
	}

	if req.Price != nil && *req.Price <= 0 {
		http.Error(w, "price must be greater than zero", http.StatusBadRequest)
		return
	}

	var start *time.Time
	if req.StartDate != nil {
		d, err := time.Parse("01-2006", *req.StartDate)
		if err != nil {
			http.Error(w, "invalid start_date format, expected MM-YYYY", http.StatusBadRequest)
			return
		}
		start = &d
	}

	var end *time.Time
	if req.EndDate != nil {
		if *req.EndDate == "" {
			end = &time.Time{}
		} else {
			d, err := time.Parse("01-2006", *req.EndDate)
			if err != nil {
				http.Error(w, "invalid end_date format, expected MM-YYYY", http.StatusBadRequest)
				return
			}
			end = &d
		}
	}

	sub, err := h.svc.Update(r.Context(), subID, service.UpdateInput{
		ServiceName: req.ServiceName,
		Price:       req.Price,
		StartDate:   start,
		EndDate:     end,
	})
	if err != nil {
		if errors.Is(err, apperrors.ErrSubscriptionNotFound) {
			http.Error(w, "subscription not found", http.StatusNotFound)
			return
		}

		slog.Error("failed to update subscription due to system error",
			"subscription_id", subID,
			"error", err,
		)

		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	resp := dto.SubscriptionResponse{
		ID:          sub.ID.String(),
		ServiceName: sub.ServiceName,
		Price:       sub.Price,
		UserID:      sub.UserID.String(),
		StartDate:   sub.StartDate.Format("01-2006"),
	}
	if sub.EndDate != nil {
		end := sub.EndDate.Format("01-2006")
		resp.EndDate = &end
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(resp)
}

func (h *SubscriptionHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "missing id", http.StatusBadRequest)
		return
	}

	subID, err := uuid.Parse(id)
	if err != nil {
		http.Error(w, "invalid id format", http.StatusBadRequest)
		return
	}

	if err := h.svc.Delete(r.Context(), subID); err != nil {
		if errors.Is(err, apperrors.ErrSubscriptionNotFound) {
			http.Error(w, "subscription not found", http.StatusNotFound)
			return
		}

		slog.Error("failed to delete subscription due to system error",
			"subscription_id", subID,
			"error", err,
		)

		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *SubscriptionHandler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	userIDReq := q.Get("user_id")
	serviceNameReq := q.Get("service_name")
	limit := 10
	offset := 0

	var userID *uuid.UUID
	if userIDReq != "" {
		uid, err := uuid.Parse(userIDReq)
		if err != nil {
			http.Error(w, "invalid user_id format", http.StatusBadRequest)
			return
		}
		userID = &uid
	}

	var serviceName *string
	if serviceNameReq != "" {
		serviceName = &serviceNameReq
	}

	if limitReq := q.Get("limit"); limitReq != "" {
		l, err := strconv.Atoi(limitReq)
		if err == nil && l > 0 {
			limit = l
		}
	}

	if offsetReq := q.Get("offset"); offsetReq != "" {
		o, err := strconv.Atoi(offsetReq)
		if err == nil && o > 0 {
			offset = o
		}
	}

	subs, err := h.svc.List(r.Context(), service.ListFilter{
		UserID:      userID,
		ServiceName: serviceName,
		Limit:       limit,
		Offset:      offset,
	})
	if err != nil {

		slog.Error("failed to fetch subscription due to system error",
			"user_id", userID,
			"service_name", serviceName,
			"error", err,
		)

		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	resp := make([]dto.SubscriptionResponse, len(subs))
	for i, sub := range subs {
		resp[i] = dto.SubscriptionResponse{
			ID:          sub.ID.String(),
			ServiceName: sub.ServiceName,
			Price:       sub.Price,
			UserID:      sub.UserID.String(),
			StartDate:   sub.StartDate.Format("01-2006"),
		}
		if sub.EndDate != nil {
			end := sub.EndDate.Format("01-2006")
			resp[i].EndDate = &end
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(resp)
}

func (h *SubscriptionHandler) Summary(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	fromReq := q.Get("from")
	toReq := q.Get("to")
	userIDReq := q.Get("user_id")
	serviceNameReq := q.Get("service_name")

	if fromReq == "" || toReq == "" {
		http.Error(w, "missing from/to parameters", http.StatusBadRequest)
		return
	}

	from, err := time.Parse("01-2006", fromReq)
	if err != nil {
		http.Error(w, "invalid from format, expected MM-YYYY", http.StatusBadRequest)
		return
	}

	to, err := time.Parse("01-2006", toReq)
	if err != nil {
		http.Error(w, "invalid to format, expected MM-YYYY", http.StatusBadRequest)
		return
	}

	var userID *uuid.UUID
	if userIDReq != "" {
		uid, err := uuid.Parse(userIDReq)
		if err != nil {
			http.Error(w, "invalid user_id format", http.StatusBadRequest)
			return
		}
		userID = &uid
	}

	var serviceName *string
	if serviceNameReq != "" {
		serviceName = &serviceNameReq
	}

	total, err := h.svc.Summary(r.Context(), service.SummaryFilter{
		From:        from,
		To:          to,
		UserID:      userID,
		ServiceName: serviceName,
	})
	if err != nil {

		slog.Error("failed to calculate summary due to system error",
			"from", from,
			"to", to,
			"user_id", userID,
			"service_name", serviceName,
			"error", err,
		)

		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	resp := map[string]int{"total": total}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(resp)
}
