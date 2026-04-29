package route

import (
	"net/http"

	"dift_backend_go/gateway-service/internal/handler"
)

func RegisterHTTPRoutes(mux *http.ServeMux, h *handler.RideHandler) {
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	mux.HandleFunc("/api/v1/rides/quote", h.Quote)
	mux.HandleFunc("/api/v1/rides/request", h.RequestRide)
	mux.HandleFunc("/api/v1/rides/coupons/", h.GetCoupons)
	mux.HandleFunc("/api/v1/rides/draft/summary", h.DraftSummary)
	mux.HandleFunc("/api/v1/rides/draft/", h.GetDraft)
	mux.HandleFunc("/api/v1/rides/confirm/", h.ConfirmRide)
	mux.HandleFunc("/api/v1/rides/cancel/", h.CancelRide)
}
