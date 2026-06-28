# Stage 1: Build
FROM golang:1.26-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o main ./cmd/app/main.go

# Stage 2: Final minimal image
FROM alpine:latest
WORKDIR /root/
COPY --from=builder /app/main .
COPY --from=builder /app/config/config.yaml ./config/config.yaml
# Копируем утилиту миграций (golang-migrate) для авто-наката при старте
ADD https://github.com/golang-migrate/migrate/releases/download/v4.15.2/migrate.linux-amd64.tar.gz ./
RUN tar -xzf migrate.linux-amd64.tar.gz && mv migrate /usr/local/bin/migrate

COPY migrations ./migrations
EXPOSE 8080

# Скрипт, который сначала накатывает миграции, а затем запускает приложение
CMD migrate -path ./migrations -database "postgres://${DB_USER}:${DB_PASSWORD}@${DB_HOST}:${DB_PORT}/${DB_NAME}?sslmode=disable" up && ./main