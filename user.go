package xsearch

import (
	"errors"
	"fmt"

	"github.com/labyla/x-search/utils/Json"
	"github.com/labyla/x-search/utils/Map"
	"github.com/labyla/x-search/utils/Strings"
)

type User struct {
	TypeName                          string                            `json:"__typename"`
	AffiliatesHighlightedLabel        map[string]interface{}            `json:"affiliates_highlighted_label"`
	Avatar                            UserAvatar                        `json:"avatar"`
	Core                              UserCore                          `json:"core"`
	DmPermissions                     UserDMPermissions                 `json:"dm_permissions"`
	FollowRequestSent                 bool                              `json:"follow_request_sent"`
	GrokTranslatedBioWithAvailability UserTranslatedBioWithAvailability `json:"grok_translated_bio_with_availability"`
	HasGraduatedAccess                bool                              `json:"has_graduated_access"`
	Id                                string                            `json:"id"`
	IsBlueVerified                    bool                              `json:"is_blue_verified"`
	Legacy                            UserLegacy                        `json:"legacy"`
	Location                          UserLocation                      `json:"location"`
	MediaPermissions                  UserMediaPermissions              `json:"media_permissions"`
	ParodyCommentaryFanLabel          string                            `json:"parody_commentary_fan_label"`
	Privacy                           UserPrivacy                       `json:"privacy"`
	Professional                      UserProfessional                  `json:"professional"`
	ProfileBio                        UserProfileBio                    `json:"profile_bio"`
	ProfileDescriptionLanguage        string                            `json:"profile_description_language"`
	ProfileImageShape                 string                            `json:"profile_image_shape"`
	RelationshipPerspectives          UserRelationshipPerspectives      `json:"relationship_perspectives"`
	RestId                            string                            `json:"rest_id"`
	SuperFollowEligible               bool                              `json:"super_follow_eligible"`
	SuperFollowedBy                   bool                              `json:"super_followed_by"`
	SuperFollowing                    bool                              `json:"super_following"`
	Verification                      UserVerification                  `json:"verification"`
}

type UserAvatar struct {
	ImageURL string `json:"image_url"`
}

type UserCore struct {
	CreatedAt  string `json:"created_at"`
	Name       string `json:"name"`
	ScreenName string `json:"screen_name"`
}

type UserDMPermissions struct {
	CanDM bool `json:"can_dm"`
}

type UserTranslatedBioWithAvailability struct {
	Data        UserTranslatedBioData `json:"data"`
	IsAvailable bool                  `json:"is_available"`
}

type UserTranslatedBioData struct {
	DestinationLanguage string              `json:"destination_language"`
	Entities            TweetSimpleEntities `json:"entities"`
	SourceLanguage      string              `json:"source_language"`
	Translation         string              `json:"translation"`
}

type UserLegacy struct {
	DefaultProfile          bool               `json:"default_profile"`
	DefaultProfileImage     bool               `json:"default_profile_image"`
	Description             string             `json:"description"`
	Entities                UserLegacyEntities `json:"entities"`
	FastFollowersCount      int                `json:"fast_followers_count"`
	FavouritesCount         int                `json:"favourites_count"`
	FollowRequestSent       bool               `json:"follow_request_sent"`
	FollowersCount          int                `json:"followers_count"`
	FriendsCount            int                `json:"friends_count"`
	HasCustomTimelines      bool               `json:"has_custom_timelines"`
	IsTranslator            bool               `json:"is_translator"`
	ListedCount             int                `json:"listed_count"`
	MediaCount              int                `json:"media_count"`
	NeedsPhoneVerification  bool               `json:"needs_phone_verification"`
	NormalFollowersCount    int                `json:"normal_followers_count"`
	Notifications           bool               `json:"notifications"`
	PinnedTweetIdsStr       []string           `json:"pinned_tweet_ids_str"`
	PossiblySensitive       bool               `json:"possibly_sensitive"`
	ProfileBannerURL        string             `json:"profile_banner_url"`
	ProfileInterstitialType string             `json:"profile_interstitial_type"`
	StatusesCount           int                `json:"statuses_count"`
	TimeZone                string             `json:"time_zone"`
	TranslatorType          string             `json:"translator_type"`
	URL                     string             `json:"url"`
	UTCOffset               int                `json:"utc_offset"`
	WantRetweets            bool               `json:"want_retweets"`
	WithheldDescription     string             `json:"withheld_description"`
	WithheldScope           string             `json:"withheld_scope"`
}

type UserLegacyEntities struct {
	Description map[string]interface{} `json:"description"`
	URL         UserLegacyURLEntity    `json:"url"`
}

type UserLegacyURLEntity struct {
	Urls []UserLegacyURL `json:"urls"`
}

type UserLegacyURL struct {
	DisplayURL  string `json:"display_url"`
	ExpandedURL string `json:"expanded_url"`
	Indices     []int  `json:"indices"`
	URL         string `json:"url"`
}

type UserLocation struct {
	Location string `json:"location"`
}

type UserMediaPermissions struct {
	CanMediaTag bool `json:"can_media_tag"`
}

type UserPrivacy struct {
	Protected bool `json:"protected"`
}

type UserProfessional struct {
	Category         []UserProfessionalCategory `json:"category"`
	ProfessionalType string                     `json:"professional_type"`
	RestId           string                     `json:"rest_id"`
}

type UserProfessionalCategory struct {
	IconName string `json:"icon_name"`
	Id       int    `json:"id"`
	Name     string `json:"name"`
}

type UserProfileBio struct {
	Description string `json:"description"`
}

type UserRelationshipPerspectives struct {
	BlockedBy  bool `json:"blocked_by"`
	Blocking   bool `json:"blocking"`
	FollowedBy bool `json:"followed_by"`
	Following  bool `json:"following"`
	Muting     bool `json:"muting"`
}

type UserVerification struct {
	Verified     bool   `json:"verified"`
	VerifiedType string `json:"verified_type"`
}

func getUserFromResult(data map[string]interface{}) (*User, error) {
	if TypeName, _ := Map.RecursivelyGetValue(data, "__typename").(string); TypeName != "User" {
		return nil, fmt.Errorf("invalid user typename: %v", TypeName)
	}
	return Json.DecodeFromMapInto[User](data)
}

func getUserFromEntry(data map[string]interface{}) (*User, error) {
	if EntryId, ok := data["entryId"].(string); !ok || !Strings.StartsWith(EntryId, "user") {
		return nil, fmt.Errorf("invalid entry_id: %v", EntryId)
	}

	switch Result, ok := Map.RecursivelyGetValue(data, "content", "itemContent", "user_results", "result").(map[string]interface{}); ok {
	case true:
		return getUserFromResult(Result)
	default:
		return nil, errors.New("couldn't get user result data")
	}
}

func getUsersFromEntries(entries []interface{}) (Users []*User) {
	for Index := range entries {
		Entry, ok := entries[Index].(map[string]interface{})
		if !ok {
			continue
		}
		if User, _ := getUserFromEntry(Entry); User != nil {
			Users = append(Users, User)
		}
	}
	return Users
}
