FROM golang:1.23-alpine AS builder

WORKDIR /src
RUN apk add --no-cache git

COPY go.mod go.sum ./
RUN go mod download

COPY app ./app
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -o /out/admin ./app/admin \
 && CGO_ENABLED=0 GOOS=linux go build -trimpath -o /out/seed ./app/admin/cmd/seed

FROM alpine:3.20

RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app

COPY --from=builder /out/admin /app/admin
COPY --from=builder /out/seed /app/seed
COPY app/admin/manifest /app/manifest

EXPOSE 8000
CMD ["/app/admin"]
