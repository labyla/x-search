package Http

import (
	"fmt"
	"net/http"
	"net/url"
)

type RoundTripperWrapper func(*http.Request) (*http.Response, error)

func (t RoundTripperWrapper) RoundTrip(request *http.Request) (*http.Response, error) {
	return t(request)
}

// ======================================================

type Headers map[string]string

func (h Headers) Set(key, value string) Headers {
	if h == nil {
		h = make(Headers)
	}
	h[key] = value
	return h
}
func (h Headers) Get(key string) (string, bool) {
	Value, ok := h[key]
	return Value, ok
}

func (h Headers) Convert() http.Header {
	if h == nil {
		return nil
	}

	var (
		Header = make(http.Header)
	)
	for Key, Value := range h {
		Header.Set(Key, Value)
	}
	return Header
}

// ======================================================

type Query map[any]any

func (q Query) Set(key, value any) Query {
	if q == nil {
		q = make(Query)
	}
	q[key] = value
	return q
}
func (q Query) Get(key any) (any, bool) {
	Value, ok := q[key]
	return Value, ok
}

func (q Query) Encode() string {
	var (
		Query = make(url.Values, len(q))
	)
	for Key, Value := range q {
		Query[fmt.Sprint(Key)] = []string{fmt.Sprint(Value)}
	}
	return Query.Encode()
}
