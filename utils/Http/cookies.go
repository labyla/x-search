package Http

import (
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"

	"github.com/labyla/x-search/utils/Json"
)

type CookieJar struct {
	*cookiejar.Jar
}

func NewCookieJar(getCookiesData interface{}) (_ *CookieJar, err error) {
	RawCookieJar, err := cookiejar.New(nil)
	if err != nil {
		return nil, err
	}
	if getCookiesData != nil {
		Cookies, err := GetCookies(getCookiesData)
		if err != nil {
			return nil, fmt.Errorf("failed to get cookies: %v", err)
		}
		for Url, Cookies := range Cookies.ToJarCookies() {
			RawCookieJar.SetCookies(&Url, Cookies)
		}
	}

	return &CookieJar{
		Jar: RawCookieJar,
	}, nil
}

func (j *CookieJar) AppendCookies(cookies ...*Cookie) {
	for _, Cookie := range cookies {
		URL := Cookie.ToUrl()
		j.SetCookies(URL, append(j.Cookies(URL), Cookie.ToHttpCookie()))
	}
}

// ================================================================================

func SameSiteFromString(sameSite string) http.SameSite {
	return map[string]http.SameSite{
		"DEFAULT": http.SameSiteDefaultMode,
		"LAX":     http.SameSiteLaxMode,
		"STRICT":  http.SameSiteStrictMode,
		"NONE":    http.SameSiteNoneMode,
	}[strings.ToUpper(sameSite)]
}

type Cookie struct {
	Domain   string `json:"domain"`
	HttpOnly bool   `json:"httpOnly"`
	Name     string `json:"name"`
	Path     string `json:"path"`
	SameSite string `json:"sameSite"`
	Secure   bool   `json:"secure"`
	Value    string `json:"value"`
}

func (c *Cookie) ToUrl() *url.URL {
	URL := url.URL{
		Scheme: "http",
		Host:   c.Domain,
		Path:   c.Path,
	}
	if c.Secure {
		URL.Scheme = "https"
	}

	return &URL
}

func (c *Cookie) ToHttpCookie() *http.Cookie {
	return &http.Cookie{
		Name:  c.Name,
		Value: c.Value,

		Path:   c.Path,
		Domain: c.Domain,

		Secure:   c.Secure,
		HttpOnly: c.HttpOnly,
		SameSite: SameSiteFromString(c.SameSite),
	}
}

type Cookies []*Cookie

func GetCookies(data interface{}) (Cookies Cookies, _ error) {
	return Cookies, Json.DecodeFrom(data, &Cookies)
}

func (c Cookies) ToHttpCookies() []*http.Cookie {
	HttpCookies := make([]*http.Cookie, len(c))
	for Index := range c {
		HttpCookies[Index] = c[Index].ToHttpCookie()
	}
	return HttpCookies
}

func (c Cookies) ToJarCookies() map[url.URL][]*http.Cookie {
	JarCookies := make(map[url.URL][]*http.Cookie)

	for Index := range c {
		URL := c[Index].ToUrl()
		JarCookies[*URL] = append(JarCookies[*URL], c[Index].ToHttpCookie())
	}

	return JarCookies
}
