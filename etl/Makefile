.PHONY: run-mysql stop-mysql load-mysql clean backup-mysql build-mysql push-mysql commit-mysql deploy-mysql

# Start MySQL container in local development environment
run-mysql:
	docker run -d \
		--platform linux/amd64 \
		--name mysql-server \
		-e MYSQL_ROOT_PASSWORD=dbroot \
		-e MYSQL_DATABASE=twitter \
		-e MYSQL_USER=william18652 \
		-e MYSQL_PASSWORD=dbroot \
		-p 3306:3306 \
		mysql:5.7 \
		--local-infile=1 \

grant-admin:
	docker exec -it mysql-server mysql -uroot -pdbroot -e "\
		DROP USER IF EXISTS 'william18652'@'%'; \
		CREATE USER 'william18652'@'%' IDENTIFIED BY 'dbroot'; \
		GRANT ALL PRIVILEGES ON *.* TO 'william18652'@'%' WITH GRANT OPTION; \
		GRANT SUPER ON *.* TO 'william18652'@'%'; \
		FLUSH PRIVILEGES;"

# Load schema and data into MySQL
load-mysql: grant-admin
	docker exec -i mysql-server mysql -uwilliam18652 -pdbroot twitter < schema.sql
	source .venv/bin/activate && python load_data.py

# Backup database to SQL file
backup-mysql:
	docker exec mysql-server mysqldump -uroot -pdbroot --all-databases > backup.sql
	@echo "Database backed up to backup.sql"

# Build image from Dockerfile
build-mysql: backup-mysql
	docker build --platform=linux/amd64 -t williamodinson/twitter:latest .

# Commit running container to image
commit-mysql:
	docker commit mysql-server williamodinson/twitter:latest

# Push image to Docker Hub
push-mysql:
	docker push williamodinson/twitter:latest

# Sync database: backup, build, and push
sync-mysql: backup-mysql build-mysql push-mysql
	@echo "Database backed up, built, and pushed to Docker Hub!"

# Stop MySQL container
stop-mysql:
	docker stop mysql-server
	docker rm mysql-server

clean: stop-mysql
	docker volume prune -f
