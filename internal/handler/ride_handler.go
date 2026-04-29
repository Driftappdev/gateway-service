package handler

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"dift_backend_go/gateway-service/internal/dto"
	"dift_backend_go/gateway-service/internal/service"
)

type RideHandler struct {
	svc *service.RideGatewayService
}

func NewRideHandler(svc *service.RideGatewayService) *RideHandler { return &RideHandler{svc: svc} }

func (h *RideHandler) Quote(w http.ResponseWriter, r *http.Request) {
	var req dto.RideQuoteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	resp, err := h.svc.Quote(r.Context(), req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

func (h *RideHandler) RequestRide(w http.ResponseWriter, r *http.Request) {
	var req dto.RideRequestPayload
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	resp, err := h.svc.RequestRide(r.Context(), req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

func (h *RideHandler) ConfirmRide(w http.ResponseWriter, r *http.Request) {
	routeID := strings.TrimPrefix(r.URL.Path, "/api/v1/rides/confirm/")
	if routeID == "" {
		http.Error(w, "route_id required", http.StatusBadRequest)
		return
	}

	var req dto.RideConfirmPayload
	if r.Body != nil {
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil && err != io.EOF {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
	}

	resp, err := h.svc.ConfirmRide(r.Context(), routeID, req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

func (h *RideHandler) CancelRide(w http.ResponseWriter, r *http.Request) {
	orderID := strings.TrimPrefix(r.URL.Path, "/api/v1/rides/cancel/")
	if orderID == "" {
		http.Error(w, "order_id required", http.StatusBadRequest)
		return
	}

	var req dto.RideCancelPayload
	if r.Body != nil {
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil && err != io.EOF {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
	}

	resp, err := h.svc.CancelRide(r.Context(), orderID, req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

func (h *RideHandler) GetDraft(w http.ResponseWriter, r *http.Request) {
	orderID := strings.TrimPrefix(r.URL.Path, "/api/v1/rides/draft/")
	if orderID == "" {
		http.Error(w, "order_id required", http.StatusBadRequest)
		return
	}
	resp, err := h.svc.GetDraft(r.Context(), orderID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

func (h *RideHandler) GetCoupons(w http.ResponseWriter, r *http.Request) {
	userID := strings.TrimPrefix(r.URL.Path, "/api/v1/rides/coupons/")
	if userID == "" {
		http.Error(w, "user_id required", http.StatusBadRequest)
		return
	}
	resp, err := h.svc.GetCoupons(r.Context(), userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

func (h *RideHandler) DraftSummary(w http.ResponseWriter, r *http.Request) {
	var req dto.RideDraftSummaryPayload
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	resp, err := h.svc.DraftSummary(r.Context(), req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}
