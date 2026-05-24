package Http

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// Proxy format = host:port[:username:password][:scheme]
func newProxyURL(proxy string) (*url.URL, error) {
	URL := url.URL{
		Scheme: "http",
	}

	ProxyParts := strings.Split(proxy, ":")
	switch ProxyPartsCount := len(ProxyParts); ProxyPartsCount {
	case 5:
		URL.Scheme = ProxyParts[4]

		fallthrough

	case 4, 3:
		switch ProxyPartsCount - boolToInt(ProxyPartsCount == 5) {
		case 4:
			URL.User = url.UserPassword(ProxyParts[2], ProxyParts[3])
		default:
			URL.Scheme = ProxyParts[2]
		}

		fallthrough

	case 2:
		URL.Host = fmt.Sprintf("%v:%v", ProxyParts[0], ProxyParts[1])

	default:
		return nil, errors.New("invalid format. Expected format: 'host:port[:username:password][:scheme]'")
	}

	return &URL, nil
}

func NewProxyURL(proxy string) (func(*http.Request) (*url.URL, error), error) {
	switch URL, err := newProxyURL(proxy); err {
	case nil:
		return http.ProxyURL(URL), nil
	default:
		return nil, err
	}
}
