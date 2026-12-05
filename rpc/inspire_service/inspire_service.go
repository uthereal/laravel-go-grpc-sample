// Package inspire_service implements the InspireService ConnectRPC handler.
//
// Construct a handler with [New] backed by a [quotes.Pool] and mount it onto
// Laravel's router with pkg/router:
//
//	handler, err := inspire_service.New(quotes.New())
package inspire_service

import (
	"context"
	"errors"
	"net/http"

	"connectrpc.com/connect"
	"go.laravel.com/web"

	"laravel-go-grpc-sample/genproto/go/inspire/draw_quote"
	"laravel-go-grpc-sample/genproto/go/inspire/inspireconnect"
	"laravel-go-grpc-sample/quotes"
)

// ErrNilPool indicates that a nil quotes.Pool was passed to New.
var ErrNilPool = errors.New("quote pool cannot be nil")

// defaultHandler implements inspireconnect.InspireServiceHandler.
type defaultHandler struct {
	pool quotes.Pool
}

// New constructs an InspireServiceHandler backed by pool.
func New(pool quotes.Pool) (inspireconnect.InspireServiceHandler, error) {
	if pool == nil {
		return nil, ErrNilPool
	}
	return &defaultHandler{pool: pool}, nil
}

// DrawQuote draws a quote from the pool using an optional deterministic seed.
func (h *defaultHandler) DrawQuote(
	_ context.Context, req *connect.Request[draw_quote.DrawQuoteRequest],
) (*connect.Response[draw_quote.DrawQuoteResponse], error) {
	selected, total, err := h.pool.Draw(req.Msg.GetSeed())
	if err != nil {
		return nil, &web.Error{
			Status:  http.StatusInternalServerError,
			Message: err.Error(),
			Err:     err,
		}
	}

	msg := draw_quote.DrawQuoteResponse_builder{
		Quote:    &selected.Text,
		Author:   &selected.Author,
		PoolSize: new(int32(total)),
	}.Build()
	return connect.NewResponse(msg), nil
}
