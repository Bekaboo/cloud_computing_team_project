package edu.cmu.twitter.etl

import org.apache.spark.sql.{DataFrame, SaveMode, SparkSession}
import org.apache.spark.sql.functions.{
    col,
    when,
    lit,
    length,
    coalesce,
    size,
    to_timestamp,
    regexp_replace,
    count,
    sum,
    log,
    explode,
    row_number,
    udf
}
import org.apache.spark.sql.expressions.Window
import java.util.Locale
import org.apache.hadoop.fs.{FileSystem, Path}
import java.net.URI
import scala.io.Source

object TwitterETL {

    // val INPUT_PATH = "gs://cmuccpublicdatasets/twitter/mini-dataset/"
    // val OUTPUT_PATH = "gs://noodlehead-twitter/mini-output/"

    val INPUT_PATH = "gs://cmuccpublicdatasets/twitter/dataset/"
    val OUTPUT_PATH = "gs://noodlehead-twitter/full-output/"

    def main(args: Array[String]): Unit = {
        // Create Spark session
        val spark = SparkSession
            .builder()
            .appName("TwitterETL")
            .getOrCreate()

        // Run ETL pipeline
        runETL(spark)

        spark.stop()
    }

    def runETL(spark: SparkSession): Unit = {
        import spark.implicits._

        println(s"Reading data from: $INPUT_PATH")

        // Read raw JSON data, dropping malformed records
        // Check: https://spark.apache.org/docs/latest/sql-data-sources-json.html
        val rawTweets = spark.read
            .option("mode", "DROPMALFORMED")
            .json(INPUT_PATH)

        // Filter malformed tweets
        val filteredTweets = filterMalformedTweets(rawTweets)

        println(s"After filtering malformed tweets: ${filteredTweets.count()}")

        // Normalize tweet data
        val normalizedTweets = normalizeTweets(filteredTweets)
        val dedupedTweets = normalizedTweets.dropDuplicates("tweet_id")
        println(s"After deduplication: ${dedupedTweets.count()}")

        // Extract reply contacts
        val replies = extractReplies(dedupedTweets)
        println(s"Total reply contacts: ${replies.count()}")

        // Extract retweet contacts
        val retweets = extractRetweets(dedupedTweets)
        println(s"Total retweet contacts: ${retweets.count()}")

        // Union all contacts
        val allContacts = replies.union(retweets)

        // Filter out invalid contacts (null or empty user IDs)
        val validContacts = allContacts.filter(
            col("to_user").isNotNull &&
                col("to_user") =!= "" &&
                col("from_user").isNotNull &&
                col("from_user") =!= ""
        )

        println("Calculating interaction scores...")

        // Calculate interaction scores
        val interactionScores = calculateInteractionScores(validContacts)

        println("Calculating hashtag scores...")

        // Load excluded hashtags
        val excludedHashtags = loadExcludedHashtags(spark)

        // Calculate hashtag scores
        val hashtagScores = calculateHashtagScores(dedupedTweets, excludedHashtags)

        println("Getting latest user information...")

        // Get latest user information
        val latestUserInfo = getLatestUserInfo(validContacts)

        // Save contacts data
        println(s"Saving contacts to: ${OUTPUT_PATH}contacts")
        validContacts.write.mode(SaveMode.Overwrite).parquet(OUTPUT_PATH + "contacts")

        // Save interaction scores
        println(s"Saving interaction scores to: ${OUTPUT_PATH}interaction_scores")
        interactionScores.write.mode(SaveMode.Overwrite).parquet(OUTPUT_PATH + "interaction_scores")

        // Save hashtag scores
        println(s"Saving hashtag scores to: ${OUTPUT_PATH}hashtag_scores")
        hashtagScores.write.mode(SaveMode.Overwrite).parquet(OUTPUT_PATH + "hashtag_scores")

        // Save latest user info
        println(s"Saving user info to: ${OUTPUT_PATH}user_info")
        latestUserInfo.write.mode(SaveMode.Overwrite).parquet(OUTPUT_PATH + "user_info")

        println("ETL pipeline completed successfully!")
    }

    /**
   * Filter out malformed tweets based on specification requirements
   */
    def filterMalformedTweets(tweets: DataFrame): DataFrame = {
        val allowed = Seq("ar", "en", "fr", "in", "pt", "es", "tr", "ja")

        tweets.filter(
            // Both t.id and t.id_str are not missing or null
            (col("id").isNotNull || col("id_str").isNotNull) &&
                // Both t.user.id and t.user.id_str are not missing or null
                (col("user.id").isNotNull || col("user.id_str").isNotNull) &&
                // t.created_at is not missing or null
                col("created_at").isNotNull &&
                // t.text is not missing or null or empty string ""
                col("text").isNotNull && length(col("text")) > 0 &&
                // t.lang is one of the allowed languages
                col("lang").isin(allowed: _*) &&
                // t.entities.hashtags array is not missing or null or of length zero/empty
                coalesce(size(col("entities.hashtags")), lit(0)) > 0
        )
    }

