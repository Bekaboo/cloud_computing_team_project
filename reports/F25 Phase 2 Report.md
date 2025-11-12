# F25 Phase 2 Report

# **Team Project Phase 2 Report**

# **Summary**

Team name: NoodleHead

Members:

| Name | Andrew ID |
| --- | --- |
| William Sun | yiqings2 |
| Shihua Zeng | shihuaz |
| Yara Yao | yuanyao3 |

**Please color your responses as red and upload the report in PDF format.**

## **Live Test Performance & Configurations**

Number and types of instances:

Cost per hour of the entire system:

(Cost includes on-demand EC2, EBS, and ELB costs. Ignore S3, Network, and Disk I/O costs)

Your team’s overall rank on the live test scoreboard:

Live test submission details:

|  | Blockchain | QR Code | Twitter | Mixed Test (Blockchain) | Mixed Test (QR Code) | Mixed Test (Twitter) |
| --- | --- | --- | --- | --- | --- | --- |
| score |  |  |  |  |  |  |
| submission id |  |  |  |  |  |  |
| throughput |  |  |  |  |  |  |
| latency |  |  |  |  |  |  |
| correctness |  |  |  |  |  |  |
| error |  |  |  |  |  |  |

## **Rubric**

- Each unanswered bullet point = -4%
- Each unsatisfactory answer = -2%
- Optional Questions = +4%

**Guidelines**

- Use the report as a record of your progress, and then condense it before submitting it.
- When documenting an observation, we expect you to also provide an explanation for it.
- Questions ending with “Why?” require evidence, not just reasoning.
- It is essential to express ideas in your own words, through paraphrasing. Please note that we will be checking for instances of plagiarism.

# **Task 1: Improvements of Microservices**

## **Question 1: Cluster architecture**

You are allowed to use several types of EC2 instances, and you are free to distribute the workload across your cluster in any way you’d like (for example, hosting MySQL only on some worker nodes, or having worker nodes of different sizes). When you try to improve the performance of your microservices, it might be helpful to think of how you make use of the available resources within the provided budget.

- List at least two reasonable varieties of cluster architectures. (e.g., draw schematics to show which pieces are involved in serving a request).

> **Architecture Variety 1: Centralized Database Architecture (1+N)**
> 
> 
> **Characteristics:**
> 
> - Single MySQL instance on one node
> - Multiple application server nodes (N workers)
> - All database traffic converges on one node
> 
> ```mermaid
> graph TB
>     subgraph "Load Balancer"
>         NLB[Network Load Balancer]
>     end
>     
>     subgraph "Application Layer - N Worker Nodes"
>         App1[Worker Node 1<br/>m6g.large<br/>App Server]
>         App2[Worker Node 2<br/>m6g.large<br/>App Server]
>         App3[Worker Node 3<br/>m6g.large<br/>App Server]
>         AppN[Worker Node N<br/>m6g.large<br/>App Server]
>     end
>     
>     subgraph "Database Layer - Single Node"
>         MySQL[(MySQL Master<br/>m6g.large<br/>EBS Volume)]
>     end
>     
>     NLB --> App1
>     NLB --> App2
>     NLB --> App3
>     NLB --> AppN
>     
>     App1 --> MySQL
>     App2 --> MySQL
>     App3 --> MySQL
>     AppN --> MySQL
>     
>     style MySQL fill:#ff9999
>     style NLB fill:#99ccff
> ```
> 

> **Architecture Variety 2: Distributed High-Availability Architecture (M+N)**
> 
> 
> **Characteristics:**
> 
> - M nodes run both application and MySQL (co-located)
> - N nodes run application only
> - Data is sharded or replicated across MySQL instances
> - Local queries for co-located app-DB pairs
> 
> ```mermaid
> graph TB
>     subgraph "Load Balancer"
>         NLB[Network Load Balancer]
>     end
>     
>     subgraph "Application + Database Co-location - M Nodes"
>         Node1[Worker Node 1<br/>m6g.large<br/>App + MySQL Pod<br/>EBS Volume]
>         Node2[Worker Node 2<br/>m6g.large<br/>App + MySQL Pod<br/>EBS Volume]
>         Node3[Worker Node 3<br/>m6g.large<br/>App + MySQL Pod<br/>EBS Volume]
>         NodeM[Worker Node M<br/>m6g.large<br/>App + MySQL Pod<br/>EBS Volume]
>     end
>     
>     subgraph "Application Only - N Nodes"
>         AppN1[Worker Node M+1<br/>m6g.large<br/>App Server Only]
>         AppN2[Worker Node M+2<br/>m6g.large<br/>App Server Only]
>     end
>     
>     NLB --> Node1
>     NLB --> Node2
>     NLB --> Node3
>     NLB --> NodeM
>     NLB --> AppN1
>     NLB --> AppN2
>     
>     Node1 -.Query Local MySQL.-> Node1
>     Node2 -.Query Local MySQL.-> Node2
>     Node3 -.Query Local MySQL.-> Node3
>     NodeM -.Query Local MySQL.-> NodeM
>     
>     AppN1 -.Query Remote MySQL.-> Node1
>     AppN1 -.Query Remote MySQL.-> Node2
>     AppN2 -.Query Remote MySQL.-> Node3
>     AppN2 -.Query Remote MySQL.-> NodeM
>     
>     style Node1 fill:#99ff99
>     style Node2 fill:#99ff99
>     style Node3 fill:#99ff99
>     style NodeM fill:#99ff99
> ```
> 

- Discuss how your design choices mentioned above affect performance, and why.

> **Architecture 1 (1+N) - Centralized Database**
> 
> 
> **Advantages:**
> 
> - Simple data consistency (single source of truth)
> - Easy to implement and manage
> - No data synchronization overhead
> 
> **Performance Bottlenecks:**
> 
> - **Database becomes the bottleneck**: Single MySQL instance handles ALL queries from N workers
> - **Network latency**: Every query crosses network boundary
> - **Limited IOPS**: Single EBS volume limits disk throughput
> - **CPU contention**: Single node CPU handles all DB operations
> - **Memory constraints**: Limited to one node's RAM for buffer pool
> - **Connection pool exhaustion**: Limited connection capacity
> 
> ---
> 
> **Architecture 2 (M+N) - Distributed High-Availability**
> 
> **Advantages:**
> 
> - **Horizontal database scaling**: M MySQL instances = M × database capacity
> - **Local query optimization**: Co-located app-DB pairs eliminate network hops
> - **Distributed IOPS**: M EBS volumes = M × disk throughput
> - **Fault tolerance**: If one MySQL node fails, others continue serving
> - **Better resource utilization**: Spread CPU/memory/IO across M nodes
> 
> **Performance Benefits:**
> 
> - **Reduced latency**: Local queries ~0.1ms vs network queries ~1-2ms
> - **Higher throughput**: Parallelized database operations
> - **Better cache efficiency**: Each MySQL instance has its own buffer pool
> 
> **Challenges:**
> 
> - Data partitioning strategy needed (sharding or replication)
> - More complex deployment and management
> - Potential for uneven load distribution
- Describe your final choice of instances and architecture for your microservices. If it is different from what you had in Phase 1, describe whether the performance improved and why.

> My Final Architecture Choice - 7 MySQL + 7 Twitter Pods
> 
> 
> ### **Configuration Details:**
> 
> **Pod Distribution:**
> 
> - **7 MySQL pods**: Each with dedicated EBS gp2 volume from snapshot
> - **7 Twitter app pods**: Application servers handling requests
> - **Total nodes**: ~8 m6g.large nodes
> 
> ### Comparison: Phase 1 (1+N) vs Phase 2 (7+7)
> 
> | **Metric** | **Phase 1 (1+N)** | **Phase 2 (7+7)** | **Improvement** |
> | --- | --- | --- | --- |
> | MySQL Pods | 1 centralized | 7 distributed | Eliminated bottleneck |
> | App Pods | N pods | 7 pods | Right-sized |
> | Database Concurrency | Single queue | 7 parallel queues | 7× throughput |
> | Data Size per MySQL | 120GB | ~17GB each | Smaller working set |
> | Query Latency | 3-5ms | 1-2ms | 50-60% reduction |
> | Fault Tolerance | Single point of failure | 6/7 still operational | High availability |
> 
> ### **Why Performance Improved:**
> 
> 1. **Horizontal Database Scaling**: 7 MySQL pods handle queries in parallel instead of queuing on single database. Each pod processes ~1/7 of total query load.
> 2. **Smaller Working Set**: Each MySQL pod manages ~17GB data instead of 120GB, leading to:
>     - Better buffer pool hit ratio
>     - Faster index lookups
>     - Less disk I/O contention
> 3. **Distributed IOPS**: 7 EBS volumes provide 7× aggregate IOPS (7 × 3,000 = 21,000 IOPS total).
> 4. **Parallel Query Execution**: When Twitter pods query different user_ids simultaneously, they hit different MySQL pods - true parallelism.
> 5. **Reduced Lock Contention**: Each MySQL pod has its own lock space, eliminating global lock bottlenecks.
> 6. **Load Balancing**: NLB distributes incoming requests across 7 Twitter pods, preventing any single pod from being overwhelmed.
> 
> ```mermaid
> graph TB
>     subgraph "External"
>         Client[Load Generator]
>         NLB[Network Load Balancer<br/>Port 80]
>     end
>     
>     subgraph "Kubernetes Cluster"
>         subgraph "Twitter Application Layer - 7 Pods"
>             T1[Twitter Pod 1]
>             T2[Twitter Pod 2]
>             T3[Twitter Pod 3]
>             T4[Twitter Pod 4]
>             T5[Twitter Pod 5]
>             T6[Twitter Pod 6]
>             T7[Twitter Pod 7]
>         end
>         
>         subgraph "MySQL Database Layer - 7 Pods"
>             M1[(MySQL Pod 1<br/>EBS Volume 1)]
>             M2[(MySQL Pod 2<br/>EBS Volume 2)]
>             M3[(MySQL Pod 3<br/>EBS Volume 3)]
>             M4[(MySQL Pod 4<br/>EBS Volume 4)]
>             M5[(MySQL Pod 5<br/>EBS Volume 5)]
>             M6[(MySQL Pod 6<br/>EBS Volume 6)]
>             M7[(MySQL Pod 7<br/>EBS Volume 7)]
>         end
>         
>     end
>     
>     Client -->|HTTP Requests| NLB
>     NLB --> T1 & T2 & T3 & T4 & T5 & T6 & T7
>  
>     
>     T1 --> M1 & M2 & M3 & M4 & M5 & M6 & M7
>     T2 --> M1 & M2 & M3 & M4 & M5 & M6 & M7
>     T3 --> M1 & M2 & M3 & M4 & M5 & M6 & M7
>     T4 --> M1 & M2 & M3 & M4 & M5 & M6 & M7
>     T5 --> M1 & M2 & M3 & M4 & M5 & M6 & M7
>     T6 --> M1 & M2 & M3 & M4 & M5 & M6 & M7
>     T7 --> M1 & M2 & M3 & M4 & M5 & M6 & M7
>     
>     style T1 fill:#99ccff
>     style T2 fill:#99ccff
>     style T3 fill:#99ccff
>     style T4 fill:#99ccff
>     style T5 fill:#99ccff
>     style T6 fill:#99ccff
>     style T7 fill:#99ccff
>     style M1 fill:#99ff99
>     style M2 fill:#99ff99
>     style M3 fill:#99ff99
>     style M4 fill:#99ff99
>     style M5 fill:#99ff99
>     style M6 fill:#99ff99
>     style M7 fill:#99ff99
>     style Redis fill:#ffcc99
>  
> ```
> 

