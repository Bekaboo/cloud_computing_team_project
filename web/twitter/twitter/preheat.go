package twitter

import (
	"encoding/csv"
	"fmt"
	"log"
	"os"
)

// PreheatHighInteractionUsersCache loads cache data from CSV files.
func PreheatHighInteractionUsersCache(userInfoPath, userHashtagsPath string) error {
	if err := loadUserInfoFromCSV(userInfoPath); err != nil {
		return fmt.Errorf("failed to load user info: %w", err)
	}

	if err := loadUserHashtagsFromCSV(userHashtagsPath); err != nil {
		return fmt.Errorf("failed to load user hashtags: %w", err)
	}

	return nil
}

// loadUserInfoFromCSV reads user_info.csv and loads into cache
func loadUserInfoFromCSV(filepath string) error {
	file, err := os.Open(filepath)
	if err != nil {
		return fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)

	// Skip header row
	if _, err := reader.Read(); err != nil {
		return fmt.Errorf("failed to read header: %w", err)
	}

	for {
		record, err := reader.Read()
		if err != nil {
			break
		}

		if len(record) < 3 {
			continue
		}

		userID := record[0]
		screenName := record[1]
		description := record[2]

		info := UserInfo{
			ScreenName:  screenName,
			Description: description,
		}
		userInfoCacheStore.set(userID, info)
	}
	log.Printf("Loaded %d user info entries into cache", len(userInfoCacheStore.data))
	return nil
}

// loadUserHashtagsFromCSV reads user_hashtags.csv and loads into cache
func loadUserHashtagsFromCSV(filepath string) error {
	file, err := os.Open(filepath)
	if err != nil {
		return fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)

	// Skip header row
	if _, err := reader.Read(); err != nil {
		return fmt.Errorf("failed to read header: %w", err)
	}

	for {
		record, err := reader.Read()
		if err != nil {
			break
		}

		if len(record) < 2 {
			continue
		}

		userID := record[0]
		hashtagsText := record[1]

		hashtags := parseHashtags(hashtagsText)
		userHashtagsCacheStore.set(userID, hashtags)
	}
	log.Printf("Loaded %d user hashtags entries into cache", len(userHashtagsCacheStore.data))
	return nil
}
