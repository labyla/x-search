package Http

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type Body any

func ConvertBody(body Body) (io.Reader, error) {
	switch Body := body.(type) {
	case nil:
		return nil, nil
	case io.Reader:
		return Body, nil
	case string:
		return bytes.NewBufferString(Body), nil
	case []byte:
		return bytes.NewBuffer(Body), nil
	default:
		switch Data, err := json.Marshal(Body); err {
		case nil:
			return bytes.NewBuffer(Data), nil
		default:
			return nil, fmt.Errorf("failed to marshal json layout: %v", err)
		}
	}
}

type NewRequestParam struct {
	Method  string
	Url     string
	Body    Body
	Headers Headers
	Query   Query
}

func NewRequest(ctx context.Context, param NewRequestParam) (*http.Request, error) {
	Body, err := ConvertBody(param.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to convert body: %v", err)
	}

	Request, err := http.NewRequestWithContext(ctx, param.Method, param.Url, Body)
	if err != nil {
		return nil, err
	}
	Request.Header, Request.URL.RawQuery = param.Headers.Convert(), param.Query.Encode()

	return Request, nil
}

type httpClient interface {
	Do(*http.Request) (*http.Response, error)
}

func DoNewRequest(ctx context.Context, param NewRequestParam, httpClient httpClient) (*Response, error) {
	Request, err := NewRequest(ctx, param)
	if err != nil {
		return nil, err
	}

	if httpClient == nil {
		httpClient = http.DefaultClient
	}
	Response, err := httpClient.Do(Request)
	return NewResponse(Response), err
}

// =============================================================================

type requestWrapper struct{ *http.Request }

func RequestWrapper(request *http.Request) *requestWrapper {
	return &requestWrapper{request}
}

func (r *requestWrapper) QuerySet(key, value any) *requestWrapper {
	if r.URL.RawQuery != "" {
		r.URL.RawQuery = r.URL.RawQuery + "&"
	}
	r.URL.RawQuery = r.URL.RawQuery + fmt.Sprintf("%v=%v", key, value)
	return r
}