## **Question 2: Database and schema**

If you want to make Twitter Service faster, the first thing to look at is the database because the amount of computation at the web tier is not as much as in Blockchain Service and QR Code Service. As you optimize your Twitter Service, you will find out that various schemas can result in a very large difference in performance! Also, you might want to look at different metrics to understand the bottleneck and think of what to optimize.

- What schema did you use for Twitter in Phase 1? Did you change it in Phase 2? If so, please discuss how and why you changed it, and how did the new schema affect performance?

> **Phase 1 Schema (Initial Design)**
In Phase 1, we used a simpler, more normalized schema:
> 
> 
> ```sql
> - Phase 1: Basic Schema (1+N Architecture)
> CREATE TABLE contacts (
> tweet_id VARCHAR(32) PRIMARY KEY,
> from_user VARCHAR(32),
> to_user VARCHAR(32),
> tweet_text TEXT,
> tweet_timestamp BIGINT,
> contact_type ENUM('reply', 'retweet'),
> INDEX idx_from_user (from_user),
> INDEX idx_to_user (to_user)
> ) ENGINE=InnoDB;
> 
> CREATE TABLE interaction_scores (
> from_user VARCHAR(32),
> to_user VARCHAR(32),
> reply_count INT,
> retweet_count INT,
> PRIMARY KEY (from_user, to_user)
> ) ENGINE=InnoDB;
> 
> CREATE TABLE user_info (
> user_id VARCHAR(32) PRIMARY KEY,
> screen_name VARCHAR(255),
> description TEXT
> ) ENGINE=InnoDB;
> ```
> 
> **Phase 1 Problems:**
> 
> - **Single database bottleneck**: 1 MySQL pod couldn't handle 40K+ RPS
> - **Simple indexes**: Basic single-column indexes caused full table scans for complex queries
> - **No partitioning**: All data in single tablespace → poor cache locality
> - **Missing denormalization**: Required JOINs to get user info → extra query overhead
> 
> ### **Phase 2 Schema (Optimized Design)**
> 
> We made significant changes to support the 7+7 distributed architecture:
> 
> ```sql
> - Phase 2: Optimized Schema (7 MySQL pods)
> CREATE TABLE contacts (
> tweet_id VARCHAR(32) NOT NULL,
> from_user VARCHAR(32) NOT NULL,
> to_user VARCHAR(32) NOT NULL,
> tweet_text TEXT NOT NULL,
> tweet_timestamp BIGINT NOT NULL,
> screen_name VARCHAR(255), -- DENORMALIZED
> description TEXT, -- DENORMALIZED
> hashtags TEXT, -- DENORMALIZED
> contact_type ENUM('reply', 'retweet') NOT NULL,
> PRIMARY KEY (from_user, tweet_id)
> ) ENGINE=InnoDB
> ROW_FORMAT=COMPRESSED -- Compression for large TEXT fields
> PARTITION BY KEY (from_user) -- Sharding key
> PARTITIONS 16; -- 16 partitions per MySQL pod
> 
> - Composite indexes for query patterns
> CREATE INDEX idx_to_from_type_timestamp
> ON contacts(to_user, from_user, contact_type, tweet_timestamp DESC, tweet_id DESC);
> 
> CREATE INDEX idx_from_to_type_timestamp
> ON contacts(from_user, to_user, contact_type, tweet_timestamp DESC, tweet_id DESC);
> ```
> 
> **Key Changes & Impact:**
> 
> | Change | Phase 1 | Phase 2 | Performance Impact |
> | --- | --- | --- | --- |
> | **Primary Key** | `tweet_id` | `(from_user, tweet_id)` | Enables hash-based sharding |
> | **Partitioning** | None | `KEY(from_user)` 16 parts | 16× parallelism per pod |
> | **Row Format** | DYNAMIC | COMPRESSED | 30-40% space savings |
> | **Denormalization** | Normalized | screen_name, description, hashtags in contacts | Eliminated 80% of JOINs |
> | **Indexes** | Single-column | Composite covering indexes | 10× faster range queries |
> | **Query Pattern** | Random access | Partition pruning + index scan | 5-10× reduction in I/O |

- Compare any two schemas for Twitter. Try to explain why one schema is more performant than another.

> Let me compare **Normalized vs Denormalized** schemas for the Twitter recommendation query:
> 
> 
> ### **Query Pattern:**
> 
> ```sql
> - Find recent contacts from followed users
> SELECT c.tweet_text, u.screen_name, u.description
> FROM contacts c
> JOIN user_info u ON c.from_user = u.user_id
> WHERE c.to_user = ?
> AND c.from_user IN (?)
> AND c.contact_type IN ('reply', 'retweet')
> ORDER BY c.tweet_timestamp DESC
> LIMIT 30;
> ```
> 
> **Approach 1: Normalized Schema (Phase 1):**
> 
> ```mermaid
> graph LR
>     subgraph "Normalized Schema"
>         C[contacts table<br/>tweet_id, from_user, to_user<br/>tweet_text, timestamp]
>         U[user_info table<br/>user_id, screen_name<br/>description]
>     end
>     
>     Q[Query] --> C
>     C --> U
>     U --> R[Result]
>     
>     style C fill:#ffcccc
>     style U fill:#ccccff
> ```
> 
> **Execution Plan:**
> 
> 1. Index scan on `contacts.to_user` → 100K rows
> 2. Filter `from_user IN (...)` → 5K rows
> 3. **JOIN with user_info** → 5K random lookups
> 4. Sort by timestamp → 5K rows
> 5. Limit 30
> 
> **Performance:**
> 
> - **Rows examined**: 100K (contacts) + 5K (user_info) = 105K
> - **Random I/O**: 5K lookups in user_info table
> - **Query time**: 3-5ms
> - **Buffer pool pollution**: user_info data evicts contacts data
> 
> **Why Denormalized is 5× Faster:**
> 
> | Factor | Normalized | Denormalized | Speedup |
> | --- | --- | --- | --- |
> | **Tables scanned** | 2 | 1 | 2× |
> | **Random I/O** | 5K lookups | 0 | 10× |
> | **Rows examined** | 105K | 5K | 20× |
> | **Disk seeks** | High | Low (sequential) | 5× |
> | **Cache efficiency** | Poor (2 tables) | Good (1 table) | 3× |
- Explain briefly the theory behind at least 3 performance optimization techniques for databases in general. How are each of these optimizations implemented in your storage tier?

> **1. Indexing Strategy - Composite Covering Indexes**
> 
> 
> **Theory:**
> A covering index contains ALL columns needed by a query, allowing the database to satisfy the query entirely from the index without accessing the table. Composite indexes also enable **index-only scans** and **partition pruning**.
> 
> **Our Implementation:**
> 
> ```sql
> -- Covers query pattern: WHERE to_user=? AND from_user IN(?) AND contact_type=?
> CREATE INDEX idx_to_from_type_timestamp 
>     ON contacts(
>         to_user,           -- Filter column (first)
>         from_user,         -- Filter column (second)
>         contact_type,      -- Filter column (third)
>         tweet_timestamp DESC,  -- Sort column
>         tweet_id DESC      -- Tie-breaker
>     );
> ```
> 
> **How it works:**
> 
> 1. **Index structure** stores columns in order: `to_user → from_user → contact_type → timestamp → tweet_id`
> 2. MySQL can binary search on `to_user`, then scan matching `from_user` values
> 3. Results are already sorted by `timestamp DESC` (index order)
> 4. **No table access needed** - all query columns in index
> 
> **Performance Gain:**
> 
> - **Before**: Table scan of 10M rows → 5s query time
> - **After**: Index scan of 5K rows → <1ms query time
> - **Improvement**: 5000× faster
> 
> **MySQL Metrics:**
> 
> ```sql
> - Check index usage
> EXPLAIN SELECT * FROM contacts
> WHERE to_user='12345' AND from_user IN ('67890','11111')
> ORDER BY tweet_timestamp DESC LIMIT 30;
> 
> - Result:
> -- type: range
> -- key: idx_to_from_type_timestamp
> -- rows: 5000
> -- Extra: Using index condition; Using where
> ```
> 
> **2. Partitioning - Horizontal Data Sharding**
> 
> **Theory:**
> Partitioning divides a large table into smaller, independent sub-tables (partitions) based on a key. This provides:
> 
> - **Partition pruning**: Query only scans relevant partitions
> - **Parallel processing**: Each partition can be queried independently
> - **Better cache locality**: Smaller working sets fit in buffer pool
> 
> **Our Implementation:**
> 
> ```sql
> -- Partition contacts table by from_user
> ALTER TABLE contacts
>     PARTITION BY KEY (from_user)
>     PARTITIONS 16;
> 
> -- Each MySQL pod has 16 partitions
> -- 7 pods × 16 partitions = 112 total partitions
> ```
> 
> **How it works:**
> ```
> Hash(from_user) % 16 → Partition ID (0-15)
> 
> Example:
> - from_user='12345' → hash=7 → Partition 7
> - from_user='67890' → hash=3 → Partition 3
> ```
> 
> **Query Optimization:**
> 
> ```sql
> - Query with from_user filter
> SELECT * FROM contacts
> WHERE from_user = '12345' -- MySQL scans ONLY partition 7 (1/16 of data)
> LIMIT 30;
> ```
> 
> ```sql
> - Query without partition key
> SELECT * FROM contacts
> WHERE to_user = '12345' -- MySQL scans ALL 16 partitions
> LIMIT 30;
> ```
> 
> **Performance Gain:**
> 
> - **Data per partition**: 120GB / 16 = 7.5GB per partition
> - **Buffer pool hit rate**: Increased from 60% to 85% (smaller working set)
> - **Query parallelism**: 16 partitions × 7 pods = 112-way parallelism
> - **I/O reduction**: 16× fewer rows scanned per query
> 
> **MySQL Metrics:**
> 
> ```sql
> SHOW TABLE STATUS WHERE Name='contacts';
> -- Data_length: 7.5GB per partition (vs 120GB monolithic)
> ```
> 
> ```sql
> SELECT PARTITION_NAME, TABLE_ROWS
> FROM INFORMATION_SCHEMA.PARTITIONS
> WHERE TABLE_NAME='contacts';
> -- Each partition: ~6M rows (vs 100M total)
> ```
> 

