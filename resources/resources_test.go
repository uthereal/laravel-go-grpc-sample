package resources_test

import (
	"context"
	"io/fs"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"laravel-go-grpc-sample/resources"
)

func TestViews(t *testing.T) {
	ctxTimeout, cancel := context.WithTimeout(
		context.Background(), 5*time.Second,
	)
	defer cancel()
	require.NoError(t, ctxTimeout.Err())

	tests := []struct {
		name     string
		filePath string
		wantText string
	}{
		{
			name:     "embeds welcome template",
			filePath: "welcome.html",
			wantText: `data-testid="inspire-app"`,
		},
	}

	errTests := []struct {
		name     string
		filePath string
	}{
		{
			name:     "missing template returns not exist",
			filePath: "nonexistent.html",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.NotNil(t, resources.Views)
			data, err := fs.ReadFile(resources.Views, tt.filePath)

			require.NoError(t, err)
			assert.Contains(t, string(data), tt.wantText)
		})
	}

	for _, tt := range errTests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := fs.ReadFile(resources.Views, tt.filePath)
			require.Error(t, err)
			assert.ErrorIs(t, err, fs.ErrNotExist)
		})
	}
}
