package main

import (
	"go.laravel.com"

	"laravel-go-grpc-sample/bootstrap"
)

// main boots and runs the Laravel for Go application.
func main() {
	laravel.Run(bootstrap.Options())
}
