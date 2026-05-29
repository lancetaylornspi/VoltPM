package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gorilla/websocket"
	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"

	"github.com/voltpm/realtime-svc/internal/hub"
	"github.com/voltpm/realtime-svc/internal/subscriber"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 4096,
	CheckOrigin:    func(r *http.Request) bool { return true }, // restrict in prod
}

func main() {
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	level := zerolog.InfoLevel
	if os.Getenv("LOG_LEVEL") == "debug" {
		level = zerolog.DebugLevel
	}
	log.Logger = zerolog.New(os.Stdout).With().Timestamp().Logger().Level(level)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Redis
	redisOpts, err := redis.ParseURL(mustEnv("REDIS_URL"))
	if err != nil {
		log.Fatal().Err(err).Msg("parse redis url")
	}
	rdb := redis.NewClient(redisOpts)
	defer rdb.Close()

	// Hub
	h := hub.New(log.Logger)

	// Redis subscriber
	sub := subscriber.New(rdb, h, log.Logger)
	go sub.Run(ctx)

	// HTTP server for WebSocket upgrades
	wsPort := envOr("WS_PORT", "8081")
	mux := http.NewServeMux()

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"status":"ok","clients":%d}`, h.ConnectedCount())
	})

	mux.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			log.Debug().Err(err).Msg("ws upgrade failed")
			return
		}

		// Parse initial room subscriptions from query string
		rooms := r.URL.Query()["room"]
		if len(rooms) == 0 {
			rooms = []string{"global"}
		}

		userID := r.URL.Query().Get("user_id")
		if userID == "" {
			userID = "anonymous"
		}

		client := h.Register(userID, conn, rooms)
		h.ReadPump(client) // blocks until disconnect
	})

	srv := &http.Server{
		Addr:         ":" + wsPort,
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	go func() {
		log.Info().Str("port", wsPort).Msg("realtime-svc WebSocket server starting")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal().Err(err).Msg("ws server")
		}
	}()

	<-ctx.Done()
	log.Info().Msg("shutting down realtime-svc")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	srv.Shutdown(shutdownCtx)
}

func mustEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		log.Fatal().Str("key", key).Msg("required env var missing")
	}
	return v
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
