.PHONY: tests lint generate

tests:
	go test ./... -count=1 -race

lint:
	golangci-lint run ./...

generate:
	go generate ./...
