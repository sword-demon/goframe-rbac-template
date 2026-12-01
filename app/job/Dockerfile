# Production image for the scheduler process. It mirrors app/admin/Dockerfile:
# one static binary built from the repository root, the app's manifest directory,
# and a fallback from the gitignored local config to the committed default.
FROM golang:1.23-alpine AS builder

WORKDIR /src
RUN apk add --no-cache git

COPY go.mod go.sum ./
RUN go mod download

# `app` and `utility` are both part of this module and both needed: the
# scheduler imports utility/db and utility/cron, so copying only app would leave
# the build with an unresolved import.
COPY app ./app
COPY utility ./utility
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -o /out/job ./app/job

FROM alpine:3.20

RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app

COPY --from=builder /out/job /app/job
COPY app/job/manifest /app/manifest
# `manifest/config/config.yaml` is gitignored, so a clean checkout ships no
# configuration and GoFrame would fall back to an empty config: no probe
# address and no database link. Fall back to the committed default; a local
# config.yaml in the build context still wins.
RUN if [ ! -f /app/manifest/config/config.yaml ]; then \
      cp /app/manifest/config/config.default.yaml /app/manifest/config/config.yaml; \
    fi

# The scheduler serves its probes on their own port, separate from the admin API.
EXPOSE 8100
CMD ["/app/job"]
