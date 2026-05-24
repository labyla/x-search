package xsearch

import (
	"context"
	"log"
	"testing"

	http "github.com/labyla/x-search/utils/Http"
	json "github.com/labyla/x-search/utils/Json"
)

func TestTweets(t *testing.T) {
	var (
		ctx = context.Background()
	)

	cookies := `[
    {
        "domain": ".x.com",
        "expirationDate": 1803072508.892753,
        "hostOnly": false,
        "httpOnly": true,
        "name": "auth_token",
        "path": "/",
        "sameSite": "no_restriction",
        "secure": true,
        "session": false,
        "storeId": null,
        "value": "3aadc86606c67013cac556bf64328a8c1457b934"
    },
    {
        "domain": ".x.com",
        "expirationDate": 1803072128.874907,
        "hostOnly": false,
        "httpOnly": false,
        "name": "guest_id",
        "path": "/",
        "sameSite": "no_restriction",
        "secure": true,
        "session": false,
        "storeId": null,
        "value": "v1%3A176885772879908199"
    },
    {
        "domain": ".x.com",
        "expirationDate": 1808432460.502765,
        "hostOnly": false,
        "httpOnly": false,
        "name": "twid",
        "path": "/",
        "sameSite": "no_restriction",
        "secure": true,
        "session": false,
        "storeId": null,
        "value": "u%3D1906700133703589888"
    },
    {
        "domain": ".x.com",
        "expirationDate": 1776897724.601705,
        "hostOnly": false,
        "httpOnly": true,
        "name": "__cf_bm",
        "path": "/",
        "sameSite": null,
        "secure": true,
        "session": false,
        "storeId": null,
        "value": "Y9HPsIRt_rCbG.qYt_kEIEyeptGPTYSyPy9et__N.6M-1776895924.5272362-1.0.1.1-.a72LJ2SDupUjMGoETlGlp0N.6dEI0riE_fELV7uTWvbZXp7Q0y8zwS69n.bOi3ZWMbNkbhKluU9IgnjT2tlN_FpXjW1m68YKFp8w9RfGv.QdhgQGLR32xkyEPViykGp"
    },
    {
        "domain": ".x.com",
        "expirationDate": 1803072509.288972,
        "hostOnly": false,
        "httpOnly": false,
        "name": "ct0",
        "path": "/",
        "sameSite": "lax",
        "secure": true,
        "session": false,
        "storeId": null,
        "value": "0874681c35825656cfc4d286f9be5a64e52851c75a1733024f80c9beaf87177b6428626c7bb22732b7bc30adfebe987784ac98946816b35a074fe813d5e63a1a87617472f51e1adcb10b2acb64fb32a5"
    },
    {
        "domain": ".x.com",
        "expirationDate": 1786752477.817281,
        "hostOnly": false,
        "httpOnly": false,
        "name": "d_prefs",
        "path": "/",
        "sameSite": null,
        "secure": true,
        "session": false,
        "storeId": null,
        "value": "MToxLGNvbnNlbnRfdmVyc2lvbjoyLHRleHRfdmVyc2lvbjoxMDAw"
    },
    {
        "domain": ".x.com",
        "expirationDate": 1803072128.677636,
        "hostOnly": false,
        "httpOnly": false,
        "name": "dnt",
        "path": "/",
        "sameSite": "no_restriction",
        "secure": true,
        "session": false,
        "storeId": null,
        "value": "1"
    },
    {
        "domain": ".x.com",
        "expirationDate": 1808950664.780166,
        "hostOnly": false,
        "httpOnly": false,
        "name": "guest_id_ads",
        "path": "/",
        "sameSite": "no_restriction",
        "secure": true,
        "session": false,
        "storeId": null,
        "value": "v1%3A176885772879908199"
    },
    {
        "domain": ".x.com",
        "expirationDate": 1808950664.780551,
        "hostOnly": false,
        "httpOnly": false,
        "name": "guest_id_marketing",
        "path": "/",
        "sameSite": "no_restriction",
        "secure": true,
        "session": false,
        "storeId": null,
        "value": "v1%3A176885772879908199"
    },
    {
        "domain": ".x.com",
        "expirationDate": 1803072508.892407,
        "hostOnly": false,
        "httpOnly": true,
        "name": "kdt",
        "path": "/",
        "sameSite": null,
        "secure": true,
        "session": false,
        "storeId": null,
        "value": "E8OLgS7TZK7Dh3TbyKftjjqMMrjG6SZ3o79mZEKG"
    },
    {
        "domain": ".x.com",
        "expirationDate": 1805414878.377324,
        "hostOnly": false,
        "httpOnly": false,
        "name": "personalization_id",
        "path": "/",
        "sameSite": "no_restriction",
        "secure": true,
        "session": false,
        "storeId": null,
        "value": "\"v1_LbzEJ+eT2JsLP6OOX/jvKA==\""
    }
]`

	Client, err := NewClient(ctx, NewClientParam{
		HttpClientParam: http.NewClientParam{
			GetCookiesData: cookies,

			//UserAgent: "Mozilla/5.0 (Macintosh; Intel Mac OS X 14_6_1) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.5 Safari/605.1.15",

			//Proxy: "127.0.0.1:1080:socks5",
		},

		// AuthorizationMethod: AuthorizationMethodAuthToken{
		// 	AuthToken: "3aadc86606c67013cac556bf64328a8c1457b934",
		// },
	})
	if err != nil {
		t.Fatalf("failed to create new client: %v", err)
	}

	Result, err := Client.SearchTweets(ctx, SearchTweetsParam{
		Variables: SearchTweetsVariables{
			Query: BuildQuery(BuildQueryParam{
				//Words:    []string{"cat", "dog"},
				FromUsers: []string{"readylayerone"},
				Language:  LANGUAGE_ENGLISH,
			}),
			Count: 20,
			//Cursor:  "DAADDAABCgABGiuxdNKWEJkKAAIaK4CMVleQPgAIAAIAAAABCAADAAAAAQgABAAAAAAKAAUaK7FNfsBOIAoABhorsU1-v9jwAAA",
			Product: PRODUCT_LATEST,
		},
		Features: FEATURES_DEFAULT,
	})
	if err != nil {
		log.Fatalf("failed to get tweets: %v", err)
	}
	for _, Tweet := range Result.Tweets {
		log.Print(Tweet.FullText)
		log.Print("========================================")
	}
	log.Print(Result.CursorTop)
	log.Print(Result.CursorBottom)
}

