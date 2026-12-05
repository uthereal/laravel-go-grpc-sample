## Introduction

`laravel-go-grpc-sample` is a reference [Laravel for Go](https://laravel.com/go/) application demonstrating [`github.com/uthereal/laravel-go-grpc`](https://github.com/uthereal/laravel-go-grpc) with Buf v2, ConnectRPC (gRPC, gRPC-Web, and Connect JSON), TypeScript clients via `protoc-gen-es`, Vite, and Alpine.js.

## Requirements

- Go 1.27 or later
- Node.js 20+ (for Vite frontend bundling)
- `buf`, `protoc-gen-go`, `protoc-gen-connect-go`, and `protoc-gen-es` (installed automatically via `proto:install --protoc-gen-es --install-tools`)

## Getting started

Install the Buf configuration and codegen tools, build the Protobuf schemas, and start the server:

```bash
go run . proto:install --protoc-gen-es --install-tools --force
go run . proto:build
npm install && npm run build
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
