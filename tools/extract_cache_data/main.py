import os
import sys
import csv
import mysql.connector
from mysql.connector import Error


def get_db_connection():
    """Create MySQL database connection from environment variables."""
    try:
        connection = mysql.connector.connect(
            host=os.getenv("MYSQL_HOST"),
            port=os.getenv("MYSQL_PORT", 3306),
            user=os.getenv("MYSQL_USER"),
            password=os.getenv("MYSQL_PASSWORD"),
            database=os.getenv("MYSQL_NAME"),
        )
        return connection
    except Error as e:
        print(f"Error connecting to MySQL: {e}", file=sys.stderr)
        sys.exit(1)


def get_high_interaction_users(cursor, threshold=400):
    """Get all users with total interactions > threshold."""
    query = """
        SELECT user
        FROM (
            SELECT from_user as user, SUM(reply_count + retweet_count) as interaction_count
            FROM interaction_scores
            GROUP BY from_user
            UNION ALL
            SELECT to_user as user, SUM(reply_count + retweet_count) as interaction_count
            FROM interaction_scores
            GROUP BY to_user
        ) as combined
        GROUP BY user
        HAVING SUM(interaction_count) > %s
    """
    cursor.execute(query, (threshold,))
    users = [row[0] for row in cursor.fetchall()]
    print(f"Found {len(users)} high-interaction users")
    return users


def get_connected_users(cursor, user_ids, batch_size=1000):
    """Get all connected users from interaction_scores table."""
    all_user_ids = set(user_ids)

    # Process in batches
    for i in range(0, len(user_ids), batch_size):
        batch = user_ids[i : i + batch_size]
        placeholders = ",".join(["%s"] * len(batch))

        # Query 1: Get to_user where from_user IN (batch)
        query1 = f"SELECT DISTINCT to_user FROM interaction_scores WHERE from_user IN ({placeholders})"
        cursor.execute(query1, batch)
        all_user_ids.update(row[0] for row in cursor.fetchall())

        # Query 2: Get from_user where to_user IN (batch)
        query2 = f"SELECT DISTINCT from_user FROM interaction_scores WHERE to_user IN ({placeholders})"
        cursor.execute(query2, batch)
        all_user_ids.update(row[0] for row in cursor.fetchall())

        print(
            f"Processed batch {i // batch_size + 1}/{(len(user_ids) + batch_size - 1) // batch_size}, total users: {len(all_user_ids)}"
        )

    return list(all_user_ids)


def export_user_info(cursor, user_ids, output_file="user_info.csv", batch_size=5000):
    """Export user_info to CSV file."""
    print(f"Exporting user_info for {len(user_ids)} users...")

    with open(output_file, "w", newline="", encoding="utf-8") as f:
        writer = csv.writer(f)
        writer.writerow(["user_id", "screen_name", "description"])

        # Process in batches
        for i in range(0, len(user_ids), batch_size):
            batch = user_ids[i : i + batch_size]
            placeholders = ",".join(["%s"] * len(batch))

            query = f"SELECT user_id, screen_name, description FROM user_info WHERE user_id IN ({placeholders})"
            cursor.execute(query, batch)

            for row in cursor.fetchall():
                user_id, screen_name, description = row
                # Handle NULL values
                screen_name = screen_name if screen_name else ""
                description = description if description else ""
                writer.writerow([user_id, screen_name, description])

            print(
                f"  Exported batch {i // batch_size + 1}/{(len(user_ids) + batch_size - 1) // batch_size}"
            )

    print(f"User info exported to {output_file}")


def export_user_hashtags(
    cursor, user_ids, output_file="user_hashtags.csv", batch_size=5000
):
    """Export user_hashtags to CSV file using RIGHT JOIN with user_info to ensure all users have entries."""
    print(f"Exporting user_hashtags for {len(user_ids)} users...")

    with open(output_file, "w", newline="", encoding="utf-8") as f:
        writer = csv.writer(f)
        writer.writerow(["user_id", "hashtags"])

        # Process in batches
        for i in range(0, len(user_ids), batch_size):
            batch = user_ids[i : i + batch_size]
            placeholders = ",".join(["%s"] * len(batch))

            # RIGHT JOIN ensures all users from user_info are included, even if they have no hashtags
            query = f"""
                SELECT ui.user_id, COALESCE(uh.hashtags, '') as hashtags
                FROM user_hashtags uh
                RIGHT JOIN user_info ui ON uh.user_id = ui.user_id
                WHERE ui.user_id IN ({placeholders})
            """
            cursor.execute(query, batch)

            for row in cursor.fetchall():
                user_id, hashtags = row
                writer.writerow([user_id, hashtags])

            print(
                f"  Exported batch {i // batch_size + 1}/{(len(user_ids) + batch_size - 1) // batch_size}"
            )

    print(f"User hashtags exported to {output_file}")


def main():
    threshold = int(sys.argv[1]) if len(sys.argv) > 1 else 400
    print(f"Starting cache data extraction (threshold: {threshold})...")

    connection = get_db_connection()
    cursor = connection.cursor()

    try:
        # Step 1: Get high-interaction users
        high_interaction_users = get_high_interaction_users(cursor, threshold)

        # Step 2: Get all connected users
        all_users = get_connected_users(cursor, high_interaction_users)
        print(f"Total users to cache: {len(all_users)}")

        # Step 3: Export user_info
        export_user_info(cursor, all_users)

        # Step 4: Export user_hashtags
        export_user_hashtags(cursor, all_users)

        print("Cache data extraction completed successfully!")

    finally:
        cursor.close()
        connection.close()


if __name__ == "__main__":
    main()
