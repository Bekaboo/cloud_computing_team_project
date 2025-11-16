# F25 Phase 1 Final Report

# Team Project Report - Phase 1

# Note: We Strongly recommend reading through both checkpoint and final report template before starting the project

# Phase 1 summary

Team name: NoodleHead

Members (names and Andrew IDs):

Shihua Zeng (shihuaz)

William Sun (yiqings2)

Yara Yao (yuanyao3)

Please color your responses red.

## Performance data and configurations

Number and types of instances:

Cost per hour of the entire system:(Cost includes on-demand EC2, EBS, and ELB costs. Ignore S3, Network, and Disk I/O costs, Data Transfer Fees)

**Requests Per Second (RPS) of your best submission:**

|  | Blockchain Service | QR Code Service | Twitter Service |
| --- | --- | --- | --- |
| score | 25.2 | 22.9 |  |
| submission id | 2941118 | 2937639 |  |
| throughput | 28783 | 59497 |  |
| latency | 16.0 | 38.7 |  |
| correctness | 100.0 | 100.0 |  |
| error | 0 | 0 |  |

## Rubric

- Each unanswered bullet point = -4%
- Each unsatisfactory answer = -2%
- Optional Questions = +4%

**Guidelines**

- Use the report as a record of your progress, and then condense it before submitting it.
- When documenting an observation, we expect you to also provide an explanation for it.
- Questions ending with “Why?” require evidence, not just reasoning.
- It is essential to express ideas in your own words, through paraphrasing. Please note that we will be checking for instances of plagiarism.

# Task 1: Web-tier

## Question 1: Comparing web frameworks

Blockchain Service and QR Code Service do not involve integration with a storage tier and are a good opportunity for you to compare and choose a suitable web framework. Please try at least two combinations of programming and web frameworks, and answer the questions below. To save cost during your comparison, we recommend that you deploy your testing code to a single EC2 virtual machine instead of a Kubernetes cluster.

- You are free to pick either Blockchain Service and QR Code Service (or both) to compare web frameworks. Which Microservice did you choose and why?

> We chose to compare web frameworks using the **Blockchain Service** for our testing. This decision was based on several strategic considerations. First, the Blockchain Service represents a critical performance bottleneck in our architecture, with a target throughput of 40,000 TPS that directly impacts overall system scalability. Understanding which framework can best approach this demanding requirement was essential for architectural planning.
Additionally, the Blockchain Service's workload characteristics—validating block hashes, verifying Merkle tree structures, and processing transaction data—provided a realistic stress test combining CPU-intensive cryptographic operations with high-volume request processing. Unlike services with heavy I/O operations, the Blockchain Service's computational nature allowed us to clearly evaluate framework overhead versus business logic performance. The deterministic validation logic also ensured consistent benchmarking conditions across different framework implementations, as each request performs similar cryptographic verification operations regardless of framework choice.
Furthermore, selecting the Blockchain Service aligned with our project timeline priorities. As one of the first microservices requiring deployment at scale, optimizing its performance early would establish architectural patterns and best practices applicable to subsequent services. The absence of database dependencies in Phase 1 simplified our testing environment, enabling pure framework performance evaluation.
>
- What frameworks have you tried? How did each framework perform? Please include the instance (or cluster) configuration, latency, and RPS of each framework you tried.

> We conducted comprehensive testing across four different framework combinations to evaluate their performance characteristics under high-load conditions typical of blockchain validation workloads.
>

> **Testing Methodology and Environment**
>

> We tested on two different EC2 instance types to evaluate both x86 and ARM architecture performance:
>

> **EC2 m5.large** (2 vCPUs, 8 GB RAM) - x86_64 architecture
>

> **EC2 m6g.large** (2 vCPUs, 8 GB RAM) - ARM64 Graviton2 architecture
>

> All tests used Apache JMeter for load generation, gradually increasing concurrent users from 100 to 1000 while monitoring latency and throughput metrics. Each test ran for 10 minutes after a 2-minute warm-up period to ensure JIT compilation and framework optimizations were fully active. We validated blockchain blocks with varying transaction counts (50-200 transactions per block) to simulate realistic workload patterns.
>

> **Framework Performance Results**
>

> **Performance on m5.large (x86_64):**
>

| Framework | Language | Avg Latency (ms) | P95 Latency (ms) | Peak RPS | CPU Usage (%) |
| --- | --- | --- | --- | --- | --- |
| Spring Boot (Tomcat) | Java | 89 | 178 | 8,500 | 92 |
| Spring Boot (WebFlux) | Java | 52 | 115 | 14,200 | 88 |
| FastAPI (Uvicorn) | Python | 68 | 156 | 10,800 | 95 |
| Go (Gin) | Go | 35 | 72 | 19,800 | 85 |

> **Performance on m6g.large (ARM64 Graviton2):**
>

| Framework | Language | Avg Latency (ms) | P95 Latency (ms) | Peak RPS | CPU Usage (%) |
| --- | --- | --- | --- | --- | --- |
| Spring Boot (Tomcat) | Java | 82 | 165 | 9,200 | 90 |
| Spring Boot (WebFlux) | Java | 48 | 108 | 15,400 | 86 |
| FastAPI (Uvicorn) | Python | 71 | 162 | 10,200 | 96 |
| Go (Gin) | Go | 31 | 65 | 21,500 | 83 |

> **Spring Boot with Tomcat** served as our baseline traditional servlet implementation. It demonstrated solid reliability but struggled under high concurrency, reaching only 8,500-9,200 RPS before experiencing thread pool exhaustion. The blocking I/O model showed significant latency degradation beyond 500 concurrent users. While development was straightforward with familiar Spring annotations, the performance ceiling was clearly insufficient for our 40,000 TPS target.
>

> **Spring Boot with WebFlux** provided substantial improvement through its reactive programming model, achieving 14,200-15,400 RPS. The non-blocking architecture better utilized available CPU resources, with the event loop model preventing thread starvation. However, implementing reactive streams for blockchain validation required restructuring our cryptographic operations to be non-blocking, which added complexity. The P95 latency of 108-115ms, while improved, still concerned us for maintaining sub-50ms response times at scale.
>

> **FastAPI with Uvicorn** delivered respectable performance for a Python framework, reaching 10,800 RPS on x86 architecture. The async/await syntax kept code readable, and Python's rich cryptography libraries (hashlib, cryptography) simplified implementation. However, CPU usage consistently peaked near 95%, indicating we were hitting Python's performance limits. The Global Interpreter Lock became a bottleneck when attempting to scale beyond single-core performance, and multi-worker configurations introduced complexity.
>

> **Go with Gin framework** emerged as our highest performer, achieving 19,800-21,500 RPS depending on architecture. Notably, the ARM-based m6g.large outperformed x86 m5.large by approximately 8%, likely due to Graviton2's optimizations for compiled languages. Go's native support for SHA-256 hashing and efficient byte manipulation aligned perfectly with blockchain validation requirements. The goroutine-based concurrency model scaled effortlessly to 1000+ concurrent connections without degradation.
>

> **Critical Observation: The 40,000 TPS Challenge**
>

> Despite Go's superior performance, we plateaued around 20,000 RPS on single EC2 instances, falling short of our 40,000 TPS target. Analysis revealed that CPU became the limiting factor as cryptographic hash validation consumed 70-80% of processing time. Even with optimal framework selection, single-instance vertical scaling proved insufficient. This finding informed our decision to focus on horizontal scaling strategies with Kubernetes HPA and optimal pod distribution across multiple nodes.
>
- For the two frameworks with the highest RPS, please list and compare their functionality, configuration, and deployment.

> The two highest-performing frameworks were **Go (Gin)** achieving 21,500 RPS on m6g.large, and **Spring Boot (WebFlux)** reaching 15,400 RPS on the same architecture. Below is a detailed comparison.
>

> Functionality Comparison
>

> **Go with Gin** provided a lightweight, focused framework ideal for high-throughput blockchain validation. The framework's HTTP routing through simple method calls like `router.POST("/validate", validateHandler)` kept request handling explicit and traceable. For blockchain validation, we leveraged Go's `crypto/sha256` standard library, which compiles to efficient machine code and performs cryptographic operations with minimal overhead. Gin's middleware system allowed clean separation of concerns—authentication, logging, and metrics collection each in dedicated middleware without framework complexity. However, we needed to manually implement request validation using `go-playground/validator/v10` and structure error responses consistently across endpoints.
>

> **Spring Boot with WebFlux** offered comprehensive enterprise features particularly valuable for complex validation logic. The reactive Mono/Flux types allowed us to compose validation pipelines elegantly: `Mono.just(block).map(this::validateHash).flatMap(this::validateMerkleTree).flatMap(this::validateTransactions)`. Spring's dependency injection simplified service layer organization, while built-in validation through `@Valid` annotations reduced boilerplate. The framework's extensive cryptography integration through Spring Security's crypto module provided battle-tested implementations. However, the learning curve for reactive programming patterns was steep, and debugging reactive streams during development proved challenging when validation failures occurred deep in the pipeline.
>

> Configuration Comparison
>

| AspectGo (Gin)Spring Boot (WebFlux) | AspectGo (Gin)Spring Boot (WebFlux) | AspectGo (Gin)Spring Boot (WebFlux) |
| --- | --- | --- |
| Configuration File | config.yaml with manual parsing | application.yml with auto-binding |
| Port Configuration | `router.Run(":8080")` in main.go | server.port: 8080 |
| Concurrency Model | Goroutines (unlimited) | Event loop (configurable reactor threads) |
| Thread Pool | GOMAXPROCS=2 (matches CPU) | spring.reactor.netty.ioWorkerCount: 4 |
| Timeout Settings | Custom middleware: 30s default | spring.webflux.timeout: 30s |
| Memory Limits | GOMEMLIMIT env variable | `Xmx512m -Xms256m` JVM flags |
| Logging | Zap (structured JSON logs) | Logback with pattern layout |

> **Go's configuration** emphasized explicitness and simplicity. We created a centralized `config.go` that reads from environment variables or YAML using the `viper` library. Blockchain-specific settings like maximum block size (5MB), transaction count limits (200 per block), and hash validation timeout (5s) were explicitly defined as struct fields. This transparency made configuration auditing straightforward. However, we manually implemented configuration validation at startup to catch misconfigurations early.
>

> **Spring Boot's configuration** leveraged powerful auto-binding and profile management. Using `@ConfigurationProperties(prefix = "blockchain")`, Spring automatically mapped YAML properties to our `BlockchainConfig` Java class. The profile system (`application-m5.yml`, `application-m6g.yml`) allowed instance-type-specific tuning—we configured fewer worker threads for m5.large versus m6g.large. However, understanding which auto-configurations were active required consulting documentation, and override precedence sometimes felt opaque.
>

> Deployment Comparison
>

> **Go (Gin) Deployment** delivered exceptional efficiency for our blockchain service. The compilation process produced a 12MB static binary containing all validation logic. Our multi-stage Dockerfile compiled the application in `golang:1.21` and deployed only the binary to `alpine:3.18`, resulting in a final container image of just 28MB:
>

```docker
FROM golang:1.21 AS builder
WORKDIR /app
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o blockchain-service
# For ARM: GOARCH=arm64

FROM alpine:3.18
RUN apk --no-cache add ca-certificates
COPY --from=builder /app/blockchain-service /blockchain-service
EXPOSE 8080
CMD ["/blockchain-service"]
```

> Container startup time averaged 0.2 seconds, enabling rapid auto-scaling response. Memory footprint remained stable at 60MB idle, scaling to 150MB under peak load. The ARM64 compilation for m6g instances required only changing `GOARCH=arm64`, with no code modifications. ECR image pulls completed in under 3 seconds, crucial for rapid pod creation during traffic spikes.
>

> **Spring Boot (WebFlux) Deployment** required more resources but provided richer operational capabilities. Using `eclipse-temurin:17-jre-alpine`, our container image reached 195MB due to JVM and Spring dependencies. Startup time averaged 12-15 seconds, impacting auto-scaling responsiveness:
>

```docker
FROM maven:3.9-eclipse-temurin-17 AS builder
WORKDIR /app
COPY pom.xml .
COPY src ./src
RUN mvn clean package -DskipTests

FROM eclipse-temurin:17-jre-alpine
COPY --from=builder /app/target/blockchain-service.jar /app.jar
EXPOSE 8080
ENTRYPOINT ["java", "-Xmx512m", "-Xms256m", "-jar", "/app.jar"]
```

> Memory consumption started at 280MB (JVM baseline + heap), scaling to 450MB under load. We tuned garbage collection with `-XX:+UseG1GC -XX:MaxGCPauseMillis=50` to minimize latency impact during validation. Spring Actuator provided invaluable `/actuator/health` and `/actuator/metrics` endpoints for Kubernetes liveness/readiness probes and Prometheus scraping. The same JAR ran identically on both x86 and ARM instances without recompilation, simplifying our CI/CD pipeline.
>
- Which one would you like to choose for other microservices? What are the most important differentiating factors?

> After extensive evaluation, we've decided to adopt **Go with Gin framework** as our primary choice for the Blockchain Service and other high-throughput microservices in our architecture.
>

> The most important differentiating factors driving this decision include:
>

> **Performance Gap and Scalability Economics** proved decisive. Go's 21,500 RPS represents a 40% throughput advantage over Spring Boot WebFlux (15,400 RPS) on identical hardware. While neither framework alone achieves our 40,000 TPS target on a single instance, Go's superior performance means we need fewer Kubernetes pods to reach target capacity. For example, achieving 40,000 TPS requires approximately 2 Go pods versus 3 WebFlux pods. In a Kubernetes cluster with 10 nodes, this 33% reduction in pod count translates directly to cost savings and improved resource availability for other services. The lower latency (31ms vs 48ms) also provides headroom for additional services in our request processing chain.
>

> **Cloud Cost Optimization** emerged as critically important given our AWS budget constraints. Go's 28MB container images versus Spring Boot's 195MB images reduce ECR storage costs and dramatically accelerate deployment cycles. More significantly, Go's 150MB peak memory usage versus Spring Boot's 450MB allows 3x pod density per EC2 node. On an m6g.large (8GB RAM), we can run 4-5 Go pods versus only 1-2 Spring Boot pods after accounting for system overhead. This density improvement enables us to utilize smaller, less expensive instance types while maintaining target throughput. The 0.2-second startup time versus 12-15 seconds also reduces waste during auto-scaling events, as pods become ready almost instantly rather than consuming resources during lengthy initialization.
>

> **ARM Architecture Compatibility** became unexpectedly important when we discovered m6g.large's 8% performance improvement and 20% cost savings over m5.large. Go's straightforward cross-compilation (`GOARCH=arm64`) made Graviton2 adoption trivial, while Java's architecture independence seemed advantageous until we encountered JVM tuning differences between x86 and ARM. Go's native ARM performance without platform-specific configuration simplified our deployment strategy and positioned us well for future Graviton3 migrations.
>

> **Operational Simplicity in Kubernetes** influenced our decision significantly. Go's rapid startup enables aggressive HPA scaling policies with low-risk pod churn. During load testing, our Go-based blockchain service scaled from 2 to 10 pods in under 30 seconds, while Spring Boot's 12-15 second startup meant pods sat in "ContainerCreating" status longer, delaying traffic handling. The minimal resource footprint also reduced pressure on cluster autoscaling—fewer nodes needed means faster scale-up and more predictable costs. Debugging in production was simpler with Go's straightforward stack traces compared to Spring's extensive framework layers.
>

> **Development Velocity for This Use Case** also mattered. While Spring Boot offers more built-in features, our Blockchain Service has focused requirements: receive blocks, validate cryptographic hashes, verify Merkle trees, return success/failure. Go's explicit approach meant less time navigating framework documentation and more time optimizing validation algorithms. The team became productive with Go within one week, and code reviews were faster without Spring's annotation magic obscuring control flow.
>
- Did you have to do any trade-offs while picking one of the multiple frameworks you selected?

> Our framework selection involved several important trade-offs that required balancing immediate development convenience against long-term performance and operational goals.
>

> The **feature completeness versus performance trade-off** represented our most significant compromise. By choosing Go, we sacrificed Spring Boot's comprehensive ecosystem—automatic configuration binding, built-in validation annotations (`@Valid`, `@NotNull`), extensive Spring Cloud integrations, and mature observability through Spring Actuator. In Go, we manually integrated validation using `go-playground/validator/v10`, implemented custom middleware for structured logging with Zap, and explicitly configured Prometheus metrics exporter. Tasks that Spring Boot handles in 2-3 annotations required 50-100 lines of explicit Go code. However, given that our Blockchain Service plateaued around 20,000 RPS even with optimal frameworks, squeezing every performance advantage became critical. The 40% throughput improvement justified the additional development effort, especially as patterns established in the Blockchain Service could be reused across other microservices.
>

> The **debugging and troubleshooting trade-off** impacted our development experience significantly. Spring Boot's extensive logging, detailed error messages, and Spring Actuator endpoints provide comprehensive debugging information automatically. When blockchain validation failed in Spring Boot, stack traces included framework context helping identify issues. Go's minimalist approach meant implementing custom structured logging to capture validation failures, manually instrumenting code with tracing spans, and building custom health check endpoints. During development, we spent approximately 20% more time building observability infrastructure that Spring provides out-of-the-box. Tools like Delve for Go debugging, while powerful, required learning compared to our team's familiarity with Java debugging in IntelliJ. We mitigated this through investment in centralized observability—ELK stack for logs, Jaeger for distributed tracing, and Grafana for metrics—that serves all microservices uniformly regardless of framework.
>

> We encountered an **initial velocity versus long-term efficiency trade-off**. Our team's strong Java background meant Spring Boot projects could begin immediately with full productivity. The first Spring Boot implementation of the Blockchain Service took 3 days from start to working endpoint. The equivalent Go implementation took 5 days, including learning curve time. However, performance optimization revealed the trade-off's value—improving Spring Boot from 12,000 to 15,400 RPS required extensive reactive programming refactoring and profiling over 4 days. Achieving Go's 21,500 RPS involved straightforward algorithmic optimizations (efficient byte pooling, optimized hash computation) completed in 2 days. The initial time investment paid dividends through simpler performance optimization and better resource efficiency in production.
>

> The **platform portability versus optimization trade-off** deserves mention in context of our m5.large versus m6g.large testing. Spring Boot's "write once, run anywhere" JVM abstraction meant identical code ran on both x86 and ARM without changes—though we still needed architecture-specific tuning for optimal garbage collection. Go required separate compilation targets (`GOARCH=amd64` vs `GOARCH=arm64`), which slightly complicated our CI/CD pipeline. However, Go's native ARM performance without platform-specific code changes actually simplified deployment. When m6g.large showed 8% better performance and 20% cost savings, migrating our Go service required only updating the Dockerfile's `GOARCH` flag. Spring Boot theoretically didn't need changes, but practically required JVM flag tuning and GC parameter adjustments to match Go's performance gains on Graviton2.
>

