package xsearch

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"math"
	"math/rand"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/labyla/x-search/utils/Http"
	"golang.org/x/net/html"
)

var (
	transactionIndicesRegex         = regexp.MustCompile(`\(\w{1}\[(\d{1,2})\],\s*16\)`)
	transactionOnDemandFileRegex    = regexp.MustCompile(`['"]ondemand\.s['"]:\s*['"]([\w]*)['"]`)
	transactionOnDemandChunkIDRegex = regexp.MustCompile(`(\d+):"ondemand\.s"`)
	searchTimelineQueryIDRegex      = []*regexp.Regexp{
		regexp.MustCompile(`["']?queryId["']?\s*:\s*"([A-Za-z0-9_-]+)"[^{}]{0,240}["']?operationName["']?\s*:\s*"SearchTimeline"`),
		regexp.MustCompile(`["']?operationName["']?\s*:\s*"SearchTimeline"[^{}]{0,240}["']?queryId["']?\s*:\s*"([A-Za-z0-9_-]+)"`),
	}

	mainBundleFullURLRegex = regexp.MustCompile(`https://abs\.twimg\.com/responsive-web/client-web/main\.[A-Za-z0-9._-]+\.js`)
	mainBundlePathRegex    = regexp.MustCompile(`/responsive-web/client-web/main\.[A-Za-z0-9._-]+\.js`)
	migrateURLRegex        = regexp.MustCompile(`https://x\.com/x/migrate\?tok=[^"'&\s<]+|/x/migrate\?tok=[^"'&\s<]+`)
)

const (
	transactionAdditionalRandomNumber = 3
	transactionDefaultKeyword         = "obfiowerehiring"
	transactionEpochOffset            = 1682924400.0

	transactionContextTTL      = 10 * time.Minute
	searchTimelineQueryIDTTL   = 10 * time.Minute
	tweetDetailQueryIDTTL      = 10 * time.Minute
	xHomeURL                   = "https://x.com"
	xAbsTwimgURL               = "https://abs.twimg.com"
	migrationFormContentType   = "application/x-www-form-urlencoded"
	twitterSiteVerificationTag = "twitter-site-verification"
)

type clientRuntimeState struct {
	lock sync.Mutex

	transactionContext *transactionContext

	searchTimelineQueryID          string
	searchTimelineQueryIDUpdatedAt time.Time
	tweetDetailQueryID             string
	tweetDetailQueryIDUpdatedAt    time.Time
}

type transactionContext struct {
	keyBytes     []int
	animationKey string
	updatedAt    time.Time
}

func (c *Client) getSearchTimelineQueryID(ctx context.Context) (string, error) {
	c.runtime.lock.Lock()
	defer c.runtime.lock.Unlock()

	if c.runtime.searchTimelineQueryID != "" && time.Since(c.runtime.searchTimelineQueryIDUpdatedAt) < searchTimelineQueryIDTTL {
		return c.runtime.searchTimelineQueryID, nil
	}

	QueryID, err := c.updateSearchTimelineQueryID(ctx)
	if err != nil {
		return "", err
	}
	c.runtime.searchTimelineQueryID = QueryID
	c.runtime.searchTimelineQueryIDUpdatedAt = time.Now()
	return QueryID, nil
}

func (c *Client) updateSearchTimelineQueryID(ctx context.Context) (string, error) {
	HomePage, err := c.getXHomePage(ctx)
	if err != nil {
		return "", err
	}

	MainBundleURL, err := getMainBundleURL(HomePage)
	if err != nil {
		return "", err
	}
	MainBundle, err := c.doRequestAndReadBody(ctx, Http.NewRequestParam{
		Method: http.MethodGet,
		Url:    MainBundleURL,
	})
	if err != nil {
		return "", fmt.Errorf("failed to get main bundle: %v", err)
	}

	if QueryID, ok := extractSearchTimelineQueryID(MainBundle); ok {
		return QueryID, nil
	}
	return "", errors.New("couldn't find SearchTimeline query id in main bundle")
}

