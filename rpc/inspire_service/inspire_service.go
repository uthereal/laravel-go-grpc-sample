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
	"go.laravel.com/auth"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"laravel-go-grpc-sample/genproto/go/inspire/draw_quote"
	"laravel-go-grpc-sample/genproto/go/inspire/inspireconnect"
	"laravel-go-grpc-sample/policies"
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

// DrawQuote authorizes guest callers, validates optional seed, and draws a
// quote from the pool.
func (h *defaultHandler) DrawQuote(
	ctx context.Context, req *connect.Request[draw_quote.DrawQuoteRequest],
) (*connect.Response[draw_quote.DrawQuoteResponse], error) {
	if err := auth.Authorize(ctx, policies.DrawQuote()); err != nil {
		return nil, err
	}

	in := struct {
		Seed *int64 `json:"seed"`
	}{}
	if req.Msg.HasSeed() {
		in.Seed = new(req.Msg.GetSeed())
	}

	errs, err := validation.Validate(
		ctx, &in,
		rule.Field(&in.Seed, rule.Between(1, 100)),
	)
	if err != nil {
		return nil, err
	}
	if len(errs) > 0 {
		return nil, &web.Error{
			Status:  http.StatusUnprocessableEntity,
			Message: errs[0].Messages[0],
		}
	}

	quote, total, err := h.pool.Draw(req.Msg.GetSeed())
	if err != nil {
		return nil, &web.Error{
			Status:  http.StatusInternalServerError,
			Message: err.Error(),
			Err:     err,
		}
	}

	msg := draw_quote.DrawQuoteResponse_builder{
		Quote:    &quote,
		PoolSize: new(int32(total)),
	}.Build()
	return connect.NewResponse(msg), nil
}
