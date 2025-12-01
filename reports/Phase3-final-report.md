# Phase3-final-report

# **Team Project Report - Phase 3**

# **Phase 3 Summary**

Team name: NoodleHead

Members (names and Andrew IDs):

| Name | Andrew ID |
| --- | --- |
| William Sun | yiqings2 |
| Shihua Zeng | shihuaz |
| Yara Yao | yuanyao3 |

Please color your responses as red and upload the report in PDF format.

## **Performance data and configurations**

Please note down the following information for your service in the live test.

Describe your web-tier configuration (ECS Fargate/EKS Fargate/EKS managed node group, what configuration):

Describe your storage-tier configuration (which service, what configuration):

Cost per hour of the entire system (detailed calculation):

Your team’s overall rank on the live test scoreboard:

Live test results for each microservice:

|  | Blockchain | QR Code | Twitter | Mixed Test (Blockchain) | Mixed Test (QR Code) | Mixed Test (Twitter) |
| --- | --- | --- | --- | --- | --- | --- |
| score | 25 | 7.2 | 20.5 | 5.0 | 4.4 | 5.0 |
| submission id | 3030578 | 3030584 | 3030590 | 3030595 | 3030595 | 3030595 |
| throughput | 79940 | 28861 | 8212 | 25190 | 17444 | 8212 |
| latency | 8.2 | 96.0 | 57.0 | 6.3 | 56.6 | 6.7 |
| correctness | 99.9 | 96.8 | 99.9 | 99.9 | 100.0 | 99.9 |
| error | 0.0 | 16.2 | 0.0 | 0.0 | 0.0 | 0.0 |

## **Rubric**

- Each unanswered bullet point = -4%
- Each unsatisfactory answer = -2%
- Optional Questions = +4%

**Guidelines**

- Use the report as a record of your progress, and then condense it before submitting it.
- When documenting an observation, we expect you to also explain it.
- Questions ending with “Why?” require evidence, not just reasoning.
- It is essential to express ideas in your own words, through paraphrasing. Please note that we will be checking for instances of plagiarism.

# **Task 1: Improvements of Microservices**

## **Question 1: Web-tier architecture**

In Phase 3 you can choose from ECS with Fargate, EKS with Fargate, and EKS with managed node groups to host your web tier. Modernizing your application with a fully-managed cloud service infrastructure is one of the biggest learning objectives of Phase 3. You have learned the concept of containers from Project 2 and built applications on self-managed Kubernetes clusters in Team Project. Now you will have the chance to explore fully-managed Kubernetes clusters.

- Describe and draw graphs about the architecture of ECS with Fargate. (e.g. which pieces are involved in serving a request.)

> 
> 
- Describe and draw graphs about the architecture of EKS with Fargate. (e.g. which pieces are involved in serving a request.)

> EKS with Fargate is serverless - AWS manages all compute infrastructure. Each pod runs in an isolated Fargate instance with dedicated resources.

**Key Components:**
> 
> - **ALB (target-type: ip)** - Routes directly to Fargate pod IPs
> - **EKS Control Plane** - Managed Kubernetes masters
> - **Fargate Profile** - Defines which pods run on Fargate
> - **Fargate Pods** - Isolated compute with dedicated ENI per pod
> - **No EC2 instances** - Fully serverless
> 
> **Architecture Diagram**
> 
> ```mermaid
> graph TB
>     Client[Client/User<br/>Sail Testing Platform]
>     ALB[Application Load Balancer<br/>target-type: ip<br/>Health checks every 15s]
>     
>     subgraph VPC[AWS VPC - vpc-05274a20e4ca26355]
>         subgraph ControlPlane[EKS Control Plane - AWS Managed]
>             API[API Server]
>             Scheduler[Scheduler]
>             Controller[Controller Manager]
>             ETCD[etcd]
>         end
>         
>         FargateProfile[Fargate Profile<br/>namespace: twitter-services<br/>selector: fargate=enabled]
>         
>         subgraph PublicSubnet1[Public Subnet - us-east-1a<br/>subnet-057cf5ba80a6b2d0a]
>             direction TB
>             Pod1[Fargate Pod 1<br/>Twitter Service]
>             ENI1[ENI: 10.0.x.x]
>             Container1[App Container<br/>Go Application<br/>Port 8080]
>             
>             Pod1 --> ENI1
>             ENI1 --> Container1
>         end
>         
>         subgraph PublicSubnet2[Public Subnet - us-east-1b<br/>subnet-029ecf3b725217314]
>             direction TB
>             Pod2[Fargate Pod 2<br/>QR Code Service]
>             ENI2[ENI: 10.0.y.y]
>             Container2[App Container<br/>QR Processing<br/>Port 8080]
>             
>             Pod2 --> ENI2
>             ENI2 --> Container2
>         end
>     end
>     
>     subgraph AWSServices[AWS Services]
>         ECR[ECR<br/>549291472022.dkr.ecr.us-east-1]
>         RDS[(RDS MySQL<br/>twitter-denormalized.cm3uaasiavta)]
>         CloudWatch[CloudWatch<br/>Container Insights]
>     end
>     
>     Client -->|HTTP Request| ALB
>     ALB -->|Direct to Pod IP| ENI1
>     ALB -->|Direct to Pod IP| ENI2
>     
>     API -.->|Schedules| FargateProfile
>     FargateProfile -.->|Provisions| Pod1
>     FargateProfile -.->|Provisions| Pod2
>     
>     Container1 -->|Query| RDS
>     Container1 -.->|Pull Image| ECR
>     Container2 -.->|Pull Image| ECR
>     Container1 -.->|Logs/Metrics| CloudWatch
>     Container2 -.->|Logs/Metrics| CloudWatch
>     
>     style ALB fill:#ff9900
>     style ControlPlane fill:#e8f4f8
>     style PublicSubnet1 fill:#f0f0f0
>     style PublicSubnet2 fill:#f0f0f0
>     style AWSServices fill:#fff4e6
> ```
> 
- Describe and draw graphs about the architecture of EKS with managed node groups. (e.g. which pieces are involved in serving a request.)