func (c *Client) getTweetDetailQueryID(ctx context.Context) (string, error) {
	c.runtime.lock.Lock()
	defer c.runtime.lock.Unlock()

	if c.runtime.tweetDetailQueryID != "" && time.Since(c.runtime.tweetDetailQueryIDUpdatedAt) < tweetDetailQueryIDTTL {
		return c.runtime.tweetDetailQueryID, nil
	}

	QueryID, err := c.updateTweetDetailQueryID(ctx)
	if err != nil {
		return "", err
	}
	c.runtime.tweetDetailQueryID = QueryID
	c.runtime.tweetDetailQueryIDUpdatedAt = time.Now()
	return QueryID, nil
}

func (c *Client) updateTweetDetailQueryID(ctx context.Context) (string, error) {
	HomePage, err := c.getXHomePage(ctx)
	if err != nil {
		return "", err
	}

	MainBundleURL, err := getMainBundleURL(HomePage)
	if err != nil {
		return "", err
	}
	MainBundle, err := c.doRequestAndReadBody(ctx, Http.NewRequestParam{
		Method: http.MethodGet,
		Url:    MainBundleURL,
	})
	if err != nil {
		return "", fmt.Errorf("failed to get main bundle: %v", err)
	}

	if QueryID, ok := extractOperationQueryID(MainBundle, tweetDetailOperationName); ok {
		return QueryID, nil
	}
	return "", errors.New("couldn't find TweetDetail query id in main bundle")
}

func getMainBundleURL(homePage string) (string, error) {
	NormalizedHomePage := strings.ReplaceAll(homePage, `\/`, `/`)

	if URL := mainBundleFullURLRegex.FindString(NormalizedHomePage); URL != "" {
		return URL, nil
	}
	if Path := mainBundlePathRegex.FindString(NormalizedHomePage); Path != "" {
		return xAbsTwimgURL + Path, nil
	}

	Doc, err := html.Parse(strings.NewReader(homePage))
	if err != nil {
		return "", fmt.Errorf("failed to parse x.com home page html: %v", err)
	}

	var FindMainBundle func(*html.Node) string
	FindMainBundle = func(Node *html.Node) string {
		if Node.Type == html.ElementNode && Node.Data == "script" {
			for _, Attribute := range Node.Attr {
				if Attribute.Key != "src" {
					continue
				}
				if !strings.Contains(Attribute.Val, "/client-web/main.") {
					continue
				}
				switch {
				case strings.HasPrefix(Attribute.Val, "https://"):
					return Attribute.Val
				case strings.HasPrefix(Attribute.Val, "//"):
					return "https:" + Attribute.Val
				case strings.HasPrefix(Attribute.Val, "/"):
					return xAbsTwimgURL + Attribute.Val
				default:
					return xAbsTwimgURL + "/" + strings.TrimPrefix(Attribute.Val, "/")
				}
			}
		}
		for Child := Node.FirstChild; Child != nil; Child = Child.NextSibling {
			if URL := FindMainBundle(Child); URL != "" {
				return URL
			}
		}
		return ""
	}
	if URL := FindMainBundle(Doc); URL != "" {
		return URL, nil
	}

	return "", errors.New("couldn't find main client-web bundle url")
}

func extractSearchTimelineQueryID(mainBundle string) (string, bool) {
	if QueryID, ok := extractOperationQueryID(mainBundle, searchTimelineOperationName); ok {
		return QueryID, true
	}

	for _, Pattern := range searchTimelineQueryIDRegex {
		Match := Pattern.FindStringSubmatch(mainBundle)
		if len(Match) >= 2 {
			return Match[1], true
		}
	}
	return "", false
}

func extractOperationQueryID(mainBundle, operationName string) (string, bool) {
	OperationName := regexp.QuoteMeta(operationName)
	Patterns := []*regexp.Regexp{
		regexp.MustCompile(fmt.Sprintf(`["']?queryId["']?\s*:\s*"([A-Za-z0-9_-]+)"[^{}]{0,240}["']?operationName["']?\s*:\s*"%s"`, OperationName)),
		regexp.MustCompile(fmt.Sprintf(`["']?operationName["']?\s*:\s*"%s"[^{}]{0,240}["']?queryId["']?\s*:\s*"([A-Za-z0-9_-]+)"`, OperationName)),
	}

	for _, Pattern := range Patterns {
		Match := Pattern.FindStringSubmatch(mainBundle)
		if len(Match) >= 2 {
			return Match[1], true
		}
	}

	return "", false
}

