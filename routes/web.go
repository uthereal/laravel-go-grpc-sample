package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"
)

// Web registers browser routes for the application.
func Web(route *routing.Router, _ *config.Config) {
	route.View("/", "welcome", nil).Name("welcome")
}
