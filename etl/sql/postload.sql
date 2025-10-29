-- Add Primary Keys
ALTER TABLE user_info ADD PRIMARY KEY (user_id);
ALTER TABLE contacts ADD PRIMARY KEY (from_user, tweet_id);
ALTER TABLE interaction_scores ADD PRIMARY KEY (from_user, to_user);
ALTER TABLE user_hashtags ADD PRIMARY KEY (user_id);

-- Contacts Table
ALTER TABLE contacts
    ROW_FORMAT=COMPRESSED
    PARTITION BY KEY (from_user)
    PARTITIONS 16;

CREATE INDEX idx_to_from_type_timestamp
    ON contacts(to_user, from_user, contact_type, tweet_timestamp DESC, tweet_id DESC);

CREATE INDEX idx_from_to_type_timestamp
    ON contacts(from_user, to_user, contact_type, tweet_timestamp DESC, tweet_id DESC);


-- Interaction_Scores Table
ALTER TABLE interaction_scores
    PARTITION BY KEY (from_user)
    PARTITIONS 16;

CREATE INDEX idx_to_user
    ON interaction_scores(to_user, from_user);

ANALYZE TABLE contacts;
ANALYZE TABLE interaction_scores;
ANALYZE TABLE user_info;
ANALYZE TABLE user_hashtags;
