package main

import (
	"context"
	"dift_backend_auth_go/gateway-service/internal/servicecore"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"dift_backend_auth_go/gateway-service/config"
	adapterhttp "dift_backend_auth_go/gateway-service/internal/adapter/http"
	httpinfra "dift_backend_auth_go/gateway-service/internal/integration/http"
	"dift_backend_auth_go/gateway-service/route"

	wrapper "dift_backend_auth_go/gateway-service/internal/wrapper"
	"github.com/gin-gonic/gin"
)

func main() {
	_ = sc.NewEngineUnifiedBundle(sc.LoadEngineUnifiedConfigFromEnv("gateway-service"))
	cfg, err := config.Load("config/config.yaml")
	if err != nil {
		log.Fatalf("load config failed: %v", err)
	}

	r := gin.New()
	r.Use(
		adapterhttp.RequestIDMiddleware(),
		adapterhttp.RecoveryMiddleware(),
		adapterhttp.SecurityHeadersMiddleware(),
		adapterhttp.BodyLimitMiddleware(2<<20),
		adapterhttp.IdempotencyMiddleware(10*time.Minute),
		adapterhttp.AuditMiddleware(),
		adapterhttp.RateLimitMiddleware(),
		adapterhttp.AccessLogMiddleware(),
	)
	r.GET("/metrics", gin.WrapF(wrapper.MetricsHandler()))

	route.RegisterRoutes(r, route.Downstream{
		AuthURL:     cfg.Services.AuthURL,
		UserURL:     chooseURL(cfg.Services.IAMCoreURL, cfg.Services.UserURL),
		RoleURL:     chooseURL(cfg.Services.IAMCoreURL, cfg.Services.RoleURL),
		UserRoleURL: chooseURL(cfg.Services.IAMCoreURL, cfg.Services.UserRoleURL),
		ProfileURL:  chooseURL(cfg.Services.IAMCoreURL, cfg.Services.ProfileURL),
	})

	srv := httpinfra.NewServer(
		fmt.Sprintf(":%d", cfg.Server.Port),
		r,
		time.Duration(cfg.Server.ReadTimeoutSec)*time.Second,
		time.Duration(cfg.Server.WriteTimeoutSec)*time.Second,
		time.Duration(cfg.Server.IdleTimeoutSec)*time.Second,
	)

	go func() {
		log.Printf("gateway-service started on :%d", cfg.Server.Port)
		if err := srv.Start(); err != nil {
			log.Printf("gateway stopped: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(cfg.Server.ShutdownSec)*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
}

func chooseURL(preferred, fallback string) string {
	if preferred != "" {
		return preferred
	}
	return fallback
}
