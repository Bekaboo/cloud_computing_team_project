FROM --platform=linux/arm64 mysql:8.0

# Copy backup SQL file
COPY backup.sql /docker-entrypoint-initdb.d/01-backup.sql

# Copy postload SQL file to run after initialization
COPY sql/postload.sql /docker-entrypoint-initdb.d/02-postload.sql

# Enable local infile
CMD ["--local-infile=1"]
