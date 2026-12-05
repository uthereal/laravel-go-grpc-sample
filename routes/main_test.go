package routes_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.laravel.com"
	"go.laravel.com/config"

	"laravel-go-grpc-sample/routes"
)

// newRouteTestApp constructs a Laravel application wired with API routes.
func newRouteTestApp(t *testing.T) *laravel.App {
	t.Helper()

	app, err := laravel.New(laravel.Options{
		Env: config.NewEnv(map[string]string{
			"APP_ENV":        "testing",
			"APP_KEY":        "base64:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=",
			"SESSION_DRIVER": "memory",
		}),
		Routes: laravel.Routes{
			Bare: routes.API,
		},
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = app.Close() })
	return app
}
