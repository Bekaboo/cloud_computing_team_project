DROP TABLE IF EXISTS contacts;
DROP TABLE IF EXISTS user_info;
DROP TABLE IF EXISTS interaction_scores;
DROP TABLE IF EXISTS user_hashtags;

-- ================================================================
-- 1. USER_INFO Table
--    Stores the latest screen_name and description for each user
-- ================================================================
CREATE TABLE user_info (
    user_id VARCHAR(32) NOT NULL,
    screen_name VARCHAR(255),
    description TEXT,
    PRIMARY KEY (user_id)
) ENGINE=InnoDB
DEFAULT CHARSET=utf8mb4
COLLATE=utf8mb4_unicode_ci
ROW_FORMAT=DYNAMIC;

-- ================================================================
-- 2. CONTACTS Table
--    Stores all contact tweets (only replies and retweets)
-- ================================================================
CREATE TABLE contacts (
    tweet_id VARCHAR(32) NOT NULL,
    from_user VARCHAR(32) NOT NULL,
    to_user VARCHAR(32) NOT NULL,
    tweet_text TEXT NOT NULL,
    tweet_timestamp BIGINT NOT NULL,
    screen_name VARCHAR(255),
    description TEXT,
    hashtags TEXT,
    contact_type ENUM('reply', 'retweet') NOT NULL,
    PRIMARY KEY (from_user, tweet_id)
) ENGINE=InnoDB
DEFAULT CHARSET=utf8mb4
COLLATE=utf8mb4_unicode_ci
ROW_FORMAT=COMPRESSED
PARTITION BY KEY (from_user)
PARTITIONS 16;

-- Optimizes: WHERE to_user = ? AND from_user IN (...) AND contact_type IN (?, ?)
CREATE INDEX idx_to_from_type_timestamp ON contacts(to_user, from_user, contact_type, tweet_timestamp DESC, tweet_id DESC);

-- Optimizes: WHERE from_user = ? AND to_user IN (...) AND contact_type IN (?, ?)
CREATE INDEX idx_from_to_type_timestamp ON contacts(from_user, to_user, contact_type, tweet_timestamp DESC, tweet_id DESC);

-- ================================================================
-- 3. INTERACTION_SCORES Table
--    Stores reply_count and retweet_count between user pairs
-- ================================================================
CREATE TABLE interaction_scores (
    from_user VARCHAR(32) NOT NULL,
    to_user VARCHAR(32) NOT NULL,
    reply_count INT NOT NULL,
    retweet_count INT NOT NULL,
    PRIMARY KEY (from_user, to_user)
) ENGINE=InnoDB
DEFAULT CHARSET=utf8mb4
COLLATE=utf8mb4_unicode_ci
ROW_FORMAT=DYNAMIC
PARTITION BY KEY (from_user)
PARTITIONS 16;

-- Optimizes: WHERE from_user IN (...) AND to_user = ? (reverse direction lookup)
CREATE INDEX idx_to_user ON interaction_scores(to_user, from_user);

-- ================================================================
-- 4. USER_HASHTAGS Table
--    Aggregated hashtags per user with counts
-- ================================================================
CREATE TABLE user_hashtags (
    user_id VARCHAR(32) NOT NULL,
    hashtags TEXT NOT NULL,
    PRIMARY KEY (user_id)
) ENGINE=InnoDB
DEFAULT CHARSET=utf8mb4
COLLATE=utf8mb4_unicode_ci
ROW_FORMAT=DYNAMIC;