func (c *Client) getTransactionID(ctx context.Context, method, path string) (string, error) {
	if err := c.updateTransactionContext(ctx); err != nil {
		return "", err
	}

	c.runtime.lock.Lock()
	TransactionData := c.runtime.transactionContext
	c.runtime.lock.Unlock()

	if TransactionData == nil {
		return "", errors.New("transaction context is empty")
	}

	TimeNow := math.Floor(float64(time.Now().UnixMilli())/1000.0 - transactionEpochOffset)
	TimeNowInt := int64(TimeNow)

	TimeNowBytes := make([]byte, 4)
	for Index := 0; Index < 4; Index++ {
		TimeNowBytes[Index] = byte((TimeNowInt >> (Index * 8)) & 0xFF)
	}

	HashInput := fmt.Sprintf("%s!%s!%d%s%s", strings.ToUpper(method), path, TimeNowInt, transactionDefaultKeyword, TransactionData.animationKey)
	Hash := sha256.Sum256([]byte(HashInput))
	HashBytes := Hash[:]

	RandomNum := byte(rand.Intn(256))
	BytesArr := make([]byte, 0, len(TransactionData.keyBytes)+len(TimeNowBytes)+17)

	for _, KeyByte := range TransactionData.keyBytes {
		BytesArr = append(BytesArr, byte(KeyByte))
	}
	BytesArr = append(BytesArr, TimeNowBytes...)
	BytesArr = append(BytesArr, HashBytes[:16]...)
	BytesArr = append(BytesArr, byte(transactionAdditionalRandomNumber))

	Result := []byte{RandomNum}
	for _, Item := range BytesArr {
		Result = append(Result, Item^RandomNum)
	}

	return strings.TrimRight(base64.StdEncoding.EncodeToString(Result), "="), nil
}

func (c *Client) updateTransactionContext(ctx context.Context) error {
	c.runtime.lock.Lock()
	defer c.runtime.lock.Unlock()

	if c.runtime.transactionContext != nil && time.Since(c.runtime.transactionContext.updatedAt) < transactionContextTTL {
		return nil
	}

	TransactionContext, err := c.buildTransactionContext(ctx)
	if err != nil {
		return err
	}
	c.runtime.transactionContext = TransactionContext
	return nil
}

