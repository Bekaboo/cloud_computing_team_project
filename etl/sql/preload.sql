DROP TABLE IF EXISTS contacts;
DROP TABLE IF EXISTS user_info;
DROP TABLE IF EXISTS interaction_scores;
DROP TABLE IF EXISTS user_hashtags;

CREATE TABLE user_info (
    user_id VARCHAR(32) NOT NULL,
    screen_name VARCHAR(255),
    description TEXT
) ENGINE=InnoDB
DEFAULT CHARSET=utf8mb4
COLLATE=utf8mb4_unicode_ci
ROW_FORMAT=DYNAMIC;

CREATE TABLE contacts (
    tweet_id VARCHAR(32) NOT NULL,
    from_user VARCHAR(32) NOT NULL,
    to_user VARCHAR(32) NOT NULL,
    tweet_text TEXT NOT NULL,
    tweet_timestamp BIGINT NOT NULL,
    screen_name VARCHAR(255),
    description TEXT,
    hashtags TEXT,
    contact_type ENUM('reply', 'retweet') NOT NULL
) ENGINE=InnoDB
DEFAULT CHARSET=utf8mb4
COLLATE=utf8mb4_unicode_ci
ROW_FORMAT=DYNAMIC;

CREATE TABLE interaction_scores (
    from_user VARCHAR(32) NOT NULL,
    to_user VARCHAR(32) NOT NULL,
    reply_count INT NOT NULL,
    retweet_count INT NOT NULL
) ENGINE=InnoDB
DEFAULT CHARSET=utf8mb4
COLLATE=utf8mb4_unicode_ci
ROW_FORMAT=DYNAMIC;

CREATE TABLE user_hashtags (
    user_id VARCHAR(32) NOT NULL,
    hashtags TEXT NOT NULL
) ENGINE=InnoDB
DEFAULT CHARSET=utf8mb4
COLLATE=utf8mb4_unicode_ci
ROW_FORMAT=DYNAMIC;
