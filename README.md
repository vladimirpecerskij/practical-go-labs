# Practical Go — Лабораторные работы (Амит Саха)

[![Practical Go Labs CI](https://github.compractical-go-labs/actions/workflows/go-ci.yml/badge.svg)](https://github.compractical-go-labs/actions/workflows/go-ci.yml)

Практические лабораторные работы и тесты по книге Амита Сахи *«Практический Go: создание масштабируемых сетевых и несетевых приложений»*.

## Структура репозитория
- **`chap01_02_cli/`** — Приложения командной строки: `flag.FlagSet`, подкоманды (`http`/`grpc`), инъекция `io.Reader`/`io.Writer`, `context.WithTimeout` и обработка `SIGINT`/`SIGTERM` [0.1.5489, 0.1.5490].
- **`chap03_04_http_client/`** — HTTP-клиенты: JSON, `multipart/form-data`, таймауты, `CheckRedirect`, `RoundTripper` middleware и `httptest` [0.1.5490, 0.1.5491, 0.1.5492].
- **`chap05_07_http_server/`** — HTTP-серверы: `ServeMux`, потоковый JSON и `http.Flusher`, цепочки middleware (`logging` + `recover`), `TimeoutHandler`, `Graceful Shutdown` и `TLS` [0.1.5492, 0.1.5493, 0.1.5494, 0.1.5495].
- **`chap08_10_grpc/`** — gRPC и Protobuf: Unary/Streaming RPC, `oneof`, interceptors, Healthcheck, `WaitForReady` и тесты через `bufconn` [0.1.5495, 0.1.5496, 0.1.5497, 0.1.5498].
- **`chap11_storage/`** — Хранилища данных: объектные бакеты, `database/sql`, подготовленные запросы и транзакции `BeginTx`.
- **`appendix_observability_deploy/`** — Наблюдаемость (структурированные логи, метрики, OpenTelemetry) и деплой (YAML + ENV конфиги, multi-stage `Dockerfile`) [0.1.5498, 0.1.5499].
