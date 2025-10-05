# Team Project Report - Phase 1 Blockchain Service Checkpoint

# Note: We strongly recommend reading through both checkpoint and final report template before starting the project!

# Phase 1, Blockchain Service Checkpoint Summary

Team name: NoodleHead

Members (names and Andrew IDs):

Shihua Zeng (shihuaz)
William Sun (yiqings2)
Yara Yao (yuanyao3)

**Please color your responses red.**

**Overview:**

In Phase 1, our objective is to make sure all the teams acquire the following skills through various tasks:

1. Blockchain Service and QR Code Service

| Learning Objective | How it will be graded |
| --- | --- |
| Comparing web frameworks | Test submissions, report, throughput |
| Comparing different types of load balancers | Test submissions, report, throughput |
| Exploring instance types and number, and architecture | Report, throughput |
| Web-tier deployment orchestration using Kubernetes, Helm and Terraform | Report, manual grading |
| Profile and optimize computationally expensive tasks | Report, throughput |
1. Twitter Service

| Learning Objective | How it will be graded |
| --- | --- |
| Break down requirements and **design functional database schemas** based on a given dataset | Test submissions, report, throughput |
| Design and implement effective **ETL pipeline** given the desired output | Budget usage, report |
| Implement **TDD** by writing unit tests on small data subsets | Report, manual grading |
| Storage-tier **deployment orchestration** using Kubernetes, Helm and Terraform | Report, manual grading |
| Develop **character encoding-aware** solutions | Test submissions |
| Identify **MySQL APIs** to use and integrate the APIs into the web service | Test submissions, throughput, manual grading |
1. Peripheral skills

| Learning Objective | How it will be graded |
| --- | --- |
| Using git effectively | Report, git statistics |
| Carrying out code reviews regularly | Report |
| Efficient task partition to enable parallel development and testing | Report |
| Timely and effective communication with the team | Report |
| Effective monitoring resources during the live test | Report |
| Clear concise documentation through reports | Report, manual grading |

## Phase 1 Checkpoint 1 Rubric

- Each unanswered bullet point = -4%
- Each unsatisfactory answer = -2%

**Guidelines**

- Use the report as a record of your progress and then condense it before submitting it.
- When documenting an observation, we expect you to also provide an explanation for it.
- Questions ending with "Why?" require evidence, not just reasoning.
- It is essential to express ideas in your own words, through paraphrasing. Please note that we will be checking for instances of plagiarism.

## Question 0: Knowing each other

After your first meeting, each member is required to submit the following Google Form before the Blockchain Service Checkpoint Report submission deadline:

