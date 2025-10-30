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
    udf,
    collect_list,
    struct,
    concat_ws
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
    // UDF to convert hashtag array to comma-separated lowercase string
    val hashtagsToString = udf((hashtags: Seq[String]) => {
        if (hashtags == null || hashtags.isEmpty) ""
        else hashtags.map(_.toLowerCase(Locale.ENGLISH)).mkString(", ")
    })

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

        // Set checkpoint directory for fault tolerance and lineage truncation
        spark.sparkContext.setCheckpointDir(OUTPUT_PATH + "checkpoints/")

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
        val finalTweets = dedupedTweets.checkpoint()
        println(s"After deduplication: ${finalTweets.count()}")

        // Extract reply contacts
        val replies = extractReplies(finalTweets)
        println(s"Total reply contacts: ${replies.count()}")

        // Extract retweet contacts
        val retweets = extractRetweets(finalTweets)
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

        println("Aggregating user hashtags...")

        // Load excluded hashtags
        val excludedHashtags = loadExcludedHashtags(spark)

        // Aggregate hashtags per user
        val userHashtags = aggregateUserHashtags(finalTweets, excludedHashtags)

        println("Getting latest user information...")

        // Get latest user information
        val latestUserInfo = getLatestUserInfo(finalTweets)

        // Save contacts data
        println(s"Saving contacts to: ${OUTPUT_PATH}contacts")
        validContacts.write.mode(SaveMode.Overwrite).parquet(OUTPUT_PATH + "contacts")

        // Save interaction scores
        println(s"Saving interaction scores to: ${OUTPUT_PATH}interaction_scores")
        interactionScores.write.mode(SaveMode.Overwrite).parquet(OUTPUT_PATH + "interaction_scores")

        // Save user hashtags
        println(s"Saving user hashtags to: ${OUTPUT_PATH}user_hashtags")
        userHashtags.write.mode(SaveMode.Overwrite).parquet(OUTPUT_PATH + "user_hashtags")

        // Save latest user info
        println(s"Saving user info to: ${OUTPUT_PATH}user_info")
        latestUserInfo.write.mode(SaveMode.Overwrite).parquet(OUTPUT_PATH + "user_info")

        println("ETL pipeline completed successfully!")
    }

    /** Filter out malformed tweets based on specification requirements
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

    /** Normalize tweet data by creating standardized tweet_id and user_id columns and parsing
      * timestamps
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

    /** Extract reply contacts from tweets A reply is when a tweet has in_reply_to_user_id set
      */
    def extractReplies(tweets: DataFrame): DataFrame = {
        val replies = tweets.filter(
            col("in_reply_to_user_id_str").isNotNull ||
                col("in_reply_to_user_id").isNotNull
        )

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
            col("user.screen_name"),
            col("user.description"),
            hashtagsToString(col("entities.hashtags.text")).as("hashtags"),
            lit("reply").as("contact_type")
        )
    }

    /** Extract retweet contacts from tweets A retweet is when a tweet has retweeted_status set
      */
    def extractRetweets(tweets: DataFrame): DataFrame = {
        val retweets = tweets.filter(col("retweeted_status").isNotNull)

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
            col("user.screen_name"),
            col("user.description"),
            hashtagsToString(col("retweeted_status.entities.hashtags.text")).as("hashtags"),
            lit("retweet").as("contact_type")
        )
    }

    /** Calculate interaction score between users Score = log(1 + 2 * reply_count + retweet_count)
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

    /** Load excluded hashtags from resources file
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

    /** Aggregate hashtags per user with counts Output format: user_id | hashtags (e.g.,
      * "aws=3,azure=2") Note: Hashtags are case insensitive, so Cloud, cloud, CLOUD are all counted
      * as "cloud"
      */
    def aggregateUserHashtags(tweets: DataFrame, excludedHashtags: Set[String]): DataFrame = {
        import tweets.sparkSession.implicits._

        val spark = tweets.sparkSession

        // Broadcast the excluded hashtags for efficient lookup
        val excludedHashtagsBroadcast = spark.sparkContext.broadcast(excludedHashtags)

        // UDF to check if hashtag should be excluded (case-insensitive check)
        val isExcluded = udf((tag: String) => {
            if (tag == null) true
            else excludedHashtagsBroadcast.value.contains(tag.toLowerCase(Locale.ENGLISH))
        })

        // UDF to convert to lowercase using Locale.ENGLISH
        val toLowerEnglish = udf((s: String) => {
            if (s == null) null
            else s.toLowerCase(Locale.ENGLISH)
        })

        // Step 1: Extract hashtags per user and normalize to lowercase for case-insensitive aggregation
        val userHashtagCounts = tweets
            .filter(col("entities.hashtags").isNotNull && size(col("entities.hashtags")) > 0)
            .select(
                col("user_id"),
                explode(col("entities.hashtags.text")).as("hashtag_original")
            )
            .filter(col("hashtag_original").isNotNull && col("hashtag_original") =!= "")
            .filter(!isExcluded(col("hashtag_original")))
            .withColumn("hashtag", toLowerEnglish(col("hashtag_original")))
            .groupBy("user_id", "hashtag")
            .agg(count("*").as("count"))

        println(s"Total user-hashtag pairs: ${userHashtagCounts.count()}")

        // Step 2: Format hashtags as "hashtag=count" and aggregate per user
        val formattedHashtags = userHashtagCounts
            .withColumn("hashtag_with_count", concat_ws("=", col("hashtag"), col("count")))
            .groupBy("user_id")
            .agg(concat_ws(", ", collect_list(col("hashtag_with_count"))).as("hashtags"))

        println(s"Total users with hashtags: ${formattedHashtags.count()}")

        formattedHashtags.select(
            col("user_id"),
            col("hashtags")
        )
    }

    /** Get the latest screen_name and description for each user based on the most recent timestamp
      */
    def getLatestUserInfo(tweets: DataFrame): DataFrame = {
        // Extract user info from t.user (tweet senders)
        val senderInfo = tweets.select(
            col("user_id"),
            coalesce(col("user.screen_name"), lit("")).as("screen_name"),
            coalesce(col("user.description"), lit("")).as("description"),
            col("timestamp"),
            col("tweet_id")
        )

        // Extract user info from t.retweeted_status.user (original posters in retweets)
        // Use t.created_at (already stored as timestamp) not t.retweeted_status.created_at
        val retweetedUserInfo = tweets
            .filter(col("retweeted_status.user").isNotNull)
            .select(
                when(
                    col("retweeted_status.user.id_str").isNotNull &&
                    col("retweeted_status.user.id_str") =!= "",
                    col("retweeted_status.user.id_str")
                )
                    .otherwise(col("retweeted_status.user.id").cast("string"))
                    .as("user_id"),
                coalesce(col("retweeted_status.user.screen_name"), lit("")).as("screen_name"),
                coalesce(col("retweeted_status.user.description"), lit("")).as("description"),
                col("timestamp"),  // Use outer tweet's timestamp
                col("tweet_id")
            )

        // Union both sources of user information
        val allUserInfo = senderInfo.union(retweetedUserInfo)

        // Window specification: partition by user_id, order by timestamp desc, then tweet_id desc
        val windowSpec = Window
            .partitionBy("user_id")
            .orderBy(col("timestamp").desc, col("tweet_id").cast("long").desc)

        // Get the latest information for each user
        val withRank = allUserInfo.withColumn("rank", row_number().over(windowSpec))

        // Return only the latest information
        withRank
            .filter(col("rank") === 1)
            .select("user_id", "screen_name", "description")
    }
}
