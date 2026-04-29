package service

import (
	"context"
	"strings"

	"dift_backend_go/gateway-service/internal/client"
	"dift_backend_go/gateway-service/internal/dto"
	riskpb "dift_backend_go/risk-scoring-service/proto/pb"
)

type RideGatewayService struct {
	routing *client.RoutingClient
	pricing *client.PricingClient
	risk    *client.RiskClient
	travel  *client.TravelHTTPClient
	order   *client.OrderHTTPClient
}

func NewRideGatewayService(
	routing *client.RoutingClient,
	pricing *client.PricingClient,
	risk *client.RiskClient,
	travel *client.TravelHTTPClient,
	order *client.OrderHTTPClient,
) *RideGatewayService {
	return &RideGatewayService{
		routing: routing,
		pricing: pricing,
		risk:    risk,
		travel:  travel,
		order:   order,
	}
}

func (s *RideGatewayService) Quote(ctx context.Context, in dto.RideQuoteRequest) (*dto.RideQuoteResponse, error) {
	route, err := s.routing.Calculate(ctx, in.OriginLat, in.OriginLng, in.DestLat, in.DestLng)
	if err != nil {
		return nil, err
	}
	riskResp, err := s.risk.Score(ctx, &riskpb.RiskScoreRequest{
		VehicleType:      in.VehicleType,
		AreaCode:         in.AreaCode,
		TrafficIndex:     in.TrafficIndex,
		WeatherCondition: in.WeatherCondition,
		RainIntensity:    in.RainIntensity,
		RiderRating:      in.RiderRating,
		NightTrip:        in.NightTrip,
		SpecialEvent:     in.SpecialEvent,
	})
	if err != nil {
		return nil, err
	}
	fare, err := s.pricing.Calculate(ctx, in.VehicleType, route.GetDistanceKm(), route.GetDurationMin(), in.AreaCode)
	if err != nil {
		return nil, err
	}
	return &dto.RideQuoteResponse{
		DistanceKm:  route.GetDistanceKm(),
		DurationMin: route.GetDurationMin(),
		Notes:       route.GetNotes(),
		RiskScore:   riskResp.GetRiskScore(),
		RiskLevel:   riskResp.GetRiskLevel(),
		FareTotal:   fare.GetTotalFare(),
		VehicleType: fare.GetVehicleType(),
	}, nil
}

func (s *RideGatewayService) RequestRide(ctx context.Context, req dto.RideRequestPayload) (map[string]any, error) {
	return s.travel.CreateTravel(ctx, req)
}

func (s *RideGatewayService) GetDraft(ctx context.Context, orderID string) (map[string]any, error) {
	return s.order.GetDraft(ctx, orderID)
}

func (s *RideGatewayService) GetCoupons(ctx context.Context, userID string) (map[string]any, error) {
	return s.order.GetCoupons(ctx, userID)
}

func (s *RideGatewayService) DraftSummary(ctx context.Context, req dto.RideDraftSummaryPayload) (map[string]any, error) {
	return s.order.DraftSummary(ctx, req)
}

func (s *RideGatewayService) ConfirmRide(ctx context.Context, routeID string, req dto.RideConfirmPayload) (map[string]any, error) {
	if req.PaymentMethod == "" {
		req.PaymentMethod = "cash"
	}

	resp, err := s.order.ConfirmOrder(ctx, map[string]any{
		"order_id":       routeID,
		"coupon_code":    req.CouponCode,
		"payment_method": req.PaymentMethod,
	})
	if err == nil {
		return resp, nil
	}

	// Backward compatibility: in case draft order doesn't exist yet, force old travel-confirm
	// once and retry order-confirm.
	if strings.Contains(err.Error(), "status=404") || strings.Contains(err.Error(), "order not found") {
		if travelErr := s.travel.ConfirmTravel(ctx, routeID); travelErr != nil {
			return nil, err
		}
		return s.order.ConfirmOrder(ctx, map[string]any{
			"order_id":       routeID,
			"coupon_code":    req.CouponCode,
			"payment_method": req.PaymentMethod,
		})
	}

	return nil, err
}

func (s *RideGatewayService) CancelRide(ctx context.Context, orderID string, req dto.RideCancelPayload) (map[string]any, error) {
	if req.UserID == "" {
		req.UserID = "ui-user-001"
	}
	return s.order.CancelOrder(ctx, map[string]any{
		"order_id": orderID,
		"user_id":  req.UserID,
		"reason":   req.Reason,
	})
}
