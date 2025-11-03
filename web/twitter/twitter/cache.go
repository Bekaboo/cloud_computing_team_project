package twitter

import (
	"sync"
)

// userInfoCache caches user information
type userInfoCache struct {
	data map[string]UserInfo
}

// userHashtagsCache caches user hashtags
type userHashtagsCache struct {
	data map[string]map[string]int
}

var userInfoCacheStore *userInfoCache         // global cache for user info
var userHashtagsCacheStore *userHashtagsCache // global cache for user hashtags
var cacheMutex sync.Mutex                     // mutex to protect cache writes

// initCaches initializes cache instances
func initCaches() {
	userInfoCacheStore = &userInfoCache{
		data: make(map[string]UserInfo),
	}

	userHashtagsCacheStore = &userHashtagsCache{
		data: make(map[string]map[string]int),
	}
}

// get retrieves user info from cache
func (c *userInfoCache) get(userID string) (UserInfo, bool) {
	info, exists := c.data[userID]
	return info, exists
}

// set stores user info in cache (write-once, must be called with cacheMutex held)
func (c *userInfoCache) set(userID string, info UserInfo) {
	c.data[userID] = info
}

// get retrieves user hashtags from cache
func (c *userHashtagsCache) get(userID string) (map[string]int, bool) {
	hashtags, exists := c.data[userID]
	return hashtags, exists
}

// set stores user hashtags in cache (write-once, must be called with cacheMutex held)
func (c *userHashtagsCache) set(userID string, hashtags map[string]int) {
	c.data[userID] = hashtags
}