func TestUsers(t *testing.T) {
	var (
		ctx = context.Background()
	)

	cookies := `[
    {
        "domain": ".x.com",
        "expirationDate": 1803072508.892753,
        "hostOnly": false,
        "httpOnly": true,
        "name": "auth_token",
        "path": "/",
        "sameSite": "no_restriction",
        "secure": true,
        "session": false,
        "storeId": null,
        "value": "3aadc86606c67013cac556bf64328a8c1457b934"
    },
    {
        "domain": ".x.com",
        "expirationDate": 1803072128.874907,
        "hostOnly": false,
        "httpOnly": false,
        "name": "guest_id",
        "path": "/",
        "sameSite": "no_restriction",
        "secure": true,
        "session": false,
        "storeId": null,
        "value": "v1%3A176885772879908199"
    },
    {
        "domain": ".x.com",
        "expirationDate": 1808432460.502765,
        "hostOnly": false,
        "httpOnly": false,
        "name": "twid",
        "path": "/",
        "sameSite": "no_restriction",
        "secure": true,
        "session": false,
        "storeId": null,
        "value": "u%3D1906700133703589888"
    },
    {
        "domain": ".x.com",
        "expirationDate": 1776897724.601705,
        "hostOnly": false,
        "httpOnly": true,
        "name": "__cf_bm",
        "path": "/",
        "sameSite": null,
        "secure": true,
        "session": false,
        "storeId": null,
        "value": "Y9HPsIRt_rCbG.qYt_kEIEyeptGPTYSyPy9et__N.6M-1776895924.5272362-1.0.1.1-.a72LJ2SDupUjMGoETlGlp0N.6dEI0riE_fELV7uTWvbZXp7Q0y8zwS69n.bOi3ZWMbNkbhKluU9IgnjT2tlN_FpXjW1m68YKFp8w9RfGv.QdhgQGLR32xkyEPViykGp"
    },
    {
        "domain": ".x.com",
        "expirationDate": 1803072509.288972,
        "hostOnly": false,
        "httpOnly": false,
        "name": "ct0",
        "path": "/",
        "sameSite": "lax",
        "secure": true,
        "session": false,
        "storeId": null,
        "value": "0874681c35825656cfc4d286f9be5a64e52851c75a1733024f80c9beaf87177b6428626c7bb22732b7bc30adfebe987784ac98946816b35a074fe813d5e63a1a87617472f51e1adcb10b2acb64fb32a5"
    },
    {
        "domain": ".x.com",
        "expirationDate": 1786752477.817281,
        "hostOnly": false,
        "httpOnly": false,
        "name": "d_prefs",
        "path": "/",
        "sameSite": null,
        "secure": true,
        "session": false,
        "storeId": null,
        "value": "MToxLGNvbnNlbnRfdmVyc2lvbjoyLHRleHRfdmVyc2lvbjoxMDAw"
    },
    {
        "domain": ".x.com",
        "expirationDate": 1803072128.677636,
        "hostOnly": false,
        "httpOnly": false,
        "name": "dnt",
        "path": "/",
        "sameSite": "no_restriction",
        "secure": true,
        "session": false,
        "storeId": null,
        "value": "1"
    },
    {
        "domain": ".x.com",
        "expirationDate": 1808950664.780166,
        "hostOnly": false,
        "httpOnly": false,
        "name": "guest_id_ads",
        "path": "/",
        "sameSite": "no_restriction",
        "secure": true,
        "session": false,
        "storeId": null,
        "value": "v1%3A176885772879908199"
    },
    {
        "domain": ".x.com",
        "expirationDate": 1808950664.780551,
        "hostOnly": false,
        "httpOnly": false,
        "name": "guest_id_marketing",
        "path": "/",
        "sameSite": "no_restriction",
        "secure": true,
        "session": false,
        "storeId": null,
        "value": "v1%3A176885772879908199"
    },
    {
        "domain": ".x.com",
        "expirationDate": 1803072508.892407,
        "hostOnly": false,
        "httpOnly": true,
        "name": "kdt",
        "path": "/",
        "sameSite": null,
        "secure": true,
        "session": false,
        "storeId": null,
        "value": "E8OLgS7TZK7Dh3TbyKftjjqMMrjG6SZ3o79mZEKG"
    },
    {
        "domain": ".x.com",
        "expirationDate": 1805414878.377324,
        "hostOnly": false,
        "httpOnly": false,
        "name": "personalization_id",
        "path": "/",
        "sameSite": "no_restriction",
        "secure": true,
        "session": false,
        "storeId": null,
        "value": "\"v1_LbzEJ+eT2JsLP6OOX/jvKA==\""
    }
]`

	Client, err := NewClient(ctx, NewClientParam{
		HttpClientParam: http.NewClientParam{
			GetCookiesData: cookies,

			//UserAgent: "Mozilla/5.0 (Macintosh; Intel Mac OS X 14_6_1) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.5 Safari/605.1.15",

			//Proxy: "127.0.0.1:1080:socks5",
		},

		// AuthorizationMethod: AuthorizationMethodAuthToken{
		// 	AuthToken: "3aadc86606c67013cac556bf64328a8c1457b934",
		// },
	})
	if err != nil {
		t.Fatalf("failed to create new client: %v", err)
	}

	Result, err := Client.SearchUsers(ctx, SearchUsersParam{
		Variables: SearchUsersVariables{
			Query:   Query("dsa"),
			Count:   20,
			Product: PRODUCT_PEOPLE,
		},
		Features: FEATURES_DEFAULT,
	})
	if err != nil {
		log.Fatalf("failed to search users: %v", err)
	}
	if len(Result.Users) == 0 {
		t.Fatal("expected at least one user")
	}

	for _, User := range Result.Users {
		log.Printf("@%v (%v)", User.Core.ScreenName, User.Core.Name)
		log.Print("========================================")
	}
	log.Print(Result.CursorTop)
	log.Print(Result.CursorBottom)
}

func TestGetTweetById(t *testing.T) {
	var (
		ctx = context.Background()
	)

	cookies := `[
  {
    "domain": ".x.com",
    "expirationDate": 1803072508.892753,
    "hostOnly": false,
    "httpOnly": true,
    "name": "auth_token",
    "path": "/",
    "sameSite": "no_restriction",
    "secure": true,
    "session": false,
    "storeId": null,
    "value": "3aadc86606c67013cac556bf64328a8c1457b934"
  },
  {
    "domain": ".x.com",
    "expirationDate": 1803072128.874907,
    "hostOnly": false,
    "httpOnly": false,
    "name": "guest_id",
    "path": "/",
    "sameSite": "no_restriction",
    "secure": true,
    "session": false,
    "storeId": null,
    "value": "v1%3A176885772879908199"
  },
  {
    "domain": ".x.com",
    "expirationDate": 1808432460.502765,
    "hostOnly": false,
    "httpOnly": false,
    "name": "twid",
    "path": "/",
    "sameSite": "no_restriction",
    "secure": true,
    "session": false,
    "storeId": null,
    "value": "u%3D1906700133703589888"
  },
  {
    "domain": ".x.com",
    "expirationDate": 1776897724.601705,
    "hostOnly": false,
    "httpOnly": true,
    "name": "__cf_bm",
    "path": "/",
    "sameSite": null,
    "secure": true,
    "session": false,
    "storeId": null,
    "value": "Y9HPsIRt_rCbG.qYt_kEIEyeptGPTYSyPy9et__N.6M-1776895924.5272362-1.0.1.1-.a72LJ2SDupUjMGoETlGlp0N.6dEI0riE_fELV7uTWvbZXp7Q0y8zwS69n.bOi3ZWMbNkbhKluU9IgnjT2tlN_FpXjW1m68YKFp8w9RfGv.QdhgQGLR32xkyEPViykGp"
  },
  {
    "domain": ".x.com",
    "expirationDate": 1803072509.288972,
    "hostOnly": false,
    "httpOnly": false,
    "name": "ct0",
    "path": "/",
    "sameSite": "lax",
    "secure": true,
    "session": false,
    "storeId": null,
    "value": "0874681c35825656cfc4d286f9be5a64e52851c75a1733024f80c9beaf87177b6428626c7bb22732b7bc30adfebe987784ac98946816b35a074fe813d5e63a1a87617472f51e1adcb10b2acb64fb32a5"
  },
  {
    "domain": ".x.com",
    "expirationDate": 1786752477.817281,
    "hostOnly": false,
    "httpOnly": false,
    "name": "d_prefs",
    "path": "/",
    "sameSite": null,
    "secure": true,
    "session": false,
    "storeId": null,
    "value": "MToxLGNvbnNlbnRfdmVyc2lvbjoyLHRleHRfdmVyc2lvbjoxMDAw"
  },
  {
    "domain": ".x.com",
    "expirationDate": 1803072128.677636,
    "hostOnly": false,
    "httpOnly": false,
    "name": "dnt",
    "path": "/",
    "sameSite": "no_restriction",
    "secure": true,
    "session": false,
    "storeId": null,
    "value": "1"
  },
  {
    "domain": ".x.com",
    "expirationDate": 1808950664.780166,
    "hostOnly": false,
    "httpOnly": false,
    "name": "guest_id_ads",
    "path": "/",
    "sameSite": "no_restriction",
    "secure": true,
    "session": false,
    "storeId": null,
    "value": "v1%3A176885772879908199"
  },
  {
    "domain": ".x.com",
    "expirationDate": 1808950664.780551,
    "hostOnly": false,
    "httpOnly": false,
    "name": "guest_id_marketing",
    "path": "/",
    "sameSite": "no_restriction",
    "secure": true,
    "session": false,
    "storeId": null,
    "value": "v1%3A176885772879908199"
  },
  {
    "domain": ".x.com",
    "expirationDate": 1803072508.892407,
    "hostOnly": false,
    "httpOnly": true,
    "name": "kdt",
    "path": "/",
    "sameSite": null,
    "secure": true,
    "session": false,
    "storeId": null,
    "value": "E8OLgS7TZK7Dh3TbyKftjjqMMrjG6SZ3o79mZEKG"
  },
  {
    "domain": ".x.com",
    "expirationDate": 1805414878.377324,
    "hostOnly": false,
    "httpOnly": false,
    "name": "personalization_id",
    "path": "/",
    "sameSite": "no_restriction",
    "secure": true,
    "session": false,
    "storeId": null,
    "value": "\"v1_LbzEJ+eT2JsLP6OOX/jvKA==\""
  }
]`

	Client, err := NewClient(ctx, NewClientParam{
		HttpClientParam: http.NewClientParam{
			GetCookiesData: cookies,
		},
	})
	if err != nil {
		t.Fatalf("failed to create new client: %v", err)
	}

	const TweetID = "2047354795141562644"

	Tweet, err := Client.GetTweetById(ctx, TweetID)
	if err != nil {
		t.Fatalf("failed to get tweet by id: %v", err)
	}
	if Tweet == nil {
		t.Fatal("expected tweet, got nil")
	}
	if Tweet.RestId != TweetID && Tweet.Id != TweetID {
		t.Fatalf("unexpected tweet id: rest_id=%v id=%v expected=%v", Tweet.RestId, Tweet.Id, TweetID)
	}
	if Tweet.FullText == "" {
		t.Fatal("expected non-empty tweet text")
	}

	log.Printf("tweet by id: @%v (%v)", Tweet.Core.UserResults.Result.Core.ScreenName, Tweet.FullText)
}

func BenchmarkSearchParam(b *testing.B) {
	Param := SearchTweetsParam{
		Variables: SearchTweetsVariables{
			Query: BuildQuery(BuildQueryParam{
				FromUsers:      []string{"0xMert_"},
				Language:       LANGUAGE_ENGLISH,
				IncludeReplies: true,
			}),
			Count:   20,
			Cursor:  "DAADDAABAAgAAgAAAAEIAAMAAAAACAAEAAAAAAoABRorgBFAQCcQCgAGGiuAEUA_2PAAAA",
			Product: PRODUCT_LATEST,
		},
		Features: FEATURES_DEFAULT,
	}

	log.Print(Param.Variables.String())
}

func BenchmarkGetTweetFromResult(b *testing.B) {
	JsonData := `
  {
    "__typename": "Tweet",
    "core": {
      "user_results": {
        "result": {
          "__typename": "User",
          "affiliates_highlighted_label": {},
          "avatar": {
            "image_url": "https://pbs.twimg.com/profile_images/1966498325559115776/0ts0P4uP_normal.jpg"
          },
          "core": {
            "created_at": "Sun Jun 22 03:31:24 +0000 2025",
            "name": "セナ@ADHDを才能に変える思考法",
            "screen_name": "otonashikotoba"
          },
          "dm_permissions": {
            "can_dm": false
          },
          "follow_request_sent": false,
          "grok_translated_bio_with_availability": {
            "data": {
              "destination_language": "en",
              "entities": {
                "hashtags": [],
                "symbols": [],
                "urls": [],
                "user_mentions": []
              },
              "source_language": "ja",
              "translation": "President of a web marketing company / Sharing tips to overcome the challenges of ADHD/HSP, such as inability to focus and easy distraction.  \nDelivering action techniques and income-boosting strategies based on brain science × psychology to turn traits into \"weapons.\"  \nPR and SNS management services: DM for details / Methods to achieve a natural, authentic way of working without forcing it 👇"
            },
            "is_available": true
          },
          "has_graduated_access": true,
          "id": "VXNlcjoxOTM2NjI4MDA5OTk5NzQ1MDI0",
          "is_blue_verified": true,
          "legacy": {
            "default_profile": true,
            "default_profile_image": false,
            "description": "WEBマーケ会社の社長/集中できない・すぐ気が散るADHD/HSPの生きづらさを解消するヒントを発信。 脳科学×心理学ベースで 特性を「武器」に変える行動術・収入アップ術を発信。PRやSNS運用代行はDMで/ 無理せず自分らしい働き方を実現する方法👇",
            "entities": {
              "description": {},
              "url": {
                "urls": [
                  {
                    "display_url": "sub.wismagic21.com/p/DRBMXoRgenq0",
                    "expanded_url": "https://sub.wismagic21.com/p/DRBMXoRgenq0",
                    "indices": [
                      0,
                      23
                    ],
                    "url": "https://t.co/IVz87viBSM"
                  }
                ]
              }
            },
            "fast_followers_count": 0,
            "favourites_count": 3445,
            "follow_request_sent": false,
            "followers_count": 43539,
            "friends_count": 130,
            "has_custom_timelines": false,
            "is_translator": false,
            "listed_count": 151,
            "media_count": 162,
            "needs_phone_verification": false,
            "normal_followers_count": 43539,
            "notifications": false,
            "pinned_tweet_ids_str": [
              "2007708603101151666"
            ],
            "possibly_sensitive": false,
            "profile_banner_url": "https://pbs.twimg.com/profile_banners/1936628009999745024/1761788571",
            "profile_interstitial_type": "",
            "statuses_count": 9274,
            "time_zone": "",
            "translator_type": "none",
            "url": "https://t.co/IVz87viBSM",
            "utc_offset": 0,
            "want_retweets": false,
            "withheld_description": "",
            "withheld_scope": ""
          },
          "location": {
            "location": ""
          },
          "media_permissions": {
            "can_media_tag": true
          },
          "parody_commentary_fan_label": "None",
          "privacy": {
            "protected": false
          },
          "profile_bio": {
            "description": "WEBマーケ会社の社長/集中できない・すぐ気が散るADHD/HSPの生きづらさを解消するヒントを発信。 脳科学×心理学ベースで 特性を「武器」に変える行動術・収入アップ術を発信。PRやSNS運用代行はDMで/ 無理せず自分らしい働き方を実現する方法👇"
          },
          "profile_description_language": "ja",
          "profile_image_shape": "Circle",
          "relationship_perspectives": {
            "blocked_by": false,
            "blocking": false,
            "followed_by": false,
            "following": false,
            "muting": false
          },
          "rest_id": "1936628009999745024",
          "super_follow_eligible": false,
          "super_followed_by": false,
          "super_following": false,
          "verification": {
            "verified": false
          }
        }
      }
    },
    "edit_control": {
      "edit_tweet_ids": [
        "2019161589383942284"
      ],
      "editable_until_msecs": "1770244211000",
      "edits_remaining": "5",
      "is_edit_eligible": false
    },
    "grok_analysis_button": true,
    "grok_annotations": {
      "is_image_editable_by_grok": false
    },
    "grok_translated_post_with_availability": {
      "data": {
        "associated_data": {},
        "destination_language": "en",
        "entities": {
          "hashtags": [],
          "symbols": [],
          "urls": [],
          "user_mentions": []
        },
        "source_language": "ja",
        "translation": "I'm gonna tell a bit of a scary story  \nWhen you have both ADHD and ASD  \nIt's way too hellish, you know↓"
      },
      "is_available": true
    },
    "is_translatable": true,
    "legacy": {
      "bookmark_count": 679,
      "bookmarked": false,
      "conversation_id_str": "2019161589383942284",
      "created_at": "Wed Feb 04 21:30:11 +0000 2026",
      "display_text_range": [
        0,
        34
      ],
      "entities": {
        "hashtags": [],
        "smarttags": [],
        "symbols": [],
        "timestamps": [],
        "urls": [],
        "user_mentions": []
      },
      "favorite_count": 1549,
      "favorited": false,
      "full_text": "ちょっと恐い話をするわ\nADHDとASD併発すると\n地獄すぎるねん↓",
      "id_str": "2019161589383942284",
      "is_quote_status": false,
      "lang": "ja",
      "quote_count": 42,
      "reply_count": 31,
      "retweet_count": 145,
      "retweeted": false,
      "user_id_str": "1936628009999745024"
    },
    "rest_id": "2019161589383942284",
    "source": "<a href=\"https://buffer.com\" rel=\"nofollow\">Buffer</a>",
    "unmention_data": {},
    "views": {
      "count": "394184",
      "state": "EnabledWithCount"
    }
  }
}`
	Data, err := json.DecodeFromStringInto[map[string]interface{}](JsonData)
	if err != nil {
		log.Fatal(err)
	}

	log.Print(getTweetFromResult(*Data))
}

func TestBuildQuery(t *testing.T) {
	log.Print(BuildQuery(BuildQueryParam{
		Words:         []string{"cat", "dog"},
		NegativeWords: []string{"fish", "bear"},
		Hashtags:      []string{"letsgo", "csgo"},
	}))
}
