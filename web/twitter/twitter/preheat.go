package twitter

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
)

// PreheatHighInteractionUsersCache loads cache data from JSON files.
func PreheatHighInteractionUsersCache(userInfoPath, userHashtagsPath string) error {
	if err := loadUserInfoFromJSON(userInfoPath); err != nil {
		return fmt.Errorf("failed to load user info: %w", err)
	}
	if err := loadUserHashtagsFromJSON(userHashtagsPath); err != nil {
		return fmt.Errorf("failed to load user hashtags: %w", err)
	}

	return nil
}

// loadUserInfoFromJSON reads user_info.json and loads into cache
func loadUserInfoFromJSON(filepath string) error {
	file, err := os.Open(filepath)
	if err != nil {
		return fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	// JSON structure: map[user_id]{"screen_name": "...", "description": "..."}
	var data map[string]struct {
		ScreenName  string `json:"screen_name"`
		Description string `json:"description"`
	}

	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&data); err != nil {
		return fmt.Errorf("failed to decode JSON: %w", err)
	}

	// Load into cache
	for userID, info := range data {
		userInfoCacheStore.set(userID, UserInfo{
			ScreenName:  info.ScreenName,
			Description: info.Description,
		})
	}

	log.Printf("Loaded %d user info entries into cache", len(userInfoCacheStore.data))
	return nil
}

// loadUserHashtagsFromJSON reads user_hashtags.json and loads into cache
func loadUserHashtagsFromJSON(filepath string) error {
	file, err := os.Open(filepath)
	if err != nil {
		return fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	// JSON structure: map[user_id]"hashtags_string"
	var data map[string]string

	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&data); err != nil {
		return fmt.Errorf("failed to decode JSON: %w", err)
	}

	// Load into cache
	for userID, hashtagsText := range data {
		hashtags := parseHashtags(hashtagsText)
		userHashtagsCacheStore.set(userID, hashtags)
	}
	log.Printf("Loaded %d user hashtags entries into cache", len(userHashtagsCacheStore.data))
	return nil
}
