package edu.cmu.twitter.etl

import org.apache.spark.sql.{DataFrame, SparkSession}
import org.junit.jupiter.api.{AfterEach, BeforeEach, Test}
import org.junit.jupiter.api.Assertions._
import scala.language.reflectiveCalls

class TwitterETLTest {

  private var spark: SparkSession = _

  @BeforeEach
  def setUp(): Unit = {
    spark = SparkSession
      .builder()
      .master("local[2]")
      .appName("TwitterETLTest")
      .getOrCreate()
    spark.sparkContext.setLogLevel("ERROR")
  }

  @AfterEach
  def tearDown(): Unit = {
    if (spark != null) {
      spark.stop()
      SparkSession.clearActiveSession()
      SparkSession.clearDefaultSession()
      spark = null
    }
  }

  @Test
  def filterMalformedTweets_keepsOnlyValidRows(): Unit = {
    val json = Seq(
      // Valid tweet
      """{
        |  "id": 1,
        |  "id_str": "1",
        |  "user": { "id": 10, "id_str": "user-10" },
        |  "created_at": "Wed Oct 10 20:19:24 +0000 2018",
        |  "text": "Hello Twitter!",
        |  "lang": "en",
        |  "entities": { "hashtags": [ { "text": "Spark" } ] }
        |}""".stripMargin,
      // Missing text
      """{
        |  "id": 2,
        |  "id_str": "2",
        |  "user": { "id": 11, "id_str": "user-11" },
        |  "created_at": "Wed Oct 10 20:19:24 +0000 2018",
        |  "lang": "en",
        |  "entities": { "hashtags": [ { "text": "Scala" } ] }
        |}""".stripMargin,
      // Unsupported language
      """{
        |  "id": 3,
        |  "id_str": "3",
        |  "user": { "id": 12, "id_str": "user-12" },
        |  "created_at": "Wed Oct 10 20:19:24 +0000 2018",
        |  "text": "Bonjour",
        |  "lang": "de",
        |  "entities": { "hashtags": [ { "text": "ETL" } ] }
        |}""".stripMargin
    )

    val tweets = readJson(json)
    val filtered = twitterETL.filterMalformedTweets(tweets)

    val result = filtered.select("id").collect().map(_.getLong(0)).toSet
    assertEquals(Set(1L), result)
  }

  @Test
  def aggregateUserHashtags_aggregatesAndExcludesCommonTags(): Unit = {
    val json = Seq(
      """{
        |  "user_id": "user-1",
        |  "entities": { "hashtags": [ { "text": "Cloud" }, { "text": "AI" } ] }
        |}""".stripMargin,
      """{
        |  "user_id": "user-1",
        |  "entities": { "hashtags": [ { "text": "cloud" }, { "text": "Spark" } ] }
        |}""".stripMargin,
      """{
        |  "user_id": "user-2",
        |  "entities": { "hashtags": [ { "text": "Scala" } ] }
        |}""".stripMargin
    )

    val tweets = readJson(json)
    val excluded = Set("spark")

    val aggregated = twitterETL.aggregateUserHashtags(tweets, excluded)
    val rows = aggregated.collect().map(row => row.getString(0) -> row.getString(1)).toMap

    assertEquals(2, rows.size)
    assertTrue(rows.contains("user-1"))
    val user1Tags = rows("user-1").split(", ").toSet
    assertEquals(Set("cloud=2", "ai=1"), user1Tags)

    assertEquals(Set("scala=1"), rows("user-2").split(", ").toSet)
  }

  private def readJson(lines: Seq[String]): DataFrame = {
    val ds = spark.createDataset(lines)(spark.implicits.newStringEncoder)
    spark.read.json(ds)
  }

  private def twitterETL: {
    def filterMalformedTweets(tweets: DataFrame): DataFrame
    def aggregateUserHashtags(tweets: DataFrame, excludedHashtags: Set[String]): DataFrame
  } = {
    Class
      .forName("edu.cmu.twitter.etl.TwitterETL$")
      .getField("MODULE$")
      .get(null)
      .asInstanceOf[{
        def filterMalformedTweets(tweets: DataFrame): DataFrame
        def aggregateUserHashtags(tweets: DataFrame, excludedHashtags: Set[String]): DataFrame
      }]
  }
}

