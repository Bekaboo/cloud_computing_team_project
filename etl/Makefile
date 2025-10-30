.PHONY: run-mysql stop-mysql load-mysql clean backup-mysql build-mysql push-mysql commit-mysql deploy-mysql full-build-mysql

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

grant-admin:
	docker exec -it twitter-full mysql -uroot -pdbroot -e "\
		DROP USER IF EXISTS 'william18652'@'%'; \
		CREATE USER 'william18652'@'%' IDENTIFIED BY 'dbroot'; \
		GRANT ALL PRIVILEGES ON *.* TO 'william18652'@'%' WITH GRANT OPTION; \
		GRANT SUPER ON *.* TO 'william18652'@'%'; \
		FLUSH PRIVILEGES;"

# Load schema and data into MySQL
load-mysql: grant-admin
	docker exec -i twitter-full mysql -uwilliam18652 -pdbroot twitter < 'sql/preload.sql'
	source .venv/bin/activate && python load_data.py
	docker exec -i twitter-full mysql -uwilliam18652 -pdbroot twitter < 'sql/postload.sql'

# Backup database to SQL file
backup-mysql:
	docker exec twitter-full mysqldump -uroot -pdbroot --all-databases > backup.sql
	@echo "Database backed up to backup.sql"

# Build image from Dockerfile
build-mysql: backup-mysql
	docker build --platform=linux/arm64 -t williamodinson/twitter-full:latest .

# Commit running container to image
commit-mysql:
	docker commit twitter-full williamodinson/twitter-full:latest

# Push image to Docker Hub
push-mysql:
	docker push williamodinson/twitter-full:latest

# Push image to AWS ECR
push-ecr:
	aws ecr get-login-password --region us-east-1 | docker login --username AWS --password-stdin 549291472022.dkr.ecr.us-east-1.amazonaws.com
	docker tag williamodinson/twitter-full:latest 549291472022.dkr.ecr.us-east-1.amazonaws.com/twitter-full:latest
	docker push 549291472022.dkr.ecr.us-east-1.amazonaws.com/twitter-full:latest

# Delete local backup file
clean-backup:
	rm -f backup.sql
	@echo "Local backup.sql deleted"

# Sync database: backup, build, and push
sync-mysql: backup-mysql build-mysql push-mysql clean-backup
	@echo "Database backed up, built, and pushed to Docker Hub!"

# Full build: run, load data, backup, build image, and push to ECR
full-build-mysql:
	@echo "Step 1: Starting MySQL container..."
	$(MAKE) run-mysql
	@echo "Waiting for MySQL to be ready..."
	@sleep 10
	@echo "Step 2: Granting admin privileges..."
	$(MAKE) grant-admin
	@echo "Step 3: Loading preload schema..."
	docker exec -i twitter-full mysql -uwilliam18652 -pdbroot twitter < 'sql/preload.sql'
	@echo "Step 4: Loading data..."
	source .venv/bin/activate && python load_data.py
	@echo "Step 5: Backing up database..."
	docker exec twitter-full mysqldump -uroot -pdbroot --all-databases > backup.sql
	@echo "Step 6: Building Docker image..."
	docker build --platform=linux/arm64 -t williamodinson/twitter-full:latest .
	@echo "Step 7: Pushing to AWS ECR..."
	$(MAKE) push-ecr
	@echo "Step 8: Cleaning up local backup..."
	$(MAKE) clean-backup
	@echo "Full build completed and pushed to ECR!"

# Stop MySQL container
stop-mysql:
	docker stop twitter-full
	docker rm twitter-full

clean: stop-mysql clean-backup
	docker builder prune -af
	docker volume prune -f
