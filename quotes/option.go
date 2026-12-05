package quotes

import "slices"

// Option configures a quote Pool.
type Option func(*defaultPool)

// WithQuotes overrides the default Laravel quote pool.
func WithQuotes(entries []Quote) Option {
	return func(p *defaultPool) {
		p.quotes = slices.Clone(entries)
	}
}
