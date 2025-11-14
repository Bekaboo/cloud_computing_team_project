package twitter

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/redis/go-redis/v9"
)

var redisClient *redis.Client
var ctx = context.Background()

// InitCache initializes the Redis client
func InitCache() error {
	redisHost := os.Getenv("REDIS_HOST")
	redisPort := os.Getenv("REDIS_PORT")
	redisPassword := os.Getenv("REDIS_PASSWORD")

	if redisHost == "" {
		redisHost = "localhost"
	}
	if redisPort == "" {
		redisPort = "6379"
	}

	redisClient = redis.NewClient(&redis.Options{
		Addr:         fmt.Sprintf("%s:%s", redisHost, redisPort),
		Password:     redisPassword,
		DB:           0,
		PoolSize:     50,
		MinIdleConns: 10,
	})

	// Test connection
	if err := redisClient.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("failed to connect to Redis: %w", err)
	}

	return nil
}

// CloseCache closes the Redis connection
func CloseCache() {
	if redisClient != nil {
		redisClient.Close()
	}
}

// GetCachedContacts retrieves cached contacts for a user
func GetCachedContacts(userID string) ([]ContactTweet, bool, error) {
	key := fmt.Sprintf("contacts:%s", userID)

	data, err := redisClient.Get(ctx, key).Bytes()
	if err == redis.Nil {
		return nil, false, nil // Cache miss
	}
	if err != nil {
		return nil, false, err
	}

	var contacts []ContactTweet
	if err := json.Unmarshal(data, &contacts); err != nil {
		return nil, false, err
	}

	return contacts, true, nil
}

// SetCachedContacts stores contacts in cache
func SetCachedContacts(userID string, contacts []ContactTweet) error {
	key := fmt.Sprintf("contacts:%s", userID)

	data, err := json.Marshal(contacts)
	if err != nil {
		return err
	}

	return redisClient.Set(ctx, key, data, 0).Err()
}
