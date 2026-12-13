FROM golang:1.26-alpine AS builder

WORKDIR /app
# git serve a "go mod download" quando il proxy dei moduli non ha ancora una versione appena pubblicata.
RUN apk --no-cache add git
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o visto-easy .

FROM alpine:3.20
RUN apk --no-cache add ca-certificates tzdata
WORKDIR /app
COPY --from=builder /app/visto-easy ./visto-easy
COPY --from=builder /app/web ./web

EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
  CMD wget --no-verbose --tries=1 --spider http://localhost:8080/api/v1/health || exit 1

ENV PORT=8080
ENTRYPOINT ["./visto-easy"]
