<p align="center">
  <img src=".github/gopher.png" alt="Turbo Gopher" width="480" />
</p>

## Introduction

`laravel-go-grpc-sample` is a [Laravel for Go](https://laravel.com/go/) sample application demonstrating [`github.com/uthereal/laravel-go-grpc`](https://github.com/uthereal/laravel-go-grpc) with Buf v2, ConnectRPC, and an Alpine.js browser client.

## Structure

- `bootstrap/`: wires routes, embedded views, and `grpc.New()`.
- `proto/`: Protobuf Edition 2024 schemas and Buf v2 config.
- `genproto/`: generated Go and TypeScript ConnectRPC stubs.
- `models/` & `policies/`: `User` model and `policies.DrawQuote`.
- `quotes/`: quote pool with optional deterministic seeding.
- `resources/`: embedded view (`welcome.html`) and Alpine.js client (`app.ts`).
- `rpc/inspire_service/`: ConnectRPC handler with `auth.Authorize` and `validation.Validate`.
- `routes/`: mounts browser views (`web.go`) and `InspireService` (`api.go`).

## Requirements

- Go 1.27+
- Node.js 24+ and npm
- `buf`, `protoc-gen-go`, `protoc-gen-connect-go`, `protoc-gen-es` (installed via `proto:install`)

## Getting started

```bash
cp .env.example .env
go run . key:generate
go run . proto:install --protoc-gen-es --install-tools --force
go run . proto:build
npm install
npm run build
go run . serve
```

Visit `http://127.0.0.1:8000` to view a drawn quote that refreshes every 60 seconds.

## Calling the endpoint

```bash
# Random quote
curl -sS -X POST http://127.0.0.1:8000/inspire.InspireService/DrawQuote \
  -H 'Content-Type: application/json' \
  -d '{}'

# Deterministic quote (seed 1..100)
curl -sS -X POST http://127.0.0.1:8000/inspire.InspireService/DrawQuote \
  -H 'Content-Type: application/json' \
  -d '{"seed":"42"}'
```

## Verification

```bash
npm run types:check && npm run build
go vet ./... && go test -race ./...
```

## License

`laravel-go-grpc-sample` is open-sourced software licensed under the [MIT license](LICENSE).
