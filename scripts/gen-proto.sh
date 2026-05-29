#!/usr/bin/env bash
# Regenerate gRPC stubs from proto definitions
# Prerequisites: protoc, protoc-gen-go, protoc-gen-go-grpc
# Install: go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
#          go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

set -euo pipefail

PROTO_DIR="$(cd "$(dirname "$0")/.." && pwd)/proto"
OUT_GATEWAY="$(cd "$(dirname "$0")/.." && pwd)/services/gateway/gen"
OUT_PROJECTS="$(cd "$(dirname "$0")/.." && pwd)/services/projects-svc/gen"
OUT_REALTIME="$(cd "$(dirname "$0")/.." && pwd)/services/realtime-svc/gen"

mkdir -p "$OUT_GATEWAY" "$OUT_PROJECTS" "$OUT_REALTIME"

echo "Generating projects/v1..."
protoc \
  -I "$PROTO_DIR" \
  --go_out="$OUT_PROJECTS" \
  --go_opt=paths=source_relative \
  --go-grpc_out="$OUT_PROJECTS" \
  --go-grpc_opt=paths=source_relative \
  "$PROTO_DIR/projects/v1/projects.proto"

# Copy to gateway so it can import
cp -r "$OUT_PROJECTS"/* "$OUT_GATEWAY/" 2>/dev/null || true

echo "Generating realtime/v1..."
protoc \
  -I "$PROTO_DIR" \
  --go_out="$OUT_REALTIME" \
  --go_opt=paths=source_relative \
  --go-grpc_out="$OUT_REALTIME" \
  --go-grpc_opt=paths=source_relative \
  "$PROTO_DIR/realtime/v1/realtime.proto"

cp -r "$OUT_REALTIME"/* "$OUT_GATEWAY/" 2>/dev/null || true

echo "Proto generation complete."
