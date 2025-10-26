import pandas as pd
import pymysql
import math
import logging

logging.basicConfig(
    level=logging.INFO, format="%(asctime)s - %(levelname)s - %(message)s"
)
logger = logging.getLogger(__name__)

# Configuration
DB_CONFIG = {
    "host": "127.0.0.1",
    "port": 3306,
    "user": "william18652",
    "password": "dbroot",
    "database": "twitter",
    "charset": "utf8mb4",
}

# Data paths
DATA_DIR = "./mini-output"
CONTACTS_DIR = "contacts"
INTERACTION_SCORES_DIR = "interaction_scores"
USER_HASHTAGS_DIR = "user_hashtags"
USER_INFO_DIR = "user_info"

BATCH_SIZE = 10000


class MySQLDataLoader:
    def __init__(self):
        self.connection = None

    def connect(self):
        self.connection = pymysql.connect(**DB_CONFIG)
        logger.info("Connected to MySQL")

    def close(self):
        if self.connection:
            self.connection.close()

    def load_contacts(self):
        logger.info(f"Loading contacts from {DATA_DIR}/{CONTACTS_DIR}")
        df = pd.read_parquet(f"{DATA_DIR}/{CONTACTS_DIR}")
        logger.info(f"Read {len(df)} contacts")

        # Convert timestamp to Unix milliseconds
        df["tweet_timestamp"] = pd.to_datetime(df["timestamp"]).astype("int64") // 10**6

        contacts_data = [
            (
                str(row["tweet_id"]),
                str(row["from_user"]),
                str(row["to_user"]),
                str(row["text"])[:65535],
                int(row["tweet_timestamp"]),
                str(row["screen_name"])[:255] if pd.notna(row["screen_name"]) else None,
                str(row["description"])[:65535]
                if pd.notna(row["description"])
                else None,
                str(row["hashtags"])[:65535] if pd.notna(row["hashtags"]) else None,
                str(row["contact_type"]),
            )
            for _, row in df.iterrows()
        ]

        # Insert contacts
        self._batch_insert(
            "INSERT IGNORE INTO contacts (tweet_id, from_user, to_user, tweet_text, tweet_timestamp, screen_name, description, hashtags, contact_type) VALUES (%s, %s, %s, %s, %s, %s, %s, %s, %s)",
            contacts_data,
            "contacts",
        )

        logger.info(f"Loaded {len(contacts_data)} contacts")

    def load_interaction_scores(self):
        logger.info(
            f"Loading interaction scores from {DATA_DIR}/{INTERACTION_SCORES_DIR}"
        )
        df = pd.read_parquet(f"{DATA_DIR}/{INTERACTION_SCORES_DIR}")
        logger.info(f"Read {len(df)} interaction scores")

        data = [
            (
                str(row["from_user"]),
                str(row["to_user"]),
                float(row["interaction_score"]),
            )
            for _, row in df.iterrows()
        ]

        self._batch_insert(
            "INSERT IGNORE INTO interaction_scores (from_user, to_user, interaction_score) VALUES (%s, %s, %s)",
            data,
            "interaction_scores",
        )

        logger.info(f"Loaded {len(data)} interaction scores")

    def load_user_hashtags(self):
        """Load aggregated user hashtags from ETL"""
        logger.info(f"Loading user hashtags from {DATA_DIR}/{USER_HASHTAGS_DIR}")
        df = pd.read_parquet(f"{DATA_DIR}/{USER_HASHTAGS_DIR}")
        logger.info(f"Read {len(df)} user hashtag records")

        data = [
            (
                str(row["user_id"]),
                str(row["hashtags"])[:65535],
            )
            for _, row in df.iterrows()
        ]

        self._batch_insert(
            "INSERT INTO user_hashtags (user_id, hashtags) VALUES (%s, %s) ON DUPLICATE KEY UPDATE hashtags=VALUES(hashtags)",
            data,
            "user_hashtags",
        )

        logger.info(f"Loaded {len(data)} user hashtag records")

    def load_user_info(self):
        logger.info(f"Loading user info from {DATA_DIR}/{USER_INFO_DIR}")
        df = pd.read_parquet(f"{DATA_DIR}/{USER_INFO_DIR}")
        logger.info(f"Read {len(df)} users")

        data = [
            (
                str(row["user_id"]),
                str(row["screen_name"])[:255] if pd.notna(row["screen_name"]) else None,
                str(row["description"])[:65535]
                if pd.notna(row["description"])
                else None,
            )
            for _, row in df.iterrows()
        ]

        self._batch_insert(
            "INSERT INTO user_info (user_id, screen_name, description) VALUES (%s, %s, %s) ON DUPLICATE KEY UPDATE screen_name=VALUES(screen_name), description=VALUES(description)",
            data,
            "user_info",
        )

        logger.info(f"Loaded {len(data)} users")

    def _batch_insert(self, query, data, table_name):
        """Insert data in batches"""
        if not data:
            logger.warning(f"No data for {table_name}")
            return

        total_batches = math.ceil(len(data) / BATCH_SIZE)
        logger.info(
            f"Inserting {len(data)} records into {table_name} in {total_batches} batches"
        )

        cursor = self.connection.cursor()

        try:
            for i in range(0, len(data), BATCH_SIZE):
                batch = data[i : i + BATCH_SIZE]
                cursor.executemany(query, batch)
                self.connection.commit()

                batch_num = (i // BATCH_SIZE) + 1
                if batch_num % 10 == 0 or batch_num == total_batches:
                    logger.info(f"  Batch {batch_num}/{total_batches}")

            logger.info(f"Inserted all records into {table_name}")
        except Exception as e:
            self.connection.rollback()
            logger.error(f"Error inserting into {table_name}: {e}")
            raise
        finally:
            cursor.close()


def main():
    loader = MySQLDataLoader()

    try:
        loader.connect()

        logger.info("Starting data load")

        # Load all data from ETL outputs
        loader.load_contacts()
        loader.load_interaction_scores()
        loader.load_user_hashtags()
        loader.load_user_info()

        logger.info("Data load completed successfully")

    finally:
        loader.close()


if __name__ == "__main__":
    main()
