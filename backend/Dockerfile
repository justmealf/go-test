# Stage 1: Build
FROM docker.io/library/golang:alpine AS builder

WORKDIR /app

RUN apk add --no-cache git

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o main ./cmd/api

# Stage 2: Run
FROM docker.io/library/alpine:3.19

WORKDIR /app

COPY --from=builder /app/main .
COPY --from=builder /app/.env ./.env

EXPOSE 8080

CMD ["./main"]