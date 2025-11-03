## Step 1: Build

```bash
mvn -q clean compile package
```

## Step 2: Create Cluster

Provision a Dataproc cluster with 1 master (n2-standard-2) and 7 workers (n2-standard-4).

```bash
gcloud dataproc clusters create cluster-ba94 \
  --enable-component-gateway \
  --bucket noodlehead-twitter \
  --region us-central1 \
  --no-address \
  --master-machine-type n2-standard-2 \
  --master-boot-disk-size 100 \
  --num-workers 7 \
  --worker-machine-type n2-standard-4 \
  --worker-boot-disk-size 200 \
  --image-version 2.2-debian12 \
  --scopes 'https://www.googleapis.com/auth/cloud-platform' \
  --labels project=twitter-phase-2 \
  --project ccteamproject-twitteretl
```

## Step 3: Upload JAR

Copy the compiled JAR to Google Cloud Storage bucket for job submission.

```bash
gsutil cp target/twitter-etl-1.0-SNAPSHOT.jar gs://noodlehead-twitter/
```

## Step 4: Submit Job

Submit the Spark job to the cluster.

```bash
gcloud dataproc jobs submit spark \
  --cluster=cluster-ba94 \
  --region=us-central1 \
  --class=edu.cmu.twitter.etl.TwitterETL \
  --jars=gs://noodlehead-twitter/twitter-etl-1.0-SNAPSHOT.jar \
  --properties="spark.executor.memory=8g,spark.executor.cores=4,spark.driver.memory=4g,spark.executor.memoryOverhead=2g,spark.memory.fraction=0.8,spark.sql.shuffle.partitions=400,spark.dynamicAllocation.enabled=true,spark.dynamicAllocation.minExecutors=5,spark.dynamicAllocation.maxExecutors=30,spark.network.timeout=600s"
```
