package Http

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

type ClientMiddleware func(http.RoundTripper) http.RoundTripper

func chainClientMiddlewares(tripper http.RoundTripper, middlewares ...ClientMiddleware) http.RoundTripper {
	for Index := len(middlewares) - 1; Index >= 0; Index-- {
		tripper = middlewares[Index](tripper)
	}
	return tripper
}

func UserAgentMiddleware(userAgent string) ClientMiddleware {
	return func(next http.RoundTripper) http.RoundTripper {
		return RoundTripperWrapper(func(request *http.Request) (*http.Response, error) {
			if _, ok := request.Header["User-Agent"]; !ok {
				request.Header.Set("User-Agent", userAgent)
			}
			return next.RoundTrip(request)
		})
	}
}

//	func LoggingMiddleware(logger Logger.Logger) ClientMiddleware {
//		return func(next http.RoundTripper) http.RoundTripper {
//			return RoundTripperWrapper(func(request *http.Request) (*http.Response, error) {
//				logger.Infof("sending request: %v", request.URL.String())
//				return next.RoundTrip(request)
//			})
//		}
//	}
func NewClientMiddlewares(middlewares ...ClientMiddleware) []ClientMiddleware {
	return middlewares
}

type ClientV2 interface {
	DoNewRequest(context.Context, NewRequestParam) (*Response, error)
	AppendCookies(...*Cookie)
}

type Client struct{ *http.Client }

type NewClientParam struct {
	Timeout time.Duration

	GetCookiesData interface{}

	TLSData interface{}
	Proxy   string

	Middlewares []ClientMiddleware
}

func NewClient(param NewClientParam) (_ *Client, err error) {
	Client := Client{&http.Client{
		CheckRedirect: func(*http.Request, []*http.Request) error { return nil },
		Transport:     &http.Transport{},
		Timeout:       param.Timeout,
	}}
	if Client.Jar, err = NewCookieJar(param.GetCookiesData); err != nil {
		return nil, fmt.Errorf("failed to create new cookie jar: %v", err)
	}

	if param.Proxy != "" {
		if Client.Transport.(*http.Transport).Proxy, err = NewProxyURL(param.Proxy); err != nil {
			return nil, fmt.Errorf("failed to create proxy_url: %v", err)
		}
	}
	if param.Middlewares != nil {
		Client.Transport = chainClientMiddlewares(Client.Transport, param.Middlewares...)
	}

	return &Client, nil
}

func (c *Client) DoNewRequest(ctx context.Context, param NewRequestParam) (*Response, error) {
	return DoNewRequest(ctx, param, c.Client)
}

func (c *Client) GetCookieByName(url *url.URL, name string) *http.Cookie {
	for _, Cookie := range c.Jar.Cookies(url) {
		if Cookie.Name == name {
			return Cookie
		}
	}
	return nil
}
func (c *Client) AppendCookies(cookies ...*Cookie) {
	c.Jar.(*CookieJar).AppendCookies(cookies...)
}

// ========================================================================================================

// type TlsClient struct{ tls_client.HttpClient }

// type NewTlsClientParam struct {
// 	Timeout time.Duration

// 	GetCookiesData interface{}

// 	TLSData interface{}
// 	Proxy   string

// 	Middlewares []ClientMiddleware
// }

// func NewTlsClient(param NewTlsClientParam) (_ *TlsClient, err error) {
// 	HttpClient, err := tls_client.NewHttpClient(nil)

// 	Client := TlsClient{&http.Client{
// 		CheckRedirect: func(*http.Request, []*http.Request) error { return nil },
// 		Transport:     &http.Transport{},
// 		Timeout:       param.Timeout,
// 	}}
// 	if Client.Jar, err = NewCookieJar(param.GetCookiesData); err != nil {
// 		return nil, fmt.Errorf("failed to create new cookie jar: %v", err)
// 	}

// 	if param.TLSData != nil {
// 		if Client.Transport.(*http.Transport).TLSClientConfig, err = TLS.ClientConfig(param.TLSData); err != nil {
// 			return nil, fmt.Errorf("failed to load tls client config: %v", err)
// 		}
// 	}
// 	if param.Proxy != "" {
// 		if Client.Transport.(*http.Transport).Proxy, err = NewProxyURL(param.Proxy); err != nil {
// 			return nil, fmt.Errorf("failed to create proxy_url: %v", err)
// 		}
// 	}
// 	if param.Middlewares != nil {
// 		Client.Transport = chainClientMiddlewares(Client.Transport, param.Middlewares...)
// 	}

// 	return &Client, nil
// }

// func (c *Client) DoNewRequest(ctx context.Context, param NewRequestParam) (*Response, error) {
// 	return DoNewRequest(ctx, param, c.Client)
// }

// func (c *Client) GetCookieByName(url *url.URL, name string) *http.Cookie {
// 	for _, Cookie := range c.Jar.Cookies(url) {
// 		if Cookie.Name == name {
// 			return Cookie
// 		}
// 	}
// 	return nil
// }
// func (c *Client) AppendCookies(cookies ...*Cookie) {
// 	c.Jar.(*CookieJar).AppendCookies(cookies...)
// }