    /**
   * Normalize tweet data by creating standardized tweet_id and user_id columns
   * and parsing timestamps
   */
    def normalizeTweets(tweets: DataFrame): DataFrame = {
        // Create normalized tweet_id (prefer id_str over id)
        val withTweetId = tweets.withColumn(
            "tweet_id",
            when(col("id_str").isNotNull && col("id_str") =!= "", col("id_str"))
                .otherwise(col("id").cast("string"))
        )

        // Create normalized user_id (prefer id_str over id)
        val withUserId = withTweetId.withColumn(
            "user_id",
            when(col("user.id_str").isNotNull && col("user.id_str") =!= "", col("user.id_str"))
                .otherwise(col("user.id").cast("string"))
        )

        // Parse timestamp from Twitter's date format
        val parseFmt = "MMM d HH:mm:ss Z yyyy"
        val withTimestamp = withUserId.withColumn(
            "timestamp",
            to_timestamp(regexp_replace(col("created_at"), "^[A-Za-z]{3}\\s+", ""), parseFmt)
        )

        // Filter out tweets with invalid timestamps
        withTimestamp.filter(col("timestamp").isNotNull)
    }

    /**
   * Extract reply contacts from tweets
   * A reply is when a tweet has in_reply_to_user_id set
   */
    def extractReplies(tweets: DataFrame): DataFrame = {
        val replies = tweets.filter(
            col("in_reply_to_user_id_str").isNotNull ||
                col("in_reply_to_user_id").isNotNull
        )

        // Check if entities column exists
        val hasEntities = replies.columns.contains("entities")
        val hashtagsCol = if (hasEntities) col("entities.hashtags") else lit(null)

        replies.select(
            col("tweet_id"),
            col("user_id").as("from_user"),
            when(
                col("in_reply_to_user_id_str").isNotNull && col("in_reply_to_user_id_str") =!= "",
                col("in_reply_to_user_id_str")
            )
                .otherwise(col("in_reply_to_user_id").cast("string"))
                .as("to_user"),
            col("text"),
            col("timestamp"),
            hashtagsCol.as("hashtags"),
            col("user.screen_name"),
            col("user.description"),
            lit("reply").as("contact_type")
        )
    }

    /**
   * Extract retweet contacts from tweets
   * A retweet is when a tweet has retweeted_status set
   */
    def extractRetweets(tweets: DataFrame): DataFrame = {
        val retweets = tweets.filter(col("retweeted_status").isNotNull)

        // Check if entities column exists
        val hasEntities = retweets.columns.contains("entities")
        val hashtagsCol = if (hasEntities) col("entities.hashtags") else lit(null)

        retweets.select(
            col("tweet_id"),
            col("user_id").as("from_user"),
            when(
                col("retweeted_status.user.id_str").isNotNull &&
                    col("retweeted_status.user.id_str") =!= "",
                col("retweeted_status.user.id_str")
            )
                .otherwise(col("retweeted_status.user.id").cast("string"))
                .as("to_user"),
            col("text"),
            col("timestamp"),
            hashtagsCol.as("hashtags"),
            col("user.screen_name"),
            col("user.description"),
            lit("retweet").as("contact_type")
        )
    }

    /**
   * Calculate interaction score between users
   * Score = log(1 + 2 * reply_count + retweet_count)
   */
    def calculateInteractionScores(contacts: DataFrame): DataFrame = {
        // Count interactions by type
        val interactionCounts = contacts
            .groupBy("from_user", "to_user", "contact_type")
            .agg(count("*").as("count"))

        // Pivot to get reply and retweet counts in separate columns
        val pivoted = interactionCounts
            .groupBy("from_user", "to_user")
            .pivot("contact_type")
            .agg(sum("count"))
            .na
            .fill(0)

        // Calculate interaction score
        // Score = log(1 + 2 * reply_count + retweet_count)
        val scores = pivoted.withColumn(
            "interaction_score",
            log(
                lit(1.0) +
                    lit(2.0) * coalesce(col("reply"), lit(0)) +
                    coalesce(col("retweet"), lit(0))
            )
        )

        scores.select("from_user", "to_user", "interaction_score")
    }

