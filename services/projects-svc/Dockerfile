FROM golang:1.22-alpine AS builder
RUN apk add --no-cache git ca-certificates
WORKDIR /build

COPY go.mod go.sum* ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /app/projects-svc ./main.go

# Download migrate CLI — pin to v4.17.1 which supports Go 1.22
RUN GOFLAGS='' go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@v4.17.1 && \
    cp $(go env GOPATH)/bin/migrate /app/migrate

# ─────────────────────────────────────────────
FROM gcr.io/distroless/static-debian12
WORKDIR /app
COPY --from=builder /app/projects-svc .
COPY --from=builder /app/migrate .
COPY migrations/ ./migrations/
EXPOSE 50051
ENTRYPOINT ["/app/projects-svc"]