func (c *Client) buildTransactionContext(ctx context.Context) (*transactionContext, error) {
	HomePage, err := c.getXHomePage(ctx)
	if err != nil {
		return nil, err
	}

	Doc, err := html.Parse(strings.NewReader(HomePage))
	if err != nil {
		return nil, fmt.Errorf("failed to parse x.com home page html: %v", err)
	}

	VerificationKey := findMetaContent(Doc, twitterSiteVerificationTag)
	if VerificationKey == "" {
		return nil, errors.New("couldn't find twitter-site-verification meta key")
	}

	KeyBytesDecoded, err := base64.StdEncoding.DecodeString(VerificationKey)
	if err != nil {
		return nil, fmt.Errorf("failed to decode twitter-site-verification key: %v", err)
	}
	KeyBytes := make([]int, len(KeyBytesDecoded))
	for Index := range KeyBytesDecoded {
		KeyBytes[Index] = int(KeyBytesDecoded[Index])
	}

	Frames, err := findFrames(Doc, KeyBytes)
	if err != nil {
		return nil, err
	}

	NormalizedHomePage := strings.ReplaceAll(HomePage, `\/`, `/`)
	OnDemandFileName := ""
	if Match := transactionOnDemandFileRegex.FindStringSubmatch(NormalizedHomePage); len(Match) >= 2 {
		OnDemandFileName = Match[1]
	} else {
		ChunkMatch := transactionOnDemandChunkIDRegex.FindStringSubmatch(NormalizedHomePage)
		if len(ChunkMatch) < 2 {
			return nil, errors.New("couldn't find ondemand.s chunk id")
		}
		ChunkID := ChunkMatch[1]

		NameIndex := strings.Index(NormalizedHomePage, ChunkMatch[0])
		if NameIndex == -1 {
			return nil, errors.New("couldn't locate ondemand.s chunk name mapping")
		}
		HashIndex := strings.Index(NormalizedHomePage[NameIndex+len(ChunkMatch[0]):], fmt.Sprintf(`%s:"`, ChunkID))
		if HashIndex == -1 {
			return nil, errors.New("couldn't find ondemand.s chunk hash")
		}
		HashStart := NameIndex + len(ChunkMatch[0]) + HashIndex + len(ChunkID) + 2
		HashEnd := strings.Index(NormalizedHomePage[HashStart:], `"`)
		if HashEnd == -1 {
			return nil, errors.New("couldn't parse ondemand.s chunk hash")
		}
		OnDemandFileName = NormalizedHomePage[HashStart : HashStart+HashEnd]
	}
	if OnDemandFileName == "" {
		return nil, errors.New("ondemand.s filename is empty")
	}

	OnDemandURL := fmt.Sprintf("%s/responsive-web/client-web/ondemand.s.%sa.js", xAbsTwimgURL, OnDemandFileName)
	OnDemandBundle, err := c.doRequestAndReadBody(ctx, Http.NewRequestParam{
		Method: http.MethodGet,
		Url:    OnDemandURL,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get ondemand.s bundle: %v", err)
	}

	IndexMatches := transactionIndicesRegex.FindAllStringSubmatch(OnDemandBundle, -1)
	if len(IndexMatches) < 2 {
		return nil, errors.New("couldn't parse indices from ondemand.s bundle")
	}

	Indices := make([]int, 0, len(IndexMatches))
	for _, Match := range IndexMatches {
		Value, err := strconv.Atoi(Match[1])
		if err != nil {
			continue
		}
		Indices = append(Indices, Value)
	}
	if len(Indices) < 2 {
		return nil, errors.New("invalid indices list from ondemand.s bundle")
	}

	RowIndex := Indices[0]
	if RowIndex < 0 || RowIndex >= len(KeyBytes) {
		return nil, fmt.Errorf("invalid row index: %d", RowIndex)
	}

	KeyByteIndices := Indices[1:]
	RIndex := KeyBytes[RowIndex] % 16

	FrameTime := 1
	for _, Index := range KeyByteIndices {
		if Index < 0 || Index >= len(KeyBytes) {
			continue
		}
		FrameTime *= KeyBytes[Index] % 16
	}

	FrameTimeFloat := round(float64(FrameTime)/10.0) * 10.0
	if len(Frames) == 0 {
		return nil, errors.New("frames list is empty")
	}
	if RIndex >= len(Frames) {
		RIndex = 0
	}

	FrameRow := Frames[RIndex]
	if len(FrameRow) < 11 {
		return nil, fmt.Errorf("invalid frame row length: %d", len(FrameRow))
	}

	TargetTime := FrameTimeFloat / 4096.0
	AnimationKey := animate(FrameRow, TargetTime)
	if AnimationKey == "" {
		return nil, errors.New("animation key is empty")
	}

	return &transactionContext{
		keyBytes:     KeyBytes,
		animationKey: AnimationKey,
		updatedAt:    time.Now(),
	}, nil
}

func (c *Client) getXHomePage(ctx context.Context) (string, error) {
	HomePage, err := c.doRequestAndReadBody(ctx, Http.NewRequestParam{
		Method: http.MethodGet,
		Url:    xHomeURL,
	})
	if err != nil {
		return "", fmt.Errorf("failed to get x.com home page: %v", err)
	}
	if strings.Contains(HomePage, twitterSiteVerificationTag) {
		return HomePage, nil
	}

	MigrateURL := migrateURLRegex.FindString(HomePage)
	if MigrateURL == "" {
		return HomePage, nil
	}
	ResolvedMigrateURL, err := resolveURL(xHomeURL, MigrateURL)
	if err != nil {
		return "", fmt.Errorf("failed to resolve migrate url: %v", err)
	}

	MigratePage, err := c.doRequestAndReadBody(ctx, Http.NewRequestParam{
		Method: http.MethodGet,
		Url:    ResolvedMigrateURL,
	})
	if err != nil {
		return "", fmt.Errorf("failed to get migration page: %v", err)
	}
	if strings.Contains(MigratePage, twitterSiteVerificationTag) {
		return MigratePage, nil
	}

	FormActionURL, FormValues, ok := extractMigrationForm(MigratePage, ResolvedMigrateURL)
	if !ok {
		return MigratePage, nil
	}

	MigratedPage, err := c.doRequestAndReadBody(ctx, Http.NewRequestParam{
		Method: http.MethodPost,
		Url:    FormActionURL,
		Headers: Http.Headers{
			"content-type": migrationFormContentType,
		},
		Body: FormValues.Encode(),
	})
	if err != nil {
		return "", fmt.Errorf("failed to submit migration form: %v", err)
	}
	return MigratedPage, nil
}

func extractMigrationForm(migrationPage, migrationURL string) (string, url.Values, bool) {
	Doc, err := html.Parse(strings.NewReader(migrationPage))
	if err != nil {
		return "", nil, false
	}

	var FormNode *html.Node
	var FindForm func(*html.Node)
	FindForm = func(Node *html.Node) {
		if FormNode != nil {
			return
		}
		if Node.Type == html.ElementNode && Node.Data == "form" {
			if Action := getHTMLAttribute(Node, "action"); Action != "" {
				FormNode = Node
				return
			}
		}
		for Child := Node.FirstChild; Child != nil; Child = Child.NextSibling {
			FindForm(Child)
		}
	}
	FindForm(Doc)
	if FormNode == nil {
		return "", nil, false
	}

	ActionURL, err := resolveURL(migrationURL, getHTMLAttribute(FormNode, "action"))
	if err != nil {
		return "", nil, false
	}

	Values := make(url.Values)
	var CollectInputs func(*html.Node)
	CollectInputs = func(Node *html.Node) {
		if Node.Type == html.ElementNode && Node.Data == "input" {
			Name := getHTMLAttribute(Node, "name")
			if Name != "" {
				Values.Add(Name, getHTMLAttribute(Node, "value"))
			}
		}
		for Child := Node.FirstChild; Child != nil; Child = Child.NextSibling {
			CollectInputs(Child)
		}
	}
	CollectInputs(FormNode)

	if len(Values) == 0 {
		return "", nil, false
	}
	return ActionURL, Values, true
}

func resolveURL(baseURL, referenceURL string) (string, error) {
	Base, err := url.Parse(baseURL)
	if err != nil {
		return "", err
	}
	Reference, err := url.Parse(referenceURL)
	if err != nil {
		return "", err
	}
	return Base.ResolveReference(Reference).String(), nil
}

func getHTMLAttribute(node *html.Node, key string) string {
	for _, Attribute := range node.Attr {
		if Attribute.Key == key {
			return Attribute.Val
		}
	}
	return ""
}

func (c *Client) doRequestAndReadBody(ctx context.Context, param Http.NewRequestParam) (string, error) {
	if param.Headers == nil {
		param.Headers = make(Http.Headers)
	}

	Response, err := c.httpClient.DoNewRequest(ctx, param)
	if err != nil {
		return "", err
	}
	if Response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("unexpected status code: %v, body: %v", Response.StatusCode, Response.ReadBodyStringRaw())
	}
	Body, err := Response.ReadBodyString()
	if err != nil {
		return "", err
	}
	return Body, nil
}

