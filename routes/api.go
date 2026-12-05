// Package routes registers the application's browser views and ConnectRPC API
// endpoints on Laravel's HTTP router.
package routes

import (
	"connectrpc.com/connect"
	"github.com/uthereal/laravel-go-grpc/pkg/interceptor"
	"github.com/uthereal/laravel-go-grpc/pkg/router"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"laravel-go-grpc-sample/genproto/go/inspire/inspireconnect"
	"laravel-go-grpc-sample/models"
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

	rpcRouter, err := router.New(
		route,
		router.WithMiddleware(web.MiddlewareFunc(attachUser)),
	)
	if err != nil {
		panic(err)
	}
	_, err = rpcRouter.Mount(router.Service{
		Path:    path,
		Handler: handler,
	})
	if err != nil {
		panic(err)
	}
}

// attachUser binds a demo User when an Authorization header is present, or a
// nil *models.User for unauthenticated guests so GuestAbility policies run.
func attachUser(r *web.Request, next web.Next) *web.Response {
	var user *models.User
	if r.Header.Get("Authorization") != "" {
		user = &models.User{ID: 1}
	}
	r.Request = r.Request.WithContext(auth.WithUser(r.Request.Context(), user))
	return next(r)
}