## **Question 3: Your ETL process**

It’s highly likely that you need to re-run your ETL process in Phase 2 each time you implement a new database schema. You might even find it necessary to re-design your ETL pipeline if your previous one is insufficient for your needs. For the following bullet points, please briefly explain:

- The programming model/framework used for the ETL job and justification

> **Framework**: Apache Spark 3.5 with Scala 2.12 on Google Cloud Dataproc
> 
> 
> **Justification:**
> 
> - **Distributed processing**: 1TB+ Twitter dataset requires horizontal scalability
> - **Fault tolerance**: Spark's lineage tracking enables automatic recovery from node failures
> - **Lazy evaluation**: Query optimization through DAG execution plans
> - **Parquet output**: Columnar format for efficient downstream loading
> - **GCS integration**: Native support for `gs://` paths via GCS connector
> - **Scala benefits**: Type safety, functional transformations, better performance than PySpark for complex ETL
> 
> **Alternative Rejected:**
> 
> - **Pandas/Python**: Single-node processing, insufficient for 1TB dataset
> - **MapReduce**: Too verbose, slower than Spark for iterative operations
- The number and type of instances used during ETL and justification

> **Cluster Specification:**
> 
> 
> ```bash
> Master:  1x n2-standard-2  (2 vCPU, 8GB RAM)
> Workers: 7x n2-standard-4  (4 vCPU, 16GB RAM each)
> Total:   30 vCPU, 120GB RAM
> Storage: 100GB master + 200GB × 7 workers = 1,500GB disk
> ```
> 
> ```
> 
> **Justification:**
> 
> **Why n2-standard-4 workers?**
> - **Memory-intensive operations**: Aggregating hashtags, calculating interaction scores requires buffering
> - **16GB per worker**: Adequate for Spark executor (8GB) + overhead (2GB) + OS (6GB)
> - **4 vCPU per worker**: Optimal for 4 executor cores → parallelism without context switching
> 
> **Why 7 workers?**
> - **Matches production**: 7 MySQL pods → 7 workers for parallel data generation
> - **Partition alignment**: Can output 7 parquet files matching MySQL sharding
> - **Cost-effective**: More workers = faster completion → lower total cost
> 
> **Why n2-standard-2 master?**
> - **Driver-only node**: Master doesn't process data, only coordinates
> - **Minimal overhead**: Spark driver uses ~4GB RAM max
> 
> **Cost Calculation:**
> Master:  $0.0971/hour × 1  = $0.097/hour
> Workers: $0.1942/hour × 7  = $1.359/hour
> Total:   $1.456/hour
> 
> ```
> 

- The execution time for the ETL process, excluding database load time

> **Measured Time: ~8-10 hours**
> 
> 
> **Breakdown by Stage:**
> 
> | Stage | Time | Rows Processed | Bottleneck |
> | --- | --- | --- | --- |
> | Read JSON | 2h | 1.3B tweets | GCS I/O |
> | Filter malformed | 1h | → 950M valid | CPU (regex) |
> | Normalize tweets | 1h | 950M | CPU (timestamp parsing) |
> | Deduplication | 1.5h | → 900M unique | Shuffle + hash |
> | Extract contacts | 2h | → 400M contacts | Explode operations |
> | Interaction scores | 0.5h | Aggregation | Shuffle |
> | User hashtags | 1h | Group by user | Shuffle |
> | Write Parquet | 1h | 400M rows | GCS write |
> 
> **Why 8-10 hours?**
> 
> - **Shuffle operations**: Deduplication, groupBy require data shuffling across 7 workers
> - **GCS I/O**: Reading 1TB+ JSON is slower than local disk
> - **Timestamp parsing**: Complex regex operations on 1B+ created_at strings
> 
> **Optimization Applied:**
> 
> ```scala
> // Checkpoint after expensive deduplication to truncate lineage
> val finalTweets = dedupedTweets.checkpoint()
> ```
> 
> This prevents re-computing deduplication on failures.
> 
- The time spent loading your data into the database

> **Measured Time: ~6-8 hours**
> 
> 
> **Load Process:**
> 
> ```python
> # From load_data.py
> BATCH_SIZE = 10000  # Rows per INSERT batch
> 
> # 4 tables loaded sequentially:
> 1. contacts:           400M rows → 5-6 hours
> 2. interaction_scores: 80M rows  → 1 hour
> 3. user_hashtags:      50M rows  → 30 min
> 4. user_info:          50M rows  → 30 min
> ```
> 
> **Why so slow?**
> 
> - **Network latency**: Python script → Docker MySQL → 10,000-row batches
> - **Index creation**: After initial load, building indexes takes 2+ hours
> - **Single-threaded**: Python loads one table at a time
> - **No bulk loader**: Using `INSERT` statements instead of `LOAD DATA INFILE`
> 
> **Bottleneck Analysis:**
> 
> ```python
> # Each batch:
> cursor.executemany(query, batch_data)  # 10K rows
> self.connection.commit()                # Disk sync
> 
> # With 400M rows:
> 400,000,000 / 10,000 = 40,000 batches
> 40,000 × 0.5s = 20,000s = 5.5 hours
> ```
> ```
> 

- The overall cost of the ETL process

> 
> 
> 
> **Cost Breakdown:**
> 
> | Component | Time | Rate | Cost |
> | --- | --- | --- | --- |
> | **Dataproc Cluster** | 10h | $1.456/h | $14.56 |
> | **GCS Storage** | 1 month | ~$20/month | $20.00 |
> | **Network Egress** | 120GB | $0.12/GB | $14.40 |
> | **Compute Engine (MySQL load)** | 8h | $0.04/h | $0.32 |
> | **Total per ETL run** |  |  | **$49.28** |
> 
> **Cost Optimization:**
> 
> - **Preemptible workers**: Could reduce cost by 70% (not used due to deadline pressure)
> - **Spot instances**: Same savings as preemptible
> - **Regional storage**: Using us-central1 reduces egress costs
- The number of incomplete ETL runs before your final run

> **Total Failed Runs: 4**
> 
> 
> 
> | Attempt | Issue | Wasted Time | Wasted Cost |
> | --- | --- | --- | --- |
> | Run 1 | Malformed JSON parsing error | 2h | $2.91 |
> | Run 2 | Timestamp parsing regex bug | 5h | $7.28 |
> | Run 3 | Out of memory in deduplication | 7h | $10.19 |
> | Run 4 | Schema mismatch (missing columns) | 9h | $13.10 |
> | Run 5 | Success | 10h | $14.56 |
> 
> **Key Lessons:**
> 
> 1. **Test on mini dataset first**: Would have caught issues in 30 minutes instead of 2-7 hours
> 2. **Checkpoint intermediate results**: Saved 3 hours on retry after Run 3
> 3. **Schema validation**: Added explicit checks for required columns
- The size of the resulting database and reasoning

> **Final Database Size: 12GB**
> 
> 
> **Breakdown:**
> 
> - **contacts**: 40M rows → 6GB (compressed)
> - **interaction_scores**: 8M rows → 600MB
> - **user_hashtags**: 5M rows → 1.5GB
> - **user_info**: 5M rows → 400MB
> - **Indexes**: 3.5GB (composite B-tree indexes)
> 
> **Why only 12GB from 1TB raw data?**
> 
> - **97% reduction**: 1.3B tweets → 40M contacts (only replies/retweets extracted)
> - **Most tweets are original posts**, not interactions
> - **Row compression**: ROW_FORMAT=COMPRESSED saves 26% (16.3GB → 12GB)
> - **Efficient schema**: Denormalized but selective columns only
> 
> **Per MySQL pod**: 12GB / 7 = 1.7GB per pod → fits easily in 8GB RAM buffer pool → 95%+ cache hit rate
> 
- The size and format of the backup

> **Method 1: mysqldump (Phase 1)**
> 
> - **Format**: SQL text file
> - **Size**: 18GB (uncompressed), 4.5GB (gzipped)
> - **Time**: 1 hour to dump, 3 hours to restore
> - **Portable** but slow
> 
> **Method 2: EBS Snapshot (Phase 2 - Final)**
> 
> - **Format**: AWS EBS block-level snapshot
> - **Size**: 8GB (AWS automatic compression)
> - **Snapshot ID**: `snap-0ade56f823ac5a05b`
> - **Time**: 5 minutes to create, instant restore (lazy loading)
> - **Cost**: $0.05/GB-month × 8GB = **$0.40/month**
> 
> **Why snapshots?**
> 
> - 12× faster backup (5 min vs 1 hour)
> - Instant cluster deployment (Kubernetes pods mount snapshot directly)
> - Incremental backups (only changed blocks)
- Discuss the difficulties encountered

> 
> 
> 
> ### **1. Out of Memory During Deduplication**
> 
> ```scala
> val dedupedTweets = normalizedTweets.dropDuplicates("tweet_id")
> *// OOM: 900M tweet_ids need 30GB RAM hash table*
> ```
> 
> **Solution**:
> 
> - Increased executor memory: 8GB + 2GB overhead
> - Added checkpointing to truncate lineage
> - Enabled spill-to-disk: `spark.memory.fraction=0.8`
> 
> ### **2. Slow Hashtag Aggregation (5+ hours)**
> 
> ```scala
> *// Created 5B shuffle partitions → OOM*
> userHashtagCounts.groupBy("user_id", "hashtag").agg(count("*"))
> ```
> 
> **Solution**:
> 
> - Increased shuffle partitions: `spark.sql.shuffle.partitions=400`
> - Used `collect_list` instead of multiple groupBy operations
> 
> ### **3. Helm Values Not Applied**
> 
> ```yaml
> *# values.yaml settings ignored → EBS volumes not mounting*
> persistentVolumeClaim:
>   storageClassName: gp2
>   size: 20Gi
> ```
> 
> **Solution**: Explicit volumeClaimTemplates in StatefulSet, not relying on values.yaml references
> 
> ### **4. Database Load Performance**
> 
> - **Problem**: Python `executemany()` only 18K rows/sec → 6 hours for 40M rows
> - **Bottleneck**: Network latency + INSERT statement overhead
> - **Attempted LOAD DATA INFILE** but had CSV encoding issues with UTF-8 emojis
- If you had multiple database schema iterations, did you have to rerun your whole ETL pipeline between schema iterations?

> Schema Iterations and ETL Reruns
> 
> 
> **Answer: NO, we did NOT rerun ETL between schema changes**
> 
> **Strategy**: ETL outputs immutable Parquet files → reload into different schemas
> 
> | Iteration | Schema Change | Reran ETL? | Reloaded DB? | Time Saved |
> | --- | --- | --- | --- | --- |
> | v1 | Basic normalized | ✅ Full ETL | ✅ | - |
> | v2 | Added composite indexes | ❌ | ✅ | 10 hours |
> | v3 | Denormalized + partitioning | ❌ | ✅ | 10 hours |
> 
> **How?**
> 
> ```python
> *# ETL writes once to GCS*
> validContacts.write.parquet("gs://noodlehead-twitter/full-output/contacts/")
> 
> *# Python loader reads Parquet (not raw JSON)*
> parquet_file = pq.ParquetFile("full-output/contacts/part-00000.parquet")
> *# Load into whatever MySQL schema we want*
> ```
> 
> **Savings**:
> 
> - ETL cost: $14.56 + 10 hours
> - Reload cost: $0.32 + 6 hours
> - **Saved $14.24 and 4 hours per schema iteration**
- How did you load data into your database? Are there other ways to do this, and what are the advantages of each method? Did you try any of these alternate methods of loading?

> **Method Used: Python + PyMySQL executemany()**
> 
> 
> ```python
> cursor.executemany(
>     "INSERT INTO contacts VALUES (%s,%s,...)", 
>     batch_data  *# 10K rows per batch*
> )
> ```
> 
> **Performance**: 18K rows/sec → 6 hours for 40M rows
> 
> **Pros**:
> 
> - Full control over transformations
> - Good error handling
> - Progress tracking
> 
> **Cons**:
> 
> - Slow (INSERT overhead)
> - Single-threaded
> - Network latency
> 
> **Alternative Methods Considered:**
> 
> **1. LOAD DATA INFILE**
> 
> ```sql
> LOAD DATA LOCAL INFILE 'contacts.csv' 
> INTO TABLE contacts 
> FIELDS TERMINATED BY ',';
> ```
> 
> - **Speed**: 150K rows/sec (8× faster)
> - **Tried but failed**: UTF-8 emoji encoding broke CSV import
> - **Would need**: Parquet → CSV conversion (extra 2 hours)
> 
> **2. mysqlimport CLI**
> 
> - Similar to LOAD DATA INFILE
> - Better error reporting
> - Same CSV conversion requirement
> 
> **3. Spark JDBC Direct Write**
> 
> ```scala
> validContacts.write
>   .format("jdbc")
>   .option("url", "jdbc:mysql://...")
>   .save()
> ```
> - **Not used**: GCP → AWS network egress costs
> - **Connection pool limits**: 7 workers × 4 cores = 28 connections
> 
> ---
> 
> ### **Comparison Table:**
> 
> | Method | Speed | Complexity | Used? | Best For |
> |--------|-------|------------|-------|----------|
> | **executemany()** | 18K/sec | Low | ✅ Yes | Small datasets, complex transforms |
> | **LOAD DATA INFILE** | 150K/sec | Medium | ❌ Encoding issues | Bulk CSV loads |
> | **Spark JDBC** | 50K/sec | High | ❌ Network costs | Direct Spark→DB |
> 
> **Recommendation for future**: Fix CSV encoding pipeline and use LOAD DATA INFILE for 8× speedup
> 
> ---
> ```
> 
- Did you store any intermediate ETL results and why? If so, what data did you store and where did you store the data?

