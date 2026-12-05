package inspire

import (
	"math/rand/v2"
	"slices"

	"go.laravel.com/inspiring"
)

// Option configures an InspireService handler.
type Option func(*handlerConfig)

// WithPicker sets the random index selector used to pick a quote from n items.
func WithPicker(fn func(n int) int) Option {
	return func(cfg *handlerConfig) {
		cfg.picker = fn
	}
}

// WithQuotes overrides the default quote pool used by the handler.
func WithQuotes(quotes []Quote) Option {
	return func(cfg *handlerConfig) {
		cfg.quotes = slices.Clone(quotes)
	}
}

// defaultConfig builds a handlerConfig with defaults and applies opts.
func defaultConfig(opts ...Option) handlerConfig {
	cfg := handlerConfig{
		quotes: parseQuotes(inspiring.Quotes()),
		picker: rand.IntN,
	}
	for _, opt := range opts {
		opt(&cfg)
	}
	return cfg
}
