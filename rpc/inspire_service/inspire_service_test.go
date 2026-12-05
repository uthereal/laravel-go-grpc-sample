package inspire_service_test

import (
	"net/http"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.laravel.com/web"

	"laravel-go-grpc-sample/genproto/go/inspire/draw_quote"
	"laravel-go-grpc-sample/quotes"
	"laravel-go-grpc-sample/rpc/inspire_service"
)

func TestNew(t *testing.T) {
	t.Parallel()

	h, err := inspire_service.New(stubPool{})
	require.NoError(t, err)
	assert.NotNil(t, h)

	_, err = inspire_service.New(nil)
	assert.ErrorIs(t, err, inspire_service.ErrNilPool)
}

func TestHandler_DrawQuote(t *testing.T) {
	t.Parallel()

	seed := int64(42)
	pool := stubPool{
		quote: &quotes.Quote{
			Text:   "Simplicity is the ultimate sophistication.",
			Author: "Leonardo da Vinci",
		},
		size: 20,
	}

	t.Run("returns quote from pool", func(t *testing.T) {
		t.Parallel()

		h, err := inspire_service.New(pool)
		require.NoError(t, err)

		req := connect.NewRequest(
			draw_quote.DrawQuoteRequest_builder{Seed: &seed}.Build(),
		)
		res, err := h.DrawQuote(t.Context(), req)
		require.NoError(t, err)
		assert.Equal(
			t, "Simplicity is the ultimate sophistication.", res.Msg.GetQuote(),
		)
		assert.Equal(t, "Leonardo da Vinci", res.Msg.GetAuthor())
		assert.Equal(t, int32(20), res.Msg.GetPoolSize())
	})

	errTests := []struct {
		name       string
		pool       quotes.Pool
		wantErr    error
		wantStatus int
	}{
		{
			name:       "empty pool returns 500",
			pool:       stubPool{err: quotes.ErrEmptyPool},
			wantErr:    quotes.ErrEmptyPool,
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range errTests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			h, err := inspire_service.New(tt.pool)
			require.NoError(t, err)

			req := connect.NewRequest(&draw_quote.DrawQuoteRequest{})
			_, err = h.DrawQuote(t.Context(), req)
			require.Error(t, err)
			assert.ErrorIs(t, err, tt.wantErr)

			var webErr *web.Error
			require.ErrorAs(t, err, &webErr)
			assert.Equal(t, tt.wantStatus, webErr.Status)
		})
	}
}
