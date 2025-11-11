package twitter

import (
	"math"
	"strings"
)

// CalculateHashtagScore calculates the hashtag similarity score between two users.
func CalculateHashtagScore(fromUser, toUser string, allUserHashtags map[string]map[string]int) float64 {
	// Same user always gets a score of 1.0
	if fromUser == toUser {
		return 1.0
	}

	// Get hashtags from pre-fetched map
	fromHashtags := allUserHashtags[fromUser]
	toHashtags := allUserHashtags[toUser]

	// Count total occurrences of shared hashtags
	// For each common hashtag, add both users' counts
	sameTagCount := 0
	for tag, fromCount := range fromHashtags {
		if toCount, exists := toHashtags[tag]; exists {
			sameTagCount += fromCount + toCount
		}
	}

	// Apply logarithmic scoring for counts above threshold
	if sameTagCount > 10 {
		score := 1.0 + math.Log(1.0+float64(sameTagCount)-10.0)
		return score
	}

	return 1.0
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
		hashtagMatches := countHashtagMatches(contact.TweetHashtags, hashtag)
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

// CalculateInteractionScores calculates interaction scores
func CalculateInteractionScores(contacts []ContactTweet, queryUser string) map[string]float64 {
	type InteractionCounts struct {
		ReplyCount   int
		RetweetCount int
	}

	interactions := make(map[string]*InteractionCounts)

	// Count interactions for each user pair
	for _, contact := range contacts {
		var otherUser string
		if contact.FromUser == queryUser {
			otherUser = contact.ToUser
		} else if contact.ToUser == queryUser {
			otherUser = contact.FromUser
		} else {
			continue
		}

		if _, exists := interactions[otherUser]; !exists {
			interactions[otherUser] = &InteractionCounts{}
		}

		if contact.ContactType == "reply" {
			interactions[otherUser].ReplyCount++
		} else if contact.ContactType == "retweet" {
			interactions[otherUser].RetweetCount++
		}
	}

	// Calculate scores: log(1 + 2 * reply_count + retweet_count)
	scores := make(map[string]float64, len(interactions))
	for otherUser, counts := range interactions {
		weightedCount := 2*counts.ReplyCount + counts.RetweetCount
		score := math.Log(1.0 + float64(weightedCount))
		scores[otherUser] = score
	}

	return scores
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
