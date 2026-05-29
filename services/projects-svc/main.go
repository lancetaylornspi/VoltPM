package main

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nats-io/nats.go"
	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	grpcserver "github.com/voltpm/projects-svc/internal/grpc"
	"github.com/voltpm/projects-svc/internal/repository"
	"github.com/voltpm/projects-svc/internal/service"
	pb "github.com/voltpm/projects-svc/gen/projects/v1"
)

func main() {
	// Logger
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	level := zerolog.InfoLevel
	if os.Getenv("LOG_LEVEL") == "debug" {
		level = zerolog.DebugLevel
	}
	log.Logger = zerolog.New(os.Stdout).With().Timestamp().Logger().Level(level)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// PostgreSQL pool
	dbURL := mustEnv("DATABASE_URL")
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Fatal().Err(err).Msg("connect postgres")
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatal().Err(err).Msg("ping postgres")
	}
	log.Info().Msg("PostgreSQL connected")

	// Redis
	redisOpts, err := redis.ParseURL(mustEnv("REDIS_URL"))
	if err != nil {
		log.Fatal().Err(err).Msg("parse redis url")
	}
	rdb := redis.NewClient(redisOpts)
	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Fatal().Err(err).Msg("ping redis")
	}
	defer rdb.Close()
	log.Info().Msg("Redis connected")

	// NATS (optional — don't fatal if absent for local testing)
	var nc *nats.Conn
	natsURL := os.Getenv("NATS_URL")
	if natsURL != "" {
		nc, err = nats.Connect(natsURL,
			nats.RetryOnFailedConnect(true),
			nats.MaxReconnects(10),
			nats.ReconnectWait(2*time.Second),
		)
		if err != nil {
			log.Warn().Err(err).Msg("NATS connect failed — running without event bus")
		} else {
			defer nc.Drain()
			log.Info().Msg("NATS connected")
		}
	}

	// Wire services
	db := repository.New(pool)
	cache := service.NewCache(rdb)
	svc := service.NewProjectsService(db, cache, nc, log.Logger)
	srv := grpcserver.New(svc)

	// gRPC server
	grpcPort := envOr("GRPC_PORT", "50051")
	lis, err := net.Listen("tcp", fmt.Sprintf(":%s", grpcPort))
	if err != nil {
		log.Fatal().Err(err).Msg("listen grpc")
	}

	grpcSrv := grpc.NewServer(
		grpc.ChainUnaryInterceptor(loggingInterceptor),
	)
	pb.RegisterProjectsServiceServer(grpcSrv, srv)
	reflection.Register(grpcSrv) // enable grpc_cli / grpcurl

	log.Info().Str("port", grpcPort).Msg("projects-svc gRPC server starting")

	go func() {
		if err := grpcSrv.Serve(lis); err != nil {
			log.Fatal().Err(err).Msg("grpc serve")
		}
	}()

	<-ctx.Done()
	log.Info().Msg("shutting down")
	grpcSrv.GracefulStop()
}

func loggingInterceptor(
	ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler,
) (any, error) {
	start := time.Now()
	resp, err := handler(ctx, req)
	log.Debug().
		Str("method", info.FullMethod).
		Dur("latency", time.Since(start)).
		Err(err).
		Msg("grpc request")
	return resp, err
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
