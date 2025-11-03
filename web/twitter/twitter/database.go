package twitter

import (
	"database/sql"
	"fmt"
	"math"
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

	// Initialize caches
	initCaches()

	return nil
}

// CloseDatabase closes the database connection
func CloseDatabase() {
	if db != nil {
		db.Close()
	}
}

// GetConnectedUserIDs retrieves all user IDs that have interaction scores with the given user.
// This makes two queries faster trading the space for time: in Spark ETL we already calculated all the user-interaction entries, so there will be no missing entries, and no need for filtering and scanning the whole table.
func GetConnectedUserIDs(userID string) ([]string, error) {
	// Query 1: Get all users that within the interaction scores FROM this user
	query1 := `SELECT to_user FROM interaction_scores WHERE from_user = ?`
	rows1, err := db.Query(query1, userID)
	if err != nil {
		return nil, err
	}

	userIDs := make([]string, 0, 100)
	userIDSet := make(map[string]bool, 100)

	for rows1.Next() {
		var otherUserID string
		if err := rows1.Scan(&otherUserID); err != nil {
			continue
		}
		if !userIDSet[otherUserID] {
			userIDSet[otherUserID] = true
			userIDs = append(userIDs, otherUserID)
		}
	}
	rows1.Close()

	// Query 2: Get all users that within the interaction scores TO this user
	query2 := `SELECT from_user FROM interaction_scores WHERE to_user = ?`
	rows2, err := db.Query(query2, userID)
	if err != nil {
		return nil, err
	}

	// Scan results from second query and add any new user IDs
	for rows2.Next() {
		var otherUserID string
		if err := rows2.Scan(&otherUserID); err != nil {
			continue
		}
		if !userIDSet[otherUserID] {
			userIDSet[otherUserID] = true
			userIDs = append(userIDs, otherUserID)
		}
	}
	rows2.Close()

	return userIDs, nil
}

// GetContactTweetsForUsers retrieves contact tweets between the user and specific other users.
// Contacts can be filtered by type: "reply", "retweet", or "both".
// Optimization: the philosophy is to batch retrieve the contact tweets in two queries, instead of querying for each user individually (introducing N+1 queries)
func GetContactTweetsForUsers(userID string, otherUserIDs []string, contactType string) ([]ContactTweet, error) {
	// Early return if no users to query
	if len(otherUserIDs) == 0 {
		return []ContactTweet{}, nil
	}

	// Determine which contact types to filter by
	type1, type2 := getTypeFilters(contactType)

	// Build placeholders for IN clause ("?, ?, ?")
	placeholders := make([]string, len(otherUserIDs))
	for i := range placeholders {
		placeholders[i] = "?"
	}
	inClause := strings.Join(placeholders, ",")

	contacts := make([]ContactTweet, 0, len(otherUserIDs)*2)

	// Query 1: Get contacts where userID is the sender
	// Here We need to use FORCE INDEX to ensure the optimal index is used
	// MySQL will pick the primary key index for the query otherwise.
	query1 := fmt.Sprintf(`
		SELECT tweet_id, from_user, to_user, tweet_text, tweet_timestamp,
			screen_name, description, hashtags, contact_type
		FROM contacts FORCE INDEX (idx_from_to_type_timestamp)
		WHERE from_user = ? AND to_user IN (%s) AND contact_type IN (?, ?)
	`, inClause)

	// Build arguments: userID, all otherUserIDs, type1, type2
	args1 := make([]any, 0, len(otherUserIDs)+3)
	args1 = append(args1, userID)
	for _, otherUserID := range otherUserIDs {
		args1 = append(args1, otherUserID)
	}
	args1 = append(args1, type1, type2)

	rows1, err := db.Query(query1, args1...)
	if err != nil {
		return nil, err
	}
	scanContactRows(rows1, &contacts)
	rows1.Close()

	// Query 2: Get contacts where userID is the recipient
	// Same optimization with FORCE INDEX
	query2 := fmt.Sprintf(`
		SELECT tweet_id, from_user, to_user, tweet_text, tweet_timestamp,
			screen_name, description, hashtags, contact_type
		FROM contacts FORCE INDEX (idx_to_from_type_timestamp)
		WHERE to_user = ? AND from_user IN (%s) AND contact_type IN (?, ?)
	`, inClause)

	// Build arguments for second query
	args2 := make([]any, 0, len(otherUserIDs)+3)
	args2 = append(args2, userID)
	for _, otherUserID := range otherUserIDs {
		args2 = append(args2, otherUserID)
	}
	args2 = append(args2, type1, type2)

	rows2, err := db.Query(query2, args2...)
	if err != nil {
		return nil, err
	}
	scanContactRows(rows2, &contacts)
	rows2.Close()

	return contacts, nil
}