> Our **noodlehead-cluster** uses EKS with Managed Node Groups, running **10 x m6g.large ARM64 instances** all in **us-east-1a** to minimize cross-AZ data transfer costs. The ALB uses **target-type: ip** mode, routing directly to pod IPs bypassing NodePort.

**Configuration:**
> 
> - **Cluster**: noodlehead-cluster (EKS 1.34)
> - **Node Group**: ng-primary with 10 m6g.large instances
> - **All nodes in us-east-1a** (cost optimization)
> - **Services**: Twitter (3 replicas), QR Code (49 replicas), Blockchain (28 replicas)
> - **ALB Mode**: IP target type (direct to pods)
> - **Database**: RDS MySQL in same region
> - **Container Registry**: ECR
> 
> **Request Flow:**
> 
> 1. **Client (Sail)** sends HTTP request to ALB DNS
> 2. **ALB** (internet-facing) receives request on public subnets
> 3. **ALB Target Groups** route based on path:
>     - `/twitter/*` → Twitter service pod IPs
>     - `/qrcode/*` → QR Code service pod IPs
>     - `/blockchain/*` → Blockchain service pod IPs
> 4. **Direct to Pod IP** - ALB sends traffic directly to pod's ENI
> 5. **Container** processes request (connects to RDS if needed)
> 6. **Response** returns through same path
> 
> **Architecture Diagram**
> 
> ```mermaid
> graph TB
>     Client[Client/User<br/>Sail Testing Platform<br/>Load Testing Tool]
>     
>     subgraph Internet[Internet]
>         ALB[Application Load Balancer<br/>internet-facing<br/>target-type: ip<br/>Health: /health every 15s]
>     end
>     
>     subgraph VPC[AWS VPC - vpc-05274a20e4ca26355]
>         subgraph ControlPlane[EKS Control Plane - AWS Managed<br/>noodlehead-cluster v1.34]
>             API[API Server<br/>Authentication]
>             Scheduler[Scheduler<br/>Pod Placement]
>             Controller[Controller Manager<br/>Reconciliation]
>             ETCD[etcd<br/>Cluster State]
>         end
>         
>         NodeGroup[Managed Node Group: ng-primary<br/>Auto Scaling Group<br/>Desired: 10, Min: 10, Max: 10<br/>Instance: m6g.large ARM64<br/>Volume: 20GB gp2]
>         
>         subgraph PublicSubnetA[Public Subnet - us-east-1a ONLY<br/>subnet-057cf5ba80a6b2d0a<br/>ALL 10 NODES HERE]
>             direction TB
>             
>             subgraph Node1[EC2 Node 1 - m6g.large<br/>2 vCPU, 8GB RAM]
>                 Kubelet1[kubelet]
>                 KubeProxy1[kube-proxy]
>                 Runtime1[containerd<br/>ARM64]
>                 
>                 subgraph Pods1[Pods on Node 1]
>                     TwitterPod1[Twitter Pod 1<br/>CPU: 1500m-1700m<br/>Mem: 1Gi<br/>Port: 8080]
>                     QRPod1[QR Code Pod 1<br/>CPU: 300m-400m<br/>Mem: 256-512Mi]
>                     QRPod2[QR Code Pod 2<br/>CPU: 300m-400m<br/>Mem: 256-512Mi]
>                 end
>                 
>                 Kubelet1 -.-> Runtime1
>                 Runtime1 --> Pods1
>             end
>             
>             subgraph Node2[EC2 Node 2 - m6g.large<br/>2 vCPU, 8GB RAM]
>                 Kubelet2[kubelet]
>                 KubeProxy2[kube-proxy]
>                 Runtime2[containerd<br/>ARM64]
>                 
>                 subgraph Pods2[Pods on Node 2]
>                     TwitterPod2[Twitter Pod 2<br/>CPU: 1500m-1700m<br/>Mem: 1Gi]
>                     QRPod3[QR Code Pod 3<br/>CPU: 300m-400m<br/>Mem: 256-512Mi]
>                     BCPod1[Blockchain Pod 1<br/>CPU: 500m-1000m<br/>Mem: 256-512Mi]
>                 end
>                 
>                 Kubelet2 -.-> Runtime2
>                 Runtime2 --> Pods2
>             end
>             
>             subgraph Node3[EC2 Node 3 - m6g.large]
>                 Kubelet3[kubelet]
>                 Runtime3[containerd]
>                 
>                 subgraph Pods3[Pods on Node 3]
>                     TwitterPod3[Twitter Pod 3<br/>CPU: 1500m-1700m<br/>Mem: 1Gi]
>                     QRPod4[QR Code Pod 4-5<br/>Multiple Pods]
>                     BCPod2[Blockchain Pod 2<br/>CPU: 500m-1000m<br/>Mem: 256-512Mi]
>                 end
>                 
>                 Kubelet3 -.-> Runtime3
>                 Runtime3 --> Pods3
>             end
>             
>             MoreNodes[... 7 more nodes ...<br/>Total: 10 nodes<br/>~80 total pods<br/>3 Twitter + 49 QR + 28 Blockchain]
>         end
>         
>         subgraph PublicSubnetB[Public Subnet - us-east-1b<br/>subnet-029ecf3b725217314<br/>NO NODES - ALB only]
>             ALBSubnet[ALB spans both subnets<br/>for HA]
>         end
>         
>         subgraph Namespace[Namespace: twitter-services]
>             TwitterSvc[Service: twitter-service<br/>ClusterIP<br/>Port 80 → 8080]
>             QRSvc[Service: qrcode-service<br/>ClusterIP<br/>Port 80 → 8080]
>             BCSvc[Service: blockchain-service<br/>ClusterIP<br/>Port 80 → 8080]
>             AuthSvc[Service: auth-service<br/>ClusterIP gRPC<br/>Port 9000]
>         end
>     end
>     
>     subgraph AWSServices[AWS Services - us-east-1]
>         ECR[ECR Repository<br/>549291472022.dkr.ecr.us-east-1<br/>twitter:latest<br/>qrcode:manual<br/>blockchain:latest]
>         
>         RDS[(RDS MySQL<br/>twitter-denormalized<br/>cm3uaasiavta.us-east-1<br/>Port 3306<br/>Max 20 connections/pod)]
>         
>         CloudWatch[CloudWatch<br/>Container Insights<br/>Logs & Metrics]
>         
>         IAM[IAM Roles<br/>ALB Controller Policy<br/>CloudWatch Policy<br/>EBS Policy]
>     end
>     
>     Client -->|1. HTTP Request<br/>/twitter or /qrcode or /blockchain| ALB
>     
>     ALB -->|2. Direct to Pod IP<br/>bypasses NodePort| TwitterPod1
>     ALB -->|2. Direct to Pod IP| TwitterPod2
>     ALB -->|2. Direct to Pod IP| TwitterPod3
>     ALB -->|2. Direct to Pod IP| QRPod1
>     ALB -->|2. Direct to Pod IP| QRPod2
>     ALB -->|2. Direct to Pod IP| BCPod1
>     
>     TwitterSvc -.->|Load Balance| TwitterPod1
>     TwitterSvc -.->|Load Balance| TwitterPod2
>     TwitterSvc -.->|Load Balance| TwitterPod3
>     
>     QRSvc -.->|Load Balance| QRPod1
>     QRSvc -.->|Load Balance| QRPod2
>     QRSvc -.->|Load Balance| QRPod3
>     
>     BCSvc -.->|Load Balance| BCPod1
>     BCSvc -.->|Load Balance| BCPod2
>     
>     QRPod1 -->|gRPC Auth| AuthSvc
>     
>     TwitterPod1 -->|MySQL Query<br/>Connection Pool: 20| RDS
>     TwitterPod2 -->|MySQL Query| RDS
>     TwitterPod3 -->|MySQL Query| RDS
>     
>     API -->|Manages| NodeGroup
>     NodeGroup -.->|Provisions| Node1
>     NodeGroup -.->|Provisions| Node2
>     NodeGroup -.->|Provisions| Node3
>     
>     Kubelet1 <-->|Register & Heartbeat| API
>     Kubelet2 <-->|Register & Heartbeat| API
>     Kubelet3 <-->|Register & Heartbeat| API
>     
>     Runtime1 -.->|Pull ARM64 Images| ECR
>     Runtime2 -.->|Pull ARM64 Images| ECR
>     Runtime3 -.->|Pull ARM64 Images| ECR
>     
>     Node1 -.->|Send Logs & Metrics| CloudWatch
>     Node2 -.->|Send Logs & Metrics| CloudWatch
>     Node3 -.->|Send Logs & Metrics| CloudWatch
>     
>     Node1 -.->|Assumes| IAM
>     Node2 -.->|Assumes| IAM
>     Node3 -.->|Assumes| IAM
>     
>     style ALB fill:#ff9900
>     style ControlPlane fill:#e8f4f8
>     style PublicSubnetA fill:#d5f4e6
>     style PublicSubnetB fill:#f0f0f0
>     style Node1 fill:#d4e6f1
>     style Node2 fill:#d4e6f1
>     style Node3 fill:#d4e6f1
>     style AWSServices fill:#fff4e6
>     style Namespace fill:#fef5e7
> ```
> 
- Without SSH to connect to the instances, how would you monitor the three architectures mentioned above?

