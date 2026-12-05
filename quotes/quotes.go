// Package quotes parses and draws inspiring quotes from Laravel's built-in
// quote collection.
//
// Create a [Pool] with [New] and call [Pool.Draw] with a zero seed for random
// selection or a non-zero seed for deterministic results:
//
//	pool := quotes.New()
//	q, size, err := pool.Draw(42)
package quotes

import (
	"math/rand/v2"
	"strings"

	"go.laravel.com/inspiring"
)

// New constructs a Pool backed by Laravel's default quotes.
func New(opts ...Option) Pool {
	p := &defaultPool{
		quotes: parseQuotes(inspiring.Quotes()),
	}
	for _, opt := range opts {
		opt(p)
	}
	return p
}

// Draw selects a quote from the pool and returns it with the total pool size.
func (p *defaultPool) Draw(
	seed int64,
) (quote *Quote, total int, err error) {
	n := len(p.quotes)
	if n == 0 {
		return nil, 0, ErrEmptyPool
	}

	var idx int
	if seed != 0 {
		rng := rand.New(rand.NewPCG(uint64(seed), uint64(seed)))
		idx = rng.IntN(n)
	} else {
		idx = rand.IntN(n)
	}
	selected := p.quotes[idx]
	return &selected, n, nil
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
