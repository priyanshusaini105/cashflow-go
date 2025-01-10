package errors

// ErrorJSON is a struct which describes the errors returned to the client
type ErrorJSON struct {
	Code    string       `json:"code"`
	Message string       `json:"message"`
	Errors  []ErrorField `json:"errors,omitempty"`
}

// ErrorField gives specific information about what was wrong in each field
type ErrorField struct {
	Message string
	Field   string
}

// Error codes
const (
	InvalidInput = "INVALID_INPUT"
	NotFound     = "NOT_FOUND"
)

// NewErrorInvalidInput returns an initialised error with code INVALID_INPUT
func NewErrorInvalidInput(message string, errors []ErrorField) ErrorJSON {
	return ErrorJSON{InvalidInput, message, errors}
}

// NewErrorNotFound returns an initialised error with code NOT_FOUND
func NewErrorNotFound(message string) ErrorJSON {
	return ErrorJSON{NotFound, message, nil}
}
