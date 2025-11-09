build:
	go build -o bin/notification ./src/cmd/main

run:
	PORT=8080 DB_HOST=localhost DB_USER=user DB_PASS=pass DB_NAME=db ./bin/notification

docker-build:
	docker build -t notification .

docker-run:
	docker-compose up
