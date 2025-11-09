.PHONY: run-mysql stop-mysql full-build-mysql clean ecr-login run-twitter-full

# Start MySQL container in local development environment
run-mysql:
	docker run -d \
		--platform linux/arm64 \
		--name twitter-full \
		-e MYSQL_ROOT_PASSWORD=dbroot \
		-e MYSQL_DATABASE=twitter \
		-e MYSQL_USER=william18652 \
		-e MYSQL_PASSWORD=dbroot \
		-p 3306:3306 \
		mysql:8.0 \
		--local-infile=1

# Stop MySQL container
stop-mysql:
	docker stop twitter-full
	docker rm twitter-full

# Full build: run, load data, backup, build image, and push to ECR
full-build-mysql:
	@echo "Step 1: Starting MySQL container..."
	docker run -d \
		--platform linux/arm64 \
		--name twitter-full \
		-e MYSQL_ROOT_PASSWORD=dbroot \
		-e MYSQL_DATABASE=twitter \
		-e MYSQL_USER=william18652 \
		-e MYSQL_PASSWORD=dbroot \
		-p 3306:3306 \
		mysql:8.0 \
		--local-infile=1
	@echo "Waiting for MySQL to be ready..."
	@sleep 30
	@echo "Step 2: Granting admin privileges..."
	docker exec -it twitter-full mysql -uroot -pdbroot -e "\
		DROP USER IF EXISTS 'william18652'@'%'; \
		CREATE USER 'william18652'@'%' IDENTIFIED BY 'dbroot'; \
		GRANT ALL PRIVILEGES ON *.* TO 'william18652'@'%' WITH GRANT OPTION; \
		GRANT SUPER ON *.* TO 'william18652'@'%'; \
		FLUSH PRIVILEGES;"
	@echo "Step 3: Loading preload schema..."
	docker exec -i twitter-full mysql -uwilliam18652 -pdbroot twitter < 'sql/preload.sql'
	@echo "Step 4: Loading data..."
	source .venv/bin/activate && python load_data.py
	@echo "Step 5: Backing up database..."
	docker exec twitter-full mysqldump -uroot -pdbroot --all-databases > backup.sql
	@echo "Step 6: Building Docker image..."
	docker build --platform=linux/arm64 -t williamodinson/twitter-full:latest .
	@echo "Step 7: Logging into ECR..."
	aws ecr get-login-password --region us-east-1 | docker login --username AWS --password-stdin 549291472022.dkr.ecr.us-east-1.amazonaws.com
	@echo "Step 8: Tagging and pushing to AWS ECR..."
	docker tag williamodinson/twitter-full:latest 549291472022.dkr.ecr.us-east-1.amazonaws.com/twitter-full:latest
	docker push 549291472022.dkr.ecr.us-east-1.amazonaws.com/twitter-full:latest
	@echo "Step 9: Cleaning up local backup..."
	rm -f backup.sql
	@echo "Full build completed and pushed to ECR!"

# Remove local RDB files and stop containers
clean: stop-mysql
	rm -f backup.sql
	docker builder prune -af
	docker volume prune -f

# Start MySQL container with local volume mount and optimized settings
run-twitter-full:
	docker run -d \
		--platform linux/arm64 \
		--name twitter-full \
		-e MYSQL_ROOT_PASSWORD=dbroot \
		-e MYSQL_DATABASE=twitter \
		-e MYSQL_USER=william18652 \
		-e MYSQL_PASSWORD=dbroot \
		-p 3306:3306 \
		-v "$$(pwd)/mysql:/var/lib/mysql" \
		549291472022.dkr.ecr.us-east-1.amazonaws.com/twitter-full:latest \
		--innodb-redo-log-capacity=16G \
		--innodb-buffer-pool-instances=2 \
		--innodb-buffer-pool-size=5G \
		--table-open-cache=4000 \
		--max-allowed-packet=256M \
		--skip-log-bin