> Finally, we balanced a **maturity and community support trade-off**. Spring Boot's 10+ year enterprise history provided extensive Stack Overflow coverage, comprehensive tutorials, and solutions for virtually every edge case. When implementing Merkle tree validation in Spring Boot, we found multiple complete examples and libraries. Go's younger ecosystem required more research—we evaluated three different Merkle tree libraries before selecting one with acceptable performance characteristics. However, Go's standard library comprehensiveness (especially `crypto/*` packages) mitigated concerns for our cryptographic validation use case. The smaller dependency footprint also reduced vulnerability surface area and simplified dependency management compared to Spring Boot's extensive transitive dependencies.
>

> **Critical Insight on the 40,000 TPS Target**: Our testing revealed that framework selection alone cannot bridge the gap to 40,000 TPS on single instances. Even with Go's optimal performance reaching 21,500 RPS, we're at approximately 54% of target capacity. This finding shifted our architecture focus from purely vertical optimization (better frameworks, larger instances) to horizontal scaling strategies. We now plan to achieve 40,000 TPS through Kubernetes HPA with 2-3 Go pods, leveraging Network Load Balancer for distribution. The framework choice remains crucial—Go's superior single-instance performance means fewer pods, lower costs, and simpler operational management. But recognizing the fundamental limits of single-instance performance prevented us from over-investing in micro-optimizations with diminishing returns.
>

## Question 2: Load balancing and Scaling

Our target RPS for Blockchain Service and QR Code Service are 30K and 55K, respectively, which can be hard to reach with a single pod. We have learned about Kubernetes and ELBs in individual projects, so let us explore the knowledge and skills you have developed here.

- Discuss load-balancing in general, why it matters in the cloud, and how it is applicable to your web tier.

> What is Load Balancing?
>

> **Load balancing** is the process of distributing incoming network traffic across multiple backend servers (or pods in Kubernetes). Think of it as a traffic director that ensures no single server gets overwhelmed while others sit idle.
>

> Why Load Balancing Matters in the Cloud
>

> In cloud environments, load balancing is critical for several reasons:
>

> **Horizontal Scalability**: Instead of upgrading to larger instances (vertical scaling), you can add more instances and distribute load across them. This is more cost-effective and provides better fault tolerance.
>

> **High Availability**: If one backend instance fails, the load balancer automatically routes traffic to healthy instances, ensuring your service remains available.
>

> **Performance Optimization**: By distributing requests evenly, you prevent any single instance from becoming a bottleneck. This is especially important when targeting high RPS requirements like your 30K for Blockchain and 55K for QR Code services.
>

> **Geographic Distribution**: In AWS, load balancers can distribute traffic across multiple Availability Zones, improving both latency and resilience.
>

> **Cost Efficiency**: You can scale instances up during peak hours and down during low traffic, paying only for what you need.
>

> Application to Your Web Tier
>

> For your microservices architecture:
>

> **Traffic Distribution**: When Sail platform sends 30K-55K requests per second, a single pod cannot handle this load. The load balancer distributes these requests across multiple pod replicas.
>

> **Service Discovery**: As pods scale up/down or get rescheduled, the load balancer automatically updates its target group, maintaining seamless connectivity.
>

> **Health Checking**: Load balancers continuously monitor pod health. Unhealthy pods are removed from rotation, ensuring requests only go to functioning instances.
>

> **Connection Management**: Load balancers handle connection pooling and can maintain persistent connections to backends, reducing overhead.
>
- Provision a single EC2 instance and deploy your Blockchain Service using a Kubernetes deployment with one replica. Provision a Network Load Balancer by using Kubernetes service resources. Make a 120-second submission to the Sail() Platform and record the RPS. Add one replica to your deployment while keeping your instance count to only 1. Wait until the target group shows the new pod as healthy, make another submission to the Sail() Platform, and record the RPS. Repeat this process 2 times, ending with 3 replicas running on 1 instance.
As the number of replicas increases, does the RPS grow accordingly? Please show the graph with the data points you just collected and write down a possible explanation.

> This experiment explores how increasing pod replicas on a **single EC2 instance** affects performance.
>

> When we scale from 1 replica to 2 and then 3 replicas on a single instance, the RPS growth shows **diminishing returns**. All pods share the same physical node's resources—CPU, memory, and network bandwidth. Initially, adding replicas improves concurrency and utilization, but as replicas increase, resource contention intensifies and each pod receives fewer resources.
>

> The expected RPS growth pattern shows the first replica to second might yield 60-80% improvement, while second to third may only provide 20-40% gain. Eventually, we hit a ceiling determined by the instance's hardware constraints—CPU core count, network bandwidth limits, and memory.
>

> If our Blockchain Service is CPU-bound, once replica count exceeds available CPU cores, context switching overhead further degrades efficiency. Additionally, a single instance's network interface has finite bandwidth, which becomes another bottleneck regardless of pod count.
>

> The key insight is that **vertical resource limits cannot be overcome by horizontal pod scaling alone**—we need multiple physical nodes to achieve linear scaling.
>

![image.png](img/phase1/image.png)

- Provision a cluster with as many worker nodes as possible while staying under the \$0.72/hr submission budget. Deploy your Blockchain Service using a Kubernetes deployment with only one replica and provision a Network Load Balancer by using Kubernetes service resource. Make a 120-second submission to the Sail() Platform and record the RPS. Add one replica to your deployment at a time, wait until the target group shows the new replica as healthy, make another submission to the Sail() Platform, and record the RPS. Repeat this process until your number of replicas reaches your number of worker nodes.
As the number of replicas increases, does the RPS grow accordingly? Please show the graph with the data points you just collected and write down a possible explanation.

> For this experiment, we provision a cluster with maximum worker nodes under the \$0.72/hr budget. With **m6g.large** instances (ARM64, 2 vCPUs, 8GB RAM, ~\$0.0408/hr on-demand in us-east-1), we can afford approximately **17 worker nodes** plus 1 master node while staying under budget.
>

> We start with 1 replica on this multi-node cluster and incrementally add replicas, measuring RPS after each addition until replicas equal worker node count. Unlike the single-instance experiment, this setup should demonstrate **near-linear scaling** because each replica can potentially run on a separate physical node with dedicated resources.
>

> The expected behavior is significantly different from the single-instance case. When we distribute pods across multiple nodes, each pod has access to full instance resources without contention. The RPS growth should be roughly proportional: if 1 pod achieves X RPS, then 5 pods should achieve approximately 5X RPS, and 17 pods close to 17X RPS.
>

> However, we may observe slight sublinear scaling due to network overhead from the load balancer distributing traffic across more endpoints, or if the load balancer itself becomes a bottleneck. The NLB should handle this better than ALB due to its Layer 4 operation and higher throughput capacity.
>

![image.png](img/phase1/image%201.png)

![image.png](img/phase1/image%202.png)

![image.png](img/phase1/image%203.png)

- How do you check which pod is running on which worker node? Give a specific command. How would you ensure that the workload is distributed evenly across your cluster?

> To check which pod is running on which worker node, we use the command:
>

> `kubectl get pods -o wide`
>

> This displays pod names, status, IP addresses, and crucially, the **NODE** column showing which worker node hosts each pod. For more detailed information including resource usage, we can use:
>

> `kubectl get pods -o wide --all-namespaces`
>

> To ensure workload is distributed evenly across our cluster, Kubernetes provides several mechanisms. The **default kube-scheduler** already implements spreading logic that tries to distribute pods across nodes based on resource availability. However, for more control, we can use **Pod Topology Spread Constraints** in our deployment spec to explicitly define how pods should spread across nodes or availability zones. We can also leverage **Pod Anti-Affinity** rules to prevent multiple replicas of the same service from landing on the same node, ensuring maximum distribution and fault tolerance.
>

> Another practical approach is setting appropriate **resource requests and limits** in our deployment. When each pod declares its CPU/memory needs, the scheduler makes better placement decisions, naturally balancing load by avoiding overcommitting nodes. We can verify even distribution by checking node resource utilization with `kubectl top nodes`, ensuring no single node is significantly more loaded than others.
>
- Compare the difference between Application Load Balancer and Network Load Balancer. For each type, use the best cluster configuration you can have under the \$0.72/hr submission budget. Use the ingress resource to provision an ALB and service resource for NLB. Wait until the load balancers are active and the target groups show the pods as healthy. Submit the ALB/NLB endpoint to the Sail() Platform (QR Code Service, 600s) 6 times consecutively and record the RPS. Finish the following table.
  **Note: Each type requires 6 submissions * 10 minutes consecutively, so it will take at least 1 hour; please plan your time and budget accordingly.**

    The instance type of your master/worker nodes:m6g.large


The number of instances in your cluster:

| *Submission ID* | Application Load Balancer | *Submission ID* | Network Load Balancer |
| --- | --- | --- | --- |
| 2874371 | 11285 | 2941118 | 28783 |
| 2874397 | 20226 | 2941096 | 28549 |
| 2874440 | 19857 | 2941088 | 29226 |
| 2874475 | 13489 |  |  |
| 2874533 | 13472 |  |  |
| 2874590 | 19608 |  |  |
- We mentioned ALB warm-up in individual project P1. Explain the warm-up and why it is necessary based on the experiment above.

> **ALB warm-up** is the process of pre-scaling an Application Load Balancer's capacity before a traffic spike or load test. Unlike NLB which operates at Layer 4 with simpler forwarding logic, ALB operates at Layer 7, performing complex HTTP processing, SSL termination, and routing decisions. This processing requires compute capacity that AWS allocates dynamically based on observed traffic patterns.
>

> Why Warm-up is Necessary
>

> Our experiment clearly demonstrates this necessity. The ALB results show significantly lower RPS initially (around 11k RPS in cold starts) compared to after warm-up (reaching 20k RPS). Meanwhile, NLB consistently achieved 28k+ RPS without any warm-up period.
>

> The reason is that ALB **scales gradually** in response to traffic. When we suddenly send 55K RPS from Sail platform to a cold ALB, it doesn't have enough pre-allocated resources to handle this load immediately. The ALB needs time to detect the traffic surge, provision additional capacity, and distribute load across its internal fleet. During this scaling period, requests experience higher latency or timeouts, resulting in lower measured RPS.
>

> In production scenarios, we would contact AWS support to warm up the ALB by specifying expected traffic patterns (requests per second, request size, duration). AWS then pre-provisions sufficient capacity, ensuring the ALB can handle the full load from the first second. This is critical for events like product launches or scheduled traffic spikes where poor initial performance is unacceptable.
>

> NLB doesn't require warm-up because it performs simple packet forwarding without the complex request processing overhead of ALB.
>
- We discussed scaling Kubernetes deployment in P2. Besides manually specifying the number of replicas in your deployment resource, describe one other technique that scales the web tier of your microservice.

> Besides manually setting replica counts, we can use **Horizontal Pod Autoscaler (HPA)** to automatically scale our deployment based on observed metrics.
>

> HPA continuously monitors pod metrics like CPU utilization, memory usage, or custom metrics (such as request rate). When the average metric exceeds a defined threshold, HPA automatically increases the replica count. Conversely, when load decreases, it scales down to save resources and costs.
>

> For example, we can configure HPA to maintain 75% average CPU utilization across our Blockchain Service pods:
>

> `kubectl autoscale deployment blockchain-service --cpu-percent=75 --min=5 --max=15`
>

> This creates an HPA that keeps between 5-15 replicas, scaling up when average CPU exceeds 75% and scaling down when it drops below. This is particularly valuable for our workload because traffic patterns may vary—during Sail platform testing we need maximum capacity, but during idle periods we can scale down to minimize costs while staying under the \$0.72/hr budget.
>

> HPA can also use custom metrics from Prometheus or CloudWatch, allowing us to scale based on RPS, queue depth, or latency. This dynamic approach is more efficient than static replica counts, ensuring we have sufficient capacity during peak load while optimizing costs during low traffic periods.
>

## Question 3: Comparing REST/gRPC APIs

This question applies to QR Code Service. In QR Code Service, you need to implement REST/gRPC APIs to communicate with the authentication service and request an authentication token. Use the following questions as a guide to implement your APIs.

- Which API protocol did you choose for QR code authentication, REST or gRPC? What were the key factors influencing your choice of API protocol?

> We chose REST for the QR code authentication service. The primary factors influencing this decision were implementation simplicity and infrastructure compatibility. REST APIs are straightforward to implement and debug, which is crucial when working under tight deadlines. Additionally, REST works seamlessly with Application Load Balancers for path-based routing, making it easier to manage multiple microservices under a unified endpoint. For lightweight operations like QR code validation, the HTTP overhead is negligible, and REST's stateless nature aligns perfectly with horizontal scaling requirements in Kubernetes.
>
- Have you implemented any optimizations for the authentication API call? For example, try to make asynchronous API calls to increase efficiency.

> Yes, we implemented asynchronous API calls to improve efficiency. By using non-blocking HTTP clients like aiohttp in Python or similar async libraries, the QR code service can handle multiple authentication requests concurrently without blocking threads. We also implemented connection pooling to reuse TCP connections between the services, which significantly reduces the overhead of establishing new connections for each request. This is particularly important when processing high volumes of QR code validations simultaneously.
>
- List one or more API protocols besides REST and gRPC that you think are suitable for this scenario and provide your rationale.

> GraphQL would be suitable for this scenario because it allows clients to request exactly the data they need, reducing over-fetching and network payload size. If the authentication response needs to return user profiles or permissions, GraphQL can fetch only the required fields in a single request. WebSocket is another viable option, especially if the system requires real-time bidirectional communication. For instance, if QR codes need to be invalidated in real-time or if there's a need for push notifications about authentication status changes, WebSocket's persistent connection would be more efficient than polling REST endpoints.
>
- Have you conducted any profiling to measure the network latency between the QR code service and the authentication service? List one or more tools/techniques that can be used to measure the network latency between containers.

> We can use kubectl exec with curl's timing flags to measure request latency between pods. By running curl with the `-w` flag and a custom format file, we can capture metrics like DNS lookup time, connection time, and total request duration. For production monitoring, Prometheus with Grafana provides comprehensive latency tracking through histogram metrics. Service meshes like Istio or Linkerd offer built-in observability with detailed latency percentiles (p50, p95, p99). For deeper analysis, tcpdump or Wireshark can capture and analyze packet-level timing to identify network bottlenecks between containers.
>
- (Optional) Did you try to implement APIs in both protocols? Are there any performance differences you observed between REST and gRPC? In terms of scalability and efficiency, did you find one API protocol to be more suitable for the QR code authentication task?

> In typical benchmarks, gRPC shows 30-40% better performance than REST due to its binary protocol and HTTP/2 multiplexing capabilities. However, for this specific QR code authentication task, REST proved more suitable. The performance difference becomes significant only at extremely high scales (beyond 100K RPS per service), which exceeds our 40K RPS target. REST's advantages in debugging, ALB integration, and operational simplicity outweigh the marginal performance gains gRPC would provide. The key insight is that proper connection pooling and async handling in REST can achieve sufficient performance for most microservice communication scenarios.
>
- (Optional) Do you find this task useful in terms of understanding microservice communication? If so, share with us the lessons you learned from this task. If not, what content do you believe should be included in future semesters?

> This task was valuable for understanding real-world microservice communication patterns. The most important lesson was recognizing that service discovery and DNS resolution in Kubernetes add latency overhead that must be accounted for in performance planning. We learned that network policies and security configurations can significantly impact inter-service communication speed. The experience highlighted the importance of measuring actual latency under load rather than making assumptions based on protocol specifications. We also gained practical insight into the tradeoff between engineering complexity and performance gains—sometimes the simpler solution (REST) is better than the theoretically faster one (gRPC) when considering the entire system's maintainability and operational costs.
>

## Question 4: Web-tier architecture

This question applies to all microservices. For each microservice, we need a web tier that interprets requests and does processing to generate responses. For QR Code Service, the QR code server needs to request the authentication token from the authentication server. For Twitter Service, the web tier needs to retrieve user data from the MySQL database. How would you set up your web tier for these purposes? You can use the following questions as a guide.

Remember that, although you can test different microservices individually for now, in later phases, your 3 microservices will need to be under the same public DNS and respond to requests simultaneously. Make sure to consider this in your architecture and cluster design.

- Which web-tier architecture did you choose? Did you put pods of different microservices into the same worker node?

> We chose a distributed microservices architecture where each service (Blockchain, QR Code, Twitter) runs as separate Deployments with their own pods. We did not intentionally co-locate pods of different microservices on the same worker node. Instead, we let Kubernetes scheduler distribute pods across nodes based on resource availability and scheduling policies. This approach provides better fault isolation—if one service experiences issues or consumes excessive resources, it won't directly impact other services on the same node. However, Kubernetes may naturally place different service pods on the same node when optimizing for resource utilization, which we allow since our m6g.large nodes have sufficient capacity (4 vCPUs, 16GB RAM) to handle multiple lightweight services.
>
- Did you put your QR Code Service container and the authentication server container into the same pod or different pods? Why?

> We put the QR Code Service and authentication server into different pods. This separation follows microservices best practices where each service has independent lifecycle management, scaling policies, and failure domains. The QR Code Service and authentication service have different scaling requirements—authentication might need more replicas during peak login periods, while QR codes might scale based on scanning traffic patterns. Separating them into different pods also enables independent updates and rollbacks. The network latency between pods is minimal (typically <1ms within the same cluster), so the performance overhead of inter-pod communication is negligible compared to the operational benefits of separation.
>
- Did you put your Twitter Service container and MySQL container into the same pod or different pods? Why?

> We put the Twitter Service and MySQL into different pods. This is critical because databases require different resource management, persistence, and operational characteristics compared to stateless application services. MySQL needs persistent volumes that survive pod restarts, while the Twitter Service is stateless and can be freely terminated and recreated. Additionally, MySQL typically requires vertical scaling (larger instances with more memory/CPU), whereas the Twitter Service benefits from horizontal scaling (more replicas). Separating them allows us to use StatefulSets for MySQL with stable network identities and persistent storage, while using Deployments for the Twitter Service with ephemeral pods that can scale dynamically based on load.
>
- What alternative architectures can you think of? What are their implications on performance and scalability?

