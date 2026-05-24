package Http

import (
	"io"
	"net/http"

	"github.com/labyla/x-search/utils/Json"
)

type Response struct{ *http.Response }

func NewResponse(response *http.Response) *Response {
	return &Response{Response: response}
}

func (r *Response) ReadBodyAll() ([]byte, error) {
	return io.ReadAll(r.Body)
}

func (r *Response) ReadBodyJson(v any) error {
	return Json.DecodeFromReader(r.Body, v)
}
func (r *Response) ReadBodyJsonRaw() (Data map[string]interface{}, _ error) {
	return Data, r.ReadBodyJson(&Data)
}

func (r *Response) ReadBodyString() (string, error) {
	Body, err := io.ReadAll(r.Body)
	return string(Body), err
}
func (r *Response) ReadBodyStringRaw() string {
	Body, _ := r.ReadBodyString()
	return Body
}
