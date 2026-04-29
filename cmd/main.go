package main

import (
	"fmt"
	"net/http"
	"time"

	"dift_backend_go/gateway-service/config"
	"dift_backend_go/gateway-service/internal/client"
	"dift_backend_go/gateway-service/internal/handler"
	"dift_backend_go/gateway-service/internal/pkg"
	"dift_backend_go/gateway-service/internal/route"
	"dift_backend_go/gateway-service/internal/service"
	"dift_backend_go/gateway-service/internal/servicecore"
)

func main() {
	cfg, err := config.Load("config/config.yaml")
	if err != nil {
		panic(err)
	}
	logger := pkg.NewJSONLogger(pkg.LevelInfo)
	health := servicecore.HealthController("gateway-service", "v1")
	logger.Info("service_bootstrap", pkg.LogField("service", health.Service), pkg.LogField("status", health.Status))

	routingClient, err := client.NewRoutingClient(cfg.Services.RoutingGRPC)
	if err != nil {
		panic(err)
	}
	defer routingClient.Close()
	pricingClient, err := client.NewPricingClient(cfg.Services.PricingGRPC)
	if err != nil {
		panic(err)
	}
	defer pricingClient.Close()
	riskClient, err := client.NewRiskClient(cfg.Services.RiskGRPC)
	if err != nil {
		panic(err)
	}
	defer riskClient.Close()
	travelClient := client.NewTravelHTTPClient(cfg.Services.TravelHTTP, cfg.RequestTimeout())
	orderClient := client.NewOrderHTTPClient(cfg.Services.OrderHTTP, cfg.RequestTimeout())

	svc := service.NewRideGatewayService(routingClient, pricingClient, riskClient, travelClient, orderClient)
	h := handler.NewRideHandler(svc)
	mux := http.NewServeMux()
	route.RegisterHTTPRoutes(mux, h)

	httpSrv := &http.Server{Addr: fmt.Sprintf(":%d", cfg.Server.HTTPPort), Handler: mux, ReadTimeout: time.Duration(cfg.Server.ReadTimeoutSec) * time.Second, WriteTimeout: time.Duration(cfg.Server.WriteTimeoutSec) * time.Second}
	logger.Info("gateway started", pkg.LogField("port", cfg.Server.HTTPPort))
	if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		panic(err)
	}
}