func findMetaContent(node *html.Node, name string) string {
	if node.Type == html.ElementNode && node.Data == "meta" {
		var MetaName, MetaContent string
		for _, Attribute := range node.Attr {
			if Attribute.Key == "name" {
				MetaName = Attribute.Val
			}
			if Attribute.Key == "content" {
				MetaContent = Attribute.Val
			}
		}
		if MetaName == name {
			return MetaContent
		}
	}
	for Child := node.FirstChild; Child != nil; Child = Child.NextSibling {
		Result := findMetaContent(Child, name)
		if Result != "" {
			return Result
		}
	}
	return ""
}

func findFrames(doc *html.Node, keyBytes []int) ([][]int, error) {
	if len(keyBytes) < 6 {
		return nil, errors.New("invalid key bytes length")
	}

	var Frames []*html.Node
	var FindFrames func(*html.Node)
	FindFrames = func(Node *html.Node) {
		if Node.Type == html.ElementNode {
			for _, Attribute := range Node.Attr {
				if Attribute.Key == "id" && strings.HasPrefix(Attribute.Val, "loading-x-anim") {
					Frames = append(Frames, Node)
				}
			}
		}
		for Child := Node.FirstChild; Child != nil; Child = Child.NextSibling {
			FindFrames(Child)
		}
	}
	FindFrames(doc)

	if len(Frames) == 0 {
		return nil, errors.New("couldn't find loading animation frames")
	}

	TargetFrameIndex := keyBytes[5] % 4
	if TargetFrameIndex >= len(Frames) {
		TargetFrameIndex = 0
	}
	TargetFrame := Frames[TargetFrameIndex]

	FirstChild := TargetFrame.FirstChild
	if FirstChild == nil {
		return nil, errors.New("frame has no children")
	}

	ChildIndex := 0
	var PathElement *html.Node
	for Child := FirstChild.FirstChild; Child != nil; Child = Child.NextSibling {
		if ChildIndex == 1 {
			PathElement = Child
			break
		}
		ChildIndex++
	}
	if PathElement == nil {
		return nil, errors.New("couldn't find path element in frame")
	}

	PathData := getHTMLAttribute(PathElement, "d")
	if PathData == "" {
		return nil, errors.New("path d is empty")
	}
	if len(PathData) < 9 {
		return nil, errors.New("path d is too short")
	}

	Content := PathData[9:]
	Parts := strings.Split(Content, "C")

	Result := make([][]int, 0, len(Parts))
	NormalizeNumbersRegex := regexp.MustCompile(`[^\d]+`)
	for _, Part := range Parts {
		Cleaned := NormalizeNumbersRegex.ReplaceAllString(Part, " ")
		Numbers := strings.Fields(Cleaned)

		Row := make([]int, 0, len(Numbers))
		for _, Number := range Numbers {
			Value, err := strconv.Atoi(Number)
			if err != nil {
				continue
			}
			Row = append(Row, Value)
		}
		if len(Row) > 0 {
			Result = append(Result, Row)
		}
	}

	if len(Result) == 0 {
		return nil, errors.New("couldn't parse frame values")
	}
	return Result, nil
}

