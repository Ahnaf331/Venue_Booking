# ── Stage 1: Build ────────────────────────────────────────────────────────────
# golang:1.23-alpine gives us a full Go toolchain in ~300 MB.
# Everything compiled here stays in this layer — it never ends up in the image.
FROM golang:1.23-alpine AS builder

WORKDIR /app

# Copy module files and resolve dependencies before copying source.
# Docker caches this layer; re-runs only when go.mod / go.sum change.
COPY go.mod go.sum ./
RUN go mod download

# Copy source and build a statically-linked binary.
# -s -w strips debug info and DWARF tables (~30-40 % size reduction).
# CGO_ENABLED=0 ensures no libc dependency so the binary runs in scratch.
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -ldflags="-s -w" -o /venue-booking ./cmd/server

# ── Stage 2: Run ──────────────────────────────────────────────────────────────
# scratch is a completely empty image — no shell, no OS, nothing.
# Final image = binary + CA certificates only → well under 20 MB.
FROM scratch

# CA certs are needed for any outbound HTTPS calls (future integrations).
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

COPY --from=builder /venue-booking /venue-booking

EXPOSE 8080

ENTRYPOINT ["/venue-booking"]
