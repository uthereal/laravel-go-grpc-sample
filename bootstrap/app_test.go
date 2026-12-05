package bootstrap_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"laravel-go-grpc-sample/bootstrap"
)

func TestOptions(t *testing.T) {
	ctxTimeout, cancel := context.WithTimeout(
		context.Background(), 5*time.Second,
	)
	defer cancel()
	require.NoError(t, ctxTimeout.Err())

	tests := []struct {
		name       string
		wantHealth string
		wantPkgs   int
	}{
		{
			name:       "wires web api health views and laraproto package",
			wantHealth: "/up",
			wantPkgs:   1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts := bootstrap.Options()
			assert.NotNil(t, opts.Routes.Web)
			assert.NotNil(t, opts.Routes.Bare)
			assert.Equal(t, tt.wantHealth, opts.Routes.Health)
			assert.NotNil(t, opts.Views)
			assert.Len(t, opts.Packages, tt.wantPkgs)
		})
	}
}
