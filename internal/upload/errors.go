package upload

// RequestError represents a client-facing API error for upload/classify requests.
type RequestError struct {
	Status  int
	Code    string
	Message string
}

func (e *RequestError) Error() string {
	return e.Message
}

func newRequestError(status int, code, message string) *RequestError {
	return &RequestError{
		Status:  status,
		Code:    code,
		Message: message,
	}
}
