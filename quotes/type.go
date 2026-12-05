package quotes

// Quote represents an inspiring quotation and its attribution author.
type Quote struct {
	Text   string `json:"text"`
	Author string `json:"author"`
}

// Pool draws inspiring quotes from a configured quote collection.
type Pool interface {
	// Draw selects a quote and returns it along with the total pool size.
	// A non-zero seed produces deterministic selection.
	Draw(seed int64) (quote *Quote, total int, err error)
}

// defaultPool implements Pool over an in-memory slice of quotes.
type defaultPool struct {
	quotes []Quote
}
