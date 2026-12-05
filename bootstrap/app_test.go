package bootstrap_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"laravel-go-grpc-sample/bootstrap"
)

func TestOptions(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		wantHealth string
		wantPkgs   int
	}{
		{
			name:       "wires api routes health check and grpc package",
			wantHealth: "/up",
			wantPkgs:   1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			opts := bootstrap.Options()
			assert.NotNil(t, opts.Routes.Web)
			assert.NotNil(t, opts.Routes.Bare)
			assert.NotNil(t, opts.Views)
			assert.Equal(t, tt.wantHealth, opts.Routes.Health)
			assert.Len(t, opts.Packages, tt.wantPkgs)
		})
	}
}
