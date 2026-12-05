// Package quotes draws inspiring quotes from Laravel's built-in quote
// collection.
//
// Create a [Pool] with [New] and call [Pool.Draw] with a zero seed for random
// selection or a non-zero seed for deterministic results:
//
//	pool := quotes.New()
//	quote, total, err := pool.Draw(42)
package quotes

import (
	"cmp"
	"math/rand/v2"

	"go.laravel.com/inspiring"
)

// New constructs a Pool backed by Laravel's default quotes.
func New(opts ...Option) Pool {
	p := &defaultPool{
		quotes: inspiring.Quotes(),
	}
	for _, opt := range opts {
		opt(p)
	}
	return p
}

// Draw selects a quote from the pool and returns it with the total pool size.
func (p *defaultPool) Draw(
	seed int64,
) (quote string, total int, err error) {
	n := len(p.quotes)
	if n == 0 {
		return "", 0, ErrEmptyPool
	}

	s := cmp.Or(uint64(seed), rand.Uint64())
	return p.quotes[rand.New(rand.NewPCG(s, s)).IntN(n)], n, nil
}
