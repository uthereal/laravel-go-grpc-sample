## Introduction

`laravel-go-grpc-sample` is a minimal [Laravel for Go](https://laravel.com/go/) application demonstrating [`github.com/uthereal/laravel-go-grpc`](https://github.com/uthereal/laravel-go-grpc) with Buf v2, ConnectRPC (gRPC, gRPC-Web, and Connect JSON), and a minimal Alpine.js browser client.

## Project structure

- `bootstrap/`: wires `Routes.Web`, `Routes.Bare`, `Views`, and registers `grpc.New()`.
- `proto/`: Protobuf Edition 2024 schemas and Buf v2 config (`buf.yaml`, `buf.gen.yaml`, `buf.lock`).
- `genproto/`: generated Go (`genproto/go/`) and TypeScript (`genproto/ts/`) ConnectRPC stubs.
- `models/`: application domain models (`User`).
- `policies/`: Laravel authorization policies (`policies.DrawQuote`).
- `quotes/`: domain package for drawing quotes with an optional deterministic seed.
- `resources/`: embedded HTML view (`resources/views/welcome.html`) and Alpine.js Connect-ES client (`resources/js/app.ts`).
- `rpc/inspire_service/`: thin ConnectRPC handler with `auth.Authorize` and `validation.Validate`.
- `routes/`: mounts browser views (`web.go`) and `InspireService` (`api.go`) on Laravel's router.

## Requirements

- Go 1.27 or later
- Node.js 22+ and npm (for building the Alpine.js frontend)
- `buf`, `protoc-gen-go`, `protoc-gen-connect-go`, and `protoc-gen-es` (installed automatically via `proto:install --protoc-gen-es --install-tools`)

## Getting started

Copy `.env.example` and generate an application key, install the Buf configuration and codegen tools, generate the Go and TypeScript ConnectRPC stubs, build the frontend, and start the server:

```bash
cp .env.example .env
go run . key:generate
go run . proto:install --protoc-gen-es --install-tools --force
go run . proto:build
npm install
npm run build
go run . serve
```

Open `http://127.0.0.1:8000/` in your browser to see a drawn quote that refreshes every 60 seconds.

## Calling the RPC endpoint

```bash
# Random quote
curl -sS -X POST http://127.0.0.1:8000/inspire.InspireService/DrawQuote \
  -H 'Content-Type: application/json' \
  -d '{}'

# Deterministic quote with seed (1..100)
curl -sS -X POST http://127.0.0.1:8000/inspire.InspireService/DrawQuote \
  -H 'Content-Type: application/json' \
  -d '{"seed":"42"}'
```

## Testing

```bash
npm run types:check
npm run build
go vet ./...
go test -race ./...
```

## License

`laravel-go-grpc-sample` is open-sourced software licensed under the [MIT license](LICENSE).
