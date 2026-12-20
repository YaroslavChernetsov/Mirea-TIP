.PHONY: docs test run
docs:
	go run github.com/swaggo/swag/cmd/swag@v1.16.6 init -g main.go -d cmd/api,internal/core,internal/http/handlers --parseInternal -o docs
	go run ./cmd/export
test:
	go test -count=1 ./...
run:
	go run ./cmd/api
