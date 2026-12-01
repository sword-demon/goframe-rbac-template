FROM golang:1.23-alpine AS builder

WORKDIR /src
RUN apk add --no-cache git

COPY go.mod go.sum ./
RUN go mod download

# `utility` is part of the same module and is imported by app/admin (dialect
# detection and cron parsing), so it has to be in the build context too.
COPY app ./app
COPY utility ./utility
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -o /out/admin ./app/admin \
 && CGO_ENABLED=0 GOOS=linux go build -trimpath -o /out/seed ./app/admin/cmd/seed

FROM alpine:3.20

RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app

COPY --from=builder /out/admin /app/admin
COPY --from=builder /out/seed /app/seed
COPY app/admin/manifest /app/manifest
# `manifest/config/config.yaml` is gitignored, so a clean checkout ships no
# configuration and GoFrame would fall back to `server.address: ":0"`, making
# the published 8000 mapping and the healthcheck unreachable. Fall back to the
# committed default; a local config.yaml in the build context still wins.
RUN if [ ! -f /app/manifest/config/config.yaml ]; then \
      cp /app/manifest/config/config.default.yaml /app/manifest/config/config.yaml; \
    fi

EXPOSE 8000
CMD ["/app/admin"]
