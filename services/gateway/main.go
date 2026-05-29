package main

import (
	"fmt"
	"os"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/compress"
	"github.com/gofiber/fiber/v2/middleware/cors"
	fiberlog "github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/websocket/v2"
	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog/log"

	"github.com/voltpm/gateway/internal/auth"
	"github.com/voltpm/gateway/internal/middleware"
	"github.com/voltpm/gateway/internal/proxy"
)

func main() {
	// Redis (for rate limiting)
	redisOpts, err := redis.ParseURL(envOr("REDIS_URL", "redis://localhost:6379"))
	if err != nil {
		log.Fatal().Err(err).Msg("parse redis url")
	}
	rdb := redis.NewClient(redisOpts)

	// gRPC clients
	projectsAddr := envOr("PROJECTS_SVC_ADDR", "localhost:50051")
	projectsProxy, err := proxy.NewProjectsProxy(projectsAddr)
	if err != nil {
		log.Fatal().Err(err).Str("addr", projectsAddr).Msg("dial projects-svc")
	}

	realtimeAddr := envOr("REALTIME_SVC_ADDR", "localhost:8081")

	// Fiber app
	app := fiber.New(fiber.Config{
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		},
	})

	app.Use(recover.New())
	app.Use(compress.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
		AllowMethods: "GET,POST,PUT,PATCH,DELETE,OPTIONS",
	}))
	app.Use(fiberlog.New(fiberlog.Config{
		Format: "[${time}] ${status} ${latency} ${method} ${path}\n",
	}))

	// ── Public endpoints ──────────────────────────────────────────────
	app.Post("/auth/token", issueDevToken)
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok", "service": "gateway"})
	})

	// WebSocket upgrade → realtime-svc
	app.Use("/ws", func(c *fiber.Ctx) error {
		if websocket.IsWebSocketUpgrade(c) {
			return c.Next()
		}
		return fiber.ErrUpgradeRequired
	})
	app.Get("/ws", websocket.New(wsHandler(realtimeAddr)))

	// ── Protected API ─────────────────────────────────────────────────
	api := app.Group("/api",
		middleware.RequireAuth,
		middleware.RateLimit(rdb, 500, time.Minute),
	)

	// Portfolios
	api.Get("/portfolios", projectsProxy.ListPortfolios)
	api.Get("/portfolios/:id", projectsProxy.GetPortfolioSummary)

	// Projects
	api.Get("/projects", projectsProxy.ListProjects)
	api.Get("/projects/:id", projectsProxy.GetProject)
	api.Patch("/projects/:id/status", projectsProxy.UpdateProjectStatus)
	api.Get("/projects/:id/work-packages", projectsProxy.ListWorkPackages)

	port := envOr("PORT", "8080")
	log.Info().Str("port", port).Msg("gateway starting")
	if err := app.Listen(fmt.Sprintf(":%s", port)); err != nil {
		log.Fatal().Err(err).Msg("listen")
	}
}

// issueDevToken mints a JWT for development/testing.
// In production, replace with proper identity provider integration.
func issueDevToken(c *fiber.Ctx) error {
	var body struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := c.BodyParser(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid body"})
	}
	// Dev-only: accept any credentials, map admin@voltpm to admin role
	role := "user"
	if body.Email == "admin@voltpm.local" {
		role = "admin"
	}
	token, err := auth.Issue(body.Email, body.Email, role)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{
		"token":      token,
		"expires_in": 86400,
		"role":       role,
	})
}

// wsHandler proxies WebSocket connections to the realtime-svc.
// In production, the realtime-svc WebSocket endpoint handles this directly
// via a reverse proxy (nginx) or service mesh.
func wsHandler(realtimeAddr string) func(*websocket.Conn) {
	return func(c *websocket.Conn) {
		// Simple ping-pong proxy placeholder.
		// The full bidirectional proxy is implemented in realtime-svc.
		defer c.Close()
		for {
			mt, msg, err := c.ReadMessage()
			if err != nil {
				break
			}
			if err := c.WriteMessage(mt, msg); err != nil {
				break
			}
		}
	}
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
