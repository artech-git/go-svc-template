APP_NAME=app

.PHONY: run test fmt vet

run:
	go run ./cmd/app

test:
	go test ./...

fmt:
	gofmt -w .

vet:
	go vet ./...
