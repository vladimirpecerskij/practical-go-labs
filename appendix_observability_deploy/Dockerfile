# Этап 1: Сборка статического бинарника Go
FROM golang:1.23-alpine AS builder
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /out/app .

# Этап 2: Минимальный безопасный образ для продакшена (Приложение B)
FROM alpine:3.20
RUN adduser -D -H appuser
WORKDIR /home/appuser
COPY --from=builder /out/app ./app
USER appuser
EXPOSE 8080
ENTRYPOINT ["./app"]
