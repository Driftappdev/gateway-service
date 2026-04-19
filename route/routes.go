package route

import (
	adapterhttp "dift_backend_auth_go/gateway-service/internal/adapter/http"

	"github.com/gin-gonic/gin"
)

type Downstream struct {
	AuthURL     string
	UserURL     string
	RoleURL     string
	UserRoleURL string
	ProfileURL  string
}

func RegisterRoutes(r *gin.Engine, d Downstream) {
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "service": "gateway-service"})
	})
	r.GET("/ready", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ready"})
	})

	public := r.Group("/")
	{
		public.Any("/api/v1/auth/*any", adapterhttp.ReverseProxy(d.AuthURL))
		public.Any("/api/v1/me", adapterhttp.ReverseProxy(d.AuthURL))
	}

	protected := r.Group("/")
	protected.Use(adapterhttp.AuthnMiddleware(d.AuthURL))
	{
		protected.Any("/api/v1/users/*any", adapterhttp.ReverseProxy(d.UserURL))
	}

	adminRole := r.Group("/")
	adminRole.Use(
		adapterhttp.AuthnMiddleware(d.AuthURL),
		adapterhttp.RequirePermission(d.UserRoleURL, "role.manage"),
	)
	{
		adminRole.Any("/api/v1/roles/*any", adapterhttp.ReverseProxy(d.RoleURL))
	}

	adminUserRole := r.Group("/")
	adminUserRole.Use(
		adapterhttp.AuthnMiddleware(d.AuthURL),
		adapterhttp.RequirePermission(d.UserRoleURL, "userrole.manage"),
	)
	{
		adminUserRole.Any("/api/v1/userroles/*any", adapterhttp.ReverseProxy(d.UserRoleURL))
	}

	profileOwnerOrAdmin := r.Group("/")
	profileOwnerOrAdmin.Use(
		adapterhttp.AuthnMiddleware(d.AuthURL),
		adapterhttp.RequireOwnerOrPermission(d.UserRoleURL, "profile.admin.write", adapterhttp.OwnerFromWildcardParam("any")),
	)
	{
		profileOwnerOrAdmin.Any("/api/v1/profiles/*any", adapterhttp.ReverseProxyWithRewrite(d.ProfileURL, "/api/v1/profiles", "/api/users"))
	}

	profileAdmin := r.Group("/")
	profileAdmin.Use(
		adapterhttp.AuthnMiddleware(d.AuthURL),
		adapterhttp.RequirePermission(d.UserRoleURL, "profile.admin.write"),
	)
	{
		profileAdmin.Any("/api/v1/admin/profiles/*any", adapterhttp.ReverseProxyWithRewrite(d.ProfileURL, "/api/v1/admin/profiles", "/api/admin/users"))
	}
}
