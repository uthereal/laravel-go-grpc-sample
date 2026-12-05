package main

import (
	laravel "go.laravel.com"

	"laravel-go-grpc-sample/bootstrap"
)

// main boots and runs the Laravel Go application.
func main() {
	laravel.Run(bootstrap.Options())
}
