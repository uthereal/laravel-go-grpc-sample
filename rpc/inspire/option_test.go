package inspire_test

import (
	"context"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"laravel-go-grpc-sample/genproto/go/inspire/draw_quote"
	"laravel-go-grpc-sample/rpc/inspire"
)

func TestWithPicker(t *testing.T) {
	ctxTimeout, cancel := context.WithTimeout(
		context.Background(), 5*time.Second,
	)
	defer cancel()

	tests := []struct {
		name       string
		picker     func(n int) int
		wantAuthor string
	}{
		{
			name:       "selects deterministic index",
			picker:     func(int) int { return 1 },
			wantAuthor: "Kent Beck",
		},
		{
			name:       "out of range index falls back to zero",
			picker:     func(int) int { return 99 },
			wantAuthor: "Leonardo da Vinci",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := inspire.NewHandler(
				inspire.WithQuotes(sampleQuotes()),
				inspire.WithPicker(tt.picker),
			)
			req := connect.NewRequest(
				draw_quote.DrawQuoteRequest_builder{}.Build(),
			)
			res, err := h.DrawQuote(ctxTimeout, req)

			require.NoError(t, err)
			assert.Equal(t, tt.wantAuthor, res.Msg.GetAuthor())
		})
	}
}

func TestWithQuotes(t *testing.T) {
	ctxTimeout, cancel := context.WithTimeout(
		context.Background(), 5*time.Second,
	)
	defer cancel()

	tests := []struct {
		name       string
		quotes     []inspire.Quote
		wantPoolSz int32
	}{
		{
			name:       "overrides default quote pool and clones slice",
			quotes:     sampleQuotes(),
			wantPoolSz: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cloned := append([]inspire.Quote(nil), tt.quotes...)
			h := inspire.NewHandler(
				inspire.WithQuotes(cloned),
				inspire.WithPicker(func(int) int { return 0 }),
			)
			cloned[0].Author = "Mutated"

			req := connect.NewRequest(
				draw_quote.DrawQuoteRequest_builder{}.Build(),
			)
			res, err := h.DrawQuote(ctxTimeout, req)

			require.NoError(t, err)
			assert.Equal(t, "Leonardo da Vinci", res.Msg.GetAuthor())
			assert.Equal(t, tt.wantPoolSz, res.Msg.GetPoolSize())
		})
	}
}
