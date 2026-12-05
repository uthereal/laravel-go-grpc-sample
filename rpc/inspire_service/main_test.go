package inspire_service_test

import "laravel-go-grpc-sample/quotes"

// stubPool is a test double for quotes.Pool.
type stubPool struct {
	quote quotes.Quote
	size  int
	err   error
}

// Draw returns the configured stub quote, size, and error.
func (s stubPool) Draw(_ int64) (quotes.Quote, int, error) {
	return s.quote, s.size, s.err
}
