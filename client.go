package xsearch

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/labyla/x-search/utils/Http"
	"github.com/labyla/x-search/utils/Map"
)

const (
	authorizationHeader = "authorization"
	authorizationToken  = "Bearer AAAAAAAAAAAAAAAAAAAAANRILgAAAAAAnNwIzUejRCOuH5E6I8xnZz4puTs%3D1Zv7ttfk8LF81IUq16cHjhLTvJu4FA33AGWWjCpTnA"

	csrfTokenCookie = "ct0"
	csrfTokenHeader = "x-csrf-token"

	xClientTransactionIDHeader = "x-client-transaction-id"
	xTwitterActiveUserHeader   = "x-twitter-active-user"
	xTwitterAuthTypeHeader     = "x-twitter-auth-type"
	xTwitterClientLangHeader   = "x-twitter-client-language"
	refererHeader              = "referer"

	searchTimelineOperationName = "SearchTimeline"
	searchTimelineFallbackID    = "R0u1RWRf748KzyGBXvOYRA"
	tweetDetailOperationName    = "TweetDetail"
	tweetDetailFallbackID       = "QrLp7AR-eMyamw8D1N9l6A"
)

type authorizationData struct {
	CsrfToken string
}

type Client struct {
	httpClient *Http.Client
	authData   authorizationData
	runtime    clientRuntimeState
}

type NewClientParam struct {
	HttpClientParam     Http.NewClientParam
	AuthorizationMethod AuthorizationMethod
}

func NewClient(ctx context.Context, param NewClientParam) (_ *Client, err error) {
	Client := Client{}
	if Client.httpClient, err = Http.NewClient(param.HttpClientParam); err != nil {
		return nil, fmt.Errorf("failed to create new http client: %v", err)
	}
	if err := Client.Authorize(ctx, param.AuthorizationMethod); err != nil {
		return nil, fmt.Errorf("failed to authorize: %v", err)
	}
	return &Client, nil
}

func (c *Client) getCookies() []*http.Cookie {
	return c.httpClient.Jar.Cookies(&url.URL{Scheme: "https", Host: "x.com"})
}
func (c *Client) doNewRequest(ctx context.Context, param Http.NewRequestParam) (*Http.Response, error) {
	if param.Headers == nil {
		param.Headers = make(Http.Headers)
	}
	setHeaderIfMissing(param.Headers, authorizationHeader, authorizationToken)
	setHeaderIfMissing(param.Headers, csrfTokenHeader, c.authData.CsrfToken)

	if RequestURL, err := url.Parse(param.Url); err == nil && strings.EqualFold(RequestURL.Host, "x.com") {
		setHeaderIfMissing(param.Headers, xTwitterActiveUserHeader, "yes")
		setHeaderIfMissing(param.Headers, xTwitterAuthTypeHeader, "OAuth2Session")
		setHeaderIfMissing(param.Headers, xTwitterClientLangHeader, "en")
		setHeaderIfMissing(param.Headers, refererHeader, "https://x.com")

		if strings.HasPrefix(RequestURL.Path, "/i/api/graphql/") {
			if _, hasTransactionID := getHeader(param.Headers, xClientTransactionIDHeader); !hasTransactionID {
				switch TransactionID, err := c.getTransactionID(ctx, param.Method, RequestURL.Path); {
				case err == nil && TransactionID != "":
					param.Headers[xClientTransactionIDHeader] = TransactionID
				case err != nil:
					return nil, fmt.Errorf("failed to get transaction id: %v", err)
				}
			}
		}
	}
	return c.httpClient.DoNewRequest(ctx, param)
}

type AuthorizationMethodAuthToken struct {
	AuthToken string
}
type AuthorizationMethod interface{}

func (c *Client) Authorize(ctx context.Context, method AuthorizationMethod) error {
	switch Method := method.(type) {
	case nil:

	case AuthorizationMethodAuthToken:
		c.httpClient.AppendCookies(&Http.Cookie{
			Domain:   "x.com",
			HttpOnly: false,
			Name:     "auth_token",
			Path:     "/",
			Secure:   true,
			Value:    Method.AuthToken,
		})

		Response, err := c.httpClient.DoNewRequest(ctx, Http.NewRequestParam{
			Method: http.MethodGet,
			Url:    "https://x.com",
		})
		if err != nil {
			return err
		}
		if Response.StatusCode != http.StatusOK {
			return fmt.Errorf("unexpected status code: %v", Response.StatusCode)
		}

	default:
		return fmt.Errorf("invalid method: %T", method)
	}

	for _, Cookie := range c.getCookies() {
		if Cookie.Name == csrfTokenCookie {
			c.authData.CsrfToken = Cookie.Value
		}
	}
	if c.authData.CsrfToken == "" {
		return errors.New("couldn't find csrf_token in cookies")
	}

	return nil
}

type (
	SearchTimelineVariables struct {
		Query   Query
		Count   uint8
		Cursor  Cursor
		Product Product
	}
	SearchTimelineParam struct {
		Variables SearchTimelineVariables
		Features  Features
	}
)