> 
> 
> 
> ## A. Real-time Kubernetes Monitoring
> 
> ### 1. **Check Overall Cluster Health**
> 
> ```bash
> *# Node status*
> kubectl get nodes
> kubectl top nodes
> 
> *# Expected output: 10 nodes, all Ready, in us-east-1a# CPU usage should be distributed across nodes# All pods status*
> kubectl get pods -n twitter-services
> kubectl get pods -n twitter-services -o wide  *# Shows which node each pod is on# Resource consumption by pod*
> kubectl top pods -n twitter-services --sort-by=cpu
> kubectl top pods -n twitter-services --sort-by=memory
> 
> *# Expected high CPU: Twitter pods (1500m-1700m each)# Expected high count: QR Code pods (49 replicas)*
> ```
> 
> ### 2. **Monitor Specific Services**
> 
> ```bash
> *# Twitter service (targeting 10K RPS)*
> kubectl get deployment twitter -n twitter-services
> kubectl describe deployment twitter -n twitter-services
> kubectl logs -f deployment/twitter -n twitter-services --tail=100
> 
> *# QR Code service (targeting 60K RPS)*
> kubectl get deployment qrcode -n twitter-services
> kubectl logs -f deployment/qrcode -n twitter-services --tail=100
> 
> *# Blockchain service (targeting 40K RPS)*
> kubectl get deployment blockchain -n twitter-services
> kubectl logs -f deployment/blockchain -n twitter-services --tail=100
> 
> *# Check if pods are being throttled (CPU limits hit)*
> kubectl describe pod <pod-name> -n twitter-services | grep -A 10 "Limits\|Requests"
> ```
> 
> ### 3. **Check Service Endpoints and Health**
> 
> ```bash
> *# Verify services have endpoints (pod IPs registered)*
> kubectl get endpoints -n twitter-services
> 
> *# Should show:# twitter-service: 3 IPs (one per pod)# qrcode-service: 49 IPs# blockchain-service: 28 IPs# Check ALB target registration*
> kubectl get ingress twitter-services-ingress -n twitter-services
> kubectl describe ingress twitter-services-ingress -n twitter-services
> 
> *# Get ALB DNS name*
> kubectl get ingress twitter-services-ingress -n twitter-services -o jsonpath='{.status.loadBalancer.ingress[0].hostname}'
> 
> *# Test health endpoints*
> ALBDNS=$(kubectl get ingress twitter-services-ingress -n twitter-services -o jsonpath='{.status.loadBalancer.ingress[0].hostname}')
> curl http://$ALBDNS/twitter/health
> curl http://$ALBDNS/qrcode/health
> curl http://$ALBDNS/blockchain/health
> ```
> 
> ### 4. **Monitor Pod Events and Issues**
> 
> ```bash
> *# Recent events (failures, scheduling issues, restarts)*
> kubectl get events -n twitter-services --sort-by='.lastTimestamp' | head -20
> 
> *# Check for pod restarts*
> kubectl get pods -n twitter-services | grep -v "Running\|Completed"
> 
> *# Describe problem pods*
> kubectl describe pod <failing-pod> -n twitter-services
> 
> *# Check readiness/liveness probe failures*
> kubectl get events -n twitter-services --field-selector reason=Unhealthy
> ```
> 
> ## B. AWS CloudWatch Container Insights
> 
> ### 1. **View Metrics in CloudWatch Console**
> 
> Navigate to: **CloudWatch → Container Insights → Performance Monitoring**
> 
> **Cluster-level metrics**:
> 
> - Total CPU/Memory utilization across 10 nodes
> - Total pod count (~80 pods)
> - Network traffic
> 
> **Node-level metrics**:
> 
> - CPU/Memory per m6g.large instance
> - Disk I/O on 20GB gp2 volumes
> - Network bytes in/out
> 
> **Namespace metrics** (twitter-services):
> 
> - CPU/Memory by service (Twitter vs QR vs Blockchain)
> - Pod restart counts
> - Failed pod counts
> 
> **Pod-level metrics**:
> 
> - Individual pod CPU (compare to 1500m limit for Twitter)
> - Memory usage (compare to 1Gi limit for Twitter, 512Mi for others)
> - Container throttling
> 
> ## C. Application Load Balancer Monitoring
> 
> ### 1. **ALB Metrics in CloudWatch**
> 
> ```bash
> *# Get ALB ARN*
> ALB_ARN=$(kubectl get ingress twitter-services-ingress -n twitter-services -o jsonpath='{.metadata.annotations.alb\.ingress\.kubernetes\.io/load-balancer-arn}')
> 
> *# View metrics via CLI*
> aws cloudwatch get-metric-statistics \
>     --namespace AWS/ApplicationELB \
>     --metric-name RequestCount \
>     --dimensions Name=LoadBalancer,Value=app/twitter-services/xxxxx \
>     --start-time $(date -u -d '1 hour ago' +%Y-%m-%dT%H:%M:%S)Z \
>     --end-time $(date -u +%Y-%m-%dT%H:%M:%S)Z \
>     --period 60 \
>     --statistics Sum
> ```
> 
> ### 2. **Key ALB Metrics to Monitor**
> 
> Navigate to: **EC2 → Load Balancers → Select your ALB → Monitoring tab**
> 
> **Critical metrics for Sail testing**:
> 
> - `RequestCount` - Total RPS (should reach 10K + 60K + 40K = 110K RPS combined)
> - `TargetResponseTime` - Latency from ALB to pods (should be < 100ms)
> - `HTTPCode_Target_2XX_Count` - Successful responses
> - `HTTPCode_Target_5XX_Count` - Server errors (should be 0)
> - `HTTPCode_Target_4XX_Count` - Client errors
> - `HealthyHostCount` - Should be 3 (Twitter) + 49 (QR) + 28 (Blockchain) = 80 total
> - `UnhealthyHostCount` - Should be 0
> - `ActiveConnectionCount` - Current active connections
> - `ProcessedBytes` - Network throughput
> 
> **Target Group Health**:
> 
> ```bash
> *# List target groups*
> aws elbv2 describe-target-groups --load-balancer-arn $ALB_ARN
> 
> *# Check target health (should show all 80 pod IPs as healthy)*
> aws elbv2 describe-target-health --target-group-arn <target-group-arn>
> ```
> 
> ## D. Database (RDS) Monitoring
> 
> ### 1. **RDS CloudWatch Metrics**
> 
> Navigate to: **RDS → Databases → twitter-denormalized → Monitoring**
> 
> **Key metrics**:
> 
> - `DatabaseConnections` - Should be ≤ 60 (3 Twitter pods × 20 max connections)
> - `CPUUtilization` - DB instance CPU usage
> - `ReadLatency` / `WriteLatency` - Query performance
> - `NetworkReceiveThroughput` - Data transfer from pods
> - `FreeableMemory` - Available RAM
> 
> ```bash
> *# Check current connections*
> aws rds describe-db-instances \
>     --db-instance-identifier twitter-denormalized \
>     --query 'DBInstances[0].[Endpoint.Address,Endpoint.Port,DBInstanceStatus]'
> 
> *# View connection count*
> aws cloudwatch get-metric-statistics \
>     --namespace AWS/RDS \
>     --metric-name DatabaseConnections \
>     --dimensions Name=DBInstanceIdentifier,Value=twitter-denormalized \
>     --start-time $(date -u -d '10 minutes ago' +%Y-%m-%dT%H:%M:%S)Z \
>     --end-time $(date -u +%Y-%m-%dT%H:%M:%S)Z \
>     --period 60 \
>     --statistics Average
> ```
> 
> ### 2. **MySQL Performance Schema** (via kubectl port-forward)
> 
> ```bash
> *# Port forward to a Twitter pod*
> kubectl port-forward -n twitter-services deployment/twitter 3306:3306
> 
> *# Connect to MySQL (from another terminal)*
> mysql -h twitter-denormalized.cm3uaasiavta.us-east-1.rds.amazonaws.com \
>       -u admin -p twitter
> 
> *# Check active connections*
> SELECT * FROM information_schema.processlist WHERE db = 'twitter';
> 
> *# Check slow queries*
> SELECT * FROM mysql.slow_log ORDER BY start_time DESC LIMIT 10;
> ```
> 
- Launch **all** of your microservices using either ECS or EKS with Fargate. Try to maximize your performance while making your web tier stay under an hourly budget limit of $1.28. We want you to practice microservice architecture. That is, each container must only host one of the microservices. What is the RPS of each microservice?

