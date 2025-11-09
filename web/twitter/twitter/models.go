package twitter

// ContactTweet represents a contact tweet between users
type ContactTweet struct {
	TweetID        string `json:"tweet_id"`
	FromUser       string `json:"from_user"`
	ToUser         string `json:"to_user"`
	TweetText      string `json:"tweet_text"`
	TweetTimestamp int64  `json:"tweet_timestamp"`
	ScreenName     string `json:"screen_name"`
	Description    string `json:"description"`
	Hashtags       string `json:"hashtags"`     // comma-separated list
	ContactType    string `json:"contact_type"` // enum: "reply" or "retweet"
}

// UserResult represents the final result for a contacted user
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
