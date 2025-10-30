package twitter

import (
	"math"
	"strconv"
	"strings"
)

// CalculateHashtagScore calculates the hashtag similarity score between two users.
func CalculateHashtagScore(fromUser, toUser string) (float64, error) {
	// Same user always gets a score of 1.0
	if fromUser == toUser {
		return 1.0, nil
	}

	// Fetch hashtags for both users from the database
	fromHashtags, err := GetUserHashtags([]string{fromUser})
	if err != nil {
		return 1.0, err
	}

	toHashtags, err := GetUserHashtags([]string{toUser})
	if err != nil {
		return 1.0, err
	}

	// Count total occurrences of shared hashtags
	// For each common hashtag, add both users' counts
	sameTagCount := 0
	for tag, fromCount := range fromHashtags[fromUser] {
		if toCount, exists := toHashtags[toUser][tag]; exists {
			sameTagCount += fromCount + toCount
		}
	}

	// Apply logarithmic scoring for counts above threshold
	if sameTagCount > 10 {
		score := 1.0 + math.Log(1.0+float64(sameTagCount)-10.0)
		return score, nil
	}

	return 1.0, nil
}

// CalculateKeywordsScore calculates the keywords score based on phrase and hashtag matches in contact tweets.
// It searches for occurrences of the given phrase in tweet text and the given hashtag in tweet hashtags.
func CalculateKeywordsScore(contacts []ContactTweet, phrase, hashtag, contactType string) float64 {
	// Filter contacts by type if not "both"
	var relevantContacts []ContactTweet
	if contactType == "both" {
		relevantContacts = contacts
	} else {
		for _, c := range contacts {
			if c.ContactType == contactType {
				relevantContacts = append(relevantContacts, c)
			}
		}
	}

	// Return 0 if no relevant contacts found
	if len(relevantContacts) == 0 {
		return 0.0
	}

	// Count all matches across all relevant contacts
	totalMatches := 0
	for _, contact := range relevantContacts {
		// Count overlapping phrase matches in tweet text
		phraseMatches := countOverlappingMatches(contact.TweetText, phrase)
		// Count hashtag matches
		hashtagMatches := countHashtagMatches(contact.Hashtags, hashtag)
		totalMatches += phraseMatches + hashtagMatches
	}

	// Apply logarithmic scoring
	score := 1.0 + math.Log(float64(totalMatches+1))
	return score
}

// countOverlappingMatches counts overlapping occurrences of pattern in text.
func countOverlappingMatches(text, pattern string) int {
	if pattern == "" {
		return 0
	}

	count := 0

	// Case-sensitive substring matching
	for i := 0; i <= len(text)-len(pattern); i++ {
		if text[i:i+len(pattern)] == pattern {
			count++
		}
	}

	return count
}

// countHashtagMatches counts exact hashtag matches in the hashtags field from contacts table.
func countHashtagMatches(hashtagsText, targetHashtag string) int {
	if hashtagsText == "" || targetHashtag == "" {
		return 0
	}

	// Split comma-separated hashtags
	hashtags := strings.Split(hashtagsText, ",")
	count := 0
	targetLower := strings.ToLower(targetHashtag)

	// Case-insensitive exact matches
	for _, tag := range hashtags {
		tag = strings.TrimSpace(tag)
		if strings.ToLower(tag) == targetLower {
			count++
		}
	}

	return count
}

// CalculateFinalScore computes the final score by multiplying the three component scores.
func CalculateFinalScore(interactionScore, hashtagScore, keywordsScore float64) float64 {
	score := interactionScore * hashtagScore * keywordsScore
	return math.Round(score*100000) / 100000
}

// GetLatestContactTweet finds the latest contact tweet between two users.
func GetLatestContactTweet(contacts []ContactTweet, queryUser, otherUser, contactType string) *ContactTweet {
	var latest *ContactTweet

	for i := range contacts {
		c := &contacts[i]

		// Check if this contact involves both users (in either direction)
		isRelevant := false
		if c.FromUser == queryUser && c.ToUser == otherUser {
			isRelevant = true
		} else if c.ToUser == queryUser && c.FromUser == otherUser {
			isRelevant = true
		}

		if !isRelevant {
			continue
		}

		// Filter by contact type if not "both"
		if contactType != "both" && c.ContactType != contactType {
			continue
		}

		// Update latest based on timestamp, then tweet ID for tie-breaking
		if latest == nil {
			latest = c
		} else if c.TweetTimestamp > latest.TweetTimestamp {
			latest = c
		} else if c.TweetTimestamp == latest.TweetTimestamp {

			// Tie-break by tweet ID (higher ID is more recent)
			cID, _ := strconv.ParseInt(c.TweetID, 10, 64)
			latestID, _ := strconv.ParseInt(latest.TweetID, 10, 64)
			if cID > latestID {
				latest = c
			}
		}
	}

	return latest
}
