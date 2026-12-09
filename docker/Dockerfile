# ============================================================
# Stage 1: Build the jameclaw binary
# ============================================================
FROM golang:1.25-alpine AS builder

RUN apk add --no-cache git make

WORKDIR /src

# Cache dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy source and build
COPY . .
RUN make build

# ============================================================
# Stage 2: Minimal runtime image
# ============================================================
FROM alpine:3.23

RUN apk add --no-cache ca-certificates tzdata curl su-exec

# Health check. curl is the client installed above.
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD curl -fsS -o /dev/null http://localhost:18790/health || exit 1

# Copy binary
COPY --from=builder /src/build/jameclaw /usr/local/bin/jameclaw
COPY docker/entrypoint.sh /usr/local/bin/entrypoint.sh

# Create non-root user and group. The entrypoint starts as root so it can
# chown a bind-mounted data directory, then drops to this user.
RUN addgroup -g 1000 jameclaw && \
    adduser -D -u 1000 -G jameclaw jameclaw && \
    chmod +x /usr/local/bin/entrypoint.sh

ENV JAMECLAW_HOME=/home/jameclaw/.jameclaw

# Seed a default workspace into the image for runs without a volume.
USER jameclaw
RUN /usr/local/bin/jameclaw onboard

USER root
ENTRYPOINT ["/usr/local/bin/entrypoint.sh"]
CMD ["gateway"]
