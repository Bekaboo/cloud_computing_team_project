package twitter

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"strings"

	_ "github.com/go-sql-driver/mysql"
)

var db *sql.DB

// InitDatabase initializes the MySQL database connection
func InitDatabase() error {
	dbHost := os.Getenv("MYSQL_HOST")
	dbPort := os.Getenv("MYSQL_PORT")
	dbUser := os.Getenv("MYSQL_USER")
	dbPass := os.Getenv("MYSQL_PASSWORD")
	dbName := os.Getenv("MYSQL_NAME")

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local&interpolateParams=true",
		dbUser, dbPass, dbHost, dbPort, dbName)

	var err error
	db, err = sql.Open("mysql", dsn)
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}

	db.SetMaxOpenConns(100)
	db.SetMaxIdleConns(10)

	// Verify the connection is working
	if err := db.Ping(); err != nil {
		return fmt.Errorf("failed to ping database: %w", err)
	}

	return nil
}

// CloseDatabase closes the database connection
func CloseDatabase() {
	if db != nil {
		db.Close()
	}
}

// GetAllContactsForUser retrieves ALL contact tweets for a user in just 2 queries
func GetAllContactsForUser(userID string) ([]ContactTweet, error) {
	// Try to get from cache first
	if redisClient != nil {
		cachedContacts, found, err := GetCachedContacts(userID)
		if err != nil {
			log.Printf("Cache read error for user %s: %v", userID, err)
		} else if found {
			return cachedContacts, nil
		}
	}

	// Cache miss
	contacts := make([]ContactTweet, 0, 200)

	// Query 1: Get all contacts where user is the sender (from contacts_from)
	query1 := `
		SELECT tweet_id, from_user, to_user, tweet_text, tweet_timestamp,
			tweet_hashtags, from_user_screen_name, from_user_description, from_user_hashtags,
			to_user_screen_name, to_user_description, to_user_hashtags, contact_type
		FROM contacts_from FORCE INDEX(idx_from_type_timestamp)
		WHERE from_user = ? AND contact_type IN ('reply', 'retweet')
	`

	rows1, err := db.Query(query1, userID)
	if err != nil {
		return nil, err
	}
	scanContactRows(rows1, &contacts)
	rows1.Close()

	// Query 2: Get all contacts where user is the recipient (from contacts_to)
	query2 := `
		SELECT tweet_id, from_user, to_user, tweet_text, tweet_timestamp,
			tweet_hashtags, from_user_screen_name, from_user_description, from_user_hashtags,
			to_user_screen_name, to_user_description, to_user_hashtags, contact_type
		FROM contacts_to FORCE INDEX(idx_to_type_timestamp)
		WHERE to_user = ? AND from_user != ? AND contact_type IN ('reply', 'retweet')
	`
	rows2, err := db.Query(query2, userID, userID)
	if err != nil {
		return nil, err
	}
	scanContactRows(rows2, &contacts)
	rows2.Close()

	// Store in cache for next time
	if redisClient != nil {
		if err := SetCachedContacts(userID, contacts); err != nil {
			log.Printf("Cache write error for user %s: %v", userID, err)
		}
	}

	return contacts, nil
}

// scanContactRows scans SQL rows into the contacts slice.
// Handles NULL values for optional fields (screen_name, description, hashtags).
// Continues scanning even if individual rows fail to parse.
func scanContactRows(rows *sql.Rows, contacts *[]ContactTweet) {
	for rows.Next() {
		var c ContactTweet
		var tweetHashtags, fromScreenName, fromDescription, fromHashtags sql.NullString
		var toScreenName, toDescription, toHashtags sql.NullString

		// Scan all fields from the row
		err := rows.Scan(&c.TweetID, &c.FromUser, &c.ToUser, &c.TweetText, &c.TweetTimestamp,
			&tweetHashtags, &fromScreenName, &fromDescription, &fromHashtags,
			&toScreenName, &toDescription, &toHashtags, &c.ContactType)
		if err != nil {
			continue
		}

		c.TweetHashtags = tweetHashtags.String
		c.FromUserScreenName = fromScreenName.String
		c.FromUserDescription = fromDescription.String
		c.FromUserHashtags = fromHashtags.String
		c.ToUserScreenName = toScreenName.String
		c.ToUserDescription = toDescription.String
		c.ToUserHashtags = toHashtags.String

		*contacts = append(*contacts, c)
	}
}

// ExtractUserInfo extracts user info for all users
func ExtractUserInfo(contacts []ContactTweet) map[string]UserInfo {
	userInfo := make(map[string]UserInfo)

	for _, contact := range contacts {
		if _, exists := userInfo[contact.FromUser]; !exists {
			userInfo[contact.FromUser] = UserInfo{
				ScreenName:  contact.FromUserScreenName,
				Description: contact.FromUserDescription,
			}
		}

		if _, exists := userInfo[contact.ToUser]; !exists {
			userInfo[contact.ToUser] = UserInfo{
				ScreenName:  contact.ToUserScreenName,
				Description: contact.ToUserDescription,
			}
		}
	}

	return userInfo
}

// ExtractUserHashtags extracts user hashtags for all users
func ExtractUserHashtags(contacts []ContactTweet) map[string]map[string]int {
	userHashtags := make(map[string]map[string]int)

	for _, contact := range contacts {
		if _, exists := userHashtags[contact.FromUser]; !exists {
			userHashtags[contact.FromUser] = parseHashtags(contact.FromUserHashtags)
		}

		if _, exists := userHashtags[contact.ToUser]; !exists {
			userHashtags[contact.ToUser] = parseHashtags(contact.ToUserHashtags)
		}
	}

	return userHashtags
}

// parseHashtags parses a hashtag string in the format
// "tag1=count1,tag2=count2,..." into a map of hashtag -> count.
func parseHashtags(hashtagsText string) map[string]int {
	hashtags := make(map[string]int)

	if hashtagsText == "" {
		return hashtags
	}

	// Split by comma to get individual tag=count pairs
	pairs := strings.Split(hashtagsText, ",")
	for _, pair := range pairs {
		pair = strings.TrimSpace(pair)
		if pair == "" {
			continue
		}

		// Split each pair by '=' to get tag and count
		parts := strings.SplitN(pair, "=", 2)
		if len(parts) != 2 {
			continue // Skip malformed pairs
		}

		tag := strings.TrimSpace(parts[0])
		var count int
		// Parse count as integer
		if _, err := fmt.Sscanf(strings.TrimSpace(parts[1]), "%d", &count); err != nil {
			continue // Skip if count is not a valid integer
		}

		hashtags[tag] = count
	}

	return hashtags
}
