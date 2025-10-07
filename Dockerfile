FROM golang:1.24-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o app ./cmd/1337b04rd/main.go

FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/app .
COPY --from=builder /app/internal/adapters/http/templates ./internal/adapters/http/templates
RUN apk --no-cache add ca-certificates && \
    chmod +x /app/app

EXPOSE 8080

CMD ["/app/app"]