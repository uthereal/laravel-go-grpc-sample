package inspire_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.laravel.com/web"

	"laravel-go-grpc-sample/genproto/go/inspire/draw_quote"
	"laravel-go-grpc-sample/rpc/inspire"
)

func TestNewHandler(t *testing.T) {
	ctxTimeout, cancel := context.WithTimeout(
		context.Background(), 5*time.Second,
	)
	defer cancel()

	tests := []struct {
		name string
	}{
		{name: "uses built-in laravel inspiring quotes by default"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := inspire.NewHandler()
			require.NotNil(t, h)

			req := connect.NewRequest(
				draw_quote.DrawQuoteRequest_builder{}.Build(),
			)
			res, err := h.DrawQuote(ctxTimeout, req)

			require.NoError(t, err)
			assert.NotEmpty(t, res.Msg.GetQuote())
			assert.NotEmpty(t, res.Msg.GetAuthor())
			assert.GreaterOrEqual(t, res.Msg.GetPoolSize(), int32(20))
		})
	}
}

func TestDefaultHandler_DrawQuote(t *testing.T) {
	tests := []struct {
		name       string
		topic      string
		pickerIdx  int
		wantQuote  string
		wantAuthor string
		wantPoolSz int32
	}{
		{
			name:       "draws full pool when topic is empty",
			topic:      "",
			pickerIdx:  2,
			wantQuote:  "Well begun is half done.",
			wantAuthor: "Aristotle",
			wantPoolSz: 3,
		},
		{
			name:       "filters pool by quote text case-insensitively",
			topic:      "SIMPLICITY",
			pickerIdx:  0,
			wantQuote:  "Simplicity is the ultimate sophistication.",
			wantAuthor: "Leonardo da Vinci",
			wantPoolSz: 1,
		},
		{
			name:       "filters pool by author name",
			topic:      "kent beck",
			pickerIdx:  0,
			wantQuote:  "Make it work, make it right, make it fast.",
			wantAuthor: "Kent Beck",
			wantPoolSz: 1,
		},
	}

	errTests := []struct {
		name       string
		cancelCtx  bool
		nilReq     bool
		quotes     []inspire.Quote
		topic      string
		wantErr    error
		wantStatus int
	}{
		{
			name:      "canceled context returns context error",
			cancelCtx: true,
			quotes:    sampleQuotes(),
			wantErr:   context.Canceled,
		},
		{
			name:       "nil request returns bad request",
			nilReq:     true,
			quotes:     sampleQuotes(),
			wantErr:    inspire.ErrNilRequest,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "empty quote pool returns internal error",
			quotes:     []inspire.Quote{},
			wantErr:    inspire.ErrEmptyPool,
			wantStatus: http.StatusInternalServerError,
		},
		{
			name:       "unmatched topic returns not found",
			quotes:     sampleQuotes(),
			topic:      "nonexistent-topic-xyz",
			wantErr:    inspire.ErrQuoteNotFound,
			wantStatus: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctxTimeout, cancel := context.WithTimeout(
				context.Background(), 5*time.Second,
			)
			defer cancel()

			h := inspire.NewHandler(
				inspire.WithQuotes(sampleQuotes()),
				inspire.WithPicker(func(int) int { return tt.pickerIdx }),
			)
			topic := tt.topic
			req := connect.NewRequest(
				draw_quote.DrawQuoteRequest_builder{Topic: &topic}.Build(),
			)

			res, err := h.DrawQuote(ctxTimeout, req)
			require.NoError(t, err)
			assert.Equal(t, tt.wantQuote, res.Msg.GetQuote())
			assert.Equal(t, tt.wantAuthor, res.Msg.GetAuthor())
			assert.Equal(t, tt.wantPoolSz, res.Msg.GetPoolSize())
		})
	}

	for _, tt := range errTests {
		t.Run(tt.name, func(t *testing.T) {
			ctxTimeout, cancel := context.WithTimeout(
				context.Background(), 5*time.Second,
			)
			defer cancel()

			if tt.cancelCtx {
				cancel()
			}

			h := inspire.NewHandler(inspire.WithQuotes(tt.quotes))
			var req *connect.Request[draw_quote.DrawQuoteRequest]
			if !tt.nilReq {
				topic := tt.topic
				req = connect.NewRequest(
					draw_quote.DrawQuoteRequest_builder{Topic: &topic}.Build(),
				)
			}

			res, err := h.DrawQuote(ctxTimeout, req)
			require.Error(t, err)
			assert.Nil(t, res)
			assert.ErrorIs(t, err, tt.wantErr)

			if tt.wantStatus > 0 {
				var webErr *web.Error
				require.ErrorAs(t, err, &webErr)
				assert.Equal(t, tt.wantStatus, webErr.Status)
			}
		})
	}
}
