package inspire

// Quote represents an inspiring quotation and its attribution author.
type Quote struct {
	Text   string `json:"text"`
	Author string `json:"author"`
}

// handlerConfig holds configuration options for the InspireService handler.
type handlerConfig struct {
	quotes []Quote
	picker func(n int) int
}

// defaultHandler implements inspireconnect.InspireServiceHandler.
type defaultHandler struct {
	quotes []Quote
	picker func(n int) int
}
