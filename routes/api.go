package routes

import (
	"connectrpc.com/connect"
	"github.com/uthereal/laravel-go-grpc/pkg/interceptor"
	"github.com/uthereal/laravel-go-grpc/pkg/router"
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"laravel-go-grpc-sample/genproto/go/inspire/inspireconnect"
	"laravel-go-grpc-sample/quotes"
	"laravel-go-grpc-sample/rpc/inspire_service"
)

// API registers stateless ConnectRPC endpoints at their canonical RPC paths.
func API(route *routing.Router, _ *config.Config) {
	svc, err := inspire_service.New(quotes.New())
	if err != nil {
		panic(err)
	}

	path, handler := inspireconnect.NewInspireServiceHandler(
		svc,
		connect.WithInterceptors(interceptor.New()),
	)

	rpcRouter, err := router.New(route)
	if err != nil {
		panic(err)
	}
	if _, err := rpcRouter.Mount(router.Service{
		Path:    path,
		Handler: handler,
	}); err != nil {
		panic(err)
	}
}
