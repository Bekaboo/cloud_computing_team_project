USE twitter;

-- Add Primary Keys
ALTER TABLE contacts_from ADD PRIMARY KEY (from_user, tweet_id);
ALTER TABLE contacts_to ADD PRIMARY KEY (to_user, tweet_id);

-- Contacts_From Table
ALTER TABLE contacts_from
    ROW_FORMAT=COMPRESSED
    PARTITION BY KEY (from_user)
    PARTITIONS 16;

CREATE INDEX idx_from_type_timestamp
    ON contacts_from(from_user, contact_type, tweet_timestamp DESC, tweet_id DESC);

-- Contacts_To Table
ALTER TABLE contacts_to
    ROW_FORMAT=COMPRESSED
    PARTITION BY KEY (to_user)
    PARTITIONS 16;

CREATE INDEX idx_to_type_timestamp
    ON contacts_to(to_user, contact_type, tweet_timestamp DESC, tweet_id DESC);

ANALYZE TABLE contacts_from;
ANALYZE TABLE contacts_to;
