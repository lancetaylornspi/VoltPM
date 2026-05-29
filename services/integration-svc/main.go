package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"

	"github.com/voltpm/integration-svc/internal/maximo"
	"github.com/voltpm/integration-svc/internal/oracle"
	"github.com/voltpm/integration-svc/internal/powerplan"
)

func main() {
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	level := zerolog.InfoLevel
	if os.Getenv("LOG_LEVEL") == "debug" {
		level = zerolog.DebugLevel
	}
	log.Logger = zerolog.New(os.Stdout).With().Timestamp().Logger().Level(level)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// NATS
	var nc *nats.Conn
	natsURL := envOr("NATS_URL", nats.DefaultURL)
	var err error
	nc, err = nats.Connect(natsURL,
		nats.RetryOnFailedConnect(true),
		nats.MaxReconnects(20),
		nats.ReconnectWait(3*time.Second),
	)
	if err != nil {
		log.Warn().Err(err).Msg("NATS connect failed — integration events will not be published")
	} else {
		defer nc.Drain()
		log.Info().Msg("NATS connected")
	}

	// Start adapters if configured
	if maximoAdapter := maximo.New(nc, log.Logger); maximoAdapter != nil {
		go maximoAdapter.Run(ctx, 5*time.Minute)
	}

	if oracleAdapter := oracle.New(nc, log.Logger); oracleAdapter != nil {
		go oracleAdapter.Run(ctx, 15*time.Minute)
	}

	if ppAdapter := powerplan.New(nc, log.Logger); ppAdapter != nil {
		go ppAdapter.Run(ctx, 30*time.Minute)
	}

	log.Info().Msg("integration-svc running — waiting for signal")
	<-ctx.Done()
	log.Info().Msg("integration-svc shutting down")
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
