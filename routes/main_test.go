package routes_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.laravel.com"
	"go.laravel.com/config"

	"laravel-go-grpc-sample/resources"
	"laravel-go-grpc-sample/routes"
)

// testAppKey is a static 32-byte base64 key used for isolated route tests.
const testAppKey = "base64:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="

// newRouteTestApp constructs a Laravel application wired with web and API
// routes.
func newRouteTestApp(t *testing.T) *laravel.App {
	t.Helper()

	app, err := laravel.New(laravel.Options{
		Env: config.NewEnv(map[string]string{
			"APP_ENV":        "testing",
			"APP_KEY":        testAppKey,
			"SESSION_DRIVER": "memory",
		}),
		Routes: laravel.Routes{
			Web:  routes.Web,
			Bare: routes.API,
		},
		Views: resources.Views,
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = app.Close() })
	return app
}
