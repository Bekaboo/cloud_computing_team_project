package twitter

import (
	"sync"
)

// userInfoCache caches user information
type userInfoCache struct {
	mu   sync.RWMutex
	data map[string]UserInfo
}

// userHashtagsCache caches user hashtags
type userHashtagsCache struct {
	mu   sync.RWMutex
	data map[string]map[string]int
}

var userInfoCacheStore *userInfoCache
var userHashtagsCacheStore *userHashtagsCache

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
	c.mu.RLock()
	defer c.mu.RUnlock()
	info, exists := c.data[userID]
	return info, exists
}

// set stores user info in cache
func (c *userInfoCache) set(userID string, info UserInfo) {
	c.mu.Lock()
	defer c.mu.Unlock()
	// Check again if already set to avoid redundant writes
	if _, exists := c.data[userID]; !exists {
		c.data[userID] = info
	}
}

// get retrieves user hashtags from cache
func (c *userHashtagsCache) get(userID string) (map[string]int, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	hashtags, exists := c.data[userID]
	return hashtags, exists
}

// set stores user hashtags in cache
func (c *userHashtagsCache) set(userID string, hashtags map[string]int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	// Check again if already set to avoid redundant writes
	if _, exists := c.data[userID]; !exists {
		c.data[userID] = hashtags
	}
}
