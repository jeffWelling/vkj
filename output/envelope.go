package output

import (
	"encoding/json"
	"io"
)

// Meta holds pagination and action metadata for response envelopes.
type Meta struct {
	Total      int    `json:"total,omitempty"`
	Page       int    `json:"page,omitempty"`
	PerPage    int    `json:"per_page,omitempty"`
	TotalPages int    `json:"total_pages,omitempty"`
	Action     string `json:"action,omitempty"`
}

// Envelope is the top-level JSON wrapper for all CLI output.
type Envelope struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Meta    *Meta       `json:"meta,omitempty"`
	Error   *APIError   `json:"error,omitempty"`
}

// WriteSuccess encodes a success envelope as indented JSON to w.
func WriteSuccess(w io.Writer, data interface{}, meta *Meta) error {
	env := Envelope{
		Success: true,
		Data:    data,
		Meta:    meta,
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(env)
}

// WriteError encodes an error envelope as indented JSON to w.
// Errors are written on a best-effort basis; encoding failures are silently dropped.
func WriteError(w io.Writer, apiErr *APIError) {
	env := Envelope{
		Success: false,
		Error:   apiErr,
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	_ = enc.Encode(env)
}
