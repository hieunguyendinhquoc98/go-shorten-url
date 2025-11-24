# Variables
GO_VERSION = 1.25
GO_BUILD_FLAGS = -ldflags "-s -w"
MS_IMAGE = go-shorten-url

REPO = github.com/hieunguyendinhquoc98/go-shorten-url
DOCKER_RUN_GO = docker run \
	-v $(PWD):/go/src/$(REPO) \
	-w /go/src/$(REPO) \
	golang:$(GO_VERSION)

CMD_PATH = app
MIGRATE_PATH = cmd/migrate/main.go
.PHONY: build
install:
	go install github.com/vektra/mockery/v3@latest
	go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest
	go install -mod=mod github.com/onsi/ginkgo/v2/ginkgo@latest
tidy:
	go mod tidy && go mod vendor

deps-cleancache:
	go clean -modcache

darwin:
	go env -w GOOS=darwin

winos:
	go env -w GOOS=windows

run: winos
	go run cmd/$(CMD_PATH)/main.go

fmt:
	find . -iname '*.go' -not -path '*/vendor/*' -print0 | xargs -0 gofmt -s -w

test:
	go test ./...

test-ginkgo:
	ginkgo -r

it-test:
	go clean -testcache
	go test -v --tags=integration ./tests/integration_test/... -timeout 1m

coverage:
	go test -coverprofile=coverage.out -covermode=atomic ./...  && go tool cover -html=coverage.out

lint: fmt
	golangci-lint run --fix

mockery:
	mockery

pre-commit: winos test coverage it-test lint swag

swag-fmt:
	swag fmt -g cmd/$(CMD_PATH)/main.go

swag: swag-fmt
	swag init -g cmd/$(CMD_PATH)/main.go

docker-local:
	docker-compose up --build -d

migrate:
	go run $(MIGRATE_PATH) --project shortener --up true

build:
	rm -rf build
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build $(GO_BUILD_FLAGS) -o build/$(CMD_PATH) ./cmd/app
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build $(GO_BUILD_FLAGS) -o build/migrate ./cmd/migrate
	cp config -r ./build/config
	cp Makefile ./build/Makefile

run-prod:
	./build/migrate --project "$PROJECT" --up true
	./build/app
