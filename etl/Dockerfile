FROM --platform=linux/amd64 mysql:5.7

ENV MYSQL_ROOT_PASSWORD=dbroot
ENV MYSQL_DATABASE=twitter
ENV MYSQL_USER=william18652
ENV MYSQL_PASSWORD=dbroot

COPY backup.sql /docker-entrypoint-initdb.d/

CMD ["--local-infile=1"]