// getTypeFilters returns the type filters for the query based on the contactType parameter.
func getTypeFilters(contactType string) (string, string) {
	if contactType == "both" {
		return "reply", "retweet"
	}
	return contactType, contactType
}

// scanContactRows scans SQL rows into the contacts slice.
// Handles NULL values for optional fields (screen_name, description, hashtags).
// Continues scanning even if individual rows fail to parse.
func scanContactRows(rows *sql.Rows, contacts *[]ContactTweet) {
	for rows.Next() {
		var c ContactTweet
		var screenName, description, hashtags sql.NullString

		// Scan all fields from the row
		err := rows.Scan(&c.TweetID, &c.FromUser, &c.ToUser, &c.TweetText, &c.TweetTimestamp,
			&screenName, &description, &hashtags, &c.ContactType)
		if err != nil {
			continue // Skip rows that fail to scan
		}

		// Convert SQL NULL strings to empty strings
		c.ScreenName = screenName.String
		c.Description = description.String
		c.Hashtags = hashtags.String

		*contacts = append(*contacts, c)
	}
}

// GetInteractionScores retrieves interaction counts for multiple user pairs and calculates combined scores.
// For each user pair, it sums interactions in both directions: A->B and B->A
func GetInteractionScores(queryUser string, otherUsers []string) (map[string]float64, error) {
	// Early return if no users to query
	if len(otherUsers) == 0 {
		return make(map[string]float64), nil
	}

	// Maps to store counts for both directions
	type InteractionCounts struct {
		ReplyCount   int
		RetweetCount int
	}

	interactions := make(map[string]*InteractionCounts, len(otherUsers))

	// Initialize all users
	for _, otherUser := range otherUsers {
		interactions[otherUser] = &InteractionCounts{}
	}

	// Build placeholders and arguments for IN clause
	placeholders := make([]string, len(otherUsers))
	args := make([]any, len(otherUsers)+1)
	args[0] = queryUser
	for i, otherUser := range otherUsers {
		placeholders[i] = "?"
		args[i+1] = otherUser
	}

	// Query 1: Get counts where queryUser sent interactions to others (A -> B)
	query1 := fmt.Sprintf(`SELECT to_user, reply_count, retweet_count
		FROM interaction_scores
		WHERE from_user = ? AND to_user IN (%s)`, strings.Join(placeholders, ","))

	rows1, err := db.Query(query1, args...)
	if err != nil {
		return nil, err
	}

	// Scan scores from first query
	for rows1.Next() {
		var toUser string
		var replyCount, retweetCount int
		if err := rows1.Scan(&toUser, &replyCount, &retweetCount); err != nil {
			continue
		}
		interactions[toUser].ReplyCount += replyCount
		interactions[toUser].RetweetCount += retweetCount
	}
	rows1.Close()

	// Build arguments for second query (order is different)
	args2 := make([]any, len(otherUsers)+1)
	args2[len(args2)-1] = queryUser // queryUser goes at the end for this query
	for i, otherUser := range otherUsers {
		args2[i] = otherUser
	}

	// Query 2: Get counts where others sent interactions to queryUser (B -> A)
	query2 := fmt.Sprintf(`SELECT from_user, reply_count, retweet_count
		FROM interaction_scores
		WHERE from_user IN (%s) AND to_user = ?`, strings.Join(placeholders, ","))

	rows2, err := db.Query(query2, args2...)
	if err != nil {
		return nil, err
	}

	// Scan scores from second query
	// Special Case: Skip self-interaction to avoid double-counting
	for rows2.Next() {
		var fromUser string
		var replyCount, retweetCount int
		if err := rows2.Scan(&fromUser, &replyCount, &retweetCount); err != nil {
			continue
		}
		// Skip if fromUser is the same as queryUser (self-interaction)
		if fromUser == queryUser {
			continue
		}
		interactions[fromUser].ReplyCount += replyCount
		interactions[fromUser].RetweetCount += retweetCount
	}
	rows2.Close()

	// Calculate interaction score: log(1 + 2 * total_reply_count + total_retweet_count)
	scores := make(map[string]float64, len(otherUsers))
	for otherUser, counts := range interactions {
		weightedCount := 2*counts.ReplyCount + counts.RetweetCount
		score := math.Log(1.0 + float64(weightedCount))
		scores[otherUser] = score
	}

	return scores, nil
}

