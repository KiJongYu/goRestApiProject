package exception

import (
	"fmt"
)

type Error struct {
	Code    string
	Message string
}

func (e *Error) Error() string {
	return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}

func newError(code, message string) *Error {
	return &Error{
		Code:    code,
		Message: message,
	}
}
