DROP TABLE IF EXISTS contacts_from;
DROP TABLE IF EXISTS contacts_to;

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
    contact_type ENUM('reply', 'retweet') NOT NULL
) ENGINE=InnoDB
DEFAULT CHARSET=utf8mb4
COLLATE=utf8mb4_unicode_ci
ROW_FORMAT=DYNAMIC;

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
    contact_type ENUM('reply', 'retweet') NOT NULL
) ENGINE=InnoDB
DEFAULT CHARSET=utf8mb4
COLLATE=utf8mb4_unicode_ci
ROW_FORMAT=DYNAMIC;
