DROP TABLE IF EXISTS contacts_from;
DROP TABLE IF EXISTS contacts_to;

-- ================================================================
-- CONTACTS_FROM Table
-- Partitioned by from_user
-- ================================================================
CREATE TABLE contacts_from (
    tweet_id VARCHAR(32) NOT NULL,
    from_user VARCHAR(32) NOT NULL,
    to_user VARCHAR(32) NOT NULL,
    tweet_text TEXT NOT NULL,
    tweet_timestamp BIGINT NOT NULL,
    tweet_hashtags TEXT,
    from_user_screen_name VARCHAR(255),
    from_user_description TEXT,
    from_user_hashtags TEXT,
    to_user_screen_name VARCHAR(255),
    to_user_description TEXT,
    to_user_hashtags TEXT,
    contact_type ENUM('reply', 'retweet') NOT NULL,
    PRIMARY KEY (from_user, tweet_id)
) ENGINE=InnoDB
DEFAULT CHARSET=utf8mb4
COLLATE=utf8mb4_unicode_ci
ROW_FORMAT=COMPRESSED
PARTITION BY KEY (from_user)
PARTITIONS 16;

-- Optimizes: WHERE from_user = ? AND contact_type IN (?, ?) ORDER BY tweet_timestamp DESC
CREATE INDEX idx_from_type_timestamp ON contacts_from(from_user, contact_type, tweet_timestamp DESC, tweet_id DESC);

-- ================================================================
-- CONTACTS_TO Table
-- Partitioned by to_user (same schema as contacts_from)
-- ================================================================
CREATE TABLE contacts_to (
    tweet_id VARCHAR(32) NOT NULL,
    from_user VARCHAR(32) NOT NULL,
    to_user VARCHAR(32) NOT NULL,
    tweet_text TEXT NOT NULL,
    tweet_timestamp BIGINT NOT NULL,
    tweet_hashtags TEXT,
    from_user_screen_name VARCHAR(255),
    from_user_description TEXT,
    from_user_hashtags TEXT,
    to_user_screen_name VARCHAR(255),
    to_user_description TEXT,
    to_user_hashtags TEXT,
    contact_type ENUM('reply', 'retweet') NOT NULL,
    PRIMARY KEY (to_user, tweet_id)
) ENGINE=InnoDB
DEFAULT CHARSET=utf8mb4
COLLATE=utf8mb4_unicode_ci
ROW_FORMAT=COMPRESSED
PARTITION BY KEY (to_user)
PARTITIONS 16;

-- Optimizes: WHERE to_user = ? AND contact_type IN (?, ?) ORDER BY tweet_timestamp DESC
CREATE INDEX idx_to_type_timestamp ON contacts_to(to_user, contact_type, tweet_timestamp DESC, tweet_id DESC);
