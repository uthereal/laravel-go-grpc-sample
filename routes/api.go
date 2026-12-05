package routes

import (
	"connectrpc.com/connect"
	"github.com/uthereal/laravel-go-grpc/pkg/interceptor"
	"github.com/uthereal/laravel-go-grpc/pkg/router"
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"laravel-go-grpc-sample/genproto/go/inspire/inspireconnect"
	"laravel-go-grpc-sample/rpc/inspire"
)

// API registers stateless ConnectRPC endpoints at their canonical RPC paths.
func API(route *routing.Router, _ *config.Config) {
	path, handler := inspireconnect.NewInspireServiceHandler(
		inspire.NewHandler(),
		connect.WithInterceptors(interceptor.New()),
	)

	rpcRouter, err := router.New(route)
	if err == nil {
		_, _ = rpcRouter.Mount(router.Service{Path: path, Handler: handler})
	}
}
