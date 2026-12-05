package inspire

import "errors"

// ErrNilRequest indicates that a nil Connect request was passed to the handler.
var ErrNilRequest = errors.New("draw quote request cannot be nil")

// ErrEmptyPool indicates that the configured quote pool contains no entries.
var ErrEmptyPool = errors.New("quote pool is empty")

// ErrQuoteNotFound indicates that no quote matched the requested topic filter.
var ErrQuoteNotFound = errors.New("no quotes match requested topic")
