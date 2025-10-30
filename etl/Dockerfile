FROM --platform=linux/arm64 mysql:8.0

COPY backup.sql /docker-entrypoint-initdb.d/

CMD ["--local-infile=1"]
