package inspire_service

import "laravel-go-grpc-sample/quotes"

// defaultHandler implements inspireconnect.InspireServiceHandler.
type defaultHandler struct {
	pool quotes.Pool
}
