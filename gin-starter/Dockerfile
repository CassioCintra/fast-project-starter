# syntax=docker/dockerfile:1
# ─────────────────────────────────────────────────────────────────────────────
# Stage 1 — builder: compile a statically linked binary
# ─────────────────────────────────────────────────────────────────────────────
FROM golang:1.24-alpine AS builder

# ca-certificates and tzdata are needed at runtime for HTTPS and time zones.
# Installing here so they can be copied into the minimal final image.
RUN apk add --no-cache ca-certificates tzdata

WORKDIR /build

# Copy module files first — the download layer is cached until go.mod/go.sum change
COPY go.mod go.sum ./

# BuildKit cache mount keeps the Go module cache between builds
RUN --mount=type=cache,target=/root/go/pkg/mod \
    go mod download

COPY . .

# CGO_ENABLED=0 → statically linked binary (no glibc dependency)
# GOOS=linux    → cross-compile for Linux regardless of build host
# -ldflags="-w -s" → strip debug info and symbol table (~30 % smaller binary)
# -trimpath     → remove local paths from the binary (reproducible + smaller)
RUN --mount=type=cache,target=/root/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux \
    go build \
      -ldflags="-w -s" \
      -trimpath \
      -o /build/server \
      ./cmd/server

# ─────────────────────────────────────────────────────────────────────────────
# Stage 2 — runtime: distroless static image
# The binary is fully static — no shell, no package manager, no utilities.
# distroless/static includes only CA certificates, timezone data and a
# non-root user (nonroot:65532). Attack surface is essentially zero.
# Final image size: ~10–15 MB.
# ─────────────────────────────────────────────────────────────────────────────
FROM gcr.io/distroless/static-debian12:nonroot AS runtime

# Copy the compiled binary from the builder stage
COPY --from=builder /build/server /server

# Copy CA certificates (for outbound HTTPS calls)
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

# Copy timezone data (for time.LoadLocation in application code)
COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo

# distroless:nonroot already sets USER nonroot (uid 65532)
USER nonroot:nonroot

EXPOSE 8080

ENTRYPOINT ["/server"]

HEALTHCHECK --interval=15s --timeout=5s --start-period=10s --retries=3 \
  CMD ["/server", "-healthcheck"]

# NOTE: distroless has no shell or wget/curl.
# For HEALTHCHECK, implement a /healthz endpoint in the app and use
# a sidecar or a small health-check binary, OR switch the final stage
# to alpine:3.21 if you need in-container health checks:
#
# FROM alpine:3.21 AS runtime
# RUN addgroup -S app && adduser -S app -G app
# COPY --from=builder /build/server /server
# COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
# COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo
# USER app
# EXPOSE 8080
# ENTRYPOINT ["/server"]
# HEALTHCHECK --interval=15s --timeout=5s --start-period=10s --retries=3 \
#   CMD wget -qO- http://localhost:8080/api/v1/ping || exit 1
