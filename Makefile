.PHONY: build test fmt

build:
	go build -o xxljob.exe .

test:
	go test ./...

fmt:
	gofmt -w .
