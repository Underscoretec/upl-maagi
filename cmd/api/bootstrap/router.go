package bootstrap

import (
	"log"
	"net/http"

	"maagi/internal/shared/config"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"
)

// SetupRouter creates and configures the Gin router
func SetupRouter(cfg *config.Config) *gin.Engine {
	if cfg.Server.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.Default()

	// Trust only loopback and private networks (Docker/Tailscale).
	// Suppresses Gin's "trusted all proxies" warning.
	router.SetTrustedProxies([]string{"127.0.0.1", "::1", "10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "100.64.0.0/10"})

	return router
}

// SetupHTTPTracing wires otelgin onto the router. Must be called AFTER
// Application.InitializeTelemetry — otelgin captures the global tracer
// provider at middleware-creation time, so wiring it before the provider
// is set leaves a no-op tracer baked in. The middleware filters out the
// /health and /metrics paths so the dashboard isn't drowned in infra spans.
func SetupHTTPTracing(router *gin.Engine, cfg *config.Config) {
	if !cfg.OpenTelemetry.Enabled {
		return
	}
	log.Printf("otelgin HTTP tracing wired (service=%s)", cfg.OpenTelemetry.ServiceName)
	router.Use(otelgin.Middleware(cfg.OpenTelemetry.ServiceName,
		otelgin.WithFilter(func(req *http.Request) bool {
			p := req.URL.Path
			return p != "/metrics" && p != "/health" && p != "/health/live" && p != "/health/ready"
		}),
	))
}

// SetupMiddleware configures CORS and other middleware
func SetupMiddleware(router *gin.Engine, cfg *config.Config) {
	allowedOrigins := cfg.GetAllowedOrigins()
	originSet := make(map[string]bool, len(allowedOrigins))
	for _, o := range allowedOrigins {
		originSet[o] = true
	}

	router.Use(func(c *gin.Context) {
		origin := c.Request.Header.Get("Origin")

		originAllowed := originSet[origin]

		if originAllowed {
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Authorization, Accept, X-Requested-With")
			c.Header("Access-Control-Allow-Credentials", "true")
			c.Header("Access-Control-Max-Age", "86400") // 24 hours
		}

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	log.Printf("✅ CORS middleware configured (frontend: %s)", cfg.GetFrontendURL())
}

// SetupSwagger configures Swagger documentation endpoints
func SetupSwagger(router *gin.Engine, cfg *config.Config) {
	if cfg.Server.Env != "production" {
		// Swagger endpoints
		router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
		router.GET("/docs/swagger.json", ginSwagger.WrapHandler(swaggerFiles.Handler))
		router.GET("/api-ui", ginSwagger.WrapHandler(swaggerFiles.Handler))
		router.GET("/api-docs", ginSwagger.WrapHandler(swaggerFiles.Handler))

		// Test route
		router.GET("/test", func(c *gin.Context) {
			c.Data(200, "text/html; charset=utf-8", []byte(`<!DOCTYPE html>
<html>
<head><title>MAAGI API Test</title></head>
<body>
<h1>MAAGI API is running!</h1>
<p>Auth API: <a href="/api/v1/auth/health">/api/v1/auth/health</a></p>
<p>Property API: <a href="/api/v1/properties">/api/v1/properties</a></p>
<p>Owner API: <a href="/api/v1/owners">/api/v1/owners</a></p>
<p>Financial API: <a href="/api/v1/financial/payments">/api/v1/financial/payments</a></p>
<p>Rental API: <a href="/api/v1/rental/leases">/api/v1/rental/leases</a></p>
</body>
</html>`))
		})

		log.Printf("🧪 Test route: http://%s/test", cfg.GetServerAddress())
		log.Printf("📚 Swagger UI available at: http://%s/swagger/index.html", cfg.GetServerAddress())
	}
}
