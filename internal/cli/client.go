package cli

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	xsearch "github.com/labyla/x-search"
	"github.com/labyla/x-search/utils/Http"
)

func newClient(ctx context.Context, config Config) (*xsearch.Client, error) {
	if strings.TrimSpace(config.Auth.Cookies) == "" {
		return nil, errors.New("auth is not configured; set auth.cookies first")
	}

	Timeout := time.Duration(defaultTimeoutSeconds) * time.Second
	if Timeout <= 0 {
		Timeout = defaultTimeoutSeconds * time.Second
	}

	CookieData, err := cookieHeaderToCookieJarData(config.Auth.Cookies)
	if err != nil {
		return nil, err
	}

	HttpClientParam := Http.NewClientParam{
		Timeout:        Timeout,
		GetCookiesData: CookieData,
		Proxy:          config.Network.Proxy,
	}
	if config.Network.UserAgent != "" {
		HttpClientParam.Middlewares = Http.NewClientMiddlewares(
			Http.UserAgentMiddleware(config.Network.UserAgent),
		)
	}

	return xsearch.NewClient(ctx, xsearch.NewClientParam{
		HttpClientParam: HttpClientParam,
	})
}

func cookieHeaderToCookieJarData(header string) (string, error) {
	Cookies := parseCookieHeaderPairs(header)
	if len(Cookies) == 0 {
		return "", newCodedError(errorCodeCookiesEmpty, "no valid cookies found")
	}

	Data := make([]Http.Cookie, 0, len(Cookies))
	for _, Cookie := range Cookies {
		Data = append(Data, Http.Cookie{
			Domain: ".x.com",
			Name:   Cookie.Name,
			Path:   "/",
			Secure: true,
			Value:  Cookie.Value,
		})
	}

	Encoded, err := json.Marshal(Data)
	if err != nil {
		return "", err
	}
	return string(Encoded), nil
}