> ECS with Fargate
> 
> 
> 
> |  | RPS |
> | --- | --- |
> | blockchain | 76039 |
> | QRcode | 42159 |
> | twitter | 9898 |
> 
> ![image.png](Phase3-final-report/image.png)
> 
> ![image.png](Phase3-final-report/image%201.png)
> 
> ![image.png](Phase3-final-report/image%202.png)
> 

- Similarly, launch **all** of your microservices using EKS with managed node groups, maximizing your performance while making your web tier stay under an hourly budget limit of $1.28. What is the RPS of each microservice?

> EKS with managed node groups
> 
> 
> 
> |  | RPS |
> | --- | --- |
> | blockchain | 78172 |
> | QRcode | 65138 |
> | twitter | 10194 |
> 
> ![image.png](Phase3-final-report/image%203.png)
> 
> ![image.png](Phase3-final-report/image%204.png)
> 
> ![image.png](Phase3-final-report/image%205.png)
> 
- Which AWS-managed service did you eventually choose for the web tier and why? (You should mention performance/cost ratio, flexibility, and suitability for our use case)

> We chose **EKS with Managed Node Groups** (specifically 10 x m6g.large ARM64 instances) for our web tier.
> 
> 
> **1. Performance/Cost Ratio**
> 
> **Cost Efficiency:**
> 
> - **m6g.large (ARM64)**: ~$0.077/hour per instance
> 
> **Performance:**
> 
> - Achieved **65K+ RPS** on QR Code service (target: 60K)
> - Achieved **40K+ RPS** on Blockchain service (target: 40K)
> - **Pod density**: ~8 pods per node (80 total pods on 10 nodes)
> - **Better resource utilization** than Fargate (no 0.25 vCPU increments limitation)
> 
> **2. Flexibility**
> 
> **Full Control:**
> 
> - Can run **any container** without Fargate restrictions
> - Fine-grained resource allocation (e.g., Twitter: 1500m CPU, QR Code: 300m CPU)
> - Support for **DaemonSets, StatefulSets**, node-level configurations
> - Can customize **node AMIs, kernel parameters, CNI plugins**
> 
> **Scaling Options:**
> 
> - **Horizontal**: Scale node count (10 → 15 nodes if needed)
> - **Vertical**: Change instance types (m6g.large → m6g.xlarge)
> - **Pod-level**: Independent replica scaling per service (Twitter: 3, QR: 49, Blockchain: 28)
> - **Fast scaling**: New nodes ready in ~3-5 minutes
> 
> **Multi-service Support:**
> 
> - Run **3 different services** on same infrastructure
> - Dedicated **auth service** for gRPC (Fargate doesn't support gRPC well)
> - Easy to add more services without infrastructure changes
> 
> **3. Suitability for Our Use Case** 
> 
> **Operational Simplicity:**
> 
> - AWS manages **node provisioning, patching, updates**
> - We focus on **application code**, not infrastructure
> - **Auto Scaling Groups** handle node lifecycle
> - Integration with **AWS Load Balancer Controller, EBS CSI, CloudWatch**
- Describe your configuration of the web tier during the live test and why you choose such a configuration. (e.g. number of instances, instance type, vCPU, memory, replications, etc)

> **Infrastructure Setup**
> 
> - **Instance Type**: m6g.large (ARM64)
> - **Number of Nodes**: 10
> - **Total Capacity**: 20 vCPU, 80 GB RAM
> - **Location**: All in us-east-1a (single AZ to save cross-AZ costs)
> 
> ### 1. Twitter Service (10K RPS Target)
> 
> **Configuration:**
> 
> - **Replicas**: 3 pods
> - **CPU**: 1500m request, 1700m limit per pod
> - **Memory**: 1Gi per pod
> - **Total**: 4.5 vCPU (22.5% of cluster), 3 GB RAM
> - **DB Connections**: 20 per pod = 60 total
> 
> **Why:**
> 
> - **Low replicas, high CPU per pod**: Twitter is database-bound, not CPU-bound
> - **More pods ≠ better performance** - just creates DB connection contention
> - **Connection pool critical**: 60 connections (3×20) stays under RDS limits while maximizing throughput
> - **Heavy per-request work**: Complex SQL queries with joins/aggregations need substantial CPU per request
> 
> ### 2. QR Code Service (60K RPS Target)
> 
> **Configuration:**
> 
> - **Replicas**: 49 pods
> - **CPU**: 300m request, 400m limit per pod
> - **Memory**: 256Mi request, 512Mi limit per pod
> - **Total**: 14.7 vCPU (73.5% of cluster), ~12.5 GB RAM
> 
> **Why:**
> 
> - **CPU-intensive, embarrassingly parallel**: QR code generation is pure computation
> - **Maximize pod count** to saturate all 20 vCPU
> - **Low CPU per pod** (300m) allows high density - pack more pods per node
> - **No external dependencies**: No database, no network calls - just CPU crunching
> - **Goal**: Keep all 20 vCPU at 100% utilization during testing
> 
> ### 3. Blockchain Service (40K RPS Target)
> 
> **Configuration:**
> 
> - **Replicas**: 28 pods
> - **CPU**: 500m request, 1000m limit per pod
> - **Total**: 14 vCPU (70% of cluster), ~7 GB RAM
> 
> **Why:**
> 
> - **CPU-intensive cryptographic operations**: RSA signing/verification
> - **Medium CPU per pod** (500m-1000m): More complex than QR, less than Twitter
> - **Balance pod count vs CPU**: Need enough replicas to distribute load, but each request needs decent CPU
> - **Pure computation**: Like QR service, no I/O bottleneck - scale horizontally to use all vCPU

## **Question 2: Storage-tier architecture**

In Phase 3 you can choose any database engine as long as it’s supported by the designated managed services. As you’ve experienced in Project 3, different database engines are designed under different preferences and you need to choose one that suits Twitter Service. Various schemas can also result in a very large difference in performance! You might want to look at different metrics to understand the possible bottlenecks and think of what to optimize.

- List at least two reasonable storage-tier architecture designs using different DB engines. Explain their mechanisms of processing a Twitter Service query. (e.g., Use graphs to show which pieces are involved in serving a request.)
- Compare at least two different storage tiers with the same web-tier configuration and similar cost, and submit your endpoint to the Sail() Platform to see the Twitter Service performance. Which one did you eventually choose and why? (You should mention the performance/cost ratio, and usability)
- Describe your final choice of managed services and the architecture for your storage tier.
- What different database schemas have you designed and explored? How did the different schemas impact performance? Which one did you choose? We expect you to provide evidence that supports your decision.

## **Question 3: Optimizations and Tweaks**

Frameworks and databases generally require tuning to reach peak performance. Each of them has tens of parameters to tune. Once you are satisfied with the schema, you can start learning about the configuration parameters to see which ones might be most relevant and gather data and evidence with each optimization. You have probably tried a few in Phase 1 & Phase 2. To perform even better, you probably want to continue with your experimentation.

- List as many possible items to configure or tweak that might impact performance. You need to provide at least 3 performance optimization techniques for both the web tier and storage tier.
- Show us the benefit of your optimizations. Apply one optimization at a time and show a chart/table with their respective RPS.
- For every configuration parameter or tweak, try to explain how it contributes to performance.

# **Task 2: Managed Service**

## **Question 4: Cost and Benefit**

In Phase 3, you are required to focus on both performance and cost. You have both business constraints as well as non-functional requirements. Hence, you need to calculate the cost and compare the performance of different managed services to make your design decision on the architecture of the web service.

- What is the hourly cost of the managed services you explored (list at least 4 different managed services)? Calculate the cost for the entire system similar to how you calculated costs in the previous phases.
- How did you compare the performance/cost of the managed services you listed above and what kind of performance/cost results and ranking of the managed services did you get?
- Are there any other managed services you decided not to explore? Explain your reasoning.
- What are the optimizations that you have tried on the managed services and how did these optimizations affect your performance/cost results?
- In Phases 1 and 2, you deployed your web tier on self-managed Kubernetes clusters. When using fully-managed services like ECS and EKS, what are the benefits of using them in general? Which of those benefits are helpful in Phase 3? For the less useful features, can you list at least one scenario in which these features become handy or even critical?
- In Phases 1 and 2, you deployed the MySQL server by yourself on self-managed Kubernetes clusters. When using managed database services like AWS RDS, what are the benefits of using these in general? Which of those benefits are helpful for Phase 3? For the less useful features, can you list at least one scenario in which these features become handy or even critical?

# **Task 3: Development and Operations**

## **Question 5: Web service deployment automation**

We know it takes dozens or maybe hundreds of iterations to build a satisfactory system, and the deployment process takes a long time to complete. Setting up services automatically will save developers from repetitive manual labor and will most likely reduce errors. In this phase, you need to use managed services, and you also want to make sure you can start the services before the live test without any last-minute drama. Therefore, it is worthwhile to devote some time to the auto-deployment of your service. As in past phases, we require the use of Terraform as an orchestration and deployment tool.

- Describe how your team automated the deployment of your web service (both web tier and storage tier)? Describe the steps your team had to take every time you deployed your web service.
- What are the difficulties you encountered when you tried to connect to your storage tier from your ECS/EKS web tier? How did you solve it?
- Provide a link to your GitHub Actions pipeline page and attach a screenshot showing the workflow and test results (Q7 follows up on this).
Example URL: https://github.com/CloudComputingTeamProject/<repo>/actions/runs/<id>

## **Question 6: Live test and site reliability**

Your web service in Phase 3 is evaluated similarly to how we evaluated your web service in Phase 2. In Phase 3, you can make as many attempts as you need by the deadline. However, all these attempts do not contribute to your score. Your team’s Phase 3 score is determined solely by the live test. The live test is a one-time test of your web service during a specified period, so you will not want anything to suddenly fail; if you encounter failure, you (or some program/script) probably want to notice it immediately and react!

- How would you monitor the health of your system (both web tier and storage tier)? What metrics helped you understand the performance of your web service during the live test?
- What other monitoring or data collection tools did you use? What did the statistics tell you?
- How would your microservices continue to serve requests (possibly with slower response times) in the event of a system failure? Will this affect your overall performance? Think about this in different scenarios, such as web tier, storage tier, and so on.

# **Question 7: Deployment Automation**

Your cluster setup for Phase 3 differs significantly from Phase 2, particularly in how your Terraform scripts manage deployment. Given these changes, highlight the modifications made to your CI/CD pipeline. Provide a concise overview of the different jobs defined in your workflow YAML files, explaining their purpose, functionality, and whether they execute sequentially or in parallel.

Additionally, describe how you implement automated test cases for each microservice and how these tests can be executed without manual intervention. If you have explored additional CI/CD tasks beyond the requirements, elaborate on them. If not, discuss what additional CI/CD tasks could improve efficiency and prevent failures in your team project.

- Briefly describe the different jobs in your workflow YAML files. Describe their purpose and functionality, and also if they are executed sequentially or in parallel.
- Briefly describe how you implement test cases for each microservice and how to execute these tests without manual operations.
- Did/would you explore additional CI/CD tasks besides the requirements? If not, what kinds of CI/CD tasks do you think will be helpful to save your time and prevent failures in the team project?
- Did you encounter any difficulties while working on the CI/CD tasks? If so, please describe the challenges and how you eventually resolved them.
- Please attach your workflow YAML files and the following screenshots to this question: (1) the “Actions” tab of your CloudComputingTeamProject GitHub repository; (2) the “Summary” tab of a workflow; (3) Execution results for each job in a workflow.

# **Task 4: Reflection**

## **Question 8: Consistency and Scalability**

In this team project, we did not ask you to respond to any write requests. Think about whether your service could provide the same quality under a load of write requests or a growing amount of data.

- What problems might arise if your service served to write requests? What are some problems that you might encounter and how will you change your design to address them?
- For only read requests, would your design work as well if the quantity of data was 10 times larger? What about 100x? Why or why not? (Assume you get a proportional amount of machines.)

## **Question 9: Postmortem**

- How did you set up your local development environment? How was the development process using managed services different from what you did in Phase 2?
- Did you attempt to generate a load to test your system on your own? If yes, how? And why? (Optional)
- Describe an alternative design to your system that you wish you had time to try.
- Which were the toughest roadblocks that your team faced in Phase 3, especially for managed services?
- Did you do something unique (any cool optimization/trick/hack) in this phase that you would like to share?

# **Task 5: Summary**

## **Question 10: Summary**

After Phase 3, you are ready to make important decisions and choices about SQL vs NoSQL, trade-offs between different Cloud Service Providers, sharding vs replication, MapReduce vs Spark, self-managed vs fully-managed services, etc. as you go out to the industry. Please answer the following questions based on your experience in phases 1, 2, and 3.

- Which Cloud Service Provider did you use for ETL? Why?
- Which programming framework did you use for ETL (e.g., MapReduce, Spark, other)? Why?
- Which programming framework did you use for the web tier (e.g., Spring, Flask, other)? Why?
- Which kind of database did you use for Twitter Service e.g., SQL or NoSQL? Explain why and compare to other options by discussing their advantages and disadvantages.
- Compare the entire architecture of your web service in Phase 2 and Phase 3 in terms of performance/cost ratio, scalability, fault tolerance and the effort to deploy, maintain and monitor the service.
- What is the coolest optimization/hack/learning you have achieved throughout the team project? (eg. Cost, Scalability, Performance, etc.)