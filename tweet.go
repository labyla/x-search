package xsearch

import (
	"errors"
	"fmt"

	"github.com/labyla/x-search/utils/Json"
	"github.com/labyla/x-search/utils/Map"
	"github.com/labyla/x-search/utils/Strings"
)

type Tweet struct {
	TypeName                           string                                 `json:"__typename"`
	Core                               TweetCore                              `json:"core"`
	EditControl                        TweetEditControl                       `json:"edit_control"`
	GrokAnalysisButton                 bool                                   `json:"grok_analysis_button"`
	GrokAnnotations                    TweetGrokAnnotations                   `json:"grok_annotations"`
	GrokTranslatedPostWithAvailability TweetTranslatedContentWithAvailability `json:"grok_translated_post_with_availability"`
	IsTranslatable                     bool                                   `json:"is_translatable"`
	TweetLegacy                        `json:"legacy"`
	RestId                             string                 `json:"rest_id"`
	Source                             string                 `json:"source"`
	UnmentionData                      map[string]interface{} `json:"unmention_data"`
	Views                              TweetViews             `json:"views"`
}

type TweetCore struct {
	UserResults TweetCoreUserResults `json:"user_results"`
}

type TweetCoreUserResults struct {
	Result User `json:"result"`
}

type TweetEditControl struct {
	EditTweetIds       []string `json:"edit_tweet_ids"`
	EditableUntilMsecs string   `json:"editable_until_msecs"`
	EditsRemaining     string   `json:"edits_remaining"`
	IsEditEligible     bool     `json:"is_edit_eligible"`
}

type TweetGrokAnnotations struct {
	IsImageEditableByGrok bool `json:"is_image_editable_by_grok"`
}

type TweetTranslatedContentWithAvailability struct {
	Data        TweetTranslatedContent `json:"data"`
	IsAvailable bool                   `json:"is_available"`
}

type TweetTranslatedContent struct {
	AssociatedData      map[string]interface{} `json:"associated_data"`
	DestinationLanguage string                 `json:"destination_language"`
	Entities            TweetSimpleEntities    `json:"entities"`
	SourceLanguage      string                 `json:"source_language"`
	Translation         string                 `json:"translation"`
}

type TweetSimpleEntities struct {
	Hashtags     []map[string]interface{} `json:"hashtags"`
	Symbols      []map[string]interface{} `json:"symbols"`
	Urls         []map[string]interface{} `json:"urls"`
	UserMentions []map[string]interface{} `json:"user_mentions"`
}

type TweetViews struct {
	Count string `json:"count"`
	State string `json:"state"`
}

type TweetLegacy struct {
	BookmarkCount    int                 `json:"bookmark_count"`
	Bookmarked       bool                `json:"bookmarked"`
	ConversationId   string              `json:"conversation_id_str"`
	CreatedAt        string              `json:"created_at"`
	DisplayTextRange []int               `json:"display_text_range"`
	Entities         TweetLegacyEntities `json:"entities"`
	FavoriteCount    int                 `json:"favorite_count"`
	Favorited        bool                `json:"favorited"`
	FullText         string              `json:"full_text"`
	Id               string              `json:"id_str"`
	IsQuoteStatus    bool                `json:"is_quote_status"`
	Language         string              `json:"lang"`
	QuoteCount       int                 `json:"quote_count"`
	ReplyCount       int                 `json:"reply_count"`
	RetweetCount     int                 `json:"retweet_count"`
	Retweeted        bool                `json:"retweeted"`
	UserId           string              `json:"user_id_str"`
}

type TweetLegacyEntities struct {
	Hashtags     []map[string]interface{} `json:"hashtags"`
	SmartTags    []map[string]interface{} `json:"smarttags"`
	Symbols      []map[string]interface{} `json:"symbols"`
	Timestamps   []map[string]interface{} `json:"timestamps"`
	Urls         []map[string]interface{} `json:"urls"`
	UserMentions []map[string]interface{} `json:"user_mentions"`
}

func getTweetFromLegacy(data map[string]interface{}) (*TweetLegacy, error) {
	return Json.DecodeFromMapInto[TweetLegacy](data)
}

func getTweetFromResult(data map[string]interface{}) (*Tweet, error) {
	if WrappedTweet, ok := Map.RecursivelyGetValue(data, "tweet").(map[string]interface{}); ok {
		data = WrappedTweet
	}

	Tweet, err := Json.DecodeFromMapInto[Tweet](data)
	if err != nil {
		return nil, err
	}
	return Tweet, nil
}

func getTweetFromEntry(data map[string]interface{}) (*Tweet, error) {
	if EntryId, ok := data["entryId"].(string); !ok || !Strings.StartsWith(EntryId, "tweet") {
		return nil, fmt.Errorf("invalid entry_id: %v", EntryId)
	}

	switch Result, ok := Map.RecursivelyGetValue(data, "content", "itemContent", "tweet_results", "result").(map[string]interface{}); ok {
	case true:
		return getTweetFromResult(Result)
	default:
		return nil, errors.New("couldn't get result data")
	}
}
func getTweetsFromEntries(entries []interface{}) (Tweets []*Tweet) {
	for Index := range entries {
		Entry, ok := entries[Index].(map[string]interface{})
		if !ok {
			continue
		}
		if Tweet, _ := getTweetFromEntry(Entry); Tweet != nil {
			Tweets = append(Tweets, Tweet)
		}
	}
	return Tweets
}