func animate(frames []int, targetTime float64) string {
	FromColor := []float64{float64(frames[0]), float64(frames[1]), float64(frames[2]), 1.0}
	ToColor := []float64{float64(frames[3]), float64(frames[4]), float64(frames[5]), 1.0}

	FromRotation := []float64{0.0}
	ToRotation := []float64{solve(float64(frames[6]), 60.0, 360.0, true)}

	RemainingFrames := frames[7:]
	Curves := []float64{}
	for Index, Item := range RemainingFrames {
		Curves = append(Curves, solve(float64(Item), isOdd(float64(Index)), 1.0, false))
	}

	Cubic := newCubic(Curves)
	Value := Cubic.getValue(targetTime)

	Color := interpolate(FromColor, ToColor, Value)
	for Index, Value := range Color {
		if Value < 0 {
			Color[Index] = 0
		}
		if Value > 255 {
			Color[Index] = 255
		}
	}

	Rotation := interpolate(FromRotation, ToRotation, Value)
	Matrix := convertRotationToMatrix(Rotation[0])

	ResultArray := []string{}
	for Index := 0; Index < 3; Index++ {
		ResultArray = append(ResultArray, fmt.Sprintf("%x", int(round(Color[Index]))))
	}

	for _, Value := range Matrix {
		Rounded := round2(Value)
		if Rounded < 0 {
			Rounded = -Rounded
		}

		HexValue := floatToHex(Rounded)
		if strings.HasPrefix(HexValue, ".") {
			HexValue = "0" + HexValue
		} else if HexValue == "" {
			HexValue = "0"
		}
		ResultArray = append(ResultArray, strings.ToLower(HexValue))
	}

	ResultArray = append(ResultArray, "0", "0")

	Result := strings.Join(ResultArray, "")
	Result = strings.ReplaceAll(Result, ".", "")
	Result = strings.ReplaceAll(Result, "-", "")
	return Result
}

