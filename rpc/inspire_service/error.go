package inspire_service

import "errors"

// ErrNilPool indicates that a nil quotes.Pool was passed to New.
var ErrNilPool = errors.New("quote pool cannot be nil")
