.PHONY: build fmt lint vet clean

build:
	go build -o got .

fmt:
	gofmt -w .
	goimports -w .

lint:
	golangci-lint run ./...

vet:
	go vet ./...

clean:
	rm -f got