// GetUserHashtags retrieves hashtags for multiple users from the user_hashtags table with caching.
func GetUserHashtags(userIDs []string) (map[string]map[string]int, error) {
	// Early return if no users to query
	if len(userIDs) == 0 {
		return make(map[string]map[string]int), nil
	}

	result := make(map[string]map[string]int, len(userIDs))
	uncachedUserIDs := make([]string, 0, len(userIDs))

	// Check cache first
	for _, userID := range userIDs {
		if hashtags, found := userHashtagsCacheStore.get(userID); found {
			result[userID] = hashtags
		} else {
			uncachedUserIDs = append(uncachedUserIDs, userID)
		}
	}

	// If all users were cached, return immediately
	if len(uncachedUserIDs) == 0 {
		return result, nil
	}

	// Query database for uncached users
	placeholders := make([]string, len(uncachedUserIDs))
	args := make([]any, len(uncachedUserIDs))
	for i, userID := range uncachedUserIDs {
		placeholders[i] = "?"
		args[i] = userID
	}

	// Query user_hashtags table
	query := fmt.Sprintf(`SELECT user_id, hashtags
		FROM user_hashtags
		WHERE user_id IN (%s)`, strings.Join(placeholders, ","))

	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// Store fetched data in cache with mutex protection for writes
	cacheMutex.Lock()
	for rows.Next() {
		var userID, hashtagsText string
		if err := rows.Scan(&userID, &hashtagsText); err != nil {
			continue
		}

		hashtags := parseHashtags(hashtagsText)
		result[userID] = hashtags
		userHashtagsCacheStore.set(userID, hashtags)
	}

	// Ensure all requested users have an entry, even if empty
	for _, userID := range uncachedUserIDs {
		if _, exists := result[userID]; !exists {
			emptyHashtags := make(map[string]int)
			result[userID] = emptyHashtags
			userHashtagsCacheStore.set(userID, emptyHashtags)
		}
	}

	cacheMutex.Unlock()

	return result, nil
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

// GetUserInfo retrieves screen names and descriptions for multiple users with caching.
// This function retrieves user info in batch to avoid N+1 query issues.
// Also as the Spark ETL process already retrieved the latest user info, there will be no need for further processing.
func GetUserInfo(userIDs []string) (map[string]UserInfo, error) {
	// Early return if no users to query
	if len(userIDs) == 0 {
		return make(map[string]UserInfo), nil
	}

	result := make(map[string]UserInfo, len(userIDs))
	uncachedUserIDs := make([]string, 0, len(userIDs))

	// Check cache first
	for _, userID := range userIDs {
		if info, found := userInfoCacheStore.get(userID); found {
			result[userID] = info
		} else {
			uncachedUserIDs = append(uncachedUserIDs, userID)
		}
	}

	// If all users were cached, return immediately
	if len(uncachedUserIDs) == 0 {
		return result, nil
	}

	// Query database for uncached users
	placeholders := make([]string, len(uncachedUserIDs))
	args := make([]any, len(uncachedUserIDs))
	for i, userID := range uncachedUserIDs {
		placeholders[i] = "?"
		args[i] = userID
	}

	// Query user_info table
	query := fmt.Sprintf(`SELECT user_id, screen_name, description
		FROM user_info
		WHERE user_id IN (%s)`, strings.Join(placeholders, ","))

	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// Store fetched data in cache with mutex protection for writes
	cacheMutex.Lock()
	for rows.Next() {
		var userID string
		var screenName, description sql.NullString

		if err := rows.Scan(&userID, &screenName, &description); err != nil {
			continue
		}

		info := UserInfo{
			ScreenName:  screenName.String,
			Description: description.String,
		}
		result[userID] = info
		userInfoCacheStore.set(userID, info)
	}
	cacheMutex.Unlock()

	return result, nil
}