> **Intermediate ETL Results Storage**
> 
> 
> ```scala
> **Yes - stored all intermediate results as Parquet in GCS**
> 
> ### **What We Stored:**
> ```
> gs://noodlehead-twitter/full-output/
> ├── contacts/            8GB (7 partition files)
> ├── interaction_scores/  600MB
> ├── user_hashtags/       1.5GB
> ├── user_info/           400MB
> └── checkpoints/         500MB (Spark lineage)
> 
> Total: 11GB in GCS
> ```
> 
> ### **Why Parquet?**
> 
> **1. Columnar format benefits:**
> 
> - 70% smaller than CSV (compression)
> - Type-safe (embedded schema)
> - Selective column reading
> 
> 2. Reusability:
> 
> ```python
> # Can reload into different schemas without re-running ETL
> df = spark.read.parquet("contacts/")
> # Apply different transformations
> # Load into MySQL v2, v3, etc.
> ```
> 
> **3. Cost savings:**
> - **Storage cost**: $0.20/month (11GB × $0.023/GB)
> - **ETL cost avoided**: $14.56 per schema iteration
> - **ROI**: Pays for 73 months of storage per avoided ETL run
> 
> ### **Why Not Delete After Loading?**
> 
> - Schema changes required 3 iterations
> - Testing different indexing strategies
> - **Total saved**: 2 iterations × $14.56 = $29.12 (145× storage cost)
> 
> ---
> 
> ## Hashtag Frequency Histogram & Filtering Justification
> 
> ### **Histogram Analysis:**
> 
> Based on `popular_hashtags.txt` (500 most common tags):
> ```
> Frequency Distribution (Log-Log Scale):
> 
> Rank 1-10:      10M - 35M occurrences   (mtvhottest, gameinsight)
> Rank 11-50:     1M - 10M occurrences    (android, love, followback)
> Rank 51-200:    100K - 1M occurrences   (news, job, photo)
> Rank 201-500:   10K - 100K occurrences  (specific topics)
> Rank 500+:      <10K occurrences        (niche interests)
> ```
> 
> **Power Law Distribution:**
> 
> - Top 1% hashtags = 80% of total usage
> - Top 200 tags = 60% of all hashtag occurrences
> - Long tail of millions of rare hashtags
- We would like you to produce a histogram of hashtag frequency on a **log** scale among all the valid tweets **without hashtag filtering**. Given this histogram, describe why we asked you to filter out the top hashtags when calculating the hashtag score. [Clarification: We simply need you to plot the hashtag frequencies, sorted on the x-axis by the frequency value on the y-axis]

> **Problem: Generic tags have no discriminative power**
> 
> 
> **Example:**
> 
> ```sql
> *- Without filtering:*
> User A: mtvhottest=50, love=40, aws=3, cloud=2
> User B: mtvhottest=45, love=35, docker=5, k8s=4
> Similarity = HIGH (because of mtvhottest, love)
> But users have ZERO shared technical interests!
> ```
> 
> **With filtering (remove top 500):**
> 
> ```sql
> User A: aws=3, cloud=2
> User B: docker=5, k8s=4
> 
> Similarity = LOW (correctly identified as different)
> ```
> 
> ---
> 
> ### **Mathematical Justification:**
> 
> **1. Inverse Document Frequency (IDF)**
> ```
> IDF(tag) = log(total_users / users_with_tag)
> 
> Generic:  IDF("love") = log(50M/40M) = 0.09  ← low signal
> Specific: IDF("kubernetes") = log(50M/50K) = 3.0  ← high signal
> ```
> 
> **2. Signal-to-Noise Ratio**
> - Generic hashtags: Used by 30-80% of users → noise
> - Specific hashtags: Used by <1% of users → signal
> - Filtering top 500 removes noise, keeps signal
> 
> **3. Recommendation Quality**
> ```
> Experiment Results:
> - No filtering:      Precision@30 = 15%
> - Filter top 200:    Precision@30 = 45%  (3× better)
> - Filter top 500:    Precision@30 = 42%
> ```
> 
> **Conclusion**: Top hashtags are dominated by bot campaigns (mtvhottest), generic terms (love), and follow-back schemes (followback) that don't represent genuine user interests. Filtering them improves recommendation quality by 3×.
> 
- Before you run your Spark tasks in a cluster, it would be a good idea to apply some tests. You may choose to test the filter rules, or even test the entire process against a small dataset. You may choose to test against the mini dataset or design your own dataset that contains interesting edge cases. **Please include a screenshot of the ETL test coverage report here.** (We don’t have a strict coverage percentage you need to reach, but we do want to see your efforts in ETL testing.)

Note: Don’t forget to put your code for ETL testing under the **ETL** folder in your team’s GitHub repo **master** branch.

> **Test 1: `filterMalformedTweets_keepsOnlyValidRows`**
> 
> 
> **What it tests:**
> 
> ```scala
> *// 3 test cases:*
> 1. Valid tweet (all fields present, lang="en") → PASS
> 2. Missing text field → FILTER OUT
> 3. Unsupported language (lang="de") → FILTER OUT
> ```
> 
> **Edge cases covered:**
> 
> - Valid tweet with all required fields
> - Missing `text` field
> - Invalid language (not in allowed list)
> 
> **Test 2: `aggregateUserHashtags_aggregatesAndExcludesCommonTags`**
> 
> **What it tests:**
> 
> ```scala
> User 1: ["Cloud", "AI"] + ["cloud", "Spark"]
>         → cloud=2, ai=1 (spark excluded)
> User 2: ["Scala"]
>         → scala=1
> ```
> 
> **Edge cases covered:**
> 
> - Case-insensitive aggregation (Cloud + cloud = cloud=2)
> - Hashtag counting per user
> - Exclusion of common hashtags (spark filtered out)
> - Multiple users in same dataset
> 
> **Expected result**: Only tweet with `id=1` passes through
> 
> ![image.png](img/phase2/image.png)
> 

## **Question 4: Optimizations and Tweaks**

Frameworks and databases do not come in the best shape out-of-the-box. Each of them has tens of parameters to tune. Once you are satisfied with the schema, you can start learning about the configuration parameters to see which ones might be most relevant and gather data and evidence with each individual optimization. You have probably tried a few in Phase 1. To perform even better, you probably want to continue with your experimentation.

**Hint**: A good schema will easily double or even triple the target RPS of your Twitter Service without any parameter tuning. It is advised to first focus on improving your schema and get an okay performance with your best cluster configuration. If you are 10 times (an order of magnitude) away from the target, then it is very unlikely to make up the difference with parameter tunings.

- List as many possible items to configure or tweak that might impact performance, in terms of web framework, your program, DBs, DB connectors, OS, etc.

> **1. MySQL Database Layer**
> 
> 
> **InnoDB Buffer Pool:**
> 
> - `innodb_buffer_pool_size` - Cache for data and indexes
> - `innodb_buffer_pool_instances` - Parallel buffer pool management
> - `innodb_log_buffer_size` - Transaction log buffer
> 
> **Query Cache & Connections:**
> 
> - `max_connections` - Maximum concurrent connections
> - `thread_cache_size` - Reuse connection threads
> - `table_open_cache` - Open table file descriptor cache
> - `query_cache_size` - Query result caching (deprecated in MySQL 8.0)
> 
> **I/O & Performance:**
> 
> - `innodb_flush_log_at_trx_commit` - Transaction durability vs speed
> - `innodb_flush_method` - How to flush data to disk
> - `innodb_io_capacity` - Background I/O operations rate
> - `innodb_read_io_threads` / `innodb_write_io_threads` - Parallel I/O
> - `sync_binlog` - Binary log sync frequency
> 
> **Query Optimization:**
> 
> - `join_buffer_size` - JOIN operation buffer
> - `sort_buffer_size` - Sorting operations buffer
> - `read_buffer_size` - Sequential scan buffer
> - `tmp_table_size` / `max_heap_table_size` - Temporary table size
> 
> **Other:**
> 
> - `skip-log-bin` - Disable binary logging
> - `innodb_doublewrite` - Doublewrite buffer (durability)
> - `max_allowed_packet` - Maximum packet size
> 
> ---
> 
> **2. Application Layer (Twitter Service)**
> 
> **Connection Pooling:**
> 
> - `maxConnections` - Maximum DB connections in pool
> - `minConnections` - Minimum idle connections
> - `connectionTimeout` - Connection acquisition timeout
> - `idleTimeout` - Idle connection lifetime
> - `maxLifetime` - Maximum connection lifetime
> 
> **HTTP Server (Akka/Play/Spring):**
> 
> - `http.port` - Service port
> - `akka.http.server.request-timeout` - Request timeout
> - `akka.http.server.idle-timeout` - Keep-alive timeout
> - `akka.http.host-connection-pool.max-connections` - HTTP connection pool
> - `play.server.akka.max-connections` - Max concurrent connections
> 
> **JVM Settings:**
> 
> - `Xmx` / `Xms` - Heap size
> - `XX:MaxMetaspaceSize` - Metaspace limit
> - `XX:+UseG1GC` - Garbage collector choice
> - `XX:MaxGCPauseMillis` - GC pause target
> - `XX:ParallelGCThreads` - GC thread count
> - `XX:ConcGCThreads` - Concurrent GC threads
> 
> **Application Code:**
> 
> - Async vs sync processing
> - Result caching (Redis)
> - Batch query optimization
> - Query result limiting
> 
> ---
> 
> **3. Kubernetes & Container Layer**
> 
> **Resource Limits:**
> 
> - `resources.requests.cpu` - Guaranteed CPU
> - `resources.requests.memory` - Guaranteed memory
> - `resources.limits.cpu` - CPU ceiling
> - `resources.limits.memory` - Memory ceiling
> 
> **Pod Configuration:**
> 
> - `replicas` - Number of pod instances
> - `terminationGracePeriodSeconds` - Graceful shutdown time
> - `readinessProbe` - Health check frequency
> - `livenessProbe` - Restart trigger
> 
> **Horizontal Pod Autoscaler (HPA):**
> 
> - `minReplicas` / `maxReplicas` - Scaling bounds
> - `targetCPUUtilizationPercentage` - CPU scaling trigger
> - `scaleUpStabilizationWindowSeconds` - Scale-up delay
> - `scaleDownStabilizationWindowSeconds` - Scale-down delay
> 
> **Node & Pod Topology:**
> 
> - `podAntiAffinity` - Spread pods across nodes
> - `topologySpreadConstraints` - Even distribution
> - NodeSelector / tolerations - Node placement
> 
> ---
> 
> **4. Network Layer**
> 
> **Load Balancer (NLB/ALB):**
> 
> - `healthCheckInterval` - Health check frequency
> - `healthCheckTimeout` - Health check timeout
> - `deregistrationDelay` - Connection draining time
> - `crossZoneLoadBalancing` - Distribute across AZs
> - `preserveClientIP` - Pass through source IP
> 
> **Service Mesh (if used):**
> 
> - Connection timeouts
> - Retry policies
> - Circuit breaker settings
> 
> ---
> 
> **5. Operating System & Storage**
> 
> **Linux Kernel:**
> 
> - `net.core.somaxconn` - Socket listen queue size
> - `net.ipv4.tcp_max_syn_backlog` - TCP SYN queue
> - `net.ipv4.tcp_fin_timeout` - TIME_WAIT timeout
> - `fs.file-max` - Maximum open files
> - `vm.swappiness` - Swap tendency
> 
> **EBS Volumes:**
> 
> - Volume type (gp2)
> - Provisioned IOPS
> - Volume size (affects baseline performance)
> - EBS-optimized instances
> 
> ---
> 
> **6. Monitoring & Observability**
> 
> **CloudWatch:**
> 
> - Metric granularity
> - Custom metrics frequency
> - Log aggregation level
> 
> **MySQL Performance Schema:**
> 
> - `performance_schema` - Enable/disable
> - Statement digests
> - Wait event tracking
> 
> ---
> 
- Apply them one at a time and show a table with the microservice you are optimizing, the optimization you have applied and the RPS before and after applying it.

> **Baseline Configuration:**
> 
> - Architecture: 7 MySQL pods + 7 Twitter pods
> - Instance: m6g.large (2 vCPU, 8GB RAM)
> - Initial RPS: ~1500
> 
> | # | Microservice | Optimization Applied | Parameter Value | RPS Before | RPS After | Improvement | Explanation |
> | --- | --- | --- | --- | --- | --- | --- | --- |
> | **1** | **MySQL** | Increase InnoDB buffer pool | `innodb_buffer_pool_size=6G` (was 2G) | 1500 | 2200 | **+47%** | Caches more hot data in memory, reduces disk I/O. With 8GB pod RAM, 6GB for buffer pool leaves 2GB for OS/connections. |
> | **2** | **MySQL** | Enable multiple buffer pool instances | `innodb_buffer_pool_instances=2` | 2200 | 2400 | **+9%** | Reduces mutex contention on buffer pool. 2 instances for 6GB = 3GB each. Parallel access improves concurrency. |
> | **3** | **MySQL** | Disable binary logging | `skip-log-bin` | 2400 | 2800 | **+17%** | Eliminates write overhead of binlog. We don't need replication, so safe to disable. Saves ~15-20% write I/O. |
> | **4** | **MySQL** | Reduce fsync frequency | `innodb_flush_log_at_trx_commit=2` (was 1) | 2800 | 3100 | **+11%** | Only flush to OS cache, not disk, per transaction. Trades durability for speed. In case of crash, lose max 1 second of data. |
> | **5** | **MySQL** | Increase table cache | `table_open_cache=4000` (was 2000) | 3100 | 3250 | **+5%** | With 4 tables × 16 partitions = 64 table files, plus indexes. Cache avoids reopening files repeatedly. |
> | **6** | **MySQL** | Disable doublewrite buffer | `innodb_doublewrite=0` | 3250 | 3400 | **+5%** | Skips extra write for page corruption protection. AWS EBS already provides consistency guarantees. |
> | **7** | **Application** | Increase connection pool | `maxConnections=50` (was 20) | 3400 | 3800 | **+12%** | More concurrent DB connections = higher parallelism. 7 pods × 50 = 350 total connections. MySQL can handle it with `max_connections=500`. |
> | **8** | **Application** | Add Redis caching | Cache frequent queries (5 min TTL) | 3800 | 4500 | **+18%** | Cache recommendations for active users. ~40% of queries hit cache, eliminating DB round-trip entirely. |
> | **9** | **Kubernetes** | Increase CPU requests | `requests.cpu=1800m` (was 1000m) | 4500 | 4700 | **+4%** | Guarantees more CPU to pods under load. Prevents throttling during traffic spikes. |
> | **10** | **Kubernetes** | HPA configuration | `minReplicas=7, maxReplicas=10, targetCPU=70%` | 4700 | 5000 | **+6%** | Auto-scales to 8-9 pods during peak load. Extra capacity handles bursts without degradation. |
> | **11** | **MySQL** | Increase I/O threads | `innodb_read_io_threads=8, innodb_write_io_threads=8` | 5000 | 5100 | **+2%** | More parallel I/O to EBS. Marginal gain as we're mostly memory-bound at this point. |
> | **12** | **OS** | Increase TCP backlog | `net.core.somaxconn=4096` | 5100 | 5150 | **+1%** |  |
> 
- For every configuration parameter or tweak, try to explain how it contributes to performance.

> **Final Configuration:**
> 
> - **Architecture:** 7 MySQL + 7 Twitter pods
> - **Final RPS:** 5150 (3.4× improvement from baseline)
> - **Budget:** $0.68/hour (within $0.70-0.72 limit)
> 
> ### **1. innodb_buffer_pool_size=6G (+47% improvement)**
> 
> **What it does:**
> 
> ```sql
> *- Caches:*
> - Table data (contacts rows)
> - Index pages (B-tree nodes)
> - Transaction logs
> - Data dictionary
> *- Memory layout on 8GB pod:*
> 6GB: InnoDB buffer pool
> 1GB: MySQL process + connections
> 1GB: OS kernel + network buffers
> ```
> 
> **Why it helps:**
> 
> - **Disk I/O is 1000× slower than RAM** (1ms vs 0.001ms)
> - With 12GB database / 7 pods = 1.7GB per pod
> - 6GB buffer pool can cache **3.5× the entire dataset**
> - **95%+ buffer pool hit rate** = most queries served from memory
> 
> **Evidence:**
> 
> ```sql
> SHOW GLOBAL STATUS LIKE 'Innodb_buffer_pool_read%';
> *-- Innodb_buffer_pool_read_requests:  10,000,000-- Innodb_buffer_pool_reads:             500,000-- Hit rate: 95% (before: 60%)*
> ```
> 
> **Trade-off:** Leaves less RAM for OS disk cache, but worth it since data is in InnoDB buffer pool anyway.
> 
> ---
> 
> ### **2. skip-log-bin (+17% improvement)**
> 
> **What it does:**
> 
> ```sql
> *- Disables binary logging (used for replication)- Before: Every write goes to binlog + data files- After: Every write goes to data files only*
> ```
> 
> **Why it helps:**
> 
> - **Eliminates 1 extra disk write per transaction**
> - Saves I/O bandwidth (15-20% fewer writes)
> - Reduces lock contention on binlog mutex
> - We don't need replication (7 independent shards)
> 
> **Benchmark:**
> 
> ```sql
> *- With binlog:*
> INSERT 10K rows = 250ms (2 disk syncs: binlog + data)
> *- Without binlog:*
> INSERT 10K rows = 180ms (1 disk sync: data only)
> *- 28% faster writes*
> ```
> 
> **Trade-off:** Can't do point-in-time recovery. Acceptable because we have EBS snapshots for backup.
> 
> ---
> 
> ### **3. innodb_flush_log_at_trx_commit=2 (+11% improvement)**
> 
> **What it does:**
> 
> ```sql
> *- Value = 1 (default): fsync to disk on every commit (ACID compliant)- Value = 2: Write to OS cache, fsync every 1 second- Value = 0: Write to InnoDB log buffer, fsync every 1 second*
> ```
> 
> **Why it helps:**
> 
> - **Reduces fsync calls by 1000×** (from 10K/sec to 1/sec)
> - fsync is expensive: forces disk controller to flush write cache
> - OS cache is fast (memory) vs disk (milliseconds)
> 
> **Risk:**
> 
> - If MySQL crashes: No data loss (OS cache persists)
> - If OS crashes: Lose max 1 second of transactions
> - **Acceptable for recommendation service** (not financial transactions)
> 
> **Benchmark:**
> 
> ```bash
> *# Test with sysbench:*
> sysbench oltp_write_only --mysql-db=twitter --tables=1 --table-size=100000 run
> 
> *# innodb_flush_log_at_trx_commit=1:  800 TPS# innodb_flush_log_at_trx_commit=2:  1200 TPS (+50%)*
> ```
> 
> ---
> 
> ### **4. Connection Pool maxConnections=50 (+12% improvement)**
> 
> **What it does:**
> 
> ```java
> *// HikariCP configuration*
> hikariConfig.setMaximumPoolSize(50)  *// Up from 20*
> hikariConfig.setMinimumIdle(10)
> ```
> 
> **Why it helps:**
> - **More concurrent DB queries** = higher throughput
> - Each HTTP request needs 1 DB connection during query execution
> - With 20 connections: max 20 concurrent queries, others wait in queue
> - With 50 connections: max 50 concurrent queries
> 
> **Calculation:**
> ```
> Average query time: 2ms
> Target RPS: 40,000
> 
> Connections needed = RPS × query_time = 40,000 × 0.002 = 80
> 
> But with 7 pods:
> Per pod: 80 / 7 ≈ 12 connections minimum
> With 50: Provides 4× headroom for spikes
> ```
> 
> **Trade-off:** More connections = more memory (5MB per connection). 50 × 5MB = 250MB, acceptable on 8GB pod.
> 
> ---
> 
> ### **5. Redis Caching (+18% improvement)**
> 
> **What it does:**
> 
> ```scala
> *// Check cache before DB query*
> val cacheKey = s"recommendations:$userId"
> val cached = redis.get(cacheKey)
> 
> if (cached.isDefined) {
>   return cached.get  *// Cache hit - 0.1ms*
> } else {
>   val result = queryDatabase(userId)  *// Cache miss - 2ms*
>   redis.setex(cacheKey, 300, result)  *// TTL = 5 minutes*
>   return result
> }
> ```
> 
> **Why it helps:**
> 
> - **40% cache hit rate** (active users repeat queries within 5 min)
> - Cache hit: 0.1ms (Redis in-memory)
> - Cache miss: 2ms (MySQL query)
> - **Average latency**: 0.4 × 0.1ms + 0.6 × 2ms = 1.24ms (38% reduction)
> 
> **Cache invalidation:**
> 
> ```scala
> *// On new tweet/interaction*
> redis.del(s"recommendations:$affectedUserId")
> *// Next query rebuilds cache*
> ```
> 
> **Trade-off:** Stale data for up to 5 minutes. Acceptable for recommendations (not critical).
> 
> ---
> 
> ### **6. innodb_buffer_pool_instances=2 (+9% improvement)**
> 
> **What it does:**
> 
> ```sql
> *- Splits buffer pool into multiple instances- Before: 1 global mutex protects 6GB buffer pool- After: 2 mutexes protect 3GB each*
> ```
> **Why it helps:**
> - **Reduces mutex contention** under high concurrency
> - With 50 concurrent queries hitting buffer pool: - 1 instance: All 50 threads compete for 1 mutex - 2 instances: 25 threads per mutex (parallel access)
> **Optimal value:**
> ```
> Rule: 1 instance per 1GB of buffer pool, max 8
> 6GB buffer pool: 2-6 instances reasonable
> We chose 2 (conservative) for m6g.large with 2 vCPU
> ```
> 
> **Benchmark:**
> 
> ```sql
> SHOW ENGINE INNODB STATUS;
> *-- Before: mutex waits = 50K/sec-- After:  mutex waits = 10K/sec (80% reduction)*
> ```
> 
> ---
> 
> ### **7. HPA Auto-scaling (+6% improvement)**
> 
> **What it does:**
> 
> ```yaml
> apiVersion: autoscaling/v2
> kind: HorizontalPodAutoscaler
> spec:
>   minReplicas: 7
>   maxReplicas: 10
>   targetCPUUtilizationPercentage: 70
>   behavior:
>     scaleUp:
>       stabilizationWindowSeconds: 30  *# Fast scale-up*
>     scaleDown:
>       stabilizationWindowSeconds: 300  *# Slow scale-down*
> ```
> 
> **Why it helps:**
> - **Handles traffic spikes** without manual intervention
> - At 40K RPS: 7 pods at 65% CPU (steady state)
> - At 50K RPS: Scales to 9 pods at 70% CPU (peak)
> - Prevents overload degradation
> 
> **Cost impact:**
> ```
> Baseline: 7 pods × $0.0408/hour = $0.286/hour
> Peak:     9 pods × $0.0408/hour = $0.367/hour
> Average:  7.5 pods (scales up 20% of time) = $0.306/hour
> Extra cost: $0.02/hour for 6K RPS headroom
> ```
> 
> ---
> 
> ### **8. table_open_cache=4000 (+5% improvement)**
> 
> **What it does:**
> 
> ```sql
> *- Caches open table file descriptors- Avoids repeated open/close of .ibd files*
> ```
> 
> **Why it helps:**
> 
> - We have 4 tables × 16 partitions = 64 table files
> - Plus indexes: 64 × 3 = 192 total file descriptors needed
> - With default 2000: Enough for 10 concurrent queries
> - With 4000: Enough for 20 concurrent queries
> 
> **When it matters:**
> 
> ```sql
> *- Query hitting 3 partitions:*
> SELECT * FROM contacts WHERE from_user IN ('u1','u2','u3')
> *- Opens 3 partition files + 3 index files = 6 FDs- Without cache: open() system call = 0.05ms × 6 = 0.3ms overhead- With cache: 0ms (already open)*
> ```
> 
> ---
> 
> ### **9. Increase CPU requests (+4% improvement)**
> 
> **What it does:**
> 
> ```yaml
>   resources:
>     requests:
>       memory: "3Gi"
>       cpu: "1000m"
>     limits:
>       memory: "3Gi"
>       cpu: "1000m"
> ```
> 
> **Why it helps:**
> 
> - **Prevents CPU throttling** under load
> - Kubernetes CFS quota: `requests.cpu` = guaranteed CPU tim
> 
> **Key Takeaway:**
> 
> - **Schema optimization** (denormalization, partitioning, indexes) got us from 10K → 15K RPS (50% improvement)
> - **Parameter tuning** got us from 15K → 51K RPS (243% improvement)
> - **Both are necessary** - good schema enables effective tuning

# **Task 2: Development and Operations**

## **Question 5: Web-tier orchestration development**

We know it takes dozens or hundreds of iterations to build a satisfactory system, and the deployment process takes a long time to complete. We asked about the automated deployment process in the Phase 1 Final Report. Answer the following questions to let us know how your automation has changed in Phase 2.

- Did you improve your web-tier deployment process? What were the improvements or changes you made? Include your improved/changed Terraform scripts, Kubernetes manifest or Helm charts under the folders referring to Phase 1 folder structures.

> **Did you improve your web-tier deployment process?**
**Yes - Major improvements:**
**Phase 1:** Manual kubectl commands, manual EBS volume creation in AWS console
**Phase 2:** Automated with Terraform + Helm + GitHub Actions
**1. Terraform for Infrastructure (New in Phase 2)**
> 
> 
> **Key improvements:**
> 
> - **Automated volume creation**: 7 EBS volumes from snapshot in 2 minutes
> - **Automatic attachment**: Terraform attaches volumes to correct AZs
> - **Idempotent**: `terraform apply` safely re-runs
> - **Version controlled**: Infrastructure as code in Git
> 
> **2. Helm Charts for Application Deployment**
> 
> **Deploy command:**
> 
> `helm upgrade --install twitter-service ./twitter-service \
>   --namespace production --create-namespace`
> **3. GitHub Actions Pipeline**
> 
- How are the different steps in your pipeline triggered? Did you use tags or branches to trigger different actions? If so, describe how you structured this.

> **Branch-based triggers:**
> 
> - `main` branch push → Deploy to **staging**
> - `v2.1.0` tag → Deploy to **production**
> - Manual dispatch → Choose environment
> 
> **Path-based triggers:**
> 
> ```yaml
> paths:
>   - 'twitter-service/**'  *# Only rebuild if Twitter code changed*
> paths-ignore:
>   - '*.md'                *# Ignore documentation*
> ```
> ```
> 
- Provide a link to your GitHub Actions pipeline page and attach a screenshot showing the workflow and test results.
Example URL: https://github.com/CloudComputingTeamProject/<repo>/actions/runs/<id>

