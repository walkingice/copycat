.PHONY: build
build:
	go build .

.PHONY: test

test:
	find . -name go.mod -execdir go test ./... \;
