package errors

import (
	"fmt"
)

type Err struct {
	Code    int `json:"code"`
	Message string `json:"message"`
}

func (err *Err) Error() string {
	return fmt.Sprintf("[%d]: %s", err.Code, err.Message)
}

func CreateError(code int, message string) *Err {
	return &Err{Code: code, Message: message}
}
