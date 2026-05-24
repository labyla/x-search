package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

const (
	errorCodeConfigNotFound       = "CONFIG_NOT_FOUND"
	errorCodeInvalidCookiesFormat = "INVALID_COOKIES_FORMAT"
	errorCodeCookiesEmpty         = "COOKIES_EMPTY"
)

type cookiePair struct {
	Name  string
	Value string
}

type browserCookie struct {
	Name   string `json:"name"`
	Value  string `json:"value"`
	Domain string `json:"domain"`
}

type browserCookieObject struct {
	Cookies []browserCookie `json:"cookies"`
}

func importCookies(path string, stdin io.Reader) (string, int, string, error) {
	Source := "file"
	var Data []byte
	var err error

	if path == "-" {
		Source = "stdin"
		Data, err = io.ReadAll(stdin)
	} else {
		Data, err = os.ReadFile(path)
	}
	if err != nil {
		return "", 0, Source, err
	}

	CookieHeader, Count, err := parseCookiesInput(Data)
	return CookieHeader, Count, Source, err
}

func parseCookiesInput(data []byte) (string, int, error) {
	Trimmed := bytes.TrimSpace(data)
	if len(Trimmed) == 0 {
		return "", 0, newCodedError(errorCodeCookiesEmpty, "no valid cookies found")
	}

	switch Trimmed[0] {
	case '{', '[':
		return parseCookieJSON(Trimmed)
	default:
		Pairs := parseCookieHeaderPairs(string(Trimmed))
		if len(Pairs) == 0 {
			return "", 0, newCodedError(errorCodeCookiesEmpty, "no valid cookies found")
		}
		return formatCookieHeader(Pairs), len(Pairs), nil
	}
}

func parseCookieJSON(data []byte) (string, int, error) {
	var Cookies []browserCookie

	switch data[0] {
	case '{':
		var Object browserCookieObject
		if err := json.Unmarshal(data, &Object); err != nil {
			return "", 0, newCodedError(errorCodeInvalidCookiesFormat, "invalid cookies JSON")
		}
		Cookies = Object.Cookies
	case '[':
		if err := json.Unmarshal(data, &Cookies); err != nil {
			return "", 0, newCodedError(errorCodeInvalidCookiesFormat, "invalid cookies JSON")
		}
	default:
		return "", 0, newCodedError(errorCodeInvalidCookiesFormat, "invalid cookies JSON")
	}

	Pairs := cookiePairsFromBrowserCookies(Cookies)
	if len(Pairs) == 0 {
		return "", 0, newCodedError(errorCodeCookiesEmpty, "no valid cookies found")
	}
	return formatCookieHeader(Pairs), len(Pairs), nil
}

func cookiePairsFromBrowserCookies(cookies []browserCookie) []cookiePair {
	Pairs := make([]cookiePair, 0, len(cookies))
	for _, Cookie := range cookies {
		Name := strings.TrimSpace(Cookie.Name)
		Value := strings.TrimSpace(Cookie.Value)
		if Name == "" || Value == "" {
			continue
		}

		Domain := strings.ToLower(strings.TrimSpace(Cookie.Domain))
		if Domain != "" && !strings.Contains(Domain, "x.com") && !strings.Contains(Domain, "twitter.com") {
			continue
		}

		Pairs = append(Pairs, cookiePair{
			Name:  Name,
			Value: Value,
		})
	}
	return Pairs
}

func parseCookieHeaderPairs(header string) []cookiePair {
	Parts := strings.Split(header, ";")
	Pairs := make([]cookiePair, 0, len(Parts))

	for _, Part := range Parts {
		Name, Value, OK := strings.Cut(Part, "=")
		if !OK {
			continue
		}
		Name = strings.TrimSpace(Name)
		Value = strings.TrimSpace(Value)
		if Name == "" || Value == "" {
			continue
		}
		Pairs = append(Pairs, cookiePair{
			Name:  Name,
			Value: Value,
		})
	}
	return Pairs
}

func formatCookieHeader(pairs []cookiePair) string {
	Parts := make([]string, 0, len(pairs))
	for _, Pair := range pairs {
		Parts = append(Parts, fmt.Sprintf("%s=%s", Pair.Name, Pair.Value))
	}
	return strings.Join(Parts, "; ")
}

func configNotFoundError(path string) error {
	return newCodedError(errorCodeConfigNotFound, fmt.Sprintf("config not found at %s; run xsearch config init", path))
}

func isConfigNotFound(err error) bool {
	return errors.Is(err, os.ErrNotExist)
}
