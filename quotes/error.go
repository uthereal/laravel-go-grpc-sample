package quotes

import "errors"

// ErrEmptyPool indicates that the quote pool contains no entries.
var ErrEmptyPool = errors.New("quote pool is empty")
