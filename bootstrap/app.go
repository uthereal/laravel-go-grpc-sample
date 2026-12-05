// Package bootstrap assembles the Laravel for Go application options,
// connecting web routes, ConnectRPC API routes, embedded views, and packages.
package bootstrap

import (
	"github.com/uthereal/laravel-go-grpc"
	"go.laravel.com"

	"laravel-go-grpc-sample/resources"
	"laravel-go-grpc-sample/routes"
)

// Options configures the Laravel for Go application.
func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:    routes.Web,
			Bare:   routes.API,
			Health: "/up",
		},
		Views: resources.Views,
		Packages: []laravel.Package{
			grpc.New(),
		},
	}
}