type (
	SearchTweetsVariables = SearchTimelineVariables
	SearchUsersVariables  = SearchTimelineVariables
)

func (v SearchTimelineVariables) String() string {
	var (
		Builder strings.Builder
	)
	Builder.WriteString(fmt.Sprintf(`{"rawQuery":"%s","count":%d`, v.Query, v.Count))

	if v.Cursor != "" {
		Builder.WriteString(fmt.Sprintf(`,"cursor":"%s"`, v.Cursor))
	}

	Builder.WriteString(fmt.Sprintf(`,"querySource":"typed_query","product":"%s"}`, v.Product))
	return Builder.String()
}

type (
	SearchTweetsParam  = SearchTimelineParam
	SearchTweetsResult struct {
		Tweets []*Tweet

		CursorTop    Cursor
		CursorBottom Cursor
	}
)

type searchTimelineResult struct {
	Entries      []interface{}
	CursorTop    Cursor
	CursorBottom Cursor
}

func (c *Client) searchTimeline(ctx context.Context, param SearchTimelineParam) (Result searchTimelineResult, _ error) {
	// SearchTimelineQueryID, err := c.getSearchTimelineQueryID(ctx)
	// if err != nil {
	// 	c.logger.Warningf("failed to update SearchTimeline query id: %v", err)
	// 	SearchTimelineQueryID = searchTimelineFallbackID
	// }
	// if SearchTimelineQueryID == "" {
	// 	SearchTimelineQueryID = searchTimelineFallbackID
	// }
	SearchTimelineQueryID := searchTimelineFallbackID

	Response, err := c.doNewRequest(ctx, Http.NewRequestParam{
		Method: http.MethodGet,
		Url:    fmt.Sprintf("https://x.com/i/api/graphql/%s/%s", SearchTimelineQueryID, searchTimelineOperationName),
		Headers: Http.Headers{
			"accept":          "*/*",
			"accept-language": "en,ru;q=0.9,en-US;q=0.8",
			"content-type":    "application/json",
		},
		Query: Http.Query{
			`variables`: param.Variables.String(),
			`features`:  string(param.Features),
		},
	})
	if err != nil {
		return searchTimelineResult{}, err
	}
	if Response.StatusCode != http.StatusOK {
		return searchTimelineResult{}, fmt.Errorf("unexpected status code: %v, body: %v", Response.StatusCode, Response.ReadBodyStringRaw())
	}

	Data, err := Response.ReadBodyJsonRaw()
	if err != nil {
		return searchTimelineResult{}, fmt.Errorf("failed to read body: %v", err)
	}

	Instructions, ok := Map.RecursivelyGetValue(Data, "data", "search_by_raw_query", "search_timeline", "timeline", "instructions").([]interface{})
	if !ok {
		return searchTimelineResult{}, errors.New("couldn't get instructions")
	}
	for Index := range Instructions {
		Type, ok := Map.RecursivelyGetValue(Instructions[Index], "type").(string)
		if !ok {
			return searchTimelineResult{}, errors.New("couldn't get instruction type")
		}
		switch Type {
		case "TimelineAddEntries":
			Entries, ok := Map.RecursivelyGetValue(Instructions[Index], "entries").([]interface{})
			if !ok {
				return searchTimelineResult{}, errors.New("couldn't get entries")
			}

			Result = searchTimelineResult{
				Entries: Entries,

				CursorTop:    getCursorFromEntries(Entries, true),
				CursorBottom: getCursorFromEntries(Entries, false),
			}
			if Result.CursorTop != "" && Result.CursorBottom != "" {
				return Result, nil
			}

		case "TimelineReplaceEntry":
			Entry, ok := Map.RecursivelyGetValue(Instructions[Index], "entry").(map[string]interface{})
			if !ok {
				return searchTimelineResult{}, errors.New("couldn't get entry")
			}
			switch Cursor, Top, _ := getCursorFromEntry(Entry); Top {
			case true:
				Result.CursorTop = Cursor
			case false:
				Result.CursorBottom = Cursor
			}
		}
	}

	return Result, nil
}

func (c *Client) SearchTweets(ctx context.Context, param SearchTweetsParam) (Result SearchTweetsResult, _ error) {
	SearchResult, err := c.searchTimeline(ctx, param)
	if err != nil {
		return SearchTweetsResult{}, err
	}

	Result = SearchTweetsResult{
		Tweets:       getTweetsFromEntries(SearchResult.Entries),
		CursorTop:    SearchResult.CursorTop,
		CursorBottom: SearchResult.CursorBottom,
	}
	return Result, nil
}

type (
	SearchUsersParam  = SearchTimelineParam
	SearchUsersResult struct {
		Users []*User

		CursorTop    Cursor
		CursorBottom Cursor
	}
)

