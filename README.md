## Introduction

`laravel-go-grpc-sample` is a minimal [Laravel for Go](https://laravel.com/go/) application demonstrating [`github.com/uthereal/laravel-go-grpc`](https://github.com/uthereal/laravel-go-grpc) with Buf v2 and ConnectRPC (gRPC, gRPC-Web, and Connect JSON).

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
curl -sS -X POST http://127.0.0.1:8000/inspire.InspireService/DrawQuote \
  -H 'Content-Type: application/json' \
  -d '{}'
```

## Testing

```bash
go vet ./...
go test -race ./...
```

## License

`laravel-go-grpc-sample` is open-sourced software licensed under the [MIT license](LICENSE).
