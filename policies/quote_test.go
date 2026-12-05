package policies_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.laravel.com/auth"

	"laravel-go-grpc-sample/models"
	"laravel-go-grpc-sample/policies"
)

func TestDrawQuote(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		user       *models.User
		wantDenial string
	}{
		{
			name: "allows unauthenticated guest",
		},
		{
			name:       "denies authenticated user",
			user:       &models.User{ID: 1},
			wantDenial: "only unauthenticated callers may draw quotes",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctx := auth.WithUser(t.Context(), tt.user)
			err := auth.Authorize(ctx, policies.DrawQuote())
			if tt.wantDenial == "" {
				assert.NoError(t, err)
				return
			}

			denial, ok := errors.AsType[*auth.Denial](err)
			require.True(t, ok)
			assert.Equal(t, tt.wantDenial, denial.Message)
		})
	}
}
