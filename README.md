## Introduction

`laravel-go-grpc-sample` is a minimal [Laravel for Go](https://laravel.com/go/) application demonstrating [`github.com/uthereal/laravel-go-grpc`](https://github.com/uthereal/laravel-go-grpc) with Buf v2 and ConnectRPC (gRPC, gRPC-Web, and Connect JSON).

## Project structure

- `bootstrap/`: wires `Routes.Bare` and registers `grpc.New()`.
- `proto/`: Protobuf Edition 2024 schemas and Buf v2 config (`buf.yaml`, `buf.gen.yaml`, `buf.lock`).
- `genproto/go/`: generated Go Protobuf and ConnectRPC stubs.
- `models/`: application domain models (`User`).
- `policies/`: Laravel authorization policies (`policies.DrawQuote`).
- `quotes/`: domain package for drawing quotes with an optional deterministic seed.
- `rpc/inspire_service/`: thin ConnectRPC handler with `auth.Authorize` and `validation.Validate`.
- `routes/api.go`: mounts `InspireService` on Laravel's router with `router.New` and `interceptor.New`.

## Requirements

- Go 1.27 or later
- `buf`, `protoc-gen-go`, and `protoc-gen-connect-go` (installed automatically via `proto:install --install-tools`)

## Getting started

Install the Buf configuration and codegen tools, generate the Go Protobuf and ConnectRPC stubs, and start the server:

```bash
go run . proto:install --install-tools --force
go run . proto:build
go run . serve
```

## Calling the RPC endpoint

```bash
# Random quote
curl -sS -X POST http://127.0.0.1:8000/inspire.InspireService/DrawQuote \
  -H 'Content-Type: application/json' \
  -d '{}'

# Deterministic quote with seed
curl -sS -X POST http://127.0.0.1:8000/inspire.InspireService/DrawQuote \
  -H 'Content-Type: application/json' \
  -d '{"seed":"42"}'
```

## Testing

```bash
go vet ./...
go test -race ./...
```

## License

`laravel-go-grpc-sample` is open-sourced software licensed under the [MIT license](LICENSE).