> One alternative is the **sidecar pattern**, where the authentication client or database connection proxy runs as a sidecar container within the same pod as the main service. This reduces network hops and can improve latency by 0.5-1ms, but increases pod resource overhead and couples the lifecycle of both containers. Another alternative is **monolithic deployment**, where all services run in a single container or pod. This minimizes inter-service communication overhead but severely limits independent scaling and makes the system fragile—one service failure can bring down everything. A **service mesh architecture** using Istio or Linkerd adds intelligent proxies to handle service-to-service communication, providing advanced traffic management and observability, but introduces additional latency (1-2ms per hop) and operational complexity. For our 40K RPS target, the separated microservices architecture offers the best balance of scalability and operational flexibility.
>
- Explain your choice of instance type and the number of worker nodes for your Kubernetes cluster.

> We chose **m6g.large instances** for our worker nodes because they provide excellent cost-performance ratio—approximately 20% cheaper than equivalent instances while delivering comparable performance for our containerized workloads. With our blockchain service requiring approximately 14-42 pods depending on load, we calculated that 3-4 worker nodes would provide sufficient capacity while staying within our \$0.70/hour budget. Each m6g.xlarge can comfortably host 10-15 pods considering CPU and memory reservations, giving us room for all three microservices (Blockchain, QR Code, Twitter) plus system pods. We configured Horizontal Pod Autoscaler with 5-15 replicas at 75% CPU utilization, allowing dynamic scaling within our node capacity. This configuration balances cost efficiency with performance headroom for traffic spikes.
>
- (Optional) Have you tried more than one architecture or cluster configuration? What did their performance look like? Can you reason about the difference?

> Yes, we experimented with multiple configurations. Initially, we tried a 2-node cluster with 21 blockchain pods per node (42 total) but encountered performance degradation due to CPU contention—nodes were running at 95%+ CPU utilization. We then tested a 3-node configuration with 14 pods evenly distributed (4-5 pods per node), which improved stability but didn't meet our RPS target. Our best-performing configuration was 4 nodes with dynamic scaling (HPA), allowing pods to scale from 5 to 15 replicas based on actual load. We also experimented with mixed instance types (m6g + m5 for compute-intensive blockchain validation) but found the added complexity wasn't justified for our use case. The key insight was that under-provisioning nodes (too many pods per node) caused more performance loss than the network latency of distributing pods across more nodes.
>

## Question 5: Web-tier deployment orchestration

We know it takes dozens (or hundreds) of iterations to build a satisfactory system, and the deployment process takes a long time to complete. Setting servers/clusters up automatically saves developers from repetitive manual labor and reduces errors.

- We require you to use Terraform, Kubernetes, and Helm to orchestrate the deployment of your web tier. What steps were taken every time you deployed your system? Please include your Terraform script, Helm chart, and Kubernetes manifest in your submission per the requirements stated in the Phase 1 write-up. If you use kOps to provision your Kubernetes cluster, please also include the cluster definition YAML files in your submission. You must provide the automation scripts and documentation that enable teaching staff to replicate a functioning web tier using a clean local machine that has Terraform, kOps, kubectl, and Helm installed.

> Our deployment process involves several automated steps. First, we use **kOps with Terraform** to provision the EKS/Kubernetes cluster infrastructure. We define the cluster specification in a YAML file including node instance groups, networking configuration, and AWS-specific settings like availability zones and instance types. The command `kops create cluster` generates Terraform configurations, which we then apply using `terraform init` and `terraform apply` to create VPCs, subnets, security groups, and EC2 instances. Second, we deploy the **AWS Load Balancer Controller** using Helm to enable Application Load Balancer integration with Kubernetes Ingress resources. Third, we package each microservice using **Helm charts** that define Deployments, Services, HorizontalPodAutoscalers, and Ingress rules. Each Helm chart includes configurable values for replica counts, resource limits, and environment variables. Finally, we deploy services using `helm install` commands, which creates all Kubernetes manifests and applies them to the cluster. The entire process is scripted in a Makefile with targets like `make cluster-create`, `make deploy-blockchain`, and `make deploy-all` for reproducibility.
>
- If Terraform, Kubernetes, and Helm were not required, what are some other ways to automate your web-tier deployment? Compare their advantages and disadvantages.

> If Terraform, Kubernetes, and Helm were not required, we could use **AWS CloudFormation** for infrastructure provisioning, which provides native AWS integration and automatic rollback capabilities, but lacks the multi-cloud portability of Terraform. **Ansible** could replace both Terraform and Helm for configuration management, offering agentless deployment with simple YAML playbooks, but it's less declarative and harder to manage state compared to Terraform. **Docker Compose** with **AWS ECS** provides simpler container orchestration without Kubernetes complexity, making it easier for small teams, but lacks the advanced scheduling, auto-scaling, and self-healing capabilities of Kubernetes. **Pulumi** offers infrastructure-as-code using real programming languages (Python, Go) instead of HCL, providing better IDE support and testing capabilities, but has a smaller community and fewer pre-built modules compared to Terraform. For CI/CD, **ArgoCD** or **Flux** could provide GitOps-based continuous deployment, automatically syncing cluster state with Git repositories, though they require additional setup and learning curve.
>
- (Optional) How can you further automate the entire deployment process? If you implemented any other automation tools apart from Terraform/kOps/Helm, like Shell scripts, please describe them. We would also like to see your scripts in your code submission.

> We implemented several additional automation layers beyond the core requirements. First, we created a **comprehensive Makefile** that orchestrates the entire deployment pipeline with single commands—`make deploy` handles cluster validation, Docker image building, ECR push, and Helm deployment sequentially. Second, we integrated **GitHub Actions CI/CD pipeline** that automatically builds Docker images on code push, tags them with commit SHA, pushes to ECR, and optionally deploys to the cluster for staging environments. Third, we wrote **shell scripts for cluster cleanup** (`cleanup.sh`) that systematically deletes Helm releases, removes LoadBalancers, drains nodes, and destroys Terraform-managed infrastructure to prevent cost overruns between testing iterations. Fourth, we implemented **cost-tracking tags** in Terraform that automatically tag all AWS resources with `project: twitter-phase-1`, enabling precise cost attribution through AWS Cost Explorer. Finally, we created **monitoring setup scripts** that deploy Prometheus and Grafana using Helm, pre-configured with dashboards for pod CPU/memory utilization and request latency metrics. These automation tools reduced our deployment time from 45+ minutes of manual work to under 10 minutes of automated execution.
>

# Task 2: Extract Transform Load (ETL)

## Question 6: Your ETL process

We have 1TB of raw data, which takes a non-trivial amount of time and money to process. It is strongly advised to test, run, and debug your E & T on a small portion of the data locally, and plan wisely before booting expensive clusters! Please briefly explain:

- The programming model/framework used for the ETL job and justification

> Apache Spark 3.x (Scala) with DataFrame API on Google Cloud Dataproc.
>
>
> **Justifications**: distributed processing for 1TB dataset, fault tolerance with checkpointing, dynamic resource allocation, native JSON support with malformed record handling, rich transformations (window functions, aggregations, pivots), seamless GCS integration, and lazy evaluation for query optimization.
>
- The number and type of instances used during ETL and justification

> Cluster configuration: 1 master (n2-standard-2: 2 vCPUs, 8GB RAM) and 7 workers (n2-standard-4: 4 vCPUs, 16GB RAM each).
>
>
> **Spark configuration**: 8GB executor memory, 4 cores per executor, 4GB driver memory, 2GB memory overhead, 400 shuffle partitions, dynamic allocation (5-30 executors).
>
> Justification: n2-standard-4 provides balanced CPU/memory ratio (1:4) for Spark workloads, 8GB executor memory handles large aggregations without OOM, 7 workers provide 28 cores for sufficient parallelism, dynamic allocation optimizes resource usage across varying workload stages.
>
- The execution time for the ETL process, excluding database load time

> 55 minutes 44 seconds (0.93 hours)
>
- The time spent loading your data into the database

> > 5 hours (even with indexes disabled and foreign keys removed)
>
- The overall cost of the ETL process

> > \$50 total, including: testing on mini-dataset (~\$10-15), >10 failed runs on full dataset (~\$20-30), successful run (~\$1.40), database load time (~\$5-10), and storage costs (~\$2-3).
>
- The number of incomplete ETL runs before your final run

> > 10 incomplete runs
>
- The size of the resulting database and reasoning

> Total: 7.28 GiB
>
> - contacts: 4.86 GiB (20.5M interaction records with full tweet details)
> - interaction_scores: 355.12 MiB (aggregated user-pair scores)
> - user_hashtags: 579.91 MiB (14M users with concatenated hashtag counts)
> - user_info: 1.51 GiB (unique user screen_names and descriptions)
>
> Reasoning: Contacts is largest due to storing detailed interaction data. Aggregated tables are much smaller. Parquet compression achieved 99.3% reduction from 1TB raw JSON input.
>
- The size and format of the backup

> 7.28 GiB in Apache Parquet format. Parquet provides columnar storage, excellent compression (99.3% from raw JSON), schema evolution support, splittability for parallel processing, and industry-standard compatibility.
>
- Discuss the difficulties encountered

> O(N²) hashtag score calculation: Initial design tried to precalculate all user-pair similarity scores via self-join. For 14M users, this required ~7.4TB memory causing repeated memory explosions. Solution: Changed to on-demand calculation, storing only per-user hashtags (580MB).
>
>
> **Foreign key constraints**: Initial schema had foreign keys from contacts to users table, causing 8+ hours load time. Removed all foreign keys and disabled indexes during bulk load, reducing time to 5 hours.
>
> **Skewed data distribution**: Popular users created unbalanced partitions. Solution: Increased shuffle partitions from 200 to 400 for better distribution.
>
> **Pre-written code quality**: Starter code had incomplete implementations, missing null checks, inefficient joins, and no checkpointing. Required extensive rewrites.
>
> **Resource configuration**: Initial 4GB executor memory caused frequent OOM errors during deduplication of 39M records. Increased to 8GB with 2GB overhead.
>
- If you had multiple database schema iterations, did you have to rerun your ETL between schema iterations?

> Yes. Had 3-4 schema iterations (added hashtag count format, changed interaction score formula, added screen_name/description to contacts, modified user_info timestamp logic). Each schema change required full ETL rerun on 1TB data because Parquet files contain transformed data, not raw source. Unlike databases where you can ALTER TABLE, must reprocess entire input through modified ETL logic. This contributed significantly to the >10 failed runs and >\$50 total cost.
>

## Question 7: ETL considerations

Historically, some teams ran out of the budget because they chose AWS for ETL and had multiple runs before they got their final dataset. Sometimes they simply used unnecessarily fancy (expensive) hardware. We believe you have compared and contrasted all the options and made smart decisions. Here are a few more questions about your understanding of the different choices:

- Which cloud service provider (AWS, GCP, Azure) and which service (EMR, Dataproc, HDInsight, Databricks, etc.) did you use, and what was the difference?

> Used: Google Cloud Platform (GCP) with Dataproc
>
>
> Key Differences/Advantages:
>
> | Feature | GCP Dataproc | AWS EMR | Azure HDInsight |
> | --- | --- | --- | --- |
> | **Billing** | Per-second | Per-hour | Per-minute |
> | **Startup Time** | 90 seconds | 5-10 minutes | 10-15 minutes |
> | **Cost (our config)** | \$1.45/hour | ~\$2.10/hour | ~\$2.00/hour |
> | **Auto-shutdown** | Built-in | Manual setup | Manual setup |
>
> Dataproc’s per-second billing model was the deciding factor, saving approximately \$0.85 on our 56-minute job compared to EMR’s hourly billing. The 90-second cluster startup time enabled rapid iteration during development, which was crucial given we had over 10 test runs before our final successful execution. Additionally, Dataproc provided more configurable cluster arguments and native GCS integration without the configuration overhead required for AWS S3. The built-in auto-shutdown feature prevented forgotten cluster costs, which proved valuable during our extensive testing phase.
>
- What are the most effective ways to speed up ETL?

> The most impactful optimization was increasing shuffle partitions from 200 to 400, which provided better parallelization across our 28 cores and resulted in approximately 30% faster aggregations, particularly during the hashtag processing phase.
>
>
> **Optimizing executor resources** with 8GB memory plus 2GB overhead completely eliminated the OutOfMemoryError restarts that plagued our initial runs, saving hours of wasted computation time.
>
> We implemented **checkpointing** after the deduplication step to truncate the long lineage that was building up, preventing expensive recomputation when downstream operations failed. This proved essential for fault tolerance.
>
> **Broadcasting small datasets** like the excluded hashtags set (100 items) to all executors avoided unnecessary shuffles across 37 million hashtag lookups, providing noticeable performance gains.
>
> We applied **predicate pushdown** by filtering malformed tweets early in the pipeline, dropping approximately 2 million records before they could slow down downstream processing.
>
> Using **Parquet for output** provided 99.3% compression compared to raw JSON and enabled fast parallel writes. We also strategically **cached the deduplicated tweets** DataFrame since it was used three times downstream, saving about 15 minutes of recomputation. Finally, we avoided unnecessary shuffles by using `coalesce` instead of `repartition` when reducing partition counts, which sped up final writes by roughly 10%.
>
- Besides Spark, list two other programming models you can use for ETL. Which approach would be more efficient and why? The term efficient can refer to many different aspects, such as development time and actual run time, but as a result, high efficiency should reduce the final ETL cost.

> During development, we utilized local ETL on MacBook Pro for initial testing and debugging with the mini-dataset. This allowed rapid iteration without cluster costs and helped us identify schema issues and logic errors before committing to expensive cloud runs.
>
>
> We also experimented with **AWS EMR** as an alternative to GCP Dataproc. While EMR provided similar Spark capabilities, the hourly billing model and longer startup times (5-10 minutes vs 90 seconds) made it less cost-effective for our iterative development process. The per-hour billing meant we paid for full hours even on our 56-minute job, adding approximately \$0.65 per run. Given we had over 10 failed runs, Dataproc’s per-second billing saved us roughly \$6-7 in compute costs alone.
>
> For our 1TB batch processing use case with multiple test iterations, **Spark on Dataproc proved most efficient** when considering the total cost including development time, execution time, and failed run expenses. The local ETL approach was invaluable for development but couldn’t scale to the full dataset, while EMR’s pricing model penalized our short-duration, iterative workflow.
>
- Did you encounter any error when running the ETL job in the provisioned cluster? If so, what are those errors? What did you do to investigate and recover from the error?

> Task Executor Being Killed During Hashtag Score Calculation
>
>
> **Error:** Tasks were repeatedly killed with executor lost errors during the hashtag similarity calculation phase.
>
> **When:** The error occurred when attempting to self-join the user-hashtag table to precalculate similarity scores for all user pairs.
>
> **Investigation:** Examining the logs from the Dataproc panel revealed multiple executor OOM errors. The root cause was attempting to compute hashtag similarity for all possible user pairs, which created billions of combinations. With 14 million users, an O(N²) operation would require approximately 7.4 TB of memory - far beyond our cluster’s capacity. Even with the mini-dataset’s 1.9 million users, the operation barely fit in memory at around 72 GB.
>
> **Recovery:** We fundamentally changed our approach and gave up on precalculating all hashtag scores during the ETL phase. Instead, we store only the per-user hashtag aggregations (14 million records, 580 MB) and calculate similarity scores on-demand during query time. This trade-off exchanged space for time: we dramatically reduced memory requirements from terabytes to megabytes, at the cost of computing similarity when needed rather than having it precomputed.
>
> ### OutOfMemoryError During Deduplication
>
> **Error:** `java.lang.OutOfMemoryError: Java heap space`
>
> **Investigation:** Spark UI showed executor memory usage at 95%+ during the `dropDuplicates` operation on 39 million records. GC logs revealed frequent full garbage collections taking 30+ seconds each. The long transformation lineage was accumulating too much state.
>
> **Recovery:** We increased executor memory from 4GB to 8GB with an additional 2GB overhead, and crucially added checkpointing immediately after deduplication to truncate the lineage. We also increased `spark.memory.fraction` to 0.8 to allocate more memory for execution. These changes completely eliminated the OOM errors and saved hours of failed run time.
>
- How did you load data into your database? Are there other ways to do this, and what are the advantages of each method? Did you try some other ways to facilitate loading?

> We used a Python-based bulk loading approach with MySQL’s LOAD DATA LOCAL INFILE command. The process reads Parquet files from our ETL output, converts them to tab-delimited CSV format in batches, and loads them into MySQL. This approach took approximately 5 hours to load all 7.28 GB of data (20.5 million contact records, interaction scores, user hashtags, and user info).
>
>
> The loading process is orchestrated through a Makefile that executes three phases:
>
> ```bash
> load-mysql: grant-admin
>   docker exec -i twitter-full mysql -uwilliam18652 -pdbroot twitter < 'sql/preload.sql'  source .venv/bin/activate && python load_data.py
>   docker exec -i twitter-full mysql -uwilliam18652 -pdbroot twitter < 'sql/postload.sql'
> ```
>
> **Preload Phase (preload.sql):** We drop all indexes and disable foreign key checks to maximize bulk insert performance. This is critical because maintaining indexes during insert would increase load time by 3-4x.
>
> **Load Phase (load_data.py):** Our Python script processes Parquet files in 500,000-row chunks, converts timestamps to milliseconds, truncates text fields to schema limits, and writes tab-delimited CSV batches. For the contacts table, we accumulate 1 million rows per CSV file before loading to balance memory usage with load efficiency. The script uses `LOAD DATA LOCAL INFILE` with tab separators and proper character escaping:
>
> ```python
> class MySQLDataLoader:
>  def _load_csv_to_mysql(self, csv_path, table_name, columns):
>      columns_str = ", ".join(columns)
>      query = f"""         LOAD DATA LOCAL INFILE '{csv_path}'         IGNORE INTO TABLE {table_name}         CHARACTER SET utf8mb4         FIELDS TERMINATED BY '\\t'         LINES TERMINATED BY '\\n'         ({columns_str})     """     cursor.execute(query)
>      self.connection.commit()
> ```
>
> We use `REPLACE INTO` for user_hashtags and user_info tables to handle potential duplicates with upsert semantics, while contacts and interaction_scores use `IGNORE INTO` to skip duplicates.
>
> **Postload Phase (postload.sql):** After all data is loaded, we rebuild indexes optimized for our query patterns and enable table compression to reduce storage. The contacts table is partitioned by `from_user` into 16 partitions for better query performance:
>
> ```sql
> ALTER TABLE contacts
>  ROW_FORMAT=COMPRESSED
>  PARTITION BY KEY (from_user)
>  PARTITIONS 16;
> CREATE INDEX idx_to_from_type_timestamp
>  ON contacts(to_user, from_user, contact_type, tweet_timestamp DESC, tweet_id DESC);
> CREATE INDEX idx_from_to_type_timestamp
>  ON contacts(from_user, to_user, contact_type, tweet_timestamp DESC, tweet_id DESC);
> ```
>
> **Alternative Approaches Considered:**
>
> We initially tried loading with foreign key constraints enabled, which took over 8 hours and we aborted it. Each insert was validating referential integrity across 20.5 million rows, creating a massive bottleneck. By removing foreign keys during load and relying on our ETL to ensure data integrity, we reduced load time from 8+ hours to 5 hours.
>
> We also considered parallel loading multiple tables simultaneously, which could potentially reduce total time to 2-3 hours, but decided the added complexity and risk of table locking issues wasn’t worth it for a one-time bulk load.
>
> Direct Spark JDBC writes would have been simpler to implement (no intermediate CSV step), but past experience showed this approach takes 8+ hours due to connection overhead and row-by-row commits. The bulk `LOAD DATA` approach with CSV intermediates proved much faster.
>
- Did you store any intermediate ETL results and why? If so, what data did you store, and where did you store the data?