    /**
   * Load excluded hashtags from resources file
   */
    def loadExcludedHashtags(spark: SparkSession): Set[String] = {
        import spark.implicits._
        try {
            val stream = this.getClass.getResourceAsStream("/popular_hashtags.txt")
            val hashtags = Source
                .fromInputStream(stream, "UTF-8")
                .getLines()
                .map(_.toLowerCase(Locale.ENGLISH))
                .toSet
            stream.close()
            hashtags
        } catch {
            case e: Exception =>
                println(s"Warning: Could not load popular_hashtags.txt: ${e.getMessage}")
                Set.empty[String]
        }
    }

    /**
   * Calculate hashtag score between users
   * Based on frequency of same hashtags (case insensitive), excluding popular hashtags
   * same_tag_count = sum of (count of hashtag in user1's tweets + count of hashtag in user2's tweets) for all common hashtags
   * If same_tag_count > 10: hashtag_score = 1 + log(1 + same_tag_count - 10)
   * Else: hashtag_score = 1
   * For self-pairs: hashtag_score = 1
   */
    def calculateHashtagScores(tweets: DataFrame, excludedHashtags: Set[String]): DataFrame = {
        import tweets.sparkSession.implicits._

        // Broadcast the excluded hashtags for efficient lookup
        val excludedHashtagsBroadcast = tweets.sparkSession.sparkContext.broadcast(excludedHashtags)

        // UDF to normalize hashtag text (lowercase)
        val normalizeHashtag = udf((tag: String) => {
            if (tag == null) null
            else tag.toLowerCase(Locale.ENGLISH)
        })

        // UDF to check if hashtag should be excluded
        val isExcluded = udf((tag: String) => {
            if (tag == null) true
            else excludedHashtagsBroadcast.value.contains(tag.toLowerCase(Locale.ENGLISH))
        })

        // Extract all hashtags for each user and count occurrences
        val userHashtagCounts = tweets
            .filter(col("entities.hashtags").isNotNull && size(col("entities.hashtags")) > 0)
            .select(
                col("user_id"),
                // one tweet has multiple hashtags.
                // explode() splits it into multiple lines, with one hashtag per line.
                explode(col("entities.hashtags.text")).as("hashtag")
            )
            .filter(col("hashtag").isNotNull && col("hashtag") =!= "")
            .withColumn("hashtag_normalized", normalizeHashtag(col("hashtag")))
            .filter(!isExcluded(col("hashtag")))
            .groupBy("user_id", "hashtag_normalized")
            .agg(count("*").as("hashtag_count"))
            .select(
                col("user_id"),
                col("hashtag_normalized").as("hashtag"),
                col("hashtag_count")
            )

        // Self-join to find user pairs with common hashtags
        // For each common hashtag, add the counts from both users
        val userPairs = userHashtagCounts
            .as("u1")
            .join(
                userHashtagCounts.as("u2"),
                col("u1.hashtag") === col("u2.hashtag") && col("u1.user_id") < col("u2.user_id")
            )
            .withColumn("combined_count", col("u1.hashtag_count") + col("u2.hashtag_count"))
            .groupBy(col("u1.user_id").as("user1"), col("u2.user_id").as("user2"))
            .agg(sum("combined_count").as("same_tag_count"))

        // Calculate hashtag score
        val scores = userPairs.withColumn(
            "hashtag_score",
            when(
                col("same_tag_count") > 10,
                lit(1.0) + log(lit(1.0) + col("same_tag_count") - lit(10.0))
            ).otherwise(lit(1.0))
        )

        // Create bidirectional pairs
        val bidirectional = scores
            .select(
                col("user1").as("from_user"),
                col("user2").as("to_user"),
                col("hashtag_score")
            )
            .union(
                scores.select(
                    col("user2").as("from_user"),
                    col("user1").as("to_user"),
                    col("hashtag_score")
                )
            )

        // Add self-pairs with score of 1
        val allUsers = tweets.select(col("user_id")).distinct()
        val selfPairs = allUsers.select(
            col("user_id").as("from_user"),
            col("user_id").as("to_user"),
            lit(1.0).as("hashtag_score")
        )

        bidirectional.union(selfPairs)
    }

    /**
   * Get the latest screen_name and description for each user
   * based on the most recent timestamp
   */
    def getLatestUserInfo(contacts: DataFrame): DataFrame = {
        // Window specification to get the latest record for each user
        val windowSpec = Window
            .partitionBy("from_user")
            .orderBy(col("timestamp").desc)

        // Add rank column and filter to get only the latest record
        val withRank = contacts
            .select(
                col("from_user"),
                col("screen_name"),
                col("description"),
                col("timestamp")
            )
            .withColumn("rank", row_number().over(windowSpec))

        // Return only the latest information for each user
        withRank
            .filter(col("rank") === 1)
            .select("from_user", "screen_name", "description")
    }
}