func solve(value, minVal, maxVal float64, rounding bool) float64 {
	Result := value*(maxVal-minVal)/255 + minVal
	if rounding {
		return math.Floor(Result)
	}
	return round2(Result)
}

type cubic struct {
	curves []float64
}

func newCubic(curves []float64) *cubic {
	return &cubic{curves: curves}
}

func (c *cubic) getValue(timeVal float64) float64 {
	StartGradient := 0.0
	EndGradient := 0.0
	Start := 0.0
	Mid := 0.0
	End := 1.0

	if timeVal <= 0.0 {
		if c.curves[0] > 0.0 {
			StartGradient = c.curves[1] / c.curves[0]
		} else if c.curves[1] == 0.0 && c.curves[2] > 0.0 {
			StartGradient = c.curves[3] / c.curves[2]
		}
		return StartGradient * timeVal
	}

	if timeVal >= 1.0 {
		if c.curves[2] < 1.0 {
			EndGradient = (c.curves[3] - 1.0) / (c.curves[2] - 1.0)
		} else if c.curves[2] == 1.0 && c.curves[0] < 1.0 {
			EndGradient = (c.curves[1] - 1.0) / (c.curves[0] - 1.0)
		}
		return 1.0 + EndGradient*(timeVal-1.0)
	}

	for Start < End {
		Mid = (Start + End) / 2
		XEstimate := c.calculate(c.curves[0], c.curves[2], Mid)
		if math.Abs(timeVal-XEstimate) < 0.00001 {
			return c.calculate(c.curves[1], c.curves[3], Mid)
		}
		if XEstimate < timeVal {
			Start = Mid
		} else {
			End = Mid
		}
	}
	return c.calculate(c.curves[1], c.curves[3], Mid)
}

func (c *cubic) calculate(a, b, m float64) float64 {
	return 3.0*a*(1-m)*(1-m)*m + 3.0*b*(1-m)*m*m + m*m*m
}

func interpolate(fromValue, toValue []float64, value float64) []float64 {
	Result := make([]float64, len(fromValue))
	for Index := range fromValue {
		Result[Index] = fromValue[Index] + (toValue[Index]-fromValue[Index])*value
	}
	return Result
}

func convertRotationToMatrix(degrees float64) []float64 {
	Radians := degrees * math.Pi / 180
	Cos := math.Cos(Radians)
	Sin := math.Sin(Radians)
	return []float64{Cos, -Sin, Sin, Cos}
}

func isOdd(value float64) float64 {
	if int(value)%2 != 0 {
		return -1.0
	}
	return 0.0
}

func floatToHex(value float64) string {
	Result := []string{}
	Quotient := int(value)
	Fraction := value - float64(Quotient)

	for Quotient > 0 {
		Q := Quotient / 16
		Remainder := Quotient - (Q * 16)
		if Remainder > 9 {
			Result = append([]string{string(rune(Remainder + 55))}, Result...)
		} else {
			Result = append([]string{fmt.Sprintf("%d", Remainder)}, Result...)
		}
		Quotient = Q
	}

	if Fraction == 0 {
		if len(Result) == 0 {
			return ""
		}
		return strings.Join(Result, "")
	}

	if len(Result) == 0 {
		Result = append(Result, "0")
	}
	Result = append(Result, ".")

	for Fraction > 0 {
		Fraction *= 16
		Integer := int(Fraction)
		Fraction -= float64(Integer)

		if Integer > 9 {
			Result = append(Result, string(rune(Integer+55)))
		} else {
			Result = append(Result, fmt.Sprintf("%d", Integer))
		}
	}

	return strings.Join(Result, "")
}

func round(value float64) float64 {
	return math.Round(value)
}

func round2(value float64) float64 {
	return math.Round(value*100) / 100
}
