package domain

type Error struct {
	// Code    int    `json:"code"`
	Message string `json:"message"`
}

func NewError(message string) *Error {
	return &Error{
		// Code:    code,
		Message: message,
	}
}
