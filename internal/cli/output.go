package cli

import (
	"encoding/json"
	"fmt"
	"io"
)

type successResponse struct {
	OK   bool `json:"ok"`
	Data any  `json:"data"`
}

type errorResponse struct {
	OK    bool      `json:"ok"`
	Error errorData `json:"error"`
}

type errorData struct {
	Message string `json:"message"`
	Code    string `json:"code,omitempty"`
}

type codedError struct {
	code    string
	message string
}

func newCodedError(code string, message string) error {
	return codedError{
		code:    code,
		message: message,
	}
}

func (e codedError) Error() string {
	return e.message
}

func writeJSON(w io.Writer, value any) error {
	Encoder := json.NewEncoder(w)
	Encoder.SetIndent("", "  ")
	return Encoder.Encode(value)
}

func writeSuccess(w io.Writer, data any) error {
	return writeJSON(w, successResponse{
		OK:   true,
		Data: data,
	})
}

func writeError(w io.Writer, err error) error {
	if err == nil {
		err = fmt.Errorf("unknown error")
	}
	Error := errorData{
		Message: err.Error(),
	}
	if Coded, ok := err.(codedError); ok {
		Error.Code = Coded.code
	}
	return writeJSON(w, errorResponse{
		OK:    false,
		Error: Error,
	})
}
