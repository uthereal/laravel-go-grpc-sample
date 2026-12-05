package inspire

import (
	"context"
	"net/http"
	"strings"

	"connectrpc.com/connect"
	"go.laravel.com/web"

	"laravel-go-grpc-sample/genproto/go/inspire/draw_quote"
	"laravel-go-grpc-sample/genproto/go/inspire/inspireconnect"
)

// NewHandler constructs an InspireServiceHandler backed by Laravel quotes.
func NewHandler(opts ...Option) inspireconnect.InspireServiceHandler {
	cfg := defaultConfig(opts...)
	return &defaultHandler{
		quotes: cfg.quotes,
		picker: cfg.picker,
	}
}

// DrawQuote selects an inspiring quote from the pool and returns it.
func (h *defaultHandler) DrawQuote(
	ctx context.Context, req *connect.Request[draw_quote.DrawQuoteRequest],
) (*connect.Response[draw_quote.DrawQuoteResponse], error) {
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if req == nil || req.Msg == nil {
		return nil, &web.Error{
			Status:  http.StatusBadRequest,
			Message: ErrNilRequest.Error(),
			Err:     ErrNilRequest,
		}
	}
	if len(h.quotes) == 0 {
		return nil, &web.Error{
			Status:  http.StatusInternalServerError,
			Message: ErrEmptyPool.Error(),
			Err:     ErrEmptyPool,
		}
	}

	pool := filterQuotes(h.quotes, req.Msg.GetTopic())
	if len(pool) == 0 {
		return nil, &web.Error{
			Status:  http.StatusNotFound,
			Message: ErrQuoteNotFound.Error(),
			Err:     ErrQuoteNotFound,
		}
	}

	idx := h.selectIndex(len(pool))
	selected := pool[idx]
	poolSize := int32(len(pool))

	msg := draw_quote.DrawQuoteResponse_builder{
		Quote:    &selected.Text,
		Author:   &selected.Author,
		PoolSize: &poolSize,
	}.Build()
	return connect.NewResponse(msg), nil
}

// selectIndex picks a safe slice index in [0, n) using the configured picker.
func (h *defaultHandler) selectIndex(n int) int {
	if n <= 1 || h.picker == nil {
		return 0
	}
	idx := h.picker(n)
	if idx < 0 || idx >= n {
		return 0
	}
	return idx
}

// parseQuotes splits Laravel "Quote - Author" entries into Quote values.
func parseQuotes(entries []string) []Quote {
	parsed := make([]Quote, 0, len(entries))
	for _, entry := range entries {
		trimmed := strings.TrimSpace(entry)
		if trimmed == "" {
			continue
		}
		sep := strings.LastIndex(trimmed, " - ")
		if sep < 0 {
			parsed = append(parsed, Quote{Text: trimmed, Author: "Unknown"})
			continue
		}
		text := strings.TrimSpace(trimmed[:sep])
		author := strings.TrimSpace(trimmed[sep+3:])
		if author == "" {
			author = "Unknown"
		}
		parsed = append(parsed, Quote{Text: text, Author: author})
	}
	return parsed
}

// filterQuotes returns entries whose quote or author contains topic.
func filterQuotes(quotes []Quote, topic string) []Quote {
	needle := strings.ToLower(strings.TrimSpace(topic))
	if needle == "" {
		return quotes
	}

	matched := make([]Quote, 0, len(quotes))
	for i := range quotes {
		textMatch := strings.Contains(strings.ToLower(quotes[i].Text), needle)
		authorMatch := strings.Contains(
			strings.ToLower(quotes[i].Author), needle,
		)
		if textMatch || authorMatch {
			matched = append(matched, quotes[i])
		}
	}
	return matched
}