func (c *Client) SearchUsers(ctx context.Context, param SearchUsersParam) (Result SearchUsersResult, _ error) {
	SearchResult, err := c.searchTimeline(ctx, param)
	if err != nil {
		return SearchUsersResult{}, err
	}

	Result = SearchUsersResult{
		Users:        getUsersFromEntries(SearchResult.Entries),
		CursorTop:    SearchResult.CursorTop,
		CursorBottom: SearchResult.CursorBottom,
	}
	return Result, nil
}

func (c *Client) GetTweetById(ctx context.Context, tweetId string) (*Tweet, error) {
	TweetID := strings.TrimSpace(tweetId)
	if TweetID == "" {
		return nil, errors.New("tweet id is empty")
	}

	// TweetDetailQueryID, err := c.getTweetDetailQueryID(ctx)
	// if err != nil {
	// 	c.logger.Warningf("failed to update TweetDetail query id: %v", err)
	// 	TweetDetailQueryID = tweetDetailFallbackID
	// }
	// if TweetDetailQueryID == "" {
	// 	TweetDetailQueryID = tweetDetailFallbackID
	// }
	TweetDetailQueryID := tweetDetailFallbackID

	Response, err := c.doNewRequest(ctx, Http.NewRequestParam{
		Method: http.MethodGet,
		Url:    fmt.Sprintf("https://x.com/i/api/graphql/%s/%s", TweetDetailQueryID, tweetDetailOperationName),
		Headers: Http.Headers{
			"accept":          "*/*",
			"accept-language": "en,ru;q=0.9,en-US;q=0.8",
			"content-type":    "application/json",
		},
		Query: Http.Query{
			`variables`:    fmt.Sprintf(`{"focalTweetId":%q,"with_rux_injections":false,"rankingMode":"Relevance","includePromotedContent":true,"withCommunity":true,"withQuickPromoteEligibilityTweetFields":true,"withBirdwatchNotes":true,"withVoice":true}`, TweetID),
			`features`:     string(FEATURES_DEFAULT),
			`fieldToggles`: string(FIELD_TOGGLES_TWEET_DETAIL_DEFAULT),
		},
	})
	if err != nil {
		return nil, err
	}
	if Response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %v, body: %v", Response.StatusCode, Response.ReadBodyStringRaw())
	}

	Data, err := Response.ReadBodyJsonRaw()
	if err != nil {
		return nil, fmt.Errorf("failed to read body: %v", err)
	}

	Instructions, ok := Map.RecursivelyGetValue(Data, "data", "threaded_conversation_with_injections_v2", "instructions").([]interface{})
	if !ok {
		return nil, errors.New("couldn't get instructions")
	}

	for Index := range Instructions {
		Type, ok := Map.RecursivelyGetValue(Instructions[Index], "type").(string)
		if !ok {
			return nil, errors.New("couldn't get instruction type")
		}
		if Type != "TimelineAddEntries" {
			continue
		}

		Entries, ok := Map.RecursivelyGetValue(Instructions[Index], "entries").([]interface{})
		if !ok {
			return nil, errors.New("couldn't get entries")
		}

		if Tweet := getTweetByIDFromEntries(Entries, TweetID); Tweet != nil {
			return Tweet, nil
		}
	}

	return nil, errors.New("tweet not found")
}

func getTweetByIDFromEntries(entries []interface{}, tweetID string) *Tweet {
	for Index := range entries {
		Entry, ok := entries[Index].(map[string]interface{})
		if !ok {
			continue
		}

		if Tweet := getTweetByIDFromEntry(Entry, tweetID); Tweet != nil {
			return Tweet
		}
	}
	return nil
}

func getTweetByIDFromEntry(entry map[string]interface{}, tweetID string) *Tweet {
	if Result, ok := Map.RecursivelyGetValue(entry, "content", "itemContent", "tweet_results", "result").(map[string]interface{}); ok {
		if Tweet, err := getTweetFromResult(Result); err == nil && Tweet != nil && (Tweet.RestId == tweetID || Tweet.Id == tweetID) {
			return Tweet
		}
	}

	Items, ok := Map.RecursivelyGetValue(entry, "content", "items").([]interface{})
	if !ok {
		return nil
	}
	for Index := range Items {
		Item, ok := Items[Index].(map[string]interface{})
		if !ok {
			continue
		}

		if Result, ok := Map.RecursivelyGetValue(Item, "item", "itemContent", "tweet_results", "result").(map[string]interface{}); ok {
			if Tweet, err := getTweetFromResult(Result); err == nil && Tweet != nil && (Tweet.RestId == tweetID || Tweet.Id == tweetID) {
				return Tweet
			}
		}
	}
	return nil
}

func setHeaderIfMissing(headers Http.Headers, key, value string) {
	if value == "" {
		return
	}
	if _, ok := getHeader(headers, key); ok {
		return
	}
	headers[key] = value
}

func getHeader(headers Http.Headers, key string) (string, bool) {
	for CurrentKey, Value := range headers {
		if strings.EqualFold(CurrentKey, key) {
			return Value, true
		}
	}
	return "", false
}
