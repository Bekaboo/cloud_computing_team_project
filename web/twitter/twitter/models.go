package twitter

// ContactTweet represents a contact tweet between users
type ContactTweet struct {
	TweetID        string
	FromUser       string
	ToUser         string
	TweetText      string
	TweetTimestamp int64
	ScreenName     string
	Description    string
	Hashtags       string // comma-separated list
	ContactType    string // enum: "reply" or "retweet"
}

// UserResult represents the final result for a contacted user
type UserResult struct {
	UserID           string
	ScreenName       string
	Description      string
	ContactTweetText string
	Score            float64
}

// InteractionScore represents pre-calculated interaction score
type InteractionScore struct {
	FromUser         string
	ToUser           string
	InteractionScore float64
}
