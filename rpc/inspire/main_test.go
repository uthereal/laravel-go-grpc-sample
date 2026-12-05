package inspire_test

import (
	"laravel-go-grpc-sample/rpc/inspire"
)

// sampleQuotes provides a deterministic small pool for unit tests.
func sampleQuotes() []inspire.Quote {
	return []inspire.Quote{
		{
			Text:   "Simplicity is the ultimate sophistication.",
			Author: "Leonardo da Vinci",
		},
		{
			Text:   "Make it work, make it right, make it fast.",
			Author: "Kent Beck",
		},
		{
			Text:   "Well begun is half done.",
			Author: "Aristotle",
		},
	}
}