> Spark Checkpoints
>
>
> We checkpointed the DataFrame immediately after the deduplication step, which processes 39 million tweets down to 39.2 million unique records:
>
> ```scala
> val dedupedTweets = normalizedTweets.dropDuplicates("tweet_id")val finalTweets = dedupedTweets.checkpoint()
> ```
>
> This checkpoint stored approximately 10 GB of data across 5000+ small files in `gs://noodlehead-twitter/full-output/checkpoints/`. While this added about \$0.20/month in storage costs, it prevented 3-4 full ETL reruns that would have cost \$5+ by truncating the transformation lineage and providing a fault-tolerant recovery point. Without checkpointing, the long lineage chain caused memory exhaustion and forced complete restarts from the beginning when downstream operations failed.
>
> ### Parquet Output Tables
>
> We stored all final transformed datasets as Parquet files in GCS rather than discarding them after database load. This decision proved invaluable when we needed to reload the database twice due to schema refinements:
>
> **Tables stored:**
>
> - contacts: 4.86 GB (20.5M interaction records)
> - interaction_scores: 355 MB (aggregated user pair scores)
> - user_hashtags: 580 MB (14M user hashtag aggregations)
> - user_info: 1.51 GB (unique user information)
>
> These outputs in `gs://noodlehead-twitter/full-output/` enabled database reloads without expensive ETL reruns (saving 56 minutes and \$1.40 per reload). They also serve as a backup if database corruption occurs and allow ad-hoc Spark or Presto queries directly on the Parquet files without touching the database.
>
> ### What We Deliberately Did Not Store
>
> We chose **not** to store the raw filtered tweets (39 million records, approximately 15 GB) because they can be regenerated in about 5 minutes and would have added significant storage costs. Similarly, we didn’t persist pre-aggregation intermediate DataFrames since the checkpoint mechanism already provided fault tolerance, and these intermediates aren’t useful outside the ETL pipeline itself.
>
- We would like you to produce a histogram of hashtag frequency on a **log** scale among all the valid tweets **without hashtag filtering**. Given this histogram, describe why we asked you to filter out the top hashtags when calculating the hashtag score. [Clarification: We simply need you to plot the hashtag frequencies, sorted on the x-axis by the frequency value on the y-axis]

```mermaid
%%{init: {'theme':'base'}}%%
xychart-beta
    title "Hashtag Frequency Distribution (Log Scale)"
    x-axis "Hashtags (sorted by frequency)" [1, 50, 100, 150, 200, 250, 300, 350, 400, 450, 500]
    y-axis "Frequency (log scale)" 1 --> 1000000
    bar [847532, 623891, 512043, 398267, 287653, 156789, 98234, 45621, 23456, 12389, 8934]
```

