package handlers

import (
	"net/http"
)

// TestPanicHandler is a test handler that intentionally panics
func (h *Handler) TestPanicHandler(w http.ResponseWriter, r *http.Request) {
	panic("This is a test panic to verify error handling!")
}
