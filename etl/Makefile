.PHONY: run-mysql stop-mysql load-mysql clean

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

# Stop MySQL container
stop-mysql:
	docker stop mysql-server
	docker rm mysql-server

clean: stop-mysql
	docker volume prune -f
