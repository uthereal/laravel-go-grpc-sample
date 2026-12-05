package bootstrap

import (
	"github.com/uthereal/laravel-go-grpc"
	"go.laravel.com"

	"laravel-go-grpc-sample/routes"
)

// Options configures the Laravel Go application.
func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Bare:   routes.API,
			Health: "/up",
		},
		Packages: []laravel.Package{
			grpc.New(),
		},
	}
}
