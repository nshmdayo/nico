.PHONY: build deploy

build:
	go get -d ./...
	GOOS=linux GOARCH=amd64 go build -o cmd/server/main cmd/server/main.go

deploy:
	sam build
	sam deploy --guided