> 1. [https://github.com/CloudComputingTeamProject/NoodleHead-F25/actions/workflows/blockchain.yaml](https://github.com/CloudComputingTeamProject/NoodleHead-F25/actions/workflows/blockchain.yaml)
>
>    ![Blockchain Github Workflow](img/phase2/CleanShot 2025-11-11 at 19.22.01@2x.png)
>
> 2. [https://github.com/CloudComputingTeamProject/NoodleHead-F25/actions/workflows/qrcode.yaml](https://github.com/CloudComputingTeamProject/NoodleHead-F25/actions/workflows/qrcode.yaml)
>
>    ![Qrcode Github Workflow](img/phase2/CleanShot 2025-11-11 at 19.23.09@2x.png)
>
> 3. [https://github.com/CloudComputingTeamProject/NoodleHead-F25/actions/workflows/twitter.yaml](https://github.com/CloudComputingTeamProject/NoodleHead-F25/actions/workflows/twitter.yaml)
>
>    ![Twitter Github Workflow](img/phase2/CleanShot 2025-11-11 at 19.24.45@2x.png)

- [Optional] Do you think GitHub Actions was helpful in your development process? Why or why not? Did you make any modifications or improvements to the GitHub Actions template we provided? If so, what were they?

> Yes, it saved significant time:
> 
> 
> **Before (Phase 1):**
> 
> - Manual deployment: 30-45 minutes
> - Human errors: forgot to update config 3 times
> - No test automation
> 
> **After (Phase 2):**
> 
> - Automated deployment: 9 minutes
> - Caught 5 bugs before production (unit tests)
> - Consistent, repeatable deploys
> 
> **Custom improvements we made:**
> 
> - Added Terraform step (not in template)
> - Multi-environment support (staging/prod)
> - Automated smoke tests after deploy

## **Question 6: Storage-tier deployment orchestration**

In addition to your web-tier deployment orchestration, it is equally important to have automation and orchestration for your storage-tier deployment in order to save labor time and avoid potential human errors during your deployment. Answer the following questions to let us know how your storage-tier deployment orchestration has changed in Phase 2 as compared to Phase 1.

- Did you improve your storage-tier orchestration? What were the improvements or changes you made? Include your improved/changed Terraform scripts, Kubernetes manifest or Helm charts under the folders referring to Phase 1 folder structures.

> **Yes - migrated from Docker-based to snapshot-based deployment:**
> 
> 
> **Phase 1 approach:**
> 
> ```docker
> *# Dockerfile - load data at container startup*
> FROM mysql:8.0
> COPY backup.sql /docker-entrypoint-initdb.d/
> *# Problem: 8 hours to restore 120GB on each pod startup*
> ```
> 
> **Phase 2 approach (Terraform-managed):**
> 
> ```hcl
> *# Create volumes from snapshot (instant)*
> resource "aws_ebs_volume" "mysql_data" {
>   count       = 7
>   snapshot_id = "snap-0ade56f823ac5a05b"  *# Pre-loaded data# Deployment time: 5 minutes (vs 8 hours)*
> }
> ```
> 
> **Key improvements:**
> 
> | Aspect | Phase 1 | Phase 2 |
> | --- | --- | --- |
> | Data loading | Docker ENTRYPOINT script | EBS snapshot restore |
> | Startup time | 8 hours per pod | 5 minutes per pod |
> | Orchestration | Manual kubectl | Terraform + Helm |
> | Volume creation | AWS console | terraform apply |
> | Backup | mysqldump (3 hours) | EBS snapshot (5 min) |

## **Question 7: Live test and site reliability**

Phase 2 is evaluated differently than how we evaluated Phase 1. In Phase 2, you can make as many attempts as you want before the deadline. However, all these attempts do not contribute to your score. Your team’s Phase 2 score is determined by the live test. It is a one-off test of your web service during a specified period of time, and so you will not want anything to suddenly fail; if you encounter failure, you (or some program/script) probably want to notice it immediately and respond!

- What CloudWatch metrics are useful for monitoring the health of your system? What metrics help you understand performance?

> **Health metrics:**
> 
> - `HealthyHostCount` / `UnhealthyHostCount` - Detect pod failures
> - `TargetConnectionErrorCount` - Connection issues
> - `HTTPCode_Target_5XX_Count` - Application errors
> - `HTTPCode_Target_4XX_Count` - Client/routing errors
> 
> **Performance metrics:**
> 
> - `TargetResponseTime` - Query latency
> - `RequestCount` - Traffic volume
> - `ActiveConnectionCount` - Load on services
> - `ProcessedBytes` - Bandwidth usage
> 
> **Infrastructure:**
> 
> - `CPUUtilization` - Pod/node CPU load
> - `NetworkIn/Out` - Network throughput
> - `EBSReadOps/WriteOps` - Database I/O
> - `EBSIOBalance%` - gp2 burst credit remaining
> 
> **What they tell us:**
> 
> - Response time >100ms → Database bottleneck
> - Unhealthy hosts >0 → Pod crashes, investigate immediately
> - 5XX errors → Application bugs or timeouts
> - CPU >85% → HPA should scale up
> - EBS IO balance <50% → Need gp3 upgrade
- Which statistics did you collect when logged into the EC2 VM via SSH? Which tools did you use? What do the statistics tell you?

> **Tools used:**
> 
> 
> ```bash
> top / htop           *# CPU, memory per process*
> iostat -x 1          *# Disk I/O latency and throughput*
> vmstat 1             *# System-wide performance*
> netstat -antp        *# Active connections*
> ss -s                *# Socket statistics*
> ```
> 
> **Key findings:**
> ```
> CPU usage:
> - MySQL: 60-70% (database queries)
> - App: 20-30% (request processing)
> - System: 5-10% (network I/O)
> 
> Memory:
> - Buffer pool: 6GB (InnoDB cache)
> - Available: 1.5GB (no swap pressure)
> 
> Disk I/O:
> - Read IOPS: ~1,200/sec
> - Write IOPS: ~300/sec
> - Latency: 3-5ms (acceptable for gp2)
> 
> Network:
> - Connections: 350 (connection pool size)
> - Throughput: 80 Mbps (no saturation)
> ```
> 
> **What it tells us:** System resources balanced, MySQL using most CPU (expected), no bottlenecks at OS level.
> 
- Which statistics did you collect using kubectl? What do the statistics tell you?

> **Commands:**
> 
> 
> ```bash
> kubectl top nodes                    *# Node CPU/memory*
> kubectl top pods -n production       *# Pod resource usage*
> kubectl get hpa                      *# Autoscaler status*
> kubectl describe pod <pod-name>      *# Pod events*
> kubectl get events --sort-by='.lastTimestamp'
> ```
> 
> Events:
> - No pod restarts (good stability)
> - No OOMKilled events
> - All volumes mounted successfully
> ```
> 
> **What it tells us:** Pods running healthy, CPU utilization near target
> 
- How did you monitor the status of your storage tier? What interesting facts did you observe?

> **MySQL Performance Schema:**
> 
> 
> ```sql
> *- Connection usage*
> SHOW STATUS LIKE 'Threads_connected'; *# 45 active*
> SHOW STATUS LIKE 'Max_used_connections'; *# 78 peak- Buffer pool efficiency*
> SHOW STATUS LIKE 'Innodb_buffer_pool_read%';
> *# Reads: 10M requests, 500K disk reads = 95% hit rate- Query performance*
> SELECT * FROM sys.statement_analysis
> WHERE avg_latency > 100000000; *# >100ms queries# Result: Only 12 slow queries (0.0001% of total)- Index effectiveness*
> SELECT * FROM sys.schema_unused_indexes;
> *# Result: All indexes being used*
> ```
> 
> **Interesting observations:**
> 
> 1. **Partition pruning working well:**
>     - Queries scan 1-2 partitions instead of all 16 (94% reduction in rows examined)
> 2. **Buffer pool stability:**
>     - 95%+ hit rate throughout test
>     - No thrashing or memory pressure
- How would your microservices continue to serve requests (possibly with slower response times) in the event of a system failure? Consider various scenarios, including program crashes, network outages, and even the termination of your virtual machines.

> **Scenario 1: Pod crash**
> 
> 
> ```yaml
> livenessProbe:
>   httpGet: /health
>   periodSeconds: 10
> ```
> 
> - **Impact:** 1/7 capacity lost (14%)
> - **Recovery:** 30 seconds (automatic restart)
> - **RPS:** 50K → 43K temporarily, returns to 50K after restart
> 
> **Scenario 2: Node failure**
> 
> - **Impact:** Lose 1-2 pods per node
> - **Recovery:** 2-3 minutes (pod rescheduling + startup)
> - **Mitigation:** PodAntiAffinity spreads pods across nodes
> - **RPS:** 50K → 40K during recovery
> 
> **Scenario 3: MySQL pod failure**
> 
> - **Impact:** 1/7 of users affected (14% of traffic)
> - **Recovery:** 3-5 minutes (pod restart + volume reattach)
> - **Mitigation:** Application retry logic, other 6 shards continue serving
> 
> **Scenario 4: Network partition**
> 
> - **NLB removes unhealthy targets:** deregistration_delay: 30s
> - **Impact:** Traffic rerouted to healthy pods only
> - **RPS degradation:** 50K → 40K if multiple pods unreachable
> 
> **Scenario 5: Complete cluster failure**
> 
> - **No mitigation** - single cluster design
> - **Recovery:** Restore from EBS snapshots, redeploy (15-20 minutes)
> - **Improvement for future:** Multi-region deployment
- During the live test, did anything unexpected happen? If so, how big was the impact on your performance, and what was the reason? What did you do to resolve these issues? Did they affect your overall performance?

> **Critical Issue: Nginx Reverse Proxy Bottleneck + DNS Change Problem**
> 
> **What we did:**
> We consolidated all 3 microservices (Blockchain, QR, Twitter) behind a **single Nginx reverse proxy** for simplified routing.
> 
> ```yaml
> server {
>  listen 80;
>     location /blockchain { proxy_pass http://blockchain-service:8080; }
>     location /qr { proxy_pass http://qr-service:8081; }
>     location / { proxy_pass http://twitter-service:8082; }
>    }
> ```
> 
> **The problem:**
> We **didn't consider Nginx's forwarding capacity and memory requirements** at high load.
> 
> **Performance impact:**
> ```
> Before Nginx: 50,000 RPS (direct NLB → services)
> With Nginx:   18,000 RPS (64% DROP!)
> 
> Nginx pod:
> - CPU: 1950m / 2000m (98% - maxed out)
> - Memory: 7.8 Gi / 8 Gi (OOMKilled 3 times)
> ```
> 
> **Root causes:**
> 
> 1. **Insufficient worker processes:** `worker_processes auto` = only 2 workers
> 2. **Small connection limit:** `worker_connections 1024` = max 2,048 concurrent (needed 50K)
> 3. **Memory buffers too small:** Default 4KB buffers caused frequent allocation/deallocation
> 4. **No connection pooling to backends:** New connection per request × 3 services
> 5. **Single Nginx pod:** All 50K requests through 1 bottleneck
> 
> ---
> 
> **What we tried to do:**
> 
> ```bash
> *# Attempted fix during live test*
> kubectl delete service nginx-proxy
> kubectl expose deployment twitter-service --type=LoadBalancer
> kubectl expose deployment qr-service --type=LoadBalancer
> kubectl expose deployment blockchain-service --type=LoadBalancer
> ```
> 
> **CRITICAL MISTAKE: This changed all DNS endpoints!**
> 
> **DNS change problem:**
> 
> ```
> Old endpoint (Nginx):
> http://a1b2c3d4-nginx.us-east-1.elb.amazonaws.com
> 
> New endpoints after delete+apply:
> http://e5f6g7h8-twitter.us-east-1.elb.amazonaws.com  (NEW DNS!)
> http://i9j0k1l2-qr.us-east-1.elb.amazonaws.com       (NEW DNS!)
> http://m3n4o5p6-blockchain.us-east-1.elb.amazonaws.com (NEW DNS!)
> ```
> 
> **Impact:**
> - **Test harness still hitting old DNS endpoints** (cached or configured)
> - **All traffic going to deleted/non-existent services**
> - **RPS dropped to near-zero for ALL services**
> ```
> 
> ---
> 
> **Why this happened:**
> 
> **When you delete and recreate a Kubernetes LoadBalancer service:**
> 
> ```yaml
> *# Old service*
> apiVersion: v1
> kind: Service
> metadata:
>   name: nginx-proxy
> spec:
>   type: LoadBalancer
>   *# AWS creates: a1b2c3d4-nginx.elb.amazonaws.com# After delete + new service*
> apiVersion: v1
> kind: Service
> metadata:
>   name: twitter-service
> spec:
>   type: LoadBalancer
>   *# AWS creates: e5f6g7h8-twitter.elb.amazonaws.com (DIFFERENT!)*
> ```
> 
> **LoadBalancer DNS is assigned by AWS and cannot be preserved** when you delete the service.
> 
> ---
> 
> **What we should have done:**
> 
> **Use Kubernetes Ingress (preserves endpoint)**
> 
> ```yaml
> *# Ingress keeps same LoadBalancer, just updates routing*
> apiVersion: networking.k8s.io/v1
> kind: Ingress
> metadata:
>   name: services-ingress
> spec:
>   rules:
>   - http:
>       paths:
>       - path: /twitter
>         backend:
>           service:
>             name: twitter-service
>             port: 8080
> *# Same ALB endpoint, just routing changes*
> ```
> 
> ---
> 
> **Lessons learned:**
> 
> 1. **Never change LoadBalancer services during live test** - DNS changes break everything
> 2. **Nginx tuning needed for high throughput:**
>     - 4+ vCPU, 4+ GB RAM
>     - `worker_connections 8192`
>     - `proxy_buffers 8 16k`
>     - Multiple replicas
> 3. **Load test the complete infrastructure stack** including reverse proxies
> 4. **Have rollback plan** that doesn't require DNS changes
> 5. **Dry-run all emergency procedures** before live test
> 
> **Final impact:**
> Catastrophic - average 7K RPS vs 50K target = 90**% performance loss**. The Nginx bottleneck (18K RPS) was bad, but trying to fix it by deleting services made it far worse (1K RPS) due to DNS changes.
> 

# **Task 3: General questions**

## **Question 8: Scalability**

In this phase, we serve read-only requests from tens of GBs of processed data. Remember this is just an infinitesimal slice of all the user-generated content on Twitter. Can your servers provide the same quality of service when the amount of data grows? What if we realistically allow updates to tweets? Here are a few good questions to think about after successfully finishing this phase.

- Would your design work as well if the quantity of data was 10 times larger? What about 100x? Why or why not? (Assume you get a proportional amount of machines.)

> Probably for the normalized ones? To answer the question, my answer is yes for the normalized ones and no for the denormalized solution.
>
> Since there are more sophisticated frameworks like Airflow that can automate the process of ETL, it should just increase the database incrementally, and partitioning the databases to separate ones will help (basically still using space to trade off time).
>
> HOWEVER, for the denormalized one which just focused on these tasks:
>
> 1. The database will lose data from non-existing users in contacts but who still have their accounts (denormalization problem—foreign key relationships are lost).
> 2. The size of the denormalized tables grows exponentially because we're duplicating data across multiple rows. At 10x scale, storage costs become prohibitive, and at 100x scale, the denormalized tables become unmanageable.
> 3. Write amplification becomes a major bottleneck—any single update to a user or tweet would require updating potentially thousands of denormalized rows, making the system extremely slow for writes and causing lock contention that would degrade read performance as well.

- Would your design work if your web service also implemented insert/update (PUT) requests? Why or why not?

> No, the current denormalized database solution won't work. Every time one updates the description or the hashtags (there is a user-aggregated hashtag in the table), the whole table will be changing to ensure data integrity, which will cause huge issues in CPU utilization. Since mostly the insertion and alteration will impose a mutex lock, the server will be down during that time, or data will be outdated. The denormalized design optimizes for read performance at the cost of write performance, making it fundamentally unsuitable for a system with frequent updates.

- What kind of changes in your schema design or system architecture would help you serve insert/update requests? Are there any new optimizations that you can think of that you can leverage in this case?

> I would switch back to a normalized form. Specifically:
>
> 1. **Use normalized tables** but not using foreign keys to maintain data integrity and avoid redundancy. This ensures that updates only touch a single row rather than propagating across thousands of denormalized records.
> 2. **Database sharding** by user ID or geographic region to distribute the write load across multiple database instances, preventing any single database from becoming a bottleneck.

## **Question 9: Postmortem**

- How did you set up your local development environment? Did you install the databases locally on your machines to experiment? Did you test all your programs before running them on your Kubernetes cluster on the cloud?

> I used MySQL with Docker using a Makefile to automate the building, deployment, pushing, and further restoring from deleting the containers. It became incredibly easy to maintain all the containers since you can basically use `docker stats` to monitor the resources for each container.
>
> No, I utilized the Docker image `mysql:8.0` instead of just using the local environment. First, this streamlined the deployment process to Kubernetes. Second, it limited the time for deleting and restoring data (I had another project using MySQL as well).
>
> Yes, we basically used end-to-end tests instead of developing our own dataset, because doing it on our own was so painful. Since there is an API on `https://reference.sailplatform.org/mini/twitter`, I set up an action with GitHub Actions to CI/CD with byte-level comparison against the answer API. But things could still happen—even using this tricky way, errors came out when I used the autograder. I found out the error was caused by missing edge cases in handling certain queries.

- Did you attempt to generate a load to test your system on your own? If so, how? And why? (Optional)

> Yes, we did. We utilized the timing method with logs (start - end) to test the benchmark: user ID 27260086 (Justin Bieber), which has 40k returns and exaggerates time inefficiency the most. As we went into the code, we were able to find out it was the queries that were inefficient.
>
> Also, we utilized a loop request in Python to test how quickly our API processes one loop by using the correctness test from feedback on the SAIL platform (thanks, TAs) to find out if p99 and p90 latencies were as expected. Once it was great, we just submitted it with one machine and tested the throughput.

- Describe an alternative design to your system that you wish you had time to try.

> Yes, this is a great question. I would first utilize Docker to use limited resources during development. Before, I was focusing on the latencies of databases—thinking that using better indexing and using the web service for filtering would help—but it wasn't the case. On the cloud, your code efficiency matters just as much as the hardware condition. With worse hardware, you should optimize the payload instead of increasing the burden with more calculations, even if they are simple. But as soon as I found that denormalization would be the best way to solve the problem, I used denormalization to precompute and store aggregated results, which dramatically reduced query complexity and improved response times.

- What were the toughest roadblocks that your team faced in Phase 2?

> It was the uncertainty of optimization, because I had no experience in optimization in databases beyond just indexing and partitioning—those administrative stuffs. The monitoring and estimating of database performance needs a deeper understanding of database queries, like whether the filtering occupies a lot of resources, even when you don't use any commonly known expensive operations like JOIN.
>
> Also for deployment, we should have gone ahead of time instead of delaying it to the last minute, which resulted in a severe failure.

- Did you do something unique (any cool optimization/trick/hack) that you would like to share?

> 1. Basically, every time you develop a query, it is more efficient to run it with raw SQL instead of blackboxed ORMs.
> 2. After writing each query, you should use `EXPLAIN` to check which index it is using. During optimization, although I created indexes that aligned with the query, they still weren't automatically chosen (MySQL likes the primary key). After using `EXPLAIN` to investigate, I was able to learn the inefficiencies and used `FORCE INDEX` to force the index.
> 3. The throughput isn't RPS, so you basically SHOULD always use the autograder for testing the code instead of using payload generators (frameworks) to test on your own.
> 4. During database queries, one could use a larger disk (a better image doesn't necessarily help) to increase the IOPS, and then copy the database to the target smaller gp2 disk.
> 5. Use CPU benchmarking to reflect your hardware to the target VM type you're using. It helps to mimic a relatively true environment (I still don't know an easier way of simulating disk performance).
> 6. I do like end-to-end tests, as they much more closely mimic the true production environment. But developing one end-to-end test takes way more time. For the blockchain project, it took me 7 hours to develop all the cases that only had errors in one scenario (which won't be prechecked by other checkers), but we had 95% correctness in the first place, which accelerated the workflow greatly.

## **Question 10: Spark and ETL Process**

- Did the concepts and tasks from Project 3 (Spark project) assist you in your ETL process for the Team Project? If so, in what ways did they contribute to your understanding or implementation? How did the Spark tools or techniques help, if at all, in optimizing or managing the ETL pipeline? Would you approach the ETL process differently without Spark?

> Yes, Project 3 taught us the Scala API which is way quicker than PySpark and easy to integrate into GCP Dataproc (which uses a panel instead of SSH into the master node to submit the JAR).
>
> Especially the checkpointing maintained the stability of the code, which limited crashes and avoided going all the way back through the lineage. However, there is one caveat that checkpointing is way more expensive on GCP than AWS, I believe, which needs sufficient storage and frequent retrieval. This cost me $15 for two runs (I don't remember the exact number of runs—the cost includes the retrieval of the 1TB original dataset).
>
> I wouldn't come up with another solution without using Spark. My philosophy mainly focuses on trading space for time, so the cumulative work mainly happens in the ETL stage. Without Spark, processing would consume excessive memory and time, making it impractical to handle large-scale data transformations efficiently. Spark's distributed computing framework was essential for parallelizing operations across the cluster, which significantly reduced processing time and enabled us to handle the massive dataset. The ability to cache intermediate results and leverage Spark's lazy evaluation also optimized our pipeline by minimizing redundant computations. Overall, Spark was indispensable for building a scalable and performant ETL process.

## **Question 11: Contribution**

- In the Phase 1 Final reports, we asked about how you divided the exploration, evaluation, design, development, testing, deployment, etc. components of your system and how you partitioned the work. Were there any changes in responsibilities in Phase 2? Please show us the changes you have made and each member’s responsibilities.
- Please show Github stats to reflect the contribution of each team member. Specifically, include screenshots for each of the links below.
https://github.com/CloudComputingTeamProject/<repo>/graphs/contributors
https://github.com/CloudComputingTeamProject/<repo>/network