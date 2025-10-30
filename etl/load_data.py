import pandas as pd
import pymysql
import logging
import pyarrow.parquet as pq
from pathlib import Path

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
DATA_DIR = "./full-output"
CONTACTS_DIR = "contacts"
INTERACTION_SCORES_DIR = "interaction_scores"
USER_HASHTAGS_DIR = "user_hashtags"
USER_INFO_DIR = "user_info"

BATCH_SIZE = 10000  # Insert batch size


class MySQLDataLoader:
    def __init__(self):
        self.connection = None

    def connect(self):
        self.connection = pymysql.connect(**DB_CONFIG)
        logger.info("Connected to MySQL")

    def close(self):
        if self.connection:
            self.connection.close()

    def _get_parquet_files(self, directory):
        """Get all parquet files from a directory"""
        path = Path(directory)
        if path.is_file():
            return [str(path)]
        elif path.is_dir():
            parquet_files = list(path.glob("*.parquet"))
            if not parquet_files:
                raise ValueError(f"No parquet files found in {directory}")
            return [str(f) for f in sorted(parquet_files)]
        else:
            raise ValueError(f"Path {directory} does not exist")

    def _batch_insert(self, table_name, columns, data_rows):
        """Insert data in batches"""
        if not data_rows:
            return

        cursor = self.connection.cursor()
        try:
            placeholders = ", ".join(["%s"] * len(columns))
            columns_str = ", ".join(columns)
            query = f"INSERT INTO {table_name} ({columns_str}) VALUES ({placeholders})"

            cursor.executemany(query, data_rows)
            self.connection.commit()
        except Exception as e:
            self.connection.rollback()
            logger.error(f"Error inserting into {table_name}: {e}")
            raise
        finally:
            cursor.close()

    def load_contacts(self):
        """Load contacts from parquet files"""
        logger.info(f"Loading contacts from {DATA_DIR}/{CONTACTS_DIR}")
        parquet_files = self._get_parquet_files(f"{DATA_DIR}/{CONTACTS_DIR}")
        logger.info(f"Found {len(parquet_files)} parquet file(s)")

        total_rows = 0
        columns = [
            "tweet_id",
            "from_user",
            "to_user",
            "tweet_text",
            "tweet_timestamp",
            "screen_name",
            "description",
            "hashtags",
            "contact_type",
        ]

        for file_idx, parquet_path in enumerate(parquet_files, 1):
            logger.info(
                f"Processing file {file_idx}/{len(parquet_files)}: {Path(parquet_path).name}"
            )

            parquet_file = pq.ParquetFile(parquet_path)
            file_rows = 0
            batch_data = []

            for batch in parquet_file.iter_batches(batch_size=50000):
                df = batch.to_pandas()

                # Convert timestamp
                df["tweet_timestamp"] = (
                    pd.to_datetime(df["timestamp"]).astype("int64") // 10**6
                )

                # Prepare data rows
                for _, row in df.iterrows():
                    data_row = (
                        str(row["tweet_id"]),
                        str(row["from_user"]),
                        str(row["to_user"]),
                        str(row["text"])[:65535],
                        int(row["tweet_timestamp"]),
                        str(row.get("screen_name", ""))[:255],
                        str(row.get("description", ""))[:65535],
                        str(row.get("hashtags", ""))[:65535],
                        str(row["contact_type"]),
                    )
                    batch_data.append(data_row)

                    # Insert when batch is full
                    if len(batch_data) >= BATCH_SIZE:
                        self._batch_insert("contacts", columns, batch_data)
                        file_rows += len(batch_data)
                        batch_data = []

            # Insert remaining data
            if batch_data:
                self._batch_insert("contacts", columns, batch_data)
                file_rows += len(batch_data)

            total_rows += file_rows
            logger.info(f"  Loaded {file_rows:,} rows from file {file_idx}")

        logger.info(f"Loaded {total_rows:,} contacts total")

    def load_interaction_scores(self):
        """Load interaction scores from parquet files"""
        logger.info(
            f"Loading interaction scores from {DATA_DIR}/{INTERACTION_SCORES_DIR}"
        )
        parquet_files = self._get_parquet_files(f"{DATA_DIR}/{INTERACTION_SCORES_DIR}")
        logger.info(f"Found {len(parquet_files)} parquet file(s)")

        total_rows = 0
        columns = ["from_user", "to_user", "reply_count", "retweet_count"]

        for file_idx, parquet_path in enumerate(parquet_files, 1):
            logger.info(
                f"Processing file {file_idx}/{len(parquet_files)}: {Path(parquet_path).name}"
            )

            parquet_file = pq.ParquetFile(parquet_path)
            file_rows = 0
            batch_data = []

            for batch in parquet_file.iter_batches(batch_size=50000):
                df = batch.to_pandas()

                for _, row in df.iterrows():
                    data_row = (
                        str(row["from_user"]),
                        str(row["to_user"]),
                        int(row["reply_count"]),
                        int(row["retweet_count"]),
                    )
                    batch_data.append(data_row)

                    if len(batch_data) >= BATCH_SIZE:
                        self._batch_insert("interaction_scores", columns, batch_data)
                        file_rows += len(batch_data)
                        batch_data = []

            if batch_data:
                self._batch_insert("interaction_scores", columns, batch_data)
                file_rows += len(batch_data)

            total_rows += file_rows
            logger.info(f"  Loaded {file_rows:,} rows from file {file_idx}")

        logger.info(f"Loaded {total_rows:,} interaction scores total")

    def load_user_hashtags(self):
        """Load user hashtags from parquet files"""
        logger.info(f"Loading user hashtags from {DATA_DIR}/{USER_HASHTAGS_DIR}")
        parquet_files = self._get_parquet_files(f"{DATA_DIR}/{USER_HASHTAGS_DIR}")
        logger.info(f"Found {len(parquet_files)} parquet file(s)")

        total_rows = 0
        columns = ["user_id", "hashtags"]

        for file_idx, parquet_path in enumerate(parquet_files, 1):
            logger.info(
                f"Processing file {file_idx}/{len(parquet_files)}: {Path(parquet_path).name}"
            )

            parquet_file = pq.ParquetFile(parquet_path)
            file_rows = 0
            batch_data = []

            for batch in parquet_file.iter_batches(batch_size=50000):
                df = batch.to_pandas()

                for _, row in df.iterrows():
                    data_row = (
                        str(row["user_id"]),
                        str(row.get("hashtags", ""))[:65535],
                    )
                    batch_data.append(data_row)

                    if len(batch_data) >= BATCH_SIZE:
                        self._batch_insert("user_hashtags", columns, batch_data)
                        file_rows += len(batch_data)
                        batch_data = []

            if batch_data:
                self._batch_insert("user_hashtags", columns, batch_data)
                file_rows += len(batch_data)

            total_rows += file_rows
            logger.info(f"  Loaded {file_rows:,} rows from file {file_idx}")

        logger.info(f"Loaded {total_rows:,} user hashtag records total")

    def load_user_info(self):
        """Load user info from parquet files"""
        logger.info(f"Loading user info from {DATA_DIR}/{USER_INFO_DIR}")
        parquet_files = self._get_parquet_files(f"{DATA_DIR}/{USER_INFO_DIR}")
        logger.info(f"Found {len(parquet_files)} parquet file(s)")

        total_rows = 0
        columns = ["user_id", "screen_name", "description"]

        for file_idx, parquet_path in enumerate(parquet_files, 1):
            logger.info(
                f"Processing file {file_idx}/{len(parquet_files)}: {Path(parquet_path).name}"
            )

            parquet_file = pq.ParquetFile(parquet_path)
            file_rows = 0
            batch_data = []

            for batch in parquet_file.iter_batches(batch_size=50000):
                df = batch.to_pandas()

                for _, row in df.iterrows():
                    data_row = (
                        str(row["user_id"]),
                        str(row.get("screen_name", ""))[:255],
                        str(row.get("description", ""))[:65535],
                    )
                    batch_data.append(data_row)

                    if len(batch_data) >= BATCH_SIZE:
                        self._batch_insert("user_info", columns, batch_data)
                        file_rows += len(batch_data)
                        batch_data = []

            if batch_data:
                self._batch_insert("user_info", columns, batch_data)
                file_rows += len(batch_data)

            total_rows += file_rows
            logger.info(f"  Loaded {file_rows:,} rows from file {file_idx}")

        logger.info(f"Loaded {total_rows:,} users total")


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
