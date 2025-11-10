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
USER_HASHTAGS_DIR = "user_hashtags"
USER_INFO_DIR = "user_info"

BATCH_SIZE = 10000  # Insert batch size


class MySQLDataLoader:
    def __init__(self):
        self.connection = None
        self.user_info_dict = {}  # {user_id: (screen_name, description)}
        self.user_hashtags_dict = {}  # {user_id: hashtags}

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

    def load_user_info_to_memory(self):
        """Load user info into memory dictionary"""
        logger.info(f"Loading user info from {DATA_DIR}/{USER_INFO_DIR}")
        parquet_files = self._get_parquet_files(f"{DATA_DIR}/{USER_INFO_DIR}")
        logger.info(f"Found {len(parquet_files)} parquet file(s)")

        total_rows = 0
        for file_idx, parquet_path in enumerate(parquet_files, 1):
            logger.info(
                f"Processing file {file_idx}/{len(parquet_files)}: {Path(parquet_path).name}"
            )

            parquet_file = pq.ParquetFile(parquet_path)

            for batch in parquet_file.iter_batches(batch_size=50000):
                df = batch.to_pandas()

                for _, row in df.iterrows():
                    user_id = str(row["user_id"])
                    screen_name = str(row.get("screen_name", ""))
                    description = str(row.get("description", ""))
                    self.user_info_dict[user_id] = (screen_name, description)
                    total_rows += 1

        logger.info(f"Loaded {total_rows:,} user info records into memory")

    def load_user_hashtags_to_memory(self):
        """Load user hashtags into memory dictionary"""
        logger.info(f"Loading user hashtags from {DATA_DIR}/{USER_HASHTAGS_DIR}")
        parquet_files = self._get_parquet_files(f"{DATA_DIR}/{USER_HASHTAGS_DIR}")
        logger.info(f"Found {len(parquet_files)} parquet file(s)")

        total_rows = 0
        for file_idx, parquet_path in enumerate(parquet_files, 1):
            logger.info(
                f"Processing file {file_idx}/{len(parquet_files)}: {Path(parquet_path).name}"
            )

            parquet_file = pq.ParquetFile(parquet_path)

            for batch in parquet_file.iter_batches(batch_size=50000):
                df = batch.to_pandas()

                for _, row in df.iterrows():
                    user_id = str(row["user_id"])
                    hashtags = str(row.get("hashtags", ""))
                    self.user_hashtags_dict[user_id] = hashtags
                    total_rows += 1

        logger.info(f"Loaded {total_rows:,} user hashtag records into memory")

    def load_contacts(self):
        """Load contacts from parquet files and insert into both contacts_from and contacts_to"""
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
            "tweet_hashtags",
            "from_user_screen_name",
            "from_user_description",
            "from_user_hashtags",
            "to_user_screen_name",
            "to_user_description",
            "to_user_hashtags",
            "contact_type",
        ]

        for file_idx, parquet_path in enumerate(parquet_files, 1):
            logger.info(
                f"Processing file {file_idx}/{len(parquet_files)}: {Path(parquet_path).name}"
            )

            parquet_file = pq.ParquetFile(parquet_path)
            file_rows = 0
            batch_data_from = []
            batch_data_to = []

            for batch in parquet_file.iter_batches(batch_size=50000):
                df = batch.to_pandas()

                # Convert timestamp
                df["tweet_timestamp"] = (
                    pd.to_datetime(df["timestamp"]).astype("int64") // 10**6
                )

                # Prepare data rows
                for _, row in df.iterrows():
                    from_user = str(row["from_user"])
                    to_user = str(row["to_user"])

                    # Get from_user info
                    from_info = self.user_info_dict.get(from_user, ("", ""))
                    from_user_screen_name = from_info[0]
                    from_user_description = from_info[1]
                    from_user_hashtags = self.user_hashtags_dict.get(from_user, "")

                    # Get to_user info
                    to_info = self.user_info_dict.get(to_user, ("", ""))
                    to_user_screen_name = to_info[0]
                    to_user_description = to_info[1]
                    to_user_hashtags = self.user_hashtags_dict.get(to_user, "")

                    # Create data row (same for both tables)
                    data_row = (
                        str(row["tweet_id"]),
                        from_user,
                        to_user,
                        str(row["text"]),
                        int(row["tweet_timestamp"]),
                        str(row.get("hashtags", "")),
                        from_user_screen_name,
                        from_user_description,
                        from_user_hashtags,
                        to_user_screen_name,
                        to_user_description,
                        to_user_hashtags,
                        str(row["contact_type"]),
                    )

                    batch_data_from.append(data_row)
                    batch_data_to.append(data_row)

                    # Insert when batch is full
                    if len(batch_data_from) >= BATCH_SIZE:
                        self._batch_insert("contacts_from", columns, batch_data_from)
                        self._batch_insert("contacts_to", columns, batch_data_to)
                        file_rows += len(batch_data_from)
                        batch_data_from = []
                        batch_data_to = []

            # Insert remaining data
            if batch_data_from:
                self._batch_insert("contacts_from", columns, batch_data_from)
                self._batch_insert("contacts_to", columns, batch_data_to)
                file_rows += len(batch_data_from)

            total_rows += file_rows
            logger.info(f"  Loaded {file_rows:,} rows from file {file_idx}")

        logger.info(f"Loaded {total_rows:,} contacts total into both tables")


def main():
    loader = MySQLDataLoader()
    try:
        loader.connect()
        logger.info("Starting data load")

        # First load user info and hashtags into memory
        loader.load_user_info_to_memory()
        loader.load_user_hashtags_to_memory()

        # Then load contacts with denormalized data
        loader.load_contacts()

        logger.info("Data load completed successfully")
    finally:
        loader.close()


if __name__ == "__main__":
    main()
