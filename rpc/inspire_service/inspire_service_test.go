package inspire_service_test

import (
	"errors"
	"net/http"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"laravel-go-grpc-sample/genproto/go/inspire/draw_quote"
	"laravel-go-grpc-sample/models"
	"laravel-go-grpc-sample/quotes"
	"laravel-go-grpc-sample/rpc/inspire_service"
)

func TestNew(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		pool    quotes.Pool
		wantErr string
	}{
		{
			name: "constructs handler with non-nil pool",
			pool: stubPool{},
		},
		{
			name:    "rejects nil pool",
			wantErr: "quote pool cannot be nil",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			h, err := inspire_service.New(tt.pool)
			if tt.wantErr != "" {
				assert.ErrorContains(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			assert.NotNil(t, h)
		})
	}
}

func TestHandler_DrawQuote(t *testing.T) {
	t.Parallel()

	pool := stubPool{
		quote: "Simplicity is the ultimate sophistication. - Leonardo da Vinci",
		size:  20,
	}

	tests := []struct {
		name string
		seed *int64
	}{
		{
			name: "guest caller with omitted seed succeeds",
		},
		{
			name: "guest caller with valid seed succeeds",
			seed: new(int64(42)),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			h, err := inspire_service.New(pool)
			require.NoError(t, err)

			ctx := auth.WithUser(t.Context(), (*models.User)(nil))
			req := connect.NewRequest(
				draw_quote.DrawQuoteRequest_builder{Seed: tt.seed}.Build(),
			)
			res, err := h.DrawQuote(ctx, req)
			require.NoError(t, err)
			assert.Equal(t, pool.quote, res.Msg.GetQuote())
			assert.Equal(t, int32(20), res.Msg.GetPoolSize())
		})
	}

	errTests := []struct {
		name       string
		pool       quotes.Pool
		user       *models.User
		seed       *int64
		wantStatus int
	}{
		{
			name:       "authenticated user is denied with 403",
			pool:       pool,
			user:       &models.User{ID: 1},
			wantStatus: http.StatusForbidden,
		},
		{
			name:       "seed below 1 fails validation with 422",
			pool:       pool,
			seed:       new(int64(0)),
			wantStatus: http.StatusUnprocessableEntity,
		},
		{
			name:       "seed above 100 fails validation with 422",
			pool:       pool,
			seed:       new(int64(101)),
			wantStatus: http.StatusUnprocessableEntity,
		},
		{
			name:       "empty pool returns 500",
			pool:       stubPool{err: quotes.ErrEmptyPool},
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range errTests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			h, err := inspire_service.New(tt.pool)
			require.NoError(t, err)

			ctx := auth.WithUser(t.Context(), tt.user)
			req := connect.NewRequest(
				draw_quote.DrawQuoteRequest_builder{Seed: tt.seed}.Build(),
			)
			_, err = h.DrawQuote(ctx, req)
			require.Error(t, err)

			type statusCoder interface {
				error
				StatusCode() int
			}
			coded, ok := errors.AsType[statusCoder](err)
			require.True(t, ok)
			assert.Equal(t, tt.wantStatus, coded.StatusCode())
		})
	}

	t.Run("empty pool wraps ErrEmptyPool", func(t *testing.T) {
		t.Parallel()

		h, err := inspire_service.New(stubPool{err: quotes.ErrEmptyPool})
		require.NoError(t, err)

		ctx := auth.WithUser(t.Context(), (*models.User)(nil))
		_, err = h.DrawQuote(
			ctx, connect.NewRequest(&draw_quote.DrawQuoteRequest{}),
		)
		require.ErrorIs(t, err, quotes.ErrEmptyPool)

		webErr, ok := errors.AsType[*web.Error](err)
		require.True(t, ok)
		assert.Equal(t, http.StatusInternalServerError, webErr.Status)
	})
}
