package tests_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.laravel.com/laraveltest"

	sampletests "laravel-go-grpc-sample/tests"
)

func TestNew(t *testing.T) {
	ctxTimeout, cancel := context.WithTimeout(
		context.Background(), 5*time.Second,
	)
	defer cancel()
	require.NoError(t, ctxTimeout.Err())

	tests := []struct {
		name string
		opts []laraveltest.Option
	}{
		{
			name: "creates isolated test client with default options",
		},
		{
			name: "applies additional env overrides",
			opts: []laraveltest.Option{
				laraveltest.Env(map[string]string{"APP_DEBUG": "false"}),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := sampletests.New(t, tt.opts...)
			require.NotNil(t, client)
			client.Get("/up").AssertOK()
		})
	}
}
