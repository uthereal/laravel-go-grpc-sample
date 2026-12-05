package inspire_service

import "errors"

// ErrNilPool indicates that a nil quotes.Pool was passed to New.
var ErrNilPool = errors.New("quote pool cannot be nil")

// ErrNilRequest indicates that a nil Connect request was passed to the handler.
var ErrNilRequest = errors.New("draw quote request cannot be nil")
