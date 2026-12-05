package main_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	laravel "go.laravel.com"
	"go.laravel.com/config"

	"laravel-go-grpc-sample/bootstrap"
)

func TestMain_Bootstrap(t *testing.T) {
	ctxTimeout, cancel := context.WithTimeout(
		context.Background(), 5*time.Second,
	)
	defer cancel()
	require.NoError(t, ctxTimeout.Err())

	tests := []struct {
		name string
	}{
		{name: "boots application with bootstrap options"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts := bootstrap.Options()
			opts.Env = config.NewEnv(map[string]string{
				"APP_ENV":        "testing",
				"APP_KEY":        "base64:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=",
				"SESSION_DRIVER": "memory",
			})
			app, err := laravel.New(opts)
			require.NoError(t, err)
			t.Cleanup(func() { _ = app.Close() })

			assert.NotEmpty(t, app.Routes())
		})
	}
}
