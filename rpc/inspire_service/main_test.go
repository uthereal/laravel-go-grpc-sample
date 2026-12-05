package inspire_service_test

// stubPool is a test double for quotes.Pool.
type stubPool struct {
	quote string
	size  int
	err   error
}

// Draw returns the configured stub quote, size, and error.
func (s stubPool) Draw(_ int64) (quote string, total int, err error) {
	return s.quote, s.size, s.err
}
