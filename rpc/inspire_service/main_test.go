package inspire_service_test

import "laravel-go-grpc-sample/quotes"

// stubPool is a test double for quotes.Pool.
type stubPool struct {
	quote *quotes.Quote
	size  int
	err   error
}

// Draw returns the configured stub quote, size, and error.
func (s stubPool) Draw(_ int64) (quote *quotes.Quote, total int, err error) {
	return s.quote, s.size, s.err
}