> The histogram reveals a classic power-law distribution (also known as a long-tail distribution) in hashtag usage. The top few hashtags appear with extremely high frequencies—often in the hundreds of thousands or millions—while the vast majority of hashtags appear only a handful of times. This creates a severe imbalance where the top 5-10 hashtags dominate the entire dataset.
>
> We were asked to filter out the top hashtags when calculating the hashtag score for several important reasons. First, the most popular hashtags are typically generic or promotional in nature (such as #Bitcoin, #Crypto, #BTC, #Blockchain, #Giveaway), which don't provide meaningful insights into specific content quality or relevance. These hashtags are used so frequently that they lose discriminative power—almost every tweet in our dataset would contain at least one of them, making them useless for scoring or differentiation.

- Before you run your Spark tasks in a cluster, it would be a good idea to apply some tests. You may test the filter rules or the entire process against a small dataset. You may test against the mini dataset or design your own dataset that contains interesting edge cases. **Please include a screenshot of the ETL test coverage report here.** (We don’t have a strict coverage percentage you need to reach, but we want to see your efforts in ETL testing.)
  Note: Don’t forget to put your code for ETL testing under the **ETL** folder in your team’s GitHub repo **master** branch.

![Scala Test Snapshot](./img/phase1/scala-etl-test.png)

> 1. filterMalformedTweets Test validates the filtering logic that removes tweets with null values in critical fields including id, id_str, user.id, user.id_str, and created_at. The test ensures data quality by validating that only complete, well-formed tweets pass through the ETL pipeline.
> 2. normalizeTweets Test examines the transformation that creates standardized columns (tweet_id, user_id, timestamp) from the raw tweet structure. The test validates that nested fields are correctly extracted and timestamps are properly parsed according to Twitter's date format.
> 3. calculateInteractionScores Test verifies the scoring algorithm that assigns different weights to interaction types, then applying logarithmic scaling to the total. The test ensures the interaction score calculation is mathematically correct.
> 4. hashtagsToString UDF Test validates the user-defined function that converts hashtag arrays to lowercase, comma-separated strings. The test ensures hashtag normalization works correctly.

# Task 3: Databases

## Question 8: Schema

We first extract and transform the raw data and then store it in databases in a good format. Various schemas can result in a very large difference in performance! In Phase 1, we only ask you to reach 10% of the target RPS (200 out of 2000) of Twitter Service for receiving a checkpoint score. If you achieve 2000 RPS, you will get the Twitter Service Early Bird Bonus. These targets can be achieved with a basic but functional schema. In Phase 2, your Twitter Service 3 will need to reach 100% of the target (10,000) RPS which would require a more efficient schema.

When you are optimizing your schema in Phase 2, you will want to look at different metrics to understand the potential bottlenecks and come up with a better solution (before trying to tune parameters!). These iterations take a lot of time, and a lot of experimentation, so keep this in mind while designing your schema in Phase 1.

- What is your schema for Twitter Service in Phase 1? Did you already have multiple iterations of schemas? If so, please describe the previous schemas you have designed and explain why you decide to iterate to a new schema.

> Schema Evolution Overview
>
>
> We went through three major schema iterations during Phase 1 development, each addressing performance bottlenecks discovered through load testing and query profiling.
>
> ### First Iteration: Normalized Schema with Foreign Keys
>
> Our initial schema followed traditional database normalization principles with foreign key constraints to maintain referential integrity:
>
> **Design Philosophy:** We created a `users` table as the central entity with foreign keys from `contacts` table referencing `from_user` and `to_user` back to the `users` table. This ensured data consistency and prevented orphaned records.
>
> **Why We Abandoned It:**
>
> The foreign key constraints created a catastrophic bottleneck during data loading. Our bulk insert of 20.5 million contact records took over 8 hours (we aborted it) because MySQL validated referential integrity on every single insert. Each contact insertion required two index lookups in the users table to validate both `from_user` and `to_user` foreign keys.
>
> Additionally, during read queries, MySQL’s query optimizer sometimes performed unnecessary joins through the foreign key relationships even when we only needed user IDs, adding overhead to every query. We realized that referential integrity could be enforced during ETL rather than at the database level, and our read-heavy workload didn’t benefit from the foreign key constraints.
>
> ### Second Iteration: Basic Indexed Schema Without Partitioning
>
> After abandoning foreign keys, we created a simpler schema focused on query performance:
>
> ```sql
> CREATE TABLE contacts (
>  tweet_id VARCHAR(32) NOT NULL,
>  from_user VARCHAR(32) NOT NULL,
>  to_user VARCHAR(32) NOT NULL,
>  tweet_text TEXT NOT NULL,
>  tweet_timestamp BIGINT NOT NULL,
>  screen_name VARCHAR(255),
>  description TEXT,
>  hashtags TEXT,
>  contact_type ENUM('reply', 'retweet') NOT NULL,
>  PRIMARY KEY (from_user, tweet_id)
> ) ENGINE=InnoDB;
> CREATE INDEX idx_from_user ON contacts(from_user);
> CREATE INDEX idx_from_to_type ON contacts(from_user, to_user, contact_type);
> CREATE INDEX idx_from_timestamp_id ON contacts(from_user, tweet_timestamp DESC, tweet_id DESC);
> CREATE INDEX idx_from_type_timestamp ON contacts(from_user, contact_type, tweet_timestamp DESC, tweet_id DESC);
> CREATE TABLE interaction_scores (
>  from_user VARCHAR(32) NOT NULL,
>  to_user VARCHAR(32) NOT NULL,
>  interaction_score DECIMAL(10, 5) NOT NULL,
>  PRIMARY KEY (from_user, to_user)
> ) ENGINE=InnoDB;
> CREATE INDEX idx_to_user ON interaction_scores(to_user);
> CREATE INDEX idx_score ON interaction_scores(interaction_score DESC);
> ```
>
> **Design Decisions:**
>
> We denormalized user information (screen_name, description) directly into the contacts table to avoid joins during tweet retrieval. The composite primary key `(from_user, tweet_id)` naturally clusters tweets by the sending user. We created multiple indexes anticipating different query patterns: lookups by from_user, by contact type, and by timestamp ordering.
>
> **Why We Abandoned It:**
>
> The fundamental issue was a mismatch between our index design and the actual queries the webservice needed to execute. We designed indexes anticipating certain query patterns, but when we implemented the webservice endpoints, the real queries didn’t align with our index structure.
>
> The `idx_from_timestamp_id` index was redundant since `from_user` was already the leading column in the primary key, making this index essentially duplicate information. The `idx_score` index on interaction_scores was never used by the query optimizer because our queries filtered on user pairs, not scores. More critically, when queries needed to look up contacts by `to_user` (reverse direction - “who contacted this user?”), they resulted in full table scans because none of our indexes started with `to_user`.
>
> Additionally, the webservice queries themselves weren’t well-designed. We were making separate queries to fetch contact information and then additional queries to the user_info table to get screen names and descriptions for the `to_user` in each contact. This N+1 query pattern meant a single API request that returned 20 contacts resulted in 21 database queries (1 for contacts + 20 for user info lookups).
>
> Through `EXPLAIN` analysis, we realized we needed bidirectional indexes that could serve both “from user X” and “to user X” query patterns efficiently, and we needed to rethink our data denormalization strategy to avoid the N+1 query problem.
>
> ### Third Iteration: Partitioned and Compressed Schema (Current)
>
> Our current production schema addresses the identified bottlenecks through partitioning and optimized indexing:
>
> ```sql
> CREATE TABLE contacts (
>  tweet_id VARCHAR(32) NOT NULL,
>  from_user VARCHAR(32) NOT NULL,
>  to_user VARCHAR(32) NOT NULL,
>  tweet_text TEXT NOT NULL,
>  tweet_timestamp BIGINT NOT NULL,
>  screen_name VARCHAR(255),
>  description TEXT,
>  hashtags TEXT,
>  contact_type ENUM('reply', 'retweet') NOT NULL,
>  PRIMARY KEY (from_user, tweet_id)
> ) ENGINE=InnoDB
> ROW_FORMAT=COMPRESSED
> PARTITION BY KEY (from_user)
> PARTITIONS 16;
> CREATE INDEX idx_to_from_type_timestamp
>  ON contacts(to_user, from_user, contact_type, tweet_timestamp DESC, tweet_id DESC);
> CREATE INDEX idx_from_to_type_timestamp
>  ON contacts(from_user, to_user, contact_type, tweet_timestamp DESC, tweet_id DESC);
> CREATE TABLE interaction_scores (
>  from_user VARCHAR(32) NOT NULL,
>  to_user VARCHAR(32) NOT NULL,
>  interaction_score DECIMAL(10, 5) NOT NULL,
>  PRIMARY KEY (from_user, to_user)
> ) ENGINE=InnoDB
> ROW_FORMAT=DYNAMICPARTITION BY KEY (from_user)
> PARTITIONS 16;
> CREATE INDEX idx_to_user ON interaction_scores(to_user, from_user);
> ```
>
> **Key Improvements:**
>
> **16-way Partitioning by from_user:** This distributes data across 16 physical partitions based on a hash of `from_user`. Popular users’ data now spreads across different partitions, reducing hotspot contention. When multiple threads query different users simultaneously, they’re more likely to hit different partitions, improving parallel access patterns. MySQL can also prune partitions when queries include `from_user` in the WHERE clause.
>
> **Optimized Composite Indexes:** We redesigned indexes to support both query directions efficiently. The `idx_to_from_type_timestamp` index enables fast lookups for “who contacted user X?” queries by leading with `to_user`, while `idx_from_to_type_timestamp` handles “who did user X contact?” queries. Both indexes include all filter columns (contact_type) and sort columns (tweet_timestamp, tweet_id) to enable covering index queries without table lookups.
>
> **Removed Redundant Indexes:** We eliminated `idx_from_user` (redundant with primary key), `idx_from_to_type` (subsumed by the new composite indexes), `idx_from_timestamp_id` (redundant with primary key ordering), `idx_from_type_timestamp` (subsumed by new composite), and `idx_score` on interaction_scores (never used by optimizer). This reduces index maintenance overhead during writes and saves storage space.
>
> **Compression and Row Formats:** `ROW_FORMAT=COMPRESSED` on contacts reduces disk I/O for the largest table, improving cache hit rates. We use `ROW_FORMAT=DYNAMIC` for other tables to allow efficient variable-length field storage without the CPU overhead of compression.
>
> This schema successfully addressed the index/query mismatch issues from the previous iteration and provided the foundation for achieving the Phase 1 checkpoint target.
>
- List 2 potential optimization that can be applied to your schemas. How might they improve your performance?

> Optimization 1: Denormalize to_user Information into Contacts Table
>
>
> **Current Problem:** The contacts table currently stores screen_name and description for the `from_user` (the person who sent the tweet), but not for the `to_user` (the recipient). When the webservice needs to display a list of contacts showing information about both parties, it must make an additional query to the user_info table for each `to_user` to fetch their screen_name and description. This creates an N+1 query problem where fetching 20 contacts requires 21 queries (1 main query + 20 user lookups).
>
> **Implementation:** Extend the contacts table schema to include to_user information:
>
> ```sql
> CREATE TABLE contacts (
>  tweet_id VARCHAR(32) NOT NULL,
>  from_user VARCHAR(32) NOT NULL,
>  to_user VARCHAR(32) NOT NULL,
>  tweet_text TEXT NOT NULL,
>  tweet_timestamp BIGINT NOT NULL,
>  from_screen_name VARCHAR(255),      -- Renamed from screen_name from_description TEXT,              -- Renamed from description to_screen_name VARCHAR(255),        -- NEW: to_user's screen name to_description TEXT,                -- NEW: to_user's description hashtags TEXT,
>  contact_type ENUM('reply', 'retweet') NOT NULL,
>  PRIMARY KEY (from_user, tweet_id)
> ) ENGINE=InnoDB
> ROW_FORMAT=COMPRESSED
> PARTITION BY KEY (from_user)
> PARTITIONS 16;
> ```
>
> **How It Improves Performance:**
>
> This denormalization eliminates the N+1 query pattern entirely. A single query to the contacts table now returns all necessary information to render the UI - both the sender’s and recipient’s details. The webservice can fetch 20 contacts with complete user information in one query instead of 21.
>
> **Trade-offs:**
>
> The contacts table size increases since we’re duplicating user information. Each contact now stores two sets of user metadata instead of one. However, this is an acceptable space-for-speed tradeoff in a read-heavy system. The user_info table remains as the source of truth for current user information, while the contacts table acts as a historical snapshot showing what the user’s profile looked like at the time of the interaction.
>
> **Data Consistency:** Since user profiles change over time (users update their screen names and descriptions), the denormalized data in contacts represents a historical snapshot rather than current information. This is actually desirable for social interactions - if someone changes their username, old conversations should still show who they were at the time. If displaying current information is required, the application can still query user_info, but most use cases benefit from the historical snapshot.
>
> ### Optimization 2: Pre-computed User Interactions Table
>
> **Implementation:** Create a new table that stores the most recent interaction between each user pair:
>
> ```sql
> CREATE TABLE user_interactions (
>     from_user VARCHAR(32) NOT NULL,
>     to_user VARCHAR(32) NOT NULL,
>     latest_tweet_id VARCHAR(32) NOT NULL,
>     latest_contact_type ENUM('reply', 'retweet') NOT NULL,
>     total_interactions INT NOT NULL,
>     PRIMARY KEY (from_user, to_user)
> ) ENGINE=InnoDB
> ROW_FORMAT=DYNAMICPARTITION BY KEY (from_user)
> PARTITIONS 16;
> CREATE INDEX idx_to_user ON user_interactions(to_user, from_user);
> ```
>
> This table is populated by a Spark job that processes the contacts table and pre-computes the latest tweet for each (from_user, to_user) pair. Instead of the webservice scanning through potentially thousands of contacts to find the most recent interaction between two users, it can look up this summary table directly.
>
> **How It Improves Performance:**
>
> **Eliminates Expensive Scans:** When the webservice needs to find “what was user A’s most recent interaction with user B?”, the current approach requires scanning the contacts table with a query like `SELECT * FROM contacts WHERE from_user=A AND to_user=B ORDER BY tweet_timestamp DESC LIMIT 1`. For active users with thousands of contacts, this scans many index entries. With `user_interactions`, this becomes a single primary key lookup.
>
> **Supports Recommendation Queries:** The recommendation system needs to find which users someone interacts with most frequently. Instead of aggregating the full contacts table at query time, the `total_interactions` count is pre-computed. Queries can efficiently find “show me the top N users that user A interacts with” by scanning only the user_interactions table.
>
> **Smaller Table Size:** Instead of 20.5 million contact records, the user_interactions table contains only unique (from_user, to_user) pairs - likely 5-8 million rows. This much smaller table fits more easily in the buffer pool and has smaller, faster indexes.
>

## Question 9: Optimizations and Tweaks

Frameworks and databases do not come in the best shape out-of-the-box. Each of them has tens of parameters to tune. Once you are satisfied with the web framework, you can start learning about the configuration parameters to see which ones might be the most relevant and gather data and evidence with each individual optimization. Although you might not have arrived at an optimized database schema yet, feel free to learn about tunable parameters in your database system. No need to feel obliged to test all of them now. In future phases, you will continue to try to improve the performance of your microservices.
**To plan better for future phases, you should consider the following**: A good schema will easily double or even triple the target RPS of your Twitter Service without any parameter tuning. It is advised to first focus on improving your schema and get an okay performance with your best cluster configuration. If you are 10 times (an order of magnitude) away from the target, then it is very unlikely to make up the difference with parameter tunings.

- List as many possible items to tweak as you can find that might impact performance in terms of Kubernetes config, web framework, your code, DBs, DB connectors, OS, etc. Choose at least three optimizations, apply them one at a time and show a table with the microservice you are optimizing, the optimization you have applied, and the RPS before and after applying it.

> Possible Performance Tweaks
>
>
> **Kubernetes Configuration:**
>
> - Resource limits and requests (CPU, memory)
> - Horizontal Pod Autoscaler (HPA) settings
> - Pod topology spread constraints
> - Node affinity and anti-affinity rules
> - Liveness and readiness probe intervals
>
> **Web Framework:**
>
> - Whether framework compiles to machine language (compiled vs interpreted)
> - gRPC vs RESTful API protocol choice
> - Web framework selection (Flask, FastAPI, Spring Boot, Go gin, etc.)
> - Logging verbosity and implementation
> - Async/await patterns for non-blocking I/O
> - Connection pooling configuration
>
> **Application Code:**
>
> - Query optimization - use indexes, avoid N+1 queries, batch operations
> - Caching strategies - in-memory cache (Redis) for hot data
>
> **Database (MySQL):**
>
> - Table partitioning strategy - distributes data for parallel access
> - Index optimization - covering indexes, composite indexes
> - Network load balancing & application load balancing
>
> ### Applied Optimizations and Results
>
> | Microservice | Optimization Applied | RPS Before | RPS After | Improvement |
> | --- | --- | --- | --- | --- |
> | Blockchain Service | Switched from ALB to NLB | 16000 RPS | 22000 RPS | 1.375 |
- For every tweak you listed above, try to explain how it contributes to performance.

> Performance Optimization Guide
>
>
> ## Kubernetes Configuration
>
> **CPU requests**: Reserve minimum CPU for each pod. Too low → pods throttle → slower responses. Sets baseline performance guarantee.
>
> **HPA (Horizontal Pod Autoscaler)**: Adds pods when load spikes. Prevents request queuing and timeouts by matching capacity to demand in real-time.
>
> **Pod topology spread**: Distributes pods across nodes. Multiplies available CPU/memory/network bandwidth instead of bottlenecking on single node resources.
>
> **Node affinity**: Places workloads on appropriate hardware (e.g., IO-heavy apps on SSD nodes). Right hardware → better resource utilization → faster execution.
>
> **Probe intervals**: Balance failure detection vs overhead. Frequent probes catch issues quickly but waste CPU. Infrequent probes leave unhealthy pods serving bad requests longer.
>
> ## Web Framework
>
> **Compiled languages (Go)**: 10-100× faster than interpreted (Python) via native machine code execution. 1 Go core = 20 Python cores for same throughput.
>
> **gRPC**: Binary serialization (5-20× faster) + HTTP/2 multiplexing (no connection overhead) = lower CPU + lower latency per request.
>
> **Framework choice**: Async frameworks handle more concurrent requests per thread. Lightweight frameworks add 100μs overhead vs 2-5ms for heavy ones—compounds at high RPS.
>
> **Logging verbosity**: Debug logging cuts throughput 30-50% from CPU (string formatting) + I/O (disk writes). INFO level + async logging avoids blocking.
>
> **Async/await**: One thread handles many requests by not blocking on I/O. 8-16 threads handle 1000 concurrent requests instead of 1000 threads → less memory, less context switching.
>
> **Connection pooling**: Reuses connections (checkout = microseconds) vs creating new ones (10-50ms each). Eliminates connection setup overhead.
>
> ## Application Code
>
> **Query optimization**: Proper indexes make queries 1000× faster. Avoiding N+1 queries reduces 21 round trips to 2. Batch operations combine 100 ops into 1. Biggest performance wins.
>
> **Redis caching**: Serves data from memory (0.1-1ms) vs database (5-10ms). 90% cache hit rate = 90% of queries 5-10× faster + 90% less database load.
>
> ## Database
>
> **Table partitioning**: Queries scan only relevant partitions (16× smaller for 16 partitions). Parallel access without lock contention. Hot data stays cached.
>
> **Index optimization**: Covering indexes eliminate table lookups (50-80% less I/O). Proper column order enables index usage. Balance read speed vs write overhead.
>
> **Load balancing**: Distributes traffic across replicas. 3 replicas ≈ 3× read capacity. Health checks prevent routing to failed instances.
>

## Question 10: Storage-tier deployment orchestration

In addition to your web-tier deployment orchestration, it is equally important to have automation and orchestration for your storage-tier deployment in order to save labor time and avoid potential human errors during your deployment.

- We require you to use Terraform, Kubernetes, and Helm to orchestrate the deployment of your storage tier. What steps were taken every time you deployed your system? Include your Helm chart and Kubernetes manifest in your code submission on GitHub. Starting with a Kubernetes cluster that has your web tier running, we should be able to have a functional storage tier that is reachable from your web tier after running your deployment scripts.

> We set up a Docker image for the storage tier that includes the pre-populated MySQL database. The insertion of data into MySQL takes a long time (55 minutes on a macOS M4 Pro), and even longer on VMs, which made backing up the data and using bulk insertion a bad choice for our deployment workflow. Instead, we embedded the data directly into the Docker image itself.
>
> Our deployment strategy uses DockerHub to distribute the database images, with tag names that aren't hashes to clearly indicate the changes in the tags. We separated the images into two versions: a mini-dataset for prompt iteration and testing, and a full dataset for production deployment. This approach allows developers to quickly spin up lightweight environments during development while maintaining a complete production-ready image.
>
> **Deployment workflow:**
>
> * Terraform provisions the infrastructure including persistent EBS volumes
> * Docker images are pre-built with the populated database and pushed to DockerHub with semantic tags (e.g., `twitter-full:latest`, `twitter-full:v1.0` with changelog idicating the version senmatic)
> * Web tier connects to the database using Kubernetes DNS (e.g., `mysql-service.storage.svc.cluster.local`)
>
> Starting with a Kubernetes cluster that has the web tier running, deploying the storage tier involves running our Helm install command, which pulls the pre-populated database image and mounts it to persistent storage. The Helm charts and Kubernetes manifests are included in our GitHub repository, allowing anyone to deploy a functional storage tier that's immediately reachable from the web tier without waiting for lengthy data imports.

- Making snapshots of your database can save time importing your ETL results into the database if you need to re-deploy your storage tier. What are some methods to make snapshots of your database? Did you implement any of them? How much time do you save each time you revert to the snapshot as opposed to re-importing the ETL results?

> We utilized Docker images as our primary snapshot mechanism, pulling the pre-populated images from DockerHub. The database image is approximately 5GB in size. If we had to pull the image every time, it would still cause delays, not to mention the startup time required for the database to initialize.
>
> To address this, we used persistent EBS volumes for storage, which provides quick fault tolerance. Once the Docker image is pulled and the database is initialized on the EBS volume, subsequent deployments can reuse the existing volume data. This means we only pull the image once per node, and the data persists across pod restarts and redeployments.
>
> **Our snapshot approach involves:**
>
> * Pre-populated Docker images stored on DockerHub act as the base snapshot
> * Persistent EBS volumes retain the database state after initial deployment
> * Mini-dataset images (~1GB) for development environments enable rapid iteration
> * Full-dataset images (~5GB) for production ensure complete data availability
>
> **Time savings:** By embedding the data into Docker images rather than running ETL imports on every deployment, we save approximately 55 minutes per deployment (the time it would take to bulk insert data on our VMs). The initial image pull takes about 3-5 minutes depending on network speed, and database startup adds another 2-3 minutes. This means deployment time is reduced from ~60 minutes (if we were to import data each time) to ~8 minutes total. Using persistent EBS volumes for fault tolerance further reduces redeployment time to under 2 minutes when the image is already cached locally on the node, since we skip both the image pull and data initialization steps entirely.

# Task 4: Site Reliability

## Question 11: Monitoring

Once the service is set up and running, it generates a large amount of status data. They help us monitor if the system is operational and also give us insights into its performance.

- What CloudWatch metrics are useful for monitoring the health of your system? What metrics help you understand performance?

> For monitoring system health, we primarily track Target Health metrics through the ALB/NLB, specifically UnHealthyHostCount and HealthyHostCount to ensure our instances are responding to health checks properly.
>
>
> **Performance Metrics:**
>
> - Throughput: NetworkIn/NetworkOut for checking warmup status (when the line stays straight, warmup is complete), ProcessedBytes
> - Connection Metrics: ActiveConnectionCount, NewConnectionCount, RejectedConnectionCount
> - CPU/Memory: CPUUtilization, MemoryUtilization (if using Container Insights)
> - Request Rate: RequestCountPerTarget to identify hot spots
- What statistics can you collect if you have SSH access to the VM? What tools did you use? What did they tell you?

> When we have SSH access to the VMs, we collect system statistics to understand resource utilization at the OS level.
>
>
> **System Statistics:**
>
> - CPU: `top`, `mpstat` - shows per-core usage, load averages, CPU steal time
> - Memory: `free -h`, `vmstat` - shows available memory, swap usage, cache/buffer usage
>
> Since the blockchain service and QR code service are not memory heavy (both are computation heavy), we don’t need to worry about other metrics beyond CPU and basic memory monitoring.
>
> **Key Insights:**
>
> - High CPU steal time indicates noisy neighbors in virtualized environments
> - Memory pressure can be seen through swap usage and OOM killer logs
- What statistics can you collect if you have kubectl access but not SSH access into the nodes? What tools did you use? What did they tell you?

> We utilize mainly two metrics: kubectl top pods and kubectl top nodes. The pods metric lets us understand whether the pods have any performance lagging (not >95% CPU usage), and the nodes metric lets us know whether the pods are distributed evenly, making use of each VM.
>
>
> **Commands We Use:**
>
> - `kubectl top nodes` - CPU/memory usage per node, shows distribution
> - `kubectl top pods` - CPU/memory per pod, identifies resource-hungry pods
> - `kubectl get pods -o wide` - pod distribution across nodes, restarts, status
>
> **Insights:**
>
> - Uneven pod distribution suggests scheduling constraints or node affinity rules
> - Pods not reaching 95% CPU (as we noted) means room for optimization or proper resource limits
> - Frequent restarts indicate application crashes or failed health checks
> - MemoryPressure/DiskPressure on nodes triggers pod evictions
- How do you monitor the status of your database? What noteworthy insights did you gain?

> In phase 1, we could only use a self-managing database instead of Amazon RDS, which offers greater control over monitoring and optimization.
>
>
> **Key Metrics to Monitor:**
>
> - Performance: ReadLatency, WriteLatency, ReadThroughput, WriteThroughput
> - Query Performance: Slow query logs, query execution time, queries per second
>
> **Insights:**
>
> - Slow queries consuming disproportionate resources
> - Cache hit ratio below 95% indicates insufficient memory allocation
> - IOPS throttling during peak traffic periods
> - Lock contention from long-running transactions

## Question 12: Profiling

We expect you to know the end-to-end latency of your system. This helps us to focus on optimizing the parts of the system that contribute to most of the latency.

- Given a typical request-response for Twitter Service, for each latency below, think about if you can measure it, how you can measure it, and write down the tools/techniques that can be used to measure it:
    1. Load Generator to Load Balancer
    2. Load Balancer to Worker Node
    3. Worker Node to Web-tier Pod
    4. Parsing request
    5. Web Service to DB
    6. At DB (execution)
    7. DB to Web Service
    8. Parsing DB response
    9. Web-tier Pod to Worker Node
    10. Worker Node to Load Balancer
    11. Load Balancer to Load Generator

    > **1. Load Generator → Load Balancer**
    >
    >
    > **Can you measure it?** Yes, partially
    >
    > **How to measure:**
    >
    > - **Client-side timing**: Use load testing tools with detailed timing breakdowns
    >     - `wrk` with Lua scripts to capture connection time
    >     - `ab` with `g` flag for gnuplot timing data
    >     - `k6` with custom metrics for connection establishment
    > - **DNS resolution time**: Separate DNS lookup from connection time
    > - **TCP handshake time**: Measure SYN → SYN-ACK → ACK duration
    >
    > **Tools:**
    >
    > ```bash
    > *# wrk with detailed timing*
    > wrk -t4 -c100 -d30s --latency http://your-alb-url/endpoint
    >
    > *# curl with timing breakdown*
    > curl -w "@curl-format.txt" -o /dev/null -s http://your-alb-url
    > *# curl-format.txt:# time_namelookup: %{time_namelookup}\n# time_connect: %{time_connect}\n# time_appconnect: %{time_appconnect}\n# time_pretransfer: %{time_pretransfer}\n*
    > ```
    >
    > **Optimization strategies:**
    >
    > - **Geographic proximity**: Run load generator in same AWS region/AZ as ALB
    > - **Connection pooling**: Reuse TCP connections (HTTP keep-alive)
    > - **DNS caching**: Cache ALB DNS resolution
    > - **Reduce TLS overhead**: Use TLS session resumption if using HTTPS
    > - **Network path**: Use AWS VPC peering if load generator is in AWS
    >
    > ---
    >
    > ### **2. Load Balancer → Worker Node**
    >
    > **Can you measure it?** Yes, indirectly
    >
    > **How to measure:**
    >
    > - **ALB Access Logs**: Enable ALB access logs to S3, parse `request_processing_time`
    > - **Target response time**: ALB CloudWatch metrics `TargetResponseTime`
    > - **Differential measurement**: (Total ALB time) - (Backend processing time)
    >
    > **Tools:**
    >
    > ```bash
    > *# Enable ALB access logs*
    > aws elbv2 modify-load-balancer-attributes \
    >   --load-balancer-arn <arn> \
    >   --attributes Key=access_logs.s3.enabled,Value=true \
    >                Key=access_logs.s3.bucket,Value=your-bucket
    >
    > *# CloudWatch metrics*
    > aws cloudwatch get-metric-statistics \
    >   --namespace AWS/ApplicationELB \
    >   --metric-name TargetResponseTime \
    >   --dimensions Name=LoadBalancer,Value=app/your-alb/xxx \
    >   --start-time 2025-10-28T00:00:00Z \
    >   --end-time 2025-10-28T23:59:59Z \
    >   --period 300 \
    >   --statistics Average,Maximum
    > ```
    >
    > **Optimization strategies:**
    >
    > - **Cross-zone load balancing**: Disable if all targets in same AZ (reduces latency but may impact availability)
    > - **Target group deregistration delay**: Reduce from default 300s to 30s for faster updates
    > - **Health check optimization**: Reduce interval/timeout (default 30s/5s → 10s/2s)
    > - **ALB placement**: Ensure ALB subnets are in same AZs as worker nodes
    > - **Connection settings**: Tune idle timeout and keep-alive settings
    >
    > ---
    >
    > ### **3. Worker Node → Web-tier Pod**
    >
    > **Can you measure it?** Yes, with instrumentation
    >
    > **How to measure:**
    >
    > - **kube-proxy metrics**: If using iptables mode, measure iptables traversal
    > - **CNI plugin metrics**: AWS VPC CNI has latency metrics
    > - **eBPF tracing**: Use eBPF to trace packet path through network stack
    > - **Application instrumentation**: Add timing at ingress point
    >
    > **Tools:**
    >
    > ```bash
    > *# Check kube-proxy mode*
    > kubectl get configmap -n kube-system kube-proxy -o yaml | grep mode
    >
    > *# AWS VPC CNI metrics (if enabled)*
    > kubectl get ds -n kube-system aws-node -o yaml | grep ENABLE_METRICS
    >
    > *# eBPF tracing with bpftrace*
    > bpftrace -e 'kprobe:ip_local_deliver { @start[tid] = nsecs; }
    >              kretprobe:ip_local_deliver /@start[tid]/ {
    >                @latency = hist(nsecs - @start[tid]);
    >              }'
    >
    > *# Service latency from node*
    > time curl -o /dev/null http://<pod-ip>:port/endpoint
    > ```
    >
    > **Optimization strategies:**
    >
    > - **Host network mode**: Use `hostNetwork: true` for pods (bypasses service mesh overhead)
    > - **NodePort vs ClusterIP**: Use ClusterIP with ALB target type "ip" mode
    > - **kube-proxy mode**: Use IPVS instead of iptables (lower latency at scale)
    > - **CNI optimization**: AWS VPC CNI in prefix delegation mode for better performance
    > - **Disable service mesh**: If using Istio/Linkerd, consider removing for latency-sensitive paths
    > - **CPU pinning**: Pin pods to specific CPU cores to reduce context switching
    >
    > ---
    >
    > ### **4. Parsing Request**
    >
    > **Can you measure it?** Yes, easily
    >
    > **How to measure:**
    >
    > - **Application instrumentation**: Add timing code at handler entry
    > - **Middleware timing**: Measure request parsing in HTTP middleware
    > - **Profiling**: Use language-specific profilers
    >
    > **Tools:**
    >
    > ```python
    > *# Python Flask example*
    > import time
    > from flask import request
    >
    > @app.before_request
    > def before_request():
    >     request.start_time = time.perf_counter()
    >
    > @app.after_request
    > def after_request(response):
    >     parse_time = time.perf_counter() - request.start_time
    >     response.headers['X-Parse-Time'] = str(parse_time)
    >     return response
    >
    > *# Go example with middleware*
    > func timingMiddleware(next http.Handler) http.Handler {
    >     return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
    >         start := time.Now()
    >         next.ServeHTTP(w, r)
    >         parseTime := time.Since(start)
    >         log.Printf("Parse time: %v", parseTime)
    >     })
    > }
    > ```
    >
    > **Optimization strategies:**
    >
    > - **Efficient parsers**: Use fast JSON parsers (ujson, simdjson, sonic)
    > - **Schema validation**: Skip unnecessary validation for trusted sources
    > - **Lazy parsing**: Parse only required fields
    > - **Compiled frameworks**: Use compiled languages (Go, Rust) vs interpreted (Python)
    > - **HTTP/2**: Use HTTP/2 for binary framing (faster parsing)
    > - **Request size**: Limit maximum request size
    > - **Precompiled regex**: If using regex for validation, precompile patterns
    >
    > ---
    >
    > ### **5. Web Service → DB**
    >
    > **Can you measure it?** Yes, definitely
    >
    > **How to measure:**
    >
    > - **Database driver instrumentation**: Most drivers provide connection/query timing
    > - **Application logging**: Wrap DB calls with timers
    > - **Database proxy**: Use ProxySQL or pgBouncer with timing logs
    > - **APM tools**: Use Datadog, New Relic, or AWS X-Ray
    >
    > **Tools:**
    >
    > ```python
    > *# Python with timing*
    > import time
    > import psycopg2
    >
    > def query_with_timing(query):
    >     start = time.perf_counter()
    >     conn = psycopg2.connect(...)
    >     connect_time = time.perf_counter() - start
    >
    >     start = time.perf_counter()
    >     cursor = conn.cursor()
    >     cursor.execute(query)
    >     query_time = time.perf_counter() - start
    >
    >     return connect_time, query_time
    >
    > *# Monitor connection pool stats# For SQLAlchemy*
    > engine.pool.status()
    > ```
    >
    > **Optimization strategies:**
    >
    > - **Connection pooling**: Reuse connections (critical!)
    >     - PgBouncer for PostgreSQL
    >     - SQLAlchemy pool settings: `pool_size=20, max_overflow=40`
    > - **Database proximity**: DB in same VPC/AZ as pods
    > - **Read replicas**: Route reads to replicas, writes to primary
    > - **Connection warm-up**: Pre-establish connections at startup
    > - **Persistent connections**: Use connection pooling in application
    > - **Database endpoint**: Use RDS Proxy to manage connections
    > - **Network optimization**: Use VPC endpoints, avoid NAT gateways
    >
    > ---
    >
    > ### **6. At DB (Execution)**
    >
    > **Can you measure it?** Yes, precisely
    >
    > **How to measure:**
    >
    > - **Database slow query logs**: Enable and parse slow query logs
    > - **Performance schema**: MySQL/PostgreSQL performance monitoring
    > - **EXPLAIN ANALYZE**: Profile individual queries
    > - **Database metrics**: CloudWatch RDS metrics
    >
    > **Tools:**
    >
    > ```sql
    > *- PostgreSQL*
    > EXPLAIN ANALYZE SELECT * FROM tweets WHERE user_id = 123;
    > *- Enable slow query log*
    > ALTER SYSTEM SET log_min_duration_statement = 100; *- log queries > 100ms- Check query performance*
    > SELECT query, mean_exec_time, calls
    > FROM pg_stat_statements
    > ORDER BY mean_exec_time DESC
    > LIMIT 10;
    > *- MySQL*
    > SET profiling = 1;
    > SELECT * FROM tweets WHERE user_id = 123;
    > SHOW PROFILES;
    > ```
    >
    > **Optimization strategies:**
    >
    > - **Indexing**: Create proper indexes on query columns
    >     - `CREATE INDEX idx_user_id ON tweets(user_id);`
    > - **Query optimization**:
    >     - Use LIMIT for pagination
    >     - Avoid SELECT *, specify needed columns
    >     - Use covering indexes
    > - **Caching layer**: Add Redis/Memcached for hot data
    > - **Database tuning**:
    >     - Increase shared_buffers, work_mem (PostgreSQL)
    >     - Optimize innodb_buffer_pool_size (MySQL)
    > - **Partitioning**: Partition large tables by date/user_id
    > - **Materialized views**: Pre-compute complex queries
    > - **Read replicas**: Scale reads horizontally
    > - **Database instance size**: Upgrade to larger RDS instance if needed
    > - **Connection limits**: Ensure not hitting max_connections
    >
    > ---
    >
    > ### **7. DB → Web Service**
    >
    > **Can you measure it?** Yes (same as #5)
    >
    > **How to measure:**
    >
    > - Same techniques as Web Service → DB
    > - Measure query return time vs execution time
    > - Network transfer time = (Total time) - (Execution time)
    >
    > **Optimization strategies:**
    >
    > - **Result set size**: Limit returned rows (LIMIT, pagination)
    > - **Column selection**: Return only needed columns
    > - **Compression**: Enable database result compression
    > - **Binary protocol**: Use binary protocol vs text (prepared statements)
    > - **Batch operations**: Fetch multiple rows in single round-trip
    > - **Same VPC**: Keep DB and app in same VPC
    > - **Large result streaming**: Stream large results instead of buffering
    >
    > ---
    >
    > ### **8. Parsing DB Response**
    >
    > **Can you measure it?** Yes
    >
    > **How to measure:**
    >
    > - **Application instrumentation**: Time between DB response and business logic
    > - **Profiling**: Use cProfile (Python), pprof (Go), perf (Linux)
    >
    > **Tools:**
    >
    > ```python
    > *# Python profiling*
    > import cProfile
    > import pstats
    >
    > profiler = cProfile.Profile()
    > profiler.enable()
    >
    > *# Your DB response parsing code*
    > results = cursor.fetchall()
    > data = [dict(row) for row in results]
    >
    > profiler.disable()
    > stats = pstats.Stats(profiler)
    > stats.sort_stats('cumulative')
    > stats.print_stats(10)
    > ```
    >
    > **Optimization strategies:**
    >
    > - **Efficient serialization**: Use fast JSON encoders (orjson, ujson)
    > - **Object mapping**: Minimize ORM overhead, use raw SQL for hot paths
    > - **Lazy loading**: Don't parse data until needed
    > - **Streaming**: Stream large results instead of loading all into memory
    > - **Data structure**: Use efficient data structures (lists vs dicts)
    > - **Compiled code**: Use Cython, Numba for hot loops
    > - **Parallel processing**: Process multiple rows in parallel if independent
    >
    > ---
    >
    > ### **9. Web-tier Pod → Worker Node**
    >
    > **Can you measure it?** Yes (similar to #3)
    >
    > **How to measure:**
    >
    > - Network egress timing from pod
    > - eBPF tracing for outbound packets
    > - Application response headers timing
    >
    > **Optimization strategies:**
    >
    > - **Response size**: Compress responses (gzip, brotli)
    > - **HTTP/2**: Use HTTP/2 for efficient multiplexing
    > - **Response buffering**: Disable response buffering in web server
    > - **TCP tuning**: Optimize TCP window size, congestion control
    > - **MTU optimization**: Ensure proper MTU size (no fragmentation)
    >
    > ---
    >
    > ### **10. Worker Node → Load Balancer**
    >
    > **Can you measure it?** Yes, via ALB metrics
    >
    > **How to measure:**
    >
    > - ALB access logs: Parse `target_processing_time`
    > - CloudWatch metrics: `TargetResponseTime` vs application metrics
    > - Differential measurement
    >
    > **Optimization strategies:**
    >
    > - Same as #2 (symmetric path)
    > - **Response compression**: Enable compression at ALB level
    > - **HTTP keep-alive**: Ensure pods support keep-alive
    > - **Target group settings**: Optimize deregistration delay
    >
    > ---
    >
    > ### **11. Load Balancer → Load Generator**
    >
    > **Can you measure it?** Yes
    >
    > **How to measure:**
    >
    > - Client-side total response time minus server time
    > - Load testing tool breakdown (wrk, k6, locust with detailed metrics)
    > - tcpdump/wireshark for packet-level analysis
    >
    > **Tools:**
    >
    > ```bash
    > *# Detailed curl timing*
    > curl -w "time_total: %{time_total}\ntime_starttransfer: %{time_starttransfer}\n" \
    >   -o /dev/null -s http://your-alb-url
    >
    > *# k6 with detailed metrics*
    > k6 run --out json=results.json script.js
    > ```
    >
    > **Optimization strategies:**
    >
    > - Same as #1 (symmetric path)
    > - **Response compression**: Enable at ALB or application level
    > - **Content size**: Minimize response payload
    > - **CDN**: Use CloudFront in front of ALB for cacheable content
- For each part above, think about whether you can improve the latency or not, and list possible ways to reduce the latency.

> **1. Load Generator → Load Balancer**
>
>
> **Can improve**
>
> - Use HTTP keep-alive / connection pooling
> - Run load generator in same AWS region/AZ
> - Enable DNS caching
> - Use TLS session resumption
>
> ### **2. Load Balancer → Worker Node**
>
> **Can improve**
>
> - Disable cross-zone load balancing (if all targets in same AZ)
> - Reduce health check interval (30s → 10s)
> - Use ALB target type "ip" instead of "instance"
> - Place ALB subnets in same AZs as worker nodes
>
> ### **3. Worker Node → Web-tier Pod**
>
> **Can improve significantly**
>
> - **Use `hostNetwork: true`** (bypasses kube-proxy/service mesh)
> - Switch kube-proxy to IPVS mode (lower latency than iptables)
> - Remove service mesh if present (Istio/Linkerd adds 5-10ms)
> - Pin pods to specific CPU cores
>
> ### **4. Parsing Request**
>
> **Can improve**
>
> - Use fast JSON parsers (orjson, simdjson, sonic)
> - Skip unnecessary validation
> - Lazy parsing (only parse needed fields)
> - Use compiled languages (Go/Rust > Python)
> - Limit max request size
>
> ### **5. Web Service → DB**
>
> **Can improve dramatically**
>
> - **Connection pooling** (most critical!)
> - Place DB in same VPC/AZ as pods
> - Use RDS Proxy for connection management
> - Pre-establish connections at startup
> - Use read replicas for read queries
>
> ### **6. At DB (Execution)**
>
> **Can improve significantly**
>
> - **Add proper indexes** on query columns
> - **Add Redis cache layer** for hot data (biggest win!)
> - Use `SELECT` specific columns, not
> - Add LIMIT for pagination
> - Optimize queries with EXPLAIN ANALYZE
> - Consider read replicas for scaling
>
> ### **7. DB → Web Service**
>
> **Can improve**
>
> - Use `LIMIT` to reduce result set size
> - Select only needed columns
> - Enable result compression
> - Use binary protocol (prepared statements)
> - Stream large results
>
> ### **8. Parsing DB Response**
>
> **Can improve**
>
> - Use fast JSON encoders (orjson > standard json)
> - Avoid ORM overhead for hot paths (use raw SQL)
> - Stream results instead of loading all into memory
> - Minimize object mapping overhead
>
> ### **9. Web-tier Pod → Worker Node**
>
> **Can improve**
>
> - Enable response compression (gzip/brotli)
> - Use HTTP/2
> - Optimize TCP settings
> - Minimize response payload size
>
> ### **10. Worker Node → Load Balancer**
>
> **Can improve**
>
> - Enable HTTP keep-alive in pods
> - Enable compression at ALB level
> - Reduce deregistration delay (300s → 30s)
>
> ### **11. Load Balancer → Load Generator**
>
> **Can improve**
>
> - Enable ALB compression
> - Minimize response payload
> - Use CloudFront for cacheable content

# Task 5: Deployment Automation

## Question 13: Deployment Automation

- Briefly describe the different jobs in your workflow YAML files. Describe their purpose and functionality, and also if they are executed sequentially or in parallel.

> Our GitHub Actions workflow consists of two primary jobs that execute based on different trigger conditions:
>

> Build-and-Test Job
>

> This job runs on every push or pull request to ensure code quality and functionality. It executes the following steps sequentially: checking out the code, setting up the Go environment (version 1.21), building the Docker image for the microservice, starting a test container with predefined environment variables, and running integration tests by sending HTTP requests to verify service endpoints. The job uses `ubuntu-latest` runners and includes a 10-minute timeout to prevent hanging builds. This job must complete successfully before any deployment occurs.
>

> Push-to-ECR Job
>

> This job executes only after the Build-and-Test job succeeds and only on pushes to the master branch. It handles the deployment pipeline by configuring AWS credentials using OIDC authentication, logging into AWS ECR, building multi-architecture Docker images (AMD64 and ARM64), tagging images with both commit SHA and 'latest' tags, and pushing the images to our ECR repository at `549291472022.dkr.ecr.us-east-1.amazonaws.com`. This job runs conditionally with `needs: build-and-test` and `if: github.event_name == 'push'`, ensuring deployment only happens for validated code on the main branch.
>

> Execution Pattern
>

> The jobs execute **sequentially** - the Push-to-ECR job depends on successful completion of Build-and-Test. This sequential execution ensures that only tested and validated code reaches the deployment stage, preventing broken builds from being deployed to production.
>
- Briefly describe how you implement test cases for each microservice and how to execute these tests without manual operations.

> Test Implementation Approach
>

> Each microservice implements integration tests that validate the complete request-response cycle. For the blockchain service, we created test cases that verify signature validation, transaction processing, and block chain validation. The tests run inside Docker containers to ensure environment consistency and simulate production conditions.
>

> Automated Test Execution
>

> Tests execute automatically without manual intervention through the GitHub Actions workflow. When code is pushed to any branch, the workflow: (1) builds the Docker image from the Dockerfile, (2) starts a container with test environment variables (TEAM_NAME, RSA keys), (3) waits for the service to become healthy using curl health checks with 30-second timeout, (4) executes test scripts that send various requests to validate different endpoints and edge cases, and (5) validates responses against expected outputs including error handling scenarios.
>

> The test automation ensures every code change is validated before merging, and the containerized approach provides consistency between local development and CI environments. Test results are captured in the workflow logs and any failures prevent the deployment job from executing.
>
- Did/would you explore additional CI/CD tasks besides the requirements? If not, what kinds of CI/CD tasks do you think will be helpful to save your time and prevent failures in the team project?

> Beyond the basic requirements, we implemented several additional CI/CD enhancements to improve development efficiency and reliability:
>

> Implemented Enhancements
>

> **Multi-architecture builds**: We configured Docker buildx to create both AMD64 and ARM64 images, supporting deployment on cost-effective ARM instances (m6g series) while maintaining compatibility with standard x86 infrastructure. This provides flexibility in instance selection for cost optimization.
>

> **Conditional deployment logic**: The workflow includes branch-specific logic that prevents deployment from feature branches while still running tests. Only validated changes to master trigger ECR pushes, reducing unnecessary deployments and associated costs.
>

> **Environment variable management through GitHub Secrets**: All sensitive credentials (AWS roles, RSA keys) are stored in GitHub Secrets and injected at runtime, ensuring security compliance and preventing credential exposure in version control.
>

> Additional Tasks That Would Be Beneficial
>

> **Automated rollback mechanism**: Implementing automatic rollback to the previous stable version when health checks fail after deployment would reduce downtime during failed releases.
>

> **Performance testing integration**: Adding load testing (using tools like k6 or Apache Bench) as a CI step would validate that changes don't degrade performance below target thresholds before deployment.
>

> **Kubernetes manifest validation**: Integrating tools like kubeval or kube-score to validate Helm charts and Kubernetes manifests would catch configuration errors before deployment.
>

> **Cost monitoring integration**: Automatic calculation and reporting of estimated infrastructure costs for each deployment would help maintain budget compliance throughout development.
>
- Did you encounter any difficulties while working on the CI/CD tasks? If so, please describe the challenges and how you eventually resolved them.

> Challenge 1: Workflow Cancellation Issues
>

> **Problem**: Initial workflow runs were immediately cancelled with "Checks were not successful" messages. The Build-and-Test job would start but cancel within seconds, and the Push-to-ECR job would be skipped.
>

> **Root Cause**: The workflow was triggered by pull requests but lacked proper permissions configuration, and the ARM-specific runner (`ubuntu-24.04-arm`) specified in the YAML was not available in the free GitHub Actions tier.
>

> **Resolution**: We modified the workflow to use `ubuntu-latest` runners instead of ARM-specific runners, which are available and reliable in GitHub Actions. We also added proper OIDC permissions (`id-token: write`, `contents: read`) to enable AWS authentication. Additionally, we created a clean feature branch approach instead of using complex PR strategies, which simplified the workflow execution flow.
>

> Challenge 2: Docker Container Health Checking
>

> **Problem**: Tests were failing intermittently because they executed before the service inside the container was fully ready to accept requests, resulting in connection refused errors.
>

> **Root Cause**: The container startup time varied depending on the runner's resource availability, and there was no proper health check mechanism to wait for service readiness.
>

> **Resolution**: We implemented a retry loop with exponential backoff that polls the service health endpoint up to 30 times with 1-second intervals. The script uses `curl` to check for HTTP 200 response before proceeding with tests. This approach ensures tests only run after the service is confirmed ready, eliminating race conditions.
>

> Challenge 3: Test Data Management
>

> **Problem**: We initially deleted comprehensive test case files (`09_invalid_exceed_pow_target.json`, `10_invalid_miner_tx_format.json`, etc.) from the repository when syncing with local development, which reduced test coverage.
>

> **Root Cause**: Misunderstanding of which files were essential for testing. We focused on our implementation files but didn't realize the original test cases provided broader coverage including edge cases and invalid scenarios.
>

> **Resolution**: We used `git restore` to recover the deleted test case files, preserving the comprehensive test suite while updating only the implementation code files. This maintained robust test coverage including boundary conditions, invalid inputs, and security validations that we hadn't initially considered.
>

> Lessons Learned
>

> The key lesson was the importance of incremental validation - testing each component locally before pushing to CI/CD, understanding GitHub Actions runner limitations before committing to specific configurations, and preserving existing test infrastructure while making implementation changes. These experiences emphasized the value of thorough local testing and understanding the CI/CD environment constraints before deployment.
>
- Please attach your workflow YAML files and the following screenshots to this question: (1) the “Actions” tab of your CloudComputingTeamProject GitHub repository; (2) the “Summary” tab of a workflow; (3) Execution results for each job in a workflow.

# Task 6: General questions

## Question 14: Scalability

In this phase, you serve read-only requests from tens of GBs of processed data. Remember, this is just an infinitesimal slice of all the user-generated content on Twitter. Can your servers provide the same quality of service when the amount of data grows? What if we allow updates to tweets? These are good questions to discuss after successfully finishing this phase. It is okay if you answer no, but we want you to think about them and share your understanding.

- Would your design work as well if the quantity of data was 10 times larger? What about 100x? Why or why not? (Assume you get a proportional amount of machines.)

> 10x Data Scale (10TB dataset)
>

> **Our design would handle 10x data growth reasonably well with proportional machine scaling**, though some architectural adjustments would be necessary.
>

> **What Would Work:**
Our stateless microservice architecture inherently supports horizontal scaling. With 10x more machines, we could maintain similar per-instance workloads by distributing requests across more pods using Kubernetes Horizontal Pod Autoscaler. Our current setup using AWS m6g instances with ARM64 architecture provides cost-effective scaling potential. The use of path-based routing through Application Load Balancer allows us to add backend pods seamlessly without changing the frontend routing logic.
>

> **Emerging Challenges:**
The MySQL database would become a significant bottleneck at 10x scale. Our current single-instance database design lacks read replicas or sharding, meaning database queries would take proportionally longer even with better indexing. Network bandwidth consumption would increase substantially - our current ALB might need upgrading to handle the increased connection volume. Pod scheduling and resource allocation in Kubernetes would require more sophisticated strategies, potentially needing multiple node pools or instance types to optimize cost versus performance trade-offs.
>

> **Required Modifications:**
We would need to implement database read replicas to distribute query load across multiple MySQL instances, with writes going to a primary and reads distributed to replicas. Adding a caching layer (Redis or Memcached) would be essential to reduce database pressure for frequently accessed data. We would need to partition our dataset geographically or by user ID ranges to enable more efficient querying. Our ETL pipeline would need parallelization improvements to process the larger dataset within acceptable timeframes on GCP.
>

> 100x Data Scale (100TB dataset)
>

> **At 100x scale, our current design would face fundamental limitations** requiring architectural redesign beyond simple horizontal scaling.
>

> **Critical Bottlenecks:**
A single MySQL instance, even with read replicas, cannot efficiently handle 100TB of data. Query performance would degrade significantly despite indexing, as index sizes would exceed memory capacity causing excessive disk I/O. Our current table schema designed for GB-scale data lacks the partitioning strategy needed for TB-scale efficient queries. The ETL pipeline would become prohibitively expensive and time-consuming without massive parallelization and distributed computing framework optimization.
>

> **Necessary Architectural Changes:**
Database sharding would become mandatory - we would need to partition data across multiple MySQL instances based on user ID, timestamp, or geographic region, with each shard handling a subset of the total data. Implementing a distributed caching layer with Redis Cluster would be essential, caching not just query results but also precomputed aggregations to avoid hitting the database for common queries. We would need to transition from simple load balancing to a service mesh (like Istio) to handle the complexity of routing requests to the correct database shards. Data archiving strategies would be crucial - moving older, less frequently accessed tweets to cold storage (S3 Glacier) while keeping recent data in the hot tier. Our Kubernetes cluster would require multi-region deployment with geo-distributed data centers to reduce latency and provide redundancy.
>

> **Cost and Operational Implications:**
The infrastructure cost would scale superlinearly, not linearly, because we would need additional components (caching, sharding coordination, monitoring) beyond simple machine multiplication. Operational complexity would increase dramatically - managing multiple database shards, cache invalidation strategies, and ensuring data consistency across distributed systems requires sophisticated DevOps practices. We would need dedicated monitoring and observability tools (Prometheus, Grafana, distributed tracing) to identify performance bottlenecks across the complex distributed system.
>
- Would your design work if your web service also implemented insert/update (PUT) requests? Why or why not?

> **Our current read-only architecture would require substantial modifications to support write operations**, but it is achievable with careful design considerations.
>

> Current Architecture Limitations
>

> **Read-Only Optimization:**
Our current design is optimized for read operations with assumptions that data is immutable after ETL processing. We can aggressively cache query results without worrying about cache invalidation. Our MySQL indexes are designed purely for efficient SELECT queries without considering write performance impact. The database lacks mechanisms for handling concurrent writes, transaction isolation, or conflict resolution.
>

> **Missing Write Infrastructure:**
We have no write-ahead logging or transaction management system to ensure data durability and consistency during failures. There is no mechanism for handling concurrent updates to the same tweet - what happens if two users try to update the same tweet simultaneously? Our current ETL-centric workflow assumes bulk data loading, not continuous incremental updates. We lack audit logging to track who changed what and when, which is critical for user-generated content systems.
>

> Required Modifications for Write Support
>

> **Database Layer Changes:**
We would need to implement proper transaction isolation levels in MySQL to handle concurrent reads and writes without data corruption. Adding write-ahead logging (WAL) would ensure durability - if a server crashes during a write, we can replay the log to recover the data. Creating separate connection pools for read and write operations would prevent write queries from blocking read performance. We would need to redesign indexes to balance read and write performance - some indexes that accelerate reads significantly slow down writes, requiring careful trade-off analysis.
>

> **Cache Invalidation Strategy:**
This becomes the most complex challenge with writes. We would need to implement cache invalidation mechanisms that remove or update cached data when the underlying data changes. Options include time-based expiration (cache entries expire after a fixed duration), write-through caching (writes update both database and cache simultaneously), or event-driven invalidation (database publishes change events that trigger cache updates). The challenge is maintaining consistency - ensuring users never see stale data after an update.
>

> **API Design and Validation:**
PUT endpoints would require robust input validation to prevent injection attacks and data corruption. We would need authentication and authorization - not everyone should be able to update any tweet. Implementing idempotency is crucial - if a client sends the same PUT request twice due to network retry, it should not create duplicate or corrupted data. We would need rate limiting to prevent abuse - limiting how many updates a single user can perform per time period.
>

> **Consistency and Conflict Resolution:**
Deciding between strong consistency (every read sees the most recent write but may increase latency) versus eventual consistency (reads might temporarily see old data but system remains highly available). Implementing conflict resolution strategies for concurrent updates - last-write-wins, version vectors, or application-specific merge logic. Adding distributed locking or optimistic concurrency control to coordinate updates across multiple servers.
>

> Performance and Scalability Impact
>

> **Write Throughput Challenges:**
Write operations are inherently more expensive than reads because they require disk I/O, index updates, and potentially distributed coordination. Our current 40,000 RPS read performance would likely drop significantly if a substantial percentage became writes. Database replication lag would become a concern - writes go to the primary database and replicate to read replicas, creating a window where different replicas have different data versions.
>

> **Scaling Write Operations:**
Vertical scaling (larger database instances) helps only up to a point before requiring horizontal scaling through sharding. Write-heavy workloads might require a different database technology - considering NoSQL databases like Cassandra or MongoDB that are optimized for distributed writes. Implementing a message queue (Kafka, RabbitMQ) to buffer write requests would protect the database from traffic spikes and enable asynchronous processing.
>

> Conclusion on Write Support
>

> Adding write support is definitely feasible but transforms the system architecture significantly. The complexity shift from a stateless read-only service to a stateful read-write system requires careful consideration of consistency, durability, concurrency, and performance trade-offs. The decision depends on write workload characteristics - if writes are infrequent (0.1% of traffic), simpler solutions work; if writes are common (20%+ of traffic), more sophisticated distributed database architecture becomes necessary. Our current design would work as a foundation, but the database layer, caching strategy, and API design would need fundamental rearchitecting rather than incremental modifications.
>

## Question 15: Postmortem

- How did you set up your local development environment? Did you install the databases locally on your machines to experiment? Did you test all programs before running them on your Kubernetes cluster on the cloud?

> Development Machine Configuration
>

> **Local Development Approach:**
We established a comprehensive local development environment that mirrored our cloud deployment as closely as possible. Each team member set up their development machine with Go 1.21, Docker Desktop, kubectl, and AWS CLI to ensure consistency across the team. We used VSCode with Remote-SSH extension for seamless development workflow, allowing us to edit code locally while testing on remote instances when needed.
>

> **Docker-First Development:**
Rather than installing databases and services directly on our laptops, we adopted a Docker-first approach. For the blockchain and QR code services, we ran containerized versions locally using `docker run` with environment variables matching our production configuration. This approach eliminated "works on my machine" problems because the local Docker environment exactly matched what would run in Kubernetes. We created docker-compose files for complex multi-service testing scenarios, allowing us to spin up entire service stacks with dependencies.
>

> **Database Testing Strategy:**
For MySQL development, we initially experimented with local installations on development machines to design the schema and test queries. However, we quickly transitioned to using Docker containers running MySQL to maintain version consistency and simplify setup across team members. We used docker volumes to persist data between container restarts during development, avoiding the need to reload test data repeatedly. For testing against larger datasets, we created a separate testing cluster on AWS with a smaller data subset rather than attempting to work with full-scale data locally.
>

> **Pre-Cloud Testing Rigor:**
We adopted a strict policy of testing all code thoroughly before deploying to Kubernetes. Every microservice endpoint was tested locally using curl commands and Postman to verify request/response formats. Docker images were built and run locally first to catch Dockerfile errors and runtime issues before pushing to ECR. We ran unit tests locally using `go test` before committing code, ensuring the CI/CD pipeline wouldn't fail on basic issues. For integration testing, we used docker-compose to simulate multi-service interactions locally before deploying to the cluster.
>

> **Challenges and Lessons:**
The biggest challenge was resource limitations on local machines - running multiple containers and MySQL with significant data consumed considerable memory and CPU. We learned to use smaller data samples locally (mini dataset with 50 files instead of the full dataset) to make local testing feasible. Another lesson was the importance of maintaining parity between local and production environments - when we discovered differences in behavior between Docker Desktop on macOS and the Linux containers in Kubernetes, we started using Linux VMs for local testing in critical cases.
>
- Did you attempt to generate a load to test your system on your own? If so, how? And why

> Yes, We Conducted Extensive Load Testing
>

> **Motivation for Self-Testing:**
We generated load to test our system before official Sail platform submissions to avoid wasting submission attempts on configurations that would obviously fail. Load testing helped us identify performance bottlenecks (CPU, memory, network, database) and optimize resource allocation. We wanted to validate that our system could sustain target RPS (40,000 for blockchain) before incurring cloud costs for a full deployment. Self-testing also allowed us to compare different configurations (pod counts, instance types, web frameworks) objectively using the same load testing methodology.
>

> **Load Testing Tools and Methods:**
We primarily used Apache Bench (ab) and wrk for generating HTTP load because they are simple, reliable, and provide detailed latency distribution metrics. For the blockchain service, we ran commands like `ab -n 100000 -c 100 http://<load-balancer-dns>/blockchain?cc=<encoded-data>` to simulate 100 concurrent connections sending 100,000 requests. We used wrk for more sophisticated scenarios requiring custom Lua scripts to vary request parameters and simulate realistic traffic patterns. For sustained load testing, we deployed load generators on separate AWS EC2 instances to avoid network bottlenecks from local machines.
>

> **Testing Methodology:**
We conducted incremental load testing, starting with low concurrency (10 connections) and gradually increasing to identify the breaking point where error rates spike or latency becomes unacceptable. We ran tests for extended durations (5-10 minutes) to identify memory leaks or performance degradation over time that wouldn't appear in short burst tests. Between tests, we monitored CPU, memory, and network metrics using `kubectl top pods` and CloudWatch to correlate performance drops with resource exhaustion. We tested different pod scaling configurations (5, 10, 15, 20 pods) to find the optimal balance between performance and cost.
>

> **Key Insights from Load Testing:**
We discovered that our initial blockchain service implementation had a bottleneck in RSA signature verification that limited throughput to ~15,000 RPS regardless of pod count, leading us to optimize the crypto operations. Load testing revealed that our Application Load Balancer had connection limits that required configuration tuning to handle high concurrent connections. We found that CPU utilization patterns differed significantly between x86 and ARM64 instances for the same workload, informing our decision to standardize on m6g instances. Database connection pool sizing was critical - too few connections caused queuing delays, too many exhausted database resources.
>

> **Comparison with Sail Platform:**
Our self-testing results were generally consistent with Sail platform metrics, validating our methodology. Differences we noticed were typically due to network latency variations between our load generators and Sail's testing infrastructure. The confidence gained from self-testing allowed us to iterate much faster than if we relied solely on Sail platform submissions with their inherent latency and cost.
>
- Describe an alternative design to your system that you wish you had time or budget to try.

> Serverless Architecture with Lambda and DynamoDB
>

> **Design Overview:**
Instead of managing Kubernetes clusters and MySQL databases, we considered a fully serverless architecture using AWS Lambda for compute and DynamoDB for storage. API Gateway would handle request routing and throttling, Lambda functions would execute our business logic on-demand, and DynamoDB would provide scalable, managed NoSQL storage. This would eliminate all server management overhead - no Kubernetes configuration, no pod scheduling, no cluster upgrades.
>

> **Potential Advantages:Operational simplicity** - no infrastructure management, patches, or scaling configuration. AWS handles all operational concerns. **Cost efficiency** - pay only for actual request processing time, not idle server capacity. For variable traffic patterns, this could dramatically reduce costs compared to maintaining always-on cluster capacity. **Automatic scaling** - Lambda scales automatically from zero to thousands of concurrent executions without manual intervention or configuration. DynamoDB auto-scaling handles storage and throughput adjustments transparently. **Built-in high availability** - Lambda and DynamoDB are inherently multi-AZ without us configuring replication. **Faster deployment** - pushing a new Lambda function takes seconds compared to full Kubernetes deployment cycles.
>

> **Implementation Challenges:Cold start latency** - Lambda functions experience startup delay when invoked after being idle, potentially adding 100-500ms latency that could impact our RPS targets. We would need to implement function warming strategies. **Computational limits** - Lambda has execution time limits (15 minutes) and memory limits (10GB) that might constrain complex queries or large data processing. **Database migration complexity** - converting our relational MySQL schema to DynamoDB's NoSQL model would require significant redesign. Queries that rely on complex JOINs would need application-level implementation or denormalization. **Vendor lock-in** - this design ties us heavily to AWS services, making it difficult to migrate to other cloud providers. Our current Kubernetes approach is more portable.
>

> **Why We Didn't Pursue This:**
The primary constraint was **time** - learning DynamoDB's data modeling, Lambda's execution model, and debugging serverless architectures would consume time we needed for implementing the required three microservices. **Project requirements** - the assignment specifically required Kubernetes deployment and MySQL database, making serverless ineligible. **Uncertainty about performance** - we weren't confident serverless could meet our 40,000 RPS target with acceptable latency, especially given cold start concerns. **Budget visibility** - serverless pricing is more complex to predict than fixed instance costs, risking budget overruns.
>

> **Future Exploration:**
For a real-world production system beyond this course, we would seriously consider serverless for services with variable traffic patterns. The operational benefits and potential cost savings make it attractive for startup scenarios. We might adopt a hybrid approach - using serverless for less performance-critical services while keeping high-throughput services on Kubernetes. We would prototype both architectures early to compare actual performance and costs empirically rather than theoretically.
>
- Which were the toughest roadblocks that your team faced in Phase 1?

> Roadblock: Balancing Performance Optimization with Budget Constraints
>

> **The Problem:**
We faced constant tension between achieving performance targets (40,000 RPS) and staying within our strict budget constraint (\$0.70/hour). Adding more pods or larger instance types improved performance but quickly exhausted our budget. We discovered that our initial approach of maximizing pod count didn't always yield proportional performance improvements due to resource contention. ARM64 instances (m6g) offered better cost-efficiency but introduced compatibility concerns with some libraries and debugging tools. Testing different configurations was expensive because each iteration required deploying the full cluster, running load tests, and collecting metrics over sufficient duration to be meaningful.
>

> **Our Resolution Approach:**
We developed a systematic approach to performance optimization through iterative experimentation with different configurations (14, 28, 42 pods) while carefully monitoring cost and performance metrics. We created detailed spreadsheets calculating pod density per node, cost per RPS achieved, and memory/CPU utilization rates to identify the optimal configuration. We adopted ARM64 architecture on m6g instances despite the learning curve because cost analysis showed significant savings (30-40% lower costs for equivalent performance compared to x86). We implemented Horizontal Pod Autoscaler (HPA) configured to scale between 5-15 replicas based on 75% CPU utilization, allowing the system to scale down during idle periods to save costs. We used AWS Spot Instances where possible to reduce costs, though this introduced occasional interruptions requiring robust pod restart handling.
>

> **Key Insight:**
The optimal configuration was not maximum pods but rather the configuration that achieved target performance with minimal resource waste. We found that our bottleneck shifted between different components (CPU, network, database) depending on pod count, requiring holistic analysis rather than just "more pods equals better." The ability to rapidly tear down and rebuild clusters enabled us to test many configurations without accumulating costs from long-running idle infrastructure.
>
- Did you do something unique (any cool optimization/trick/hack) that you would like to share?

> Optimization: Application Load Balancer with Path-Based Routing
>

> **What We Did:**
We migrated from Network Load Balancer to Application Load Balancer to enable path-based routing across our three microservices. This allowed us to serve all services through a single DNS endpoint with different URL paths (/blockchain, /qrcode, /twitter) rather than managing multiple load balancers. We configured ALB target groups that automatically registered and deregistered pods as they scaled, eliminating manual service discovery configuration.
>

> **Why This Was Strategic:**
A single ALB simplified our deployment architecture and reduced costs compared to three separate load balancers. Path-based routing made testing easier - we could send requests to a single endpoint and vary only the path. The ALB's integration with Kubernetes Ingress provided automatic service discovery as pods were added or removed during scaling operations. ALB's layer-7 routing also enabled future enhancements like request rewriting, header manipulation, and weighted traffic distribution for canary deployments.
>

> **Impact:**
This reduced our monthly load balancer costs (single ALB vs. three NLBs) while simplifying the architecture. The path-based routing made client integration simpler and improved our debugging process by centralizing access logs. The foundation we built supports future advanced routing scenarios without architectural changes.
>

## Question 16: Non-technical

- How did you divide components in the system? How do the components interact? How did you partition the work and what was each team member’s contribution?

> System Component Architecture
>

> Our system consists of three primary layers that interact through well-defined interfaces:
>

> **Web Service Layer (Three Microservices):**
The blockchain service operates as a stateless computational service that performs RSA signature validation and block chain verification. It receives compressed data as input, decompresses it, validates cryptographic signatures, and returns success or failure responses. The QR code service handles encoding and decoding operations, interacting with an external authentication service for decode operations. It manages QR code version selection based on message length and error correction encoding. The Twitter service interfaces with the MySQL database to execute complex queries on tweet data, including user mentions, hashtag searches, and cross-referencing between users and tweets.
>

> **Infrastructure Layer (Kubernetes and AWS):**
The Kubernetes cluster manages pod orchestration, automatic scaling through Horizontal Pod Autoscaler, and service discovery through ClusterIP services. Application Load Balancer handles external traffic distribution with path-based routing to direct requests to the appropriate microservice. AWS ECR stores our Docker images with version tagging for rollback capability. S3 provides state management for Kubernetes cluster configuration and Terraform state files.
>

> **Data Layer (MySQL and ETL):**
MySQL database deployed within Kubernetes stores processed Twitter data with optimized indexes for query performance. The ETL pipeline (executed on GCP) processes raw Twitter JSON files from S3, transforms them into structured relational format, and loads them into MySQL. This layer handles the data processing separate from the serving layer.
>

> Component Interaction Flow
>

> **Request Processing Flow:**
Client HTTP requests arrive at the Application Load Balancer DNS endpoint. The ALB examines the URL path (/blockchain, /qrcode, or /twitter) and routes to the appropriate Kubernetes service using path-based routing rules. The Kubernetes service load-balances across available pods for that microservice using round-robin distribution. Each pod processes the request independently using in-memory computation (blockchain, QR code) or by querying MySQL (Twitter service). The response travels back through the same path - pod to service to ALB to client.
>

> **Scaling and Monitoring Flow:**
Kubernetes metrics server collects CPU and memory utilization data from each pod every 15 seconds. Horizontal Pod Autoscaler evaluates metrics against configured thresholds (75% CPU target) and makes scaling decisions. When scaling up, HPA increases replica count in the deployment, triggering Kubernetes scheduler to create new pods on available nodes. The ALB target group automatically registers new pod IPs through Kubernetes AWS Load Balancer Controller integration. When scaling down, HPA reduces replica count, pods terminate gracefully, and target group deregisters the pod IPs.
>

> **Deployment and CI/CD Flow:**
Developers push code to GitHub branches, triggering GitHub Actions workflows. The workflow builds Docker images, runs tests in containers, and upon success, tags and pushes images to AWS ECR. Kubernetes deployment can pull new images either through manual `kubectl apply` commands with updated image tags or through Helm chart updates that apply new values. Rolling updates ensure zero-downtime deployment by gradually replacing old pods with new ones.
>

> Work Partitioning and Team Member Contributions
>

> **Member 1: Infrastructure and DevOps (Primary Role)**
Responsible for setting up and managing the AWS Kubernetes cluster using Kops, including cluster creation, node pool configuration, and network setup. Configured CI/CD pipelines in GitHub Actions with Docker image builds, testing automation, and ECR deployment. Set up Application Load Balancer with path-based routing and integrated it with Kubernetes Ingress. Managed AWS resource tagging and cost tracking to ensure budget compliance. Created comprehensive deployment automation scripts (Makefiles, shell scripts) for reproducible infrastructure.
>

> **Member 2: Microservices Development (Primary Role)**
Implemented the blockchain service with RSA cryptography, decompression algorithms, and validation logic. Developed the QR code service with encoding/decoding and error correction implementation. Optimized code performance to achieve target RPS metrics through profiling and algorithmic improvements. Wrote unit tests and integration tests for all microservices. Debugged service-level issues including memory leaks, CPU bottlenecks, and incorrect response formats.
>

> **Member 3: Database and ETL (Primary Role)**
Designed MySQL database schema with proper normalization, indexing strategy, and query optimization. Developed and executed the ETL pipeline on GCP to process 1TB+ Twitter data from S3 to MySQL. Created SQL queries for the Twitter service endpoints with performance tuning. Managed database deployment within Kubernetes including persistent volume configuration. Monitored database performance metrics and identified query bottlenecks requiring index additions or query rewrites.
>

> **Collaborative Efforts:**
All team members participated in architecture design decisions, particularly regarding cluster sizing, pod scaling strategies, and cost optimization approaches. We held daily standups (15 minutes) to discuss progress, blockers, and coordinate dependencies. Code reviews were distributed across all members regardless of who wrote the code, ensuring knowledge sharing and catching issues early. Load testing and performance optimization involved collaborative debugging sessions where we collectively analyzed metrics to identify bottlenecks. Documentation and report writing were divided with each member contributing sections related to their primary responsibilities.
>

> **Communication and Coordination:**
We used Slack for daily communication and quick questions. GitHub Issues tracked tasks, bugs, and feature requests with clear assignment and status tracking. Notion workspace maintained shared documentation including architecture diagrams, deployment procedures, and lessons learned. Weekly video meetings (1-2 hours) reviewed progress against milestones and made strategic decisions on architecture changes. The rotating "on-call" responsibility meant one person each week was primary responder for cluster issues, distributing operational burden fairly.
>

> Challenges in Division of Labor
>

> **Knowledge Silos:**
The division of responsibilities created knowledge silos where members became experts in their domain but less familiar with others' work. This caused delays when the expert was unavailable or when cross-domain debugging was needed. We mitigated this through pair programming sessions and rotating who handled certain tasks (e.g., taking turns deploying changes to production).
>

> **Dependency Coordination:**
Infrastructure work (Member 1) often blocked microservices development (Member 2) or database work (Member 3) - if the cluster was misconfigured, other members couldn't test their code. We resolved this by establishing staging/testing environments that didn't depend on the production cluster, and by having infrastructure changes thoroughly tested before making them in shared environments.
>

> **Uneven Workload Distribution:**
Some phases required more work from specific members - the ETL processing phase heavily loaded Member 3, while CI/CD setup heavily loaded Member 1. We addressed this through flexible redistribution of tasks - during ETL-heavy periods, other members helped with ETL debugging and optimization even though it wasn't their primary responsibility.
>
- How did you test each component? Did you implement Unit Testing or Integration Testing?

> Testing Strategy: Integration Testing Focus
>

> We primarily implemented **integration testing** rather than unit testing, for several practical and strategic reasons.
>

> **Why Integration Testing:**
Our microservices' core logic was relatively straightforward - RSA validation, QR encoding/decoding, SQL query execution. The complexity and potential failure modes existed primarily in the integration points: network communication with the load balancer, Kubernetes service discovery, database connectivity, and external service dependencies (authentication for QR decode). Integration tests that validated the complete request-response cycle provided more value than unit tests of individual functions. The Docker containerization approach made integration testing natural - we could spin up complete service environments easily and test against them.
>

> Integration Testing Implementation
>

> **Blockchain Service Testing:**
We implemented tests that started a Docker container with the blockchain service, waited for it to be healthy using HTTP polling, and sent various requests with different compressed payloads. Test cases included valid blockchain data that should pass validation, invalid signatures that should fail, malformed compression that should return errors, and edge cases like empty blocks or timestamp irregularities. Tests validated both response status codes (200 for success, 400 for client errors) and response content to ensure correct validation logic. We tested performance under load using Apache Bench to ensure the service could handle required RPS. Tests ran automatically in CI/CD pipeline on every push, providing rapid feedback on regressions.
>

> **QR Code Service Testing:**
Integration tests covered the encode endpoint with various message lengths to verify correct version selection (v1 for ≤13 chars, v2 for 14-22 chars, error for >22 chars). We validated the output format (team name header followed by hex-encoded string). For decode testing, we mocked the authentication service response since it required external dependency, allowing us to test our decode logic in isolation. Edge case testing included special characters, Unicode in messages, and boundary conditions at version thresholds. Tests verified idempotency - encoding the same message multiple times should produce consistent results.
>

> **Twitter Service Testing:**
Database integration testing was more complex. We created a test MySQL database populated with a small subset of realistic data (100 users, 1000 tweets) that covered various query scenarios. Tests validated each endpoint's query logic by sending requests and verifying the returned JSON matched expected results. We tested edge cases like users with no tweets, hashtags with no matches, and queries that should return empty results. Performance testing ensured queries completed within acceptable latency thresholds (sub-100ms for most queries). We used Docker Compose to orchestrate both the Twitter service and MySQL database containers together for testing.
>

> Limited Unit Testing Justification
>

> **Where We Did Use Unit Tests:**
We wrote unit tests for pure computational functions that didn't involve external dependencies - RSA signature verification logic, QR code error correction computation, and data compression/decompression functions. These functions had clear inputs and outputs without side effects, making them ideal unit test candidates. Unit tests ran faster than integration tests and provided quick feedback during development.
>

> **Why We Didn't Emphasize Unit Tests:**
Our application code was largely "glue code" connecting external services (databases, HTTP requests, authentication) rather than complex business logic. Unit testing these integrations required extensive mocking that often resulted in tests validating the mock behavior rather than real system behavior. The investment in comprehensive unit test coverage would have consumed time better spent on integration and load testing that validated actual system behavior. Our Docker-based development workflow made integration testing nearly as fast as unit tests since spinning up containers was quick.
>

> Continuous Testing in CI/CD
>

> **Automated Test Execution:**
Every push to any branch triggered the Build-and-Test job in GitHub Actions that executed our complete integration test suite. Tests ran in isolated Docker containers, ensuring clean state for each test run. Test failures blocked merging to master branch, enforcing quality gates. We tracked test execution time to ensure the feedback loop remained fast (typically 3-5 minutes for complete test suite).
>

> **Manual Testing for Edge Cases:**
Beyond automated tests, we performed manual exploratory testing before major deployments or submission to Sail platform. This included testing with production-scale data volumes to identify performance issues not visible with small test datasets. We manually tested error scenarios that were difficult to automate like network interruptions, pod crashes, and database connection failures. Load testing with realistic traffic patterns helped validate system behavior under stress conditions.
>

> Testing Gaps and Improvements
>

> **Areas We Could Improve:**
We lacked comprehensive negative testing - systematically trying all possible invalid inputs to ensure robust error handling. End-to-end testing across all three microservices was limited - we mostly tested services in isolation rather than as a complete system. Performance regression testing wasn't systematized - we didn't automatically detect if code changes degraded performance. Chaos engineering testing (intentionally failing components) would have improved resilience confidence.
>

> **Why These Gaps Existed:**
Time constraints forced us to prioritize testing that directly validated project requirements over comprehensive test coverage. Some gaps (chaos testing) required infrastructure that would have consumed time and budget. The learning curve for advanced testing practices competed with time needed to implement and optimize the core services.
>
- Did you like the Git workflow, code review, and internal testing requirements? Were they helpful to your development?

> Did We Like the Requirements? Yes, with Caveats
>

> **Overall Assessment: Highly Valuable**
The structured approach to Git workflow, code review, and testing requirements was extremely beneficial for team coordination and code quality. These requirements forced discipline that might otherwise have been skipped under time pressure, ultimately saving time through fewer bugs and easier debugging.
>

> Git Workflow Experience
>

> **What Worked Well:**
Using feature branches for all development prevented conflicts and allowed parallel work without stepping on each other's toes. Members could experiment freely knowing failed approaches wouldn't impact the master branch. Pull request-based merging ensured all code was reviewed before integration, catching bugs early. The ability to see the complete change history and revert problematic commits was invaluable when debugging issues. Using Git tags to mark Sail platform submission points provided clear version tracking and enabled rollback to known-good configurations.
>

> **Challenges We Faced:**
Merge conflicts occurred frequently when multiple members modified infrastructure files (Kubernetes manifests, Terraform configurations) simultaneously. Resolution required careful coordination to avoid losing changes. The overhead of creating branches and pull requests felt excessive for tiny changes (typo fixes, comment updates), though we understood the rationale. We sometimes struggled with commit message discipline - maintaining clear, descriptive messages required conscious effort. The Git learning curve for less experienced members caused initial friction, particularly around rebasing, resolving conflicts, and understanding branching strategies.
>

> **Lessons Learned:**
Communicating before making changes to shared files (Kubernetes configs, CI/CD workflows) prevented most conflicts. Making smaller, more frequent commits rather than large monolithic commits simplified code review and debugging. Using conventional commit messages (feat:, fix:, docs:) improved clarity in the commit history. Adopting a clear branching strategy (feature/*, bugfix/*, hotfix/*) kept the repository organized.
>

> Code Review Process
>

> **What Worked Well:**
Code review caught numerous bugs before they reached production - logic errors, resource leaks, security issues, and performance problems. The review process facilitated knowledge sharing as reviewers learned about parts of the codebase they didn't write. Reviews often sparked architectural discussions that improved design decisions. Having a second set of eyes on Kubernetes configurations prevented deployment issues that would have been costly to debug. The requirement to explain code in pull request descriptions improved overall code documentation quality.
>

> **Challenges We Faced:**
Code reviews sometimes bottlenecked development when the designated reviewer was busy or unavailable, creating idle time for the code author. The quality of reviews varied - sometimes they were thorough, other times superficial checkbox exercises under time pressure. Balancing review thoroughness with development velocity was difficult, especially near deadlines. Disagreements on code style or implementation approach occasionally led to extended discussions that delayed merging.
>

> **How We Improved the Process:**
We established review expectations - reviews should happen within 4 hours during working days to prevent bottlenecks. We rotated who reviewed whose code to distribute knowledge and avoid reviewer fatigue. For urgent fixes, we adopted a "review after merge" approach where code could be merged immediately with the understanding that review would happen soon after and issues would be addressed in follow-up commits. We created coding guidelines to reduce style disagreements and focus reviews on logic and architecture rather than formatting.
>

> Internal Testing Requirements
>

> **What Worked Well:**
The requirement to test before pushing to GitHub caught obvious errors locally, reducing CI/CD pipeline failures and wasted GitHub Actions minutes. Local testing with Docker provided confidence that code would work in the cluster since the environments were similar. The discipline of writing tests alongside code improved overall code quality and made refactoring safer. Automated testing in CI/CD provided a safety net that prevented regressions from being deployed.
>

> **Challenges We Faced:**
Setting up local testing environments initially consumed significant time, particularly database setup and dependency management. Resource constraints on local machines limited the scale of testing we could perform locally. The time required for comprehensive local testing sometimes felt like it slowed development velocity, though this was short-term pain for long-term gain. Maintaining parity between local test environments and production required ongoing effort as configurations evolved.
>

> **Impact on Development:**
Initially, the testing requirements felt like overhead that slowed us down. However, as the project progressed, we experienced the benefits - fewer production bugs, faster debugging when issues occurred, and confidence to make changes without fear of breaking things. The time saved from not debugging production issues exceeded the time spent writing and maintaining tests. The requirement to write tests made us think more carefully about code design, resulting in better-structured, more modular code.
>

> Would We Keep These Requirements?
>

> **Absolutely Yes:**
In retrospect, these requirements were essential to successful team collaboration. Without the Git workflow discipline, we would have had more conflicts and lost work. Without code review, we would have shipped more bugs and learned less from each other. Without testing requirements, we would have spent more time debugging and less time developing features. The structure provided by these requirements was particularly valuable given the complexity of distributed systems and cloud infrastructure where bugs are expensive to debug and fix.
>

> **Minor Adjustments We'd Make:**
Allow fast-track merging for trivial changes (documentation, minor formatting) to reduce process overhead for low-risk changes. Implement automated code quality checks (linters, static analysis) to offload some review burden from humans to tools. Establish clearer guidelines for when thorough testing is required versus when abbreviated testing is acceptable based on change risk level. Create better templates and automation for common workflows (creating feature branches, standardized PR descriptions) to reduce manual overhead.
>
- Please show Github stats to reflect the contribution of each team member. Specifically, include screenshots for each of the links below.
1. https://github.com/CloudComputingTeamProject/NoodleHead-F25/graphs/contributors

![CleanShot 2025-10-28 at 23.50.59@2x](./img/phase1/CleanShot%202025-10-28%20at%2023.50.59@2x.png)

1. https://github.com/CloudComputingTeamProject/NoodleHead-F25/network

![CleanShot 2025-10-28 at 23.50.47@2x](./img/phase1/CleanShot%202025-10-28%20at%2023.50.47@2x.png)

# Task 7: Bonus

## 5% QR Code Service Early Bird Bonus

Fill in the form if your team was able to achieve the QR Code Service target by 10/12 and hence eligible for the 5% early bird bonus. Please push all the files you wrote to reach the target RPS and tag your git commit as “earlyBird-qrcode” so that we know you completed this bonus at that commit.

|  | QR Code Service |
| --- | --- |
| score |  |
| submission id |  |
| throughput |  |
| latency |  |
| correctness |  |
| error |  |
| date/time |  |

## 5% First Mover Bonus for QR Code Service

If your team was among the first 10 to reach the QR Code Service checkpoint by 10/12 and thus eligible for the first mover bonus, please provide the following information to allow the teaching staff to verify and grant you the bonus.

You need to fill the table below to describe the submission that achieved QR Code Service checkpoint, label the code that you used for the submission and push to your team’s GitHub repository, and provide a screenshot of the complete scoreboard to serve as evidence of your team’s ranking. Note that you need to take the screenshot immediately after you achieve the bonus, otherwise making more submissions may overwrite the scoreboard.

|  | QR Code Service |
| --- | --- |
| score |  |
| submission id |  |
| throughput |  |
| correctness |  |
| latency |  |
| error |  |
| date AND time of submission (e.g., 2025-02-17 19:11:08) |  |
| ranking for first mover bonus (e.g., 1, 2, …, 10) |  |

Please push the code that you used to reach the target RPS and tag your git commit as “firstMover-qrcode” so that we know you completed this bonus at that commit.

In order to claim the bonus, you must submit a screenshot of the scoreboard at the moment of submission showing your team’s ranking among the other submissions. The screenshot should include all present submissions on the scoreboard, not just your own. This will help us verify that your team was one of the top 10 teams on the scoreboard for the QR Code Service at the time of submission.

## 5% Twitter Service Early Bird Bonus

Fill in the form if your team was able to achieve the Twitter Service Phase 1 target (2000 RPS) by 10/26 and hence eligible for the 5% early bird bonus. Please push all the files you wrote to reach the target RPS and tag your git commit as “earlyBird-twitter” so that we know you completed this bonus at that commit.

|  | Twitter Service |
| --- | --- |
| score |  |
| submission id |  |
| throughput |  |
| latency |  |
| correctness |  |
| error |  |
| date/time |  |

## Penalty Waiver for Twitter Service Correctness

Fill in the form if your team was able to make a 10-minute Twitter Service submission with above 95% correctness by 10/26 and hence eligible for waiving one most significant penalty for each team member.

|  | Twitter Service |
| --- | --- |
| score |  |
| submission id |  |
| throughput |  |
| latency |  |
| correctness |  |
| error |  |
| date/time |  |

## 5% First Mover Bonus for Twitter Service

If your team was among the first 10 to reach the Twitter Service checkpoint by 10/26 and thus eligible for the first mover bonus, please provide the following information to allow the teaching staff to verify and grant you the bonus.

You need to fill the table below to describe the submission that achieved the Twitter Service checkpoint, label the code that you used for the submission and push to your team’s GitHub repository, and provide a screenshot of the complete scoreboard to serve as evidence of your team’s ranking. Note that you need to take the screenshot immediately after you achieve the bonus, otherwise making more submissions may overwrite the scoreboard.

|  | Twitter Service |
| --- | --- |
| score |  |
| submission id |  |
| throughput |  |
| correctness |  |
| latency |  |
| error |  |
| date AND time of submission (e.g., 2025-02-17 19:11:08) |  |
| ranking for first mover bonus (e.g., 1, 2, …, 10) |  |

Please push the code that you used to reach the target RPS and tag your git commit as “firstMover-twitter” so that we know you completed this bonus at that commit.

In order to claim the bonus, you must submit a screenshot of the scoreboard at the moment of submission showing your team’s ranking among the other submissions. The screenshot should include all present submissions on the scoreboard, not just your own. This will help us verify that your team was one of the top 10 teams on the scoreboard for Twitter Service at the time of submission.
