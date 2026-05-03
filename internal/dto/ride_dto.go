package dto

type RideQuoteRequest struct {
	OriginLat        float64 `json:"origin_lat"`
	OriginLng        float64 `json:"origin_lng"`
	DestLat          float64 `json:"dest_lat"`
	DestLng          float64 `json:"dest_lng"`
	VehicleType      string  `json:"vehicle_type"`
	AreaCode         string  `json:"area_code"`
	TrafficIndex     float64 `json:"traffic_index"`
	WeatherCondition string  `json:"weather_condition"`
	RainIntensity    float64 `json:"rain_intensity"`
	RiderRating      float64 `json:"rider_rating"`
	NightTrip        bool    `json:"night_trip"`
	SpecialEvent     bool    `json:"special_event"`
}

type RideQuoteResponse struct {
	DistanceKm  float64 `json:"distance_km"`
	DurationMin float64 `json:"duration_min"`
	Notes       string  `json:"notes"`
	RiskScore   float64 `json:"risk_score"`
	RiskLevel   string  `json:"risk_level"`
	FareTotal   float64 `json:"fare_total"`
	VehicleType string  `json:"vehicle_type"`
}

type RideRequestPayload struct {
	UserID      string `json:"user_id"`
	Origin      string `json:"origin"`
	Destination string `json:"destination"`
	CarType     string `json:"carType"`
}

type RideDraftSummaryPayload struct {
	OrderID       string `json:"order_id"`
	CouponCode    string `json:"coupon_code"`
	PaymentMethod string `json:"payment_method"`
}

type RideConfirmPayload struct {
	CouponCode    string `json:"coupon_code"`
	PaymentMethod string `json:"payment_method"`
}

type RideCancelPayload struct {
	UserID string `json:"user_id"`
	Reason string `json:"reason"`
}
