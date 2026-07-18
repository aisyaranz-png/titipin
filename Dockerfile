# --- Build stage ---
FROM golang:1.22-alpine AS builder
WORKDIR /app

COPY go.mod ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o titipin .

# --- Final stage (small runtime image) ---
FROM alpine:3.19
WORKDIR /app

COPY --from=builder /app/titipin .
COPY --from=builder /app/static ./static

# Platform-provided PORT env var is respected by main.go (falls back to 8080)
ENV PORT=8080
EXPOSE 8080

CMD ["./titipin"]
