package policies_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.laravel.com/auth"

	"laravel-go-grpc-sample/models"
	"laravel-go-grpc-sample/policies"
)

func TestDrawQuote(t *testing.T) {
	t.Parallel()

	t.Run("allows unauthenticated guest", func(t *testing.T) {
		t.Parallel()
		ctx := auth.WithUser(t.Context(), (*models.User)(nil))
		err := auth.Authorize(ctx, policies.DrawQuote())
		assert.NoError(t, err)
	})

	t.Run("denies authenticated user", func(t *testing.T) {
		t.Parallel()
		ctx := auth.WithUser(t.Context(), &models.User{ID: 1})
		err := auth.Authorize(ctx, policies.DrawQuote())
		require.Error(t, err)

		var denial *auth.Denial
		require.ErrorAs(t, err, &denial)
		assert.Equal(
			t, "only unauthenticated callers may draw quotes", denial.Message,
		)
	})
}