[Team Introduction Survey](https://docs.google.com/forms/d/e/1FAIpQLScNtPBuaxnE7zno5i9UurOH1Ew3kTz3ycFU5cXhn6hS0yuvaQ/viewform?usp=header)

## Question 1: Scope of the project

You may need to read the write-up several times to get a general understanding of tasks. Discuss the following questions as a team:

- What skills have you learned in previous projects that will come into play here?

> In Project 0, we learned about the AWS computing services and IAM policies, which will help us in managing the infrastructure of the cluster. In Project 1, we learned about defining autoscaling policies with the ELB service and Terraform, which will help us establish a cluster by only defining the resources we need. In Project 2, we focused on containerization and orchestration with Kubernetes, which streamlined cluster management by reducing manual commands and providing a more standardized approach to defining clusters. In Project 3, we learned about Spark, a framework that simplifies distributed computation by encapsulating parallel processing and fault tolerance. This will support us in the Twitter microservice.
> 
- Have you used any web framework before? How will you compare the different web frameworks and choose one suitable for this phase? (Answer in less than 100 words)

> We had used Python Django for large recommendation systems and Flask for prompt development of MVPs for demonstration. However, due to the performance of the Python language, we gave up on re-using the framework. We compared the frameworks mainly by the ease of development (aligning with the tech stacks of teammates) and the performance (with TechEmpower). It turned out that Golang was a suitable choice, especially for its goroutines that make parallel computing lightweight and easy for development, while also enabling the web server to serve multiple requests solely with goroutines.
> 
- We want you to learn the cloud-native development and deployment approach. Explain the differences between a monolithic application and having multiple microservices.

> Note: referencing the table from Project: Containers: Docker and Kubernetes in Context & PrerequisitesApplication Size: Monolithic apps grow in size over time, while each microservice still remains minimal and can focused on specific functionality.
Scalability: Monolithic apps must scale the entire app at the same time, regardless of which component needs resources, leading to increased costs and decreased utilization, whereas microservices allow targeted scaling of individual bottlenecked services.
Modifiability: Monolithic apps require full redeployment for any modification, while microservices can be updated independently.
Fault tolerance: Bugs in a monolithic apps impact the entire application, but microservices isolate failures to individual services.
Networking costs: microservices cause higher networking costs than monolithic apps due to the communication between services. In this case, monolithic apps do not introduce networking overhead because all data is processed on the one single server.
> 
- Use one or two short sentences to explain how the index in MySQL works.

> *Reference: https://stackoverflow.com/questions/1071180/is-the-primary-key-automatically-indexed-in-mysql*
An index in MySQL is a data structure (default set on the primary key, but also user-defined) to speed up queries by pre-organizing column values for frequent lookups. In MySQL, it is mainly implemented with B-Trees, which avoid the skewness of binary search trees and ensure balanced access.
> 

## Question 2: Team

As mentioned in the Team Formation Primer, team formation is critical for the success of the team.

- What criteria did you use to choose team members, and when did you begin that process? Tell us more about yourselves and your plan of collaboration by answering the following questions. For each bullet point, please explain in 1 to 2 sentences:
- Did each member simply accept an invitation to join this team?

> Yes.
> 
- Did members observe the performance and behavior of other team members? If so, what traits did you observe? Describe the skill sets of each of your team members.

> Yes, we observed the team composition based on the tech stacks required for the project, following the primer: "A good team ideally comprises members who have experience working with web frameworks, microservice architectures, databases, scripting, system integration, MapReduce/Spark, and performance-tuning skills."
> 

> Shihua has extensive experience in Go, gRPC backend engineering, and industrial software development. William and Yara have experience in CI/CD and containerization, while William also has experience in gRPC and Python web server development, and is capable of writing Go code. Altogether, we cover most of the required tech stacks.
> 

> Lastly, we all share the same first language (Mandarin), which makes communication much easier.
> 
- Did your team follow the recommendations provided by the course staff?

> Yes, we first read the primer and then selected our team members.
> 
- Did you form the team based on friendship?

> No, the team was formed solely based on technical skills and shared mother language.
> 
- Did you follow the questionnaire posted on Piazza to find your teammates?

> Yes, Piazza was very useful for finding teammates.
> 
- Describe the interests of each of your team members in the project tasks. (we encourage you to go outside your comfort zone and work on tasks that might challenge you and give you the opportunity to learn new skills)

> Shihua is most interested in backend engineering. He secured an industrial internship last summer and is also willing to expand his skills into containerization and Kubernetes orchestration.
> 
> 
> William Sun is interested in working on web frameworks, backend engineering, and databases. He aims to pursue an internship in software development and hopes this course will equip him with the industrial knowledge required for that career path.
> 
> Yara Yao is interested in web frameworks, QR code applications, ETL processes, and databases. She has strong experience in data science through her academic background and internships, and she would like to pursue future roles in data engineering and data science.
> 

Regular meetings are necessary to review status updates, integrate code, and discuss solutions to possible challenges. The team project is known to require a heavy workload. The division of labor has to be done in a careful manner to make sure that everyone is contributing to the progress of the team.

- When will your team hold regular team meetings?

> Our team will hold regular meetings every Monday as a quick kickoff for projects and task planning. These meetings will rotate in responsibility. Smaller ad hoc meetings will only be held when issues arise or when synchronization is a must. We value asynchronous work and avoid long synchronous sessions to prevent wasting time.
> 
- Are you using a common calendar to notify members about the meetings?

> We use Slack with Zoom integration as way of notifying team members about meetings.
> 
- Is there a set of action items for each member to work on after each meeting?

> Yes, during each meeting we discuss how the work should be parallelized and determine dependencies between tasks. So the member whose work is a prerequisite will begin in advance so that subsequent tasks can proceed without delays.
> 
- Which project management tool and collaboration platform do you plan to use for the project? (some options: Jira, Asana, Slack, Trello, Notion, etc.)

> Slack.
> 

## Question 3: Design and exploration

During the implementation of the team project, you have the chance to explore different ETL tools, web frameworks, database schema designs as well as Kubernetes configurations. Show us your plan of exploration and how it will impact your design decisions. You don't necessarily need to implement them or apply them to your actual implementation.

- Which combinations of programming languages and web frameworks have you explored or do you plan to explore? Name two combinations. Use one or two sentences to explain the underlying implementation of each of them (e.g. Compiled language? Event-loop? Multi-Thread? Other? Note that the combinations you choose to explore can be in the same programming language).

> We plan to use Java Spring (Python Flask will not be used due to its poor performance in handling computationally intensive tasks), to compare with Golang gin Framework.
Java + Spring Boot compiles code into JVM bytecode and supports multithreading through the JVM's thread management.
Go + Gin is ahead-of-time compiled into a single static binary and uses lightweight goroutines, which make handling concurrency and multithreading highly efficient.
> 
- What parameters are you going to use to compare the different web frameworks? Provide at least 3 parameters.

> First, we will compare the throughput of the service to evaluate framework performance under the same conditions.
Second, we will measure the mean latency, including operations such as database connections, ORM queries, and other potential bottlenecks in the web framework that may require optimization.
Third, we will analyze the 75^th^ and 99^th^ percentile latencies to understand the long-tail performance of the services.
> 
- What are the differences between Application and Network Load Balancers? Describe one other technique that achieves load balancing and request routing. How are you going to compare them in order to decide which one is suitable for your web service?

> Reference https://aws.amazon.com/compare/the-difference-between-the-difference-between-application-network-and-gateway-load-balancing/
An ALB operates at OSI Layer 7, enabling application-level traffic manipulation and routing based on request content. An NLB operates at OSI Layer 4, handling network-level traffic management by distributing requests based on ports and IP addresses.
> 
- What's your preliminary plan for the ETL process? Can you express the process as a directed graph (see below)? What measures are you going to take to ensure the correctness of the ETL result? What can you do to enable reuse if you had to rerun the ETL process?

> (a) preliminary plan for the ETL process: We plan to use Spark on GCP Compute Engine to first extract raw tweets, then filter for valid tweets, and finally transform them into three normalized tables representing the relational schema. These transformed datasets will then be loaded into a MySQL database, which serves as the backend for the web service API.
> 

```mermaid
flowchart LR
    subgraph "Spark ETL<br>(GCP)"
        A[Raw Tweets<br>AWS S3] -->|Extract<br>& Filter| C[Valid Tweets]
        C -->|User Info #40;Update#41;| D[Users]
        C -->|Contact Info| E[Contact]
        C -->|Hashtag Info| F[Hashtag]
    end

    subgraph MySQL Storage & API
        D --> G[Database<br>#40;MySQL#41;]
        E --> G
        F --> G
        G --> H[Web Service<br>AWS EC2]
    end

```

> (b) way to ensure the correctness of the ETL result: We plan to validate the ETL correctness by processing a smaller representative dataset (<=60GB) in-memory using Python on a normal PC, then comparing these results results against the Spark ETL output to verify consistency.
(c) solution for ETL data reuse: We will implement checkpointing for valuable intermediate results to save Spark transformations. This also allows the process to resume from points of failure.
> 
- Which ETL tools (Hadoop Streaming, Hadoop Batch Processing, Apache Spark, etc.) do you plan to use? How does it fit into your ETL process? What about its development convenience, expressiveness, runtime performance, and tools for debugging given the large dataset?

> (a,b) ETL tool & How it fits our ETL process: We plan to use Spark for the ETL process as, based on the requirement analysis, it fits our workflow of extracting from S3 (and GCP, Azure blobs), performing transformations, and loading to MySQL. The infrastructure management can be helped by Kubernetes kops and in phase 3 GKE-like services for Spark.
(c) Spark characteristic: The functional style programming makes development convenient for defining the DAGs for ETL; SparkSQL operations make it easy for us to express filtering, joins, and aggregation operations; Since Spark always loads the data in-memory, it makes it much faster to perform the manipulation of data and easier for fault tolerance than MapReduce; speaking of debugging, Spark has Zeppelin that makes the ETL process iterative, which is easy for debugging during the development stage.
> 
- In order to return the response, you need to store the processed data in MySQL for the Twitter Service. How do you plan to design the database schema? What are some considerations behind your schema design?

> **Proposed Schema Design**
> 
> 
> Based on the ETL process that transforms raw tweets into three normalized tables, here's our database schema design:
> 
> ```sql
> -- Users Table
> CREATE TABLE users (
>     user_id BIGINT PRIMARY KEY,
>     username VARCHAR(50) NOT NULL,
>     user_screen_name VARCHAR(100),
>     user_description TEXT,
>     followers_count INT DEFAULT 0,
>     friends_count INT DEFAULT 0,
>     created_at TIMESTAMP,
>     INDEX idx_username (username),
>     INDEX idx_followers (followers_count)
> );
> 
> -- Tweets Table  
> CREATE TABLE tweets (
>     tweet_id BIGINT PRIMARY KEY,
>     user_id BIGINT NOT NULL,
>     tweet_text TEXT NOT NULL,
>     created_at TIMESTAMP NOT NULL,
>     retweet_count INT DEFAULT 0,
>     favorite_count INT DEFAULT 0,
>     reply_to_tweet_id BIGINT,
>     reply_to_user_id BIGINT,
>     lang VARCHAR(10),
>     FOREIGN KEY (user_id) REFERENCES users(user_id),
>     INDEX idx_user_tweets (user_id, created_at),
>     INDEX idx_created_at (created_at),
>     FULLTEXT INDEX idx_tweet_text (tweet_text)
> );
> 
> -- Hashtags Table
> CREATE TABLE hashtags (
>     hashtag_id INT AUTO_INCREMENT PRIMARY KEY,
>     hashtag_text VARCHAR(140) UNIQUE NOT NULL,
>     INDEX idx_hashtag_text (hashtag_text)
> );
> 
> -- Tweet_Hashtags Junction Table
> CREATE TABLE tweet_hashtags (
>     tweet_id BIGINT,
>     hashtag_id INT,
>     PRIMARY KEY (tweet_id, hashtag_id),
>     FOREIGN KEY (tweet_id) REFERENCES tweets(tweet_id),
>     FOREIGN KEY (hashtag_id) REFERENCES hashtags(hashtag_id),
>     INDEX idx_hashtag_tweets (hashtag_id, tweet_id)
> );
> 
> -- Mentions/Contact Table
> CREATE TABLE mentions (
>     mention_id BIGINT AUTO_INCREMENT PRIMARY KEY,
>     tweet_id BIGINT NOT NULL,
>     mentioned_user_id BIGINT NOT NULL,
>     FOREIGN KEY (tweet_id) REFERENCES tweets(tweet_id),
>     FOREIGN KEY (mentioned_user_id) REFERENCES users(user_id),
>     INDEX idx_tweet_mentions (tweet_id),
>     INDEX idx_user_mentioned (mentioned_user_id)
> );
> ```
> 
> **Key Design Considerations**
> 
> 1. **Normalization Strategy**: We adopt a 3NF (Third Normal Form) design to eliminate data redundancy while maintaining query performance. This separates users, tweets, and hashtags into distinct entities with appropriate relationships.
> 2. **Indexing Strategy**:
>     - Primary keys on all tables for fast lookups
>     - Composite indexes on frequently joined columns (user_id + created_at)
>     - Full-text index on tweet_text for content searches
>     - Covering indexes for common query patterns
> 3. **Data Type Optimization**:
>     - BIGINT for IDs to accommodate Twitter's large ID space
>     - VARCHAR with appropriate lengths to conserve storage
>     - TEXT for unbounded content like descriptions and tweets
> 4. **Scalability Considerations**:
>     - Horizontal partitioning by user_id or date ranges
>     - Junction table for many-to-many hashtag relationships
>     - Denormalized counters (followers_count, retweet_count) to eliminate expensive aggregations
> 5. **Query Performance Optimization**:
>     - Strategic foreign keys to maintain referential integrity
>     - Indexed foreign keys to accelerate joins
>     - Separate junction tables instead of storing arrays in columns

- Provide the preliminary architectural end-to-end design of your microservices for this project, including your Kubernetes cluster, load balancer, web-tier, database, etc. Discuss how the computational resources of your Kubernetes cluster will be distributed among different parts of your web service and across different machines. (You can provide an illustration of your architecture and of your cluster design here)

> **Architecture Overview**
> 
> 
> Our architecture follows a microservices pattern deployed on Kubernetes, with clear separation between ETL pipeline, web services, and data storage layers:
> 
> ```mermaid
> flowchart TB
>     subgraph "External Layer"
>         Client[Client Applications]
>         CDN[CloudFront CDN]
>     end
>     
>     subgraph "AWS Cloud"
>         subgraph "Load Balancing Layer"
>             ALB[Application Load Balancer<br/>Layer 7]
>             NLB[Network Load Balancer<br/>Layer 4 - Backup]
>         end
>         
>         subgraph "Kubernetes Cluster (EKS/kops)"
>             subgraph "Ingress Controller"
>                 NGINX[NGINX Ingress<br/>3 replicas]
>             end
>             
>             subgraph "API Gateway Layer"
>                 Gateway[API Gateway Service<br/>3 pods - 2CPU/4GB each]
>             end
>             
>             subgraph "Microservices Layer"
>                 UserSvc[User Service<br/>5 pods - 1CPU/2GB each]
>                 TweetSvc[Tweet Service<br/>8 pods - 2CPU/4GB each]
>                 SearchSvc[Search Service<br/>4 pods - 1.5CPU/3GB each]
>                 CacheSvc[Cache Service<br/>3 pods - 1CPU/8GB each]
>             end
>             
>             subgraph "Data Access Layer"
>                 DBProxy[MySQL Proxy/Connection Pool<br/>3 pods - 1CPU/2GB each]
>                 RedisCluster[Redis Cluster<br/>6 pods - 1CPU/4GB each]
>             end
>         end
>         
>         subgraph "Data Storage Layer"
>             MySQL1[(MySQL Primary<br/>RDS - db.r5.2xlarge)]
>             MySQL2[(MySQL Read Replicas<br/>2x db.r5.xlarge)]
>             S3[S3 Bucket<br/>Static Assets]
>         end
>         
>         subgraph "ETL Pipeline (Separate)"
>             Spark[Spark on GCP<br/>Dataproc Cluster]
>         end
>     end
>     
>     Client --> CDN
>     CDN --> ALB
>     ALB --> NGINX
>     NGINX --> Gateway
>     Gateway --> UserSvc
>     Gateway --> TweetSvc
>     Gateway --> SearchSvc
>     
>     UserSvc --> CacheSvc
>     TweetSvc --> CacheSvc
>     SearchSvc --> CacheSvc
>     
>     CacheSvc --> RedisCluster
>     UserSvc --> DBProxy
>     TweetSvc --> DBProxy
>     SearchSvc --> DBProxy
>     
>     DBProxy --> MySQL1
>     DBProxy --> MySQL2
>     
>     Spark --> MySQL1
>     TweetSvc --> S3
> ```
> 
> **Kubernetes Cluster Resource Distribution**
> 
> ```yaml
> # Cluster Configuration
> apiVersion: v1
> kind: ResourceQuota
> metadata:
>   name: cluster-resources
> spec:
>   hard:
>     requests.cpu: "60"      # Total CPU cores
>     requests.memory: "200Gi" # Total memory
>     persistentvolumeclaims: "20"
>     
> ---
> # Node Pool Configuration
> nodeGroups:
>   - name: web-tier-nodes
>     instanceType: 
>     minSize: 
>     maxSize: 
>     labels:
>       workload: web-tier
>       
>   - name: service-tier-nodes  
>     instanceType: 
>     minSize: 
>     maxSize: 
>     labels:
>       workload: services
>       
>   - name: data-tier-nodes
>     instanceType: 
>     minSize:
>     maxSize: 
>     labels:
>       workload: data-cache
> ```
> 
> **Key Architectural Decisions**
> 
> **Load Balancing Strategy**
> 
> - **Primary**: Application Load Balancer (ALB) for intelligent Layer 7 routing with path-based rules
> - **Fallback**: Network Load Balancer (NLB) for high-throughput Layer 4 balancing during peak loads
> - **Internal**: NGINX Ingress Controller for Kubernetes-native traffic management
> 
> **Service Mesh Architecture**
> 
> **Caching Strategy**
> 
> - **L1 Cache**: In-memory cache in each service pod (Caffeine for Java, BigCache for Go)
> - **L2 Cache**: Redis cluster with consistent hashing
> - **Cache Invalidation**: Event-driven via Kafka/RabbitMQ
> 
> **Database Connection Management**
> 
> - ProxySQL or PgBouncer for connection pooling
> - Read/write splitting at the proxy level
> - Maximum 100 connections per proxy pod
> 
> **Scaling Strategy**
> 
> ```mermaid
> graph LR
>     subgraph "Auto-Scaling Triggers"
>         CPU[CPU > 70%]
>         Memory[Memory > 80%]
>         RPS[RPS > 1000/pod]
>         Queue[Queue Depth > 100]
>     end
>     
>     subgraph "Scaling Actions"
>         HPA[Horizontal Pod Autoscaler]
>         VPA[Vertical Pod Autoscaler]
>         CA[Cluster Autoscaler]
>     end
>     
>     CPU --> HPA
>     Memory --> VPA
>     RPS --> HPA
>     Queue --> HPA
>     HPA --> CA
> ```
> 
> Resource Allocation Justification
> 
> **Tweet Service (35% of resources)**:
> 
> - Highest traffic volume
> - Complex queries with joins
> - Full-text search operations
> 
> **Cache Layer (20% of resources)**:
> 
> - High memory allocation for hot data
> - Reduces database load by 80%
> 
> **User Service (11% of resources)**:
> 
> - Authentication/authorization overhead
> - Session management
> 
> **Search Service (13% of resources)**:
> 
> - CPU-intensive text processing
> - Elasticsearch integration (future)
> 
> **Infrastructure (21% of resources)**:
> 
> - Ingress, API Gateway, monitoring
- Describe at least two methods to provision a self-managed Kubernetes cluster. Compare the methods and list their advantages and disadvantages.

> **Method Description**
> 
> 
> 
> | **Aspect** | **kops** | **kubeadm** | **Kubespray** |
> | --- | --- | --- | --- |
> | Complexity | Medium | High | Medium |
> | Cloud Support | AWS, GCP, OpenStack | Any (cloud-agnostic) | Any (cloud-agnostic) |
> | Automation Level | High | Low | High |
> | Learning Curve | Moderate | Steep | Moderate |
> | Production Ready | Yes | Requires additional setup | Yes |
> | Upgrade Process | Automated | Manual | Semi-automated |
> | Multi-master Support | Built-in | Manual configuration | Built-in |
> | State Management | S3/GCS bucket | Local files | Ansible inventory |
> 
> Advantages and Disadvantages
> 
> **kops**
> 
> **Advantages:**
> 
> - **Production-ready defaults**: Configures HA masters, auto-scaling, and networking out-of-the-box
> - **Infrastructure as Code**: Stores cluster state in S3/GCS for version control
> - **Rolling updates**: Enables seamless cluster upgrades with zero downtime
> - **AWS integration**: Offers deep integration with AWS services (IAM, ELB, Route53)
> - **Validation tools**: Includes built-in cluster validation and health checks
> 
> **Disadvantages:**
> 
> - **Cloud limitations**: Provides best support for AWS, limited functionality for other clouds
> - **Opinionated**: Offers less flexibility in customizing cluster architecture
> - **State dependency**: Requires external state storage (S3 bucket)
> - **Network complexity**: Makes VPC and subnet management potentially complex
> 
> ### **kubeadm**
> 
> **Advantages:**
> 
> - **Official tool**: Maintained by Kubernetes SIG, adheres to best practices
> - **Cloud-agnostic**: Functions on any infrastructure (bare metal, VMs, cloud)
> - **Full control**: Provides complete flexibility over cluster configuration
> - **Learning value**: Builds deep understanding of Kubernetes components
> - **Lightweight**: Runs with minimal overhead and no external dependencies
> 
> **Disadvantages:**
> 
> - **Manual everything**: Requires manual setup of HA, networking, and storage
> - **No infrastructure provisioning**: Requires nodes to be provisioned separately
> - **Complex HA setup**: Needs additional configuration for multi-master deployment
> - **Upgrade challenges**: Involves manual upgrade process with potential downtime
> - **Certificate management**: Requires manual certificate rotation
> 
> ### **Kubespray**
> 
> **Advantages:**
> 
> - **Idempotent**: Uses Ansible to ensure consistent cluster state
> - **Highly customizable**: Offers extensive configuration options via variables
> - **Multi-platform**: Supports various OS distributions
> - **Offline installation**: Works in air-gapped environments
> - **Add-ons included**: Comes with common add-ons (metrics-server, ingress)
> 
> **Disadvantages:**
> 
> - **Ansible dependency**: Requires Ansible knowledge and setup
> - **Slower deployment**: Takes longer than kops for initial setup
> - **Complex troubleshooting**: Makes debugging Ansible playbooks challenging
> - **Version lag**: May lag behind latest Kubernetes releases
> 
> ### **Recommendation for Our Project**
> 
> ```mermaid
> graph TD
>     A[Project Requirements] --> B{Learning}
>     A --> C{Production}
>     
>     B --> D[kubeadm]
>     D --> E[Benefits:<br/>- Deep learning<br/>- Full control<br/>- Cost-effective]
>     
>     C --> F[kops]
>     F --> G[Benefits:<br/>- Production-ready<br/>- Auto-scaling<br/>- Easy upgrades]
>     
>     H[Hybrid Approach]
>     H --> I[Dev: kubeadm<br/>Staging: Kubespray<br/>Prod: kops/EKS]
> ```
> 
> **For our project:**
> 
> 1. Use **kubeadm** for learning and development
>     - Understand Kubernetes internals
>     - Manual configuration helps learning
>     - Cost-effective for experimentation
> 2.  Migrate to **kops** or managed service (EKS)
>     - Production-ready features
>     - Automated scaling for handling load tests
>     - Easier cluster lifecycle management

- Since one pod in your Kubernetes cluster is not enough to reach the target throughput, how do you plan to scale up your web service? Explain which method you will adopt and how you reached this decision.

> 1. Scaling Strategy for Web Service
> 
> 
> Since one pod cannot reach target throughput, we'll implement a multi-layered scaling approach. We use Horizontal Pod Autoscaling (HPA) with Cluster Autoscaler.
> 
> **Decision Rationale:**
> 
> - **HPA over VPA**: Horizontal scaling preserves request handling during scaling
> - **Custom metrics**: RPS-based scaling more accurate than CPU alone
> - **Aggressive scale-up**: 100% increase policy for handling traffic spikes
> - **Conservative scale-down**: Prevent flapping during variable load
> 
> **Implementation Layers:**
> 
> 1. **Pod level**: 8-30 replicas per service
> 2. **Node level**: Cluster Autoscaler adds nodes when pods are pending
> 3. **Load balancer level**: Multiple ALB targets across availability zones
- Your team will be required to orchestrate the deployment of your microservices using Terraform, Kubernetes, and Helm. Briefly explain the functional role of these components.

> **Terraform** (Infrastructure as Code):
> 
> - Provisions cloud resources (VPC, subnets, security groups, RDS, S3)
> - Manages Kubernetes cluster infrastructure (master/worker nodes)
> - Handles IAM roles and policies for service accounts
> - State management for infrastructure versioning
> 
> **Kubernetes** (Container Orchestration):
> 
> - Schedules and runs containerized microservices
> - Manages service discovery and internal load balancing
> - Handles rolling updates and rollbacks
> - Provides health checks and self-healing
> 
> **Helm** (Kubernetes Package Manager):
> 
> - Templates Kubernetes manifests for different environments
> - Manages application dependencies (Redis, MySQL proxy)
> - Simplifies deployment with parameterized values
> - Tracks release history and enables rollbacks

> Roles of Terraform, Kubernetes, and Helm
> 
> 
> ```mermaid
> graph LR
>     subgraph "Infrastructure Layer"
>         T[Terraform]
>         T --> VPC[VPC/Networks]
>         T --> EC2[EC2 Instances]
>         T --> RDS[RDS MySQL]
>         T --> S3[S3 Buckets]
>         T --> IAM[IAM Roles]
>     end
>     
>     subgraph "Orchestration Layer"
>         K[Kubernetes]
>         K --> Pods[Pod Management]
>         K --> Svc[Service Discovery]
>         K --> Scale[Auto-scaling]
>         K --> Health[Health Checks]
>     end
>     
>     subgraph "Package Management"
>         H[Helm]
>         H --> Charts[Chart Templates]
>         H --> Values[Environment Configs]
>         H --> Deps[Dependencies]
>         H --> Release[Release Management]
>     end
>     
>     T --> K
>     H --> K
> ```
> 
- Reading the Phase 1 report template will provide your team with many hints on how to successfully complete this project and not waste many hours. What hints were useful to your team after reading the report template?

> Key insights from the template:
> 
> - **Performance baseline**: Start with single-pod performance testing before scaling
> - **Monitoring setup**: Implement comprehensive monitoring early (Prometheus + Grafana)
> - **Database indexing**: Proper indexing can improve performance by 10-100x
> - **Connection pooling**: Critical for handling concurrent requests efficiently
> - **Load testing strategy**: Use gradual load increase to identify breaking points

## Question 4: Time

After getting a big picture by answering the above questions, you may start thinking about how to distribute the workload amongst you and your teammates.Conducting sufficient exploring and optimization will not only help you achieve the target RPS in Phase 1 but also greatly expedite your process in Phases 2 and 3. The following questions provide a guideline for you and your teammates to plan your time wisely.

- What tasks do you plan to divide Phase 1 into? Show us the internal team deadlines you have decided for each task (provide a timeline as a table with tasks, who will work on which tasks by which days/weeks). Explain how you plan to divide the work and why it is split in this manner.

> **Rationale for Work Division**
> 
> - **Yara** specializes in data engineering and database management, so she leads the ETL pipeline and schema setup to ensure clean and reliable data for later use.
> - **Shihua** focuses on backend and web service development, which requires strong API design skills and integration with Yara’s data outputs.
> - **William** takes responsibility for testing and cloud deployment, since he has experience with CI/CD pipelines and cloud environments.
> - The timeline is staggered so each member’s output feeds into the next stage (e.g., ETL → API → testing → deployment), ensuring smooth handoffs and continuous progress without bottlenecks.
> 
> | **Task** | **Description** | **Assigned To** | **Internal Deadline** | Notes |
> | --- | --- | --- | --- | --- |
> | **1. ETL & Database Setup** | Design and build the initial data pipeline (ETL scripts for collection, cleaning, loading) and create database schema for Phase 1 datasets. | **Yara** | 10/05 |  |
> | **2. Web Service Development** | Implement the core web service that connects frontend to backend API; handle request routing, data retrieval, and basic error handling. | **Shihua** | 10/12 | early bird |
> | **3. Testing & Integration** | Write unit and integration tests to verify correct communication between web service and database layers. | **William** | 10/12 |  |
> | **4. Cloud Deployment** | Set up cloud infrastructure (e.g., AWS EC2/S3 or GCP VM/Cloud SQL), deploy the web service and database, and test end-to-end functionality. | **William
> Yara** | 10/12 |  |
> | **5. Documentation & Review** | Prepare setup guides, API docs, and a short demo for Phase 1 check-in. | **All members (collaboration)** | 10/05 |  |
- ETL will be very time-consuming. It's very common that you have to rerun the ETL job because of a trivial error in your code. In light of this almost unavoidable event, what will you do to prevent, detect, and recover from such errors?

> For **detection**, we’ll validate the **row count** after each stage to catch missing or duplicated data, perform **schema validation** after transformations, use **checksums** to detect duplicates, and track **data quality metrics** like null counts and value ranges.
> 
> 
> For **recovery**, we’ll design the pipeline with **checkpoints** so we can resume from the last successful step, and make all operations **idempotent**, meaning rerunning them won’t create duplicates. Any failed records will go into a **dead letter queue** for later review, and we’ll use **incremental daily batches** so only a small portion needs rerunning if something fails.
> 
> To **save time**, we’ll run **parallel development**, allowing different team members to test different transformations simultaneously. We’ll use **sample testing**, starting from small subsets (0.001%) and gradually scaling up to full data (100%), reducing debugging time. We’ll also **cache intermediate results** to skip recomputation of frequently used transformations and rely on **ETL pipeline templates** for reusable, standardized operations.
> 

## Question 5: Git and Code Review

In this project, we will set up a GitHub repository for the team. We expect you to follow best practices in your development effort. We have a primer on the best practices of using GitHub, please go through it carefully.

Teams are required to conduct code reviews for every piece of code written by a team member.This is usually done using the Pull Request feature on GitHub. Upon receiving a pull request, another member of the team is supposed to review the code and approve the pull request. This makes sure that the production code has been reviewed and works as expected. Skipping this process usually leads to many hidden bugs, wasted time, and frustrations. We require you to adopt these best practices fully.

Please provide the commands on how to do the following:

- How do you create a pull request on git?

> Use git commit and git push origin BRANCHNAME to commit and push your branch to GitHub. Next, go to the GitHub website, select the branch and select "Contribute," and click on "Open pull request."
> 
- How do you create a new branch on git?

> Use git checkout -b BRANCHNAME to create and switch to a new branch.
> 
- How do you merge conflicts on git?

> Check out the <<<<< markers automatically added by Git. Edit the file manually to resolve all conflicts, then make a new commit for resolving the conflict. When there are no conflicts, Git is ready for merge.
> 
- What's the difference between a git commit and a git push?

> git commit saves your changes locally. git push uploads the commits to the remote repository.
> 
- When should you push and pull? (e.g., when my feature completes, every few days, every day)

> Commit and push whenever complete a logical unit of work (like a part of a doc, a feature that works, or code that passed the unit test). In our team, we do not require uploading the code on a timely basis.
> 
- What should you look for when conducting a code review?

> Check for code correctness, review CI/CD results, and verify that format, naming, documentation, and file structure adhere to the team's coding standards and check for potential vulnerabilities.
> 
- How should you report bugs found in a code review?

> Comment directly on the specific line of code in the pull request where the bug exists. Describe the issue and its potential impact, and the circumstances that will trigger the bug.
> 

## Question 6: Profiling, Debugging, and Performance Optimization

Debugging capabilities are going to be crucial to achieving the set targets for this project. The easiest way for debugging is logging. Logging requests will help you understand where the bottleneck might be. Logging libraries offer additional features like log levels, log line numbers, timestamps, etc. So it's advisable to use a logging library. **Caution: logging in production systems can lead to a drop in performance, so only use logging while developing and debugging.**

- What should you look for when selecting a logging library?

> **1. Performance Impact:**
> 
> 
> We look for libraries that support **asynchronous logging**, so log writing happens in the background without blocking the main program. We also prefer **configurable buffer sizes** to handle bursts of logs efficiently and **lazy evaluation**, where messages are only formatted when actually needed. These features help minimize latency and keep our application responsive.
> 
> **2. Features:**
> 
> We value flexible **log levels** (such as DEBUG, INFO, WARN, ERROR) and **filtering options** to control log verbosity. We also look for **contextual logging** capabilities, allowing us to attach metadata like request IDs or user sessions to trace issues more effectively across services.
> 
> **3. Structured Logging:**
> 
> We prefer libraries that support **structured logs**, where information is stored as key-value pairs rather than plain text. This format makes it easier to query, filter, and analyze logs in centralized systems like Elasticsearch or CloudWatch.
> 
> **Recommended Libraries:**
> 
> - **Java:** SLF4J with Logback (strong async support)
> - **Go:** Zap (high performance) or Logrus (feature-rich)
> - **Python:** structlog or built-in logging with QueueHandler
> - **Node.js:** Winston or Bunyan
- How do you monitor your VM's CPU usage, and memory usage if you have direct access to them? If the VMs are in a Kubernetes cluster and you don't have SSH access to them, how would you monitor their CPU and memory usage?

> **1. With SSH Access:**
> 
> 
> If we can connect directly to the VM, we use lightweight Linux utilities for real-time monitoring and deeper analysis:
> 
> - **CPU usage:** Commands like `top` or `htop` give an overview of active processes and CPU load. For more detailed metrics, `mpstat -P ALL` shows per-core usage, and `sar -u` provides CPU trends over time.
> - **Memory usage:** We use `free -h` for a quick summary and `vmstat` or `cat /proc/meminfo` for more granular memory statistics.
> - **Process-level insights:** Tools like `ps aux` and `pidstat -p <PID>` help identify which processes are consuming resources.
> - **Disk I/O:** Since I/O bottlenecks can mimic CPU issues, we also check with `iostat` or `iotop`.
> 
> **2. Without SSH Access (e.g., Kubernetes Cluster):**
> 
> When direct access isn’t available, we rely on **cluster monitoring tools**:
> 
> - Use `kubectl top nodes` or `kubectl describe node <node-name>` to view resource usage.
> - If the **metrics-server** is enabled, we can pull usage metrics through `/apis/metrics.k8s.io/v1beta1/nodes`.
> - For detailed monitoring and alerting, we integrate **Prometheus** to query metrics like CPU and memory consumption, and visualize trends through **Grafana dashboards**.
- How do you monitor the CPU and memory usage of a Kubernetes pod? Give specific commands. How will you identify if one of them is the bottleneck of your system?

> **1. Real-Time Monitoring:**
> 
> 
> We use the **`kubectl top`** command to get live resource usage for pods. For example, `kubectl top pod <pod-name>` shows the CPU and memory consumption of a specific pod, while `kubectl top pods --all-namespaces --sort-by=cpu` lists all pods sorted by CPU usage. Running this under a watch command (`watch -n 1 kubectl top pod <pod-name>`) allows us to continuously observe resource fluctuations in real time.
> 
> **2. Detailed Pod Metrics:**
> 
> When we need more detail, `kubectl describe pod <pod-name>` provides container-level statistics, restart counts, and limit settings. If we need structured data, we can export pod status as JSON and inspect container resource fields. This helps verify whether resource requests and limits are properly configured.
> 
> **3. Historical Analysis:**
> 
> For long-term trends, we rely on **Prometheus** and **Grafana**. Prometheus queries, such as tracking `container_memory_usage_bytes` or `container_cpu_usage_seconds_total`, let us analyze historical performance data, visualize patterns, and detect gradual resource leaks or spikes.
> 
> **4. Bottleneck Identification:**
> 
> To detect potential issues, we check if any pods consistently use more than 80% of their CPU or memory allocation, which usually indicates a **resource bottleneck**. We also track pods with frequent restarts—often a sign of **memory leaks or OOM (Out of Memory) kills**—and verify whether the container is hitting its resource limits using `kubectl describe pod`.
> 
> ```bash
> #Specific Commands
> # Basic monitoring
> kubectl top pod tweet-service-7d4b5c8-x2nm
> kubectl top pods --all-namespaces --sort-by=cpu
> 
> # Detailed pod metrics
> kubectl describe pod tweet-service-7d4b5c8-x2nm
> 
> # Container-level resources
> kubectl get pod tweet-service-7d4b5c8-x2nm -o json | \
>   jq '.status.containerStatuses[].resources'
> 
> # Real-time monitoring
> watch -n 1 kubectl top pod tweet-service-7d4b5c8-x2nm
> 
> # Historical data via Prometheus
> kubectl exec -it prometheus-0 -- promtool query instant \
>   http://localhost:9090 \
>   'container_memory_usage_bytes{pod="tweet-service-7d4b5c8-x2nm"}'
> 
> #Identifying Bottlenecks
> # CPU bottleneck detection
> kubectl top pods | awk '$3+0 > 80 {print "CPU bottleneck:", $1, $3"%"}'
> 
> # Memory bottleneck detection
> kubectl top pods | awk '$5+0 > 80 {print "Memory bottleneck:", $1, $5"%"}'
> 
> # Pod restart analysis (memory leaks)
> kubectl get pods -o json | \
>   jq '.items[] | select(.status.containerStatuses[].restartCount > 5)'
> 
> # Resource limit hitting
> kubectl describe pod <pod> | grep -A 3 "Limits:"
> ```
> 
- How can you find out the execution details of a MySQL query? (e.g., what indexes it will use etc.)

> **EXPLAIN and EXPLAIN ANALYZE:**
> 
> 
> ```sql
> -- Enable slow query log
> SET GLOBAL slow_query_log = 'ON';
> SET GLOBAL long_query_time = 1;
> SET GLOBAL log_queries_not_using_indexes = 'ON';
> 
> -- Analyze slow query log
> mysqldumpslow -t 10 /var/log/mysql/slow.log
> pt-query-digest /var/log/mysql/slow.log
> ```
> 
> Query Profiling:
> 
> ```sql
> -- Enable profiling
> SET profiling = 1;
> 
> -- Run query
> SELECT * FROM tweets WHERE user_id = 12345;
> 
> -- View profile
> SHOW PROFILES;
> SHOW PROFILE FOR QUERY 1;
> SHOW PROFILE CPU, BLOCK IO FOR QUERY 1;
> 
> -- Performance schema
> SELECT * FROM performance_schema.events_statements_summary_by_digest
> ORDER BY SUM_TIMER_WAIT DESC LIMIT 10;
> ```
> 
> Slow Query Log:
> 
> ```sql
> **-- Enable slow query log
> SET GLOBAL slow_query_log = 'ON';
> SET GLOBAL long_query_time = 1;
> SET GLOBAL log_queries_not_using_indexes = 'ON';
> 
> -- Analyze slow query log
> mysqldumpslow -t 10 /var/log/mysql/slow.log
> pt-query-digest /var/log/mysql/slow.log**
> ```
> 
- ~~Read through the MySQL primer carefully. Quote the terminologies that you think will impact the database tier performance.~~

## Question 7: Integration

The integration between the web-tier and storage-tier will play a crucial role in getting good performance in the Twitter Service. Integration is typically achieved through database libraries.There are multiple libraries for integration with MySQL. The performance can vary between libraries and configurations so it will behoove the team to experiment with different libraries and configurations.

- What features would be crucial for achieving the target throughput? (e.g., connection pooling, prepared statements)

> **Connection pooling** is the most critical feature for high throughput. Without pooling, each request establishes a new database connection, adding significant latency from TCP handshakes and MySQL authentication. A properly sized pool (formula: CPU cores × 2 + disk spindles) maintains reusable connections, reducing overhead by 50-70%. Over-provisioning pools actually degrades performance due to context switching.
> 
> 
> **Prepared statements** eliminate SQL parsing overhead and cache execution plans, improving performance by 20-30% for repeated queries. This is especially valuable for our pattern-based queries like user timelines and tweet lookups. Combined with statement caching, prepared statements also provide SQL injection protection while boosting throughput.
> 
> **Batch operations** are essential for ETL and bulk inserts. Instead of thousands of individual INSERT statements, batch processing sends multiple rows per network round trip. Features supporting this include:
> 
> - Multi-value inserts for transactional data
> - LOAD DATA INFILE for bulk loading
> - Batch statement execution for updates
> 
> **Additional crucial features** include asynchronous/non-blocking I/O for handling concurrent operations without thread blocking, read/write splitting for automatic query routing to replicas, and resilience mechanisms like connection retry with exponential backoff and circuit breakers for failing nodes.
> 
- Name a few libraries that you might consider.

> **Selection criteria for our project:**
> 
> - Start with raw drivers (JDBC, go-mysql-driver) for maximum performance
> - Consider ORMs if development velocity becomes priority
> - Critical services (Tweet Service): Use lightweight, high-performance options
> - Secondary services (User Service): Can use higher-level abstractions
> 
> | Language | Library | Key Strengths | Performance Notes |
> | --- | --- | --- | --- |
> | **Java** | HikariCP + JDBC | Fastest connection pool, minimal overhead | Best raw performance |
> |  | Spring Data JPA | Full ORM with caching, easy development | 10-15% overhead vs raw JDBC |
> |  | JOOQ | Type-safe SQL, prepared statement optimization | Near-JDBC performance |
> | **Go** | database/sql + go-mysql-driver | Native pooling, excellent concurrency | Top tier performance |
> |  | sqlx | Enhanced database/sql with struct scanning | Minimal overhead |
> |  | GORM | Full ORM with pooling and read/write split | 20-30% overhead for convenience |
> | **Python** | SQLAlchemy + PyMySQL | Sophisticated pooling (QueuePool), mature | Good with proper configuration |
> |  | aiomysql | Async/await support for high concurrency | Best for async Python |
> |  | mysql-connector-python | Official Oracle driver, excellent prepared statements | Slightly slower than mysqlclient |
> | **Node.js** | mysql2 | Prepared statements, Promise-based, fastest | 2-3x faster than mysql v1 |
> |  | Knex.js | Query builder with connection pooling | Good abstraction/performance balance |
> |  | TypeORM | Full ORM with caching and lazy loading | Higher overhead but feature-rich |

## 5% Early Bird Bonus for Blockchain Service

Fill in the form if your team was able to achieve the Blockchain Service target by 10/05 and are hence eligible for the 5% early bird bonus. Please push all the files you wrote to reach the target RPS and tag your git commit as "earlyBird-blockchain" so that we know you completed this bonus at that commit.

|  | Blockchain Service |
| --- | --- |
| score |  |
| submission id |  |
| throughput |  |
| latency |  |
| correctness |  |
| error |  |
| date/time |  |

## 5% First Mover Bonus for Blockchain Service

If your team was among the first 10 to reach the Blockchain Service checkpoint by 10/05 and thus eligible for the first mover bonus, please provide the following information to allow the teaching staff to verify and grant you the bonus.

You need to fill the table below to describe the submission that achieved the Blockchain Service checkpoint, label the code that you used for the submission and push to your team's GitHub repository, and provide a screenshot of the complete scoreboard to serve as evidence of your team's ranking. Note that you need to take the screenshot immediately after you achieve the bonus, otherwise making more submissions may overwrite the scoreboard.

|  | Blockchain Service |
| --- | --- |
| score |  |
| submission id |  |
| throughput |  |
| correctness |  |
| latency |  |
| error |  |
| date AND time of submission (e.g., 2025-02-22 19:11:08) |  |
| ranking for first mover bonus (e.g., 1, 2, …, 10) |  |

Please push the code that you used to reach the target RPS and tag your git commit as "firstMover-blockchain" so that we know you completed this bonus at that commit.

In order to claim the bonus, you must submit a screenshot of the scoreboard at the moment of submission showing your team's ranking among the other submissions. The screenshot should include all present submissions on the scoreboard, not just your own. This will help us verify that your team was one of the top 10 teams on the scoreboard for Blockchain Service at the time of submission.

## Penalty Waiver for Blockchain Service Correctness

Fill in the form if your team was able to make a 10-minute Blockchain Service submission with above 95% correctness by 02/23 and hence eligible for waiving one most significant penalty for each team member.

|  | Blockchain Service |
| --- | --- |
| score |  |
| submission id |  |
| throughput |  |
| latency |  |
| correctness |  |
| error |  |
| date/time |  |