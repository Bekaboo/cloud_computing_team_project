package twitter

type ContactTweet struct {
	TweetID             string `json:"tweet_id"`
	FromUser            string `json:"from_user"`
	ToUser              string `json:"to_user"`
	TweetText           string `json:"tweet_text"`
	TweetTimestamp      int64  `json:"tweet_timestamp"`
	TweetHashtags       string `json:"tweet_hashtags"`
	FromUserScreenName  string `json:"from_user_screen_name"`
	FromUserDescription string `json:"from_user_description"`
	FromUserHashtags    string `json:"from_user_hashtags"`
	ToUserScreenName    string `json:"to_user_screen_name"`
	ToUserDescription   string `json:"to_user_description"`
	ToUserHashtags      string `json:"to_user_hashtags"`
	ContactType         string `json:"contact_type"`
}

type UserResult struct {
	UserID           string  `json:"user_id"`
	ScreenName       string  `json:"screen_name"`
	Description      string  `json:"description"`
	ContactTweetText string  `json:"contact_tweet_text"`
	Score            float64 `json:"score"`
}

type UserInfo struct {
	ScreenName  string `json:"screen_name"`
	Description string `json:"description"`
}
