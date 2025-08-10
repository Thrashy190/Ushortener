# syntax=docker/dockerfile:1.7

##############################
# 1) Build stage (Go 1.24)
##############################
ARG GO_VERSION=1.24
FROM golang:${GO_VERSION}-alpine AS builder

# Speeds up private module fetches if needed; remove if not using private repos
RUN apk add --no-cache git ca-certificates
WORKDIR /src

# Enable build cache for modules and compiled objects
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go mod download

# Copy the rest of the source
COPY . .

# Optional build metadata (pass with --build-arg)
ARG VERSION=dev
ARG COMMIT=none
ARG TARGETOS=linux
ARG TARGETARCH=amd64

# Produce a static Linux binary for minimal runtime images
RUN --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -trimpath \
      -ldflags "-s -w -X main.version=${VERSION} -X main.commit=${COMMIT}" \
      -o /out/api ./cmd/api

##############################
# 2) Runtime stage (distroless)
##############################
# Use distroless for a tiny, secure runtime. Includes CA certs.
FROM gcr.io/distroless/base-debian12:nonroot AS runtime

WORKDIR /app
COPY --from=builder /out/api /app/api

# Change if your API listens on a different port
EXPOSE 8080

# Non-root for security
USER nonroot:nonroot
ENTRYPOINT ["/app/api"]
