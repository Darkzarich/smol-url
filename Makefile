.PHONY: generate-mocks generate build run test

BINARY_NAME=smol-url
CONFIG_PATH=./config/local.yaml

init:
	@echo "📦 Installing code generation tools..."
	go install github.com/vektra/mockery/v3@v3.9.2
	@echo "✅ Tools installed successfully"

generate: generate-mocks

generate-mocks:
	@echo "🧱 Generating mocks..."
	@mockery
	@echo "✅ Mocks generated"

build:
	@echo "🔨 Building $(BINARY_NAME)..."
	@mkdir -p bin
	@go build -o bin/$(BINARY_NAME) cmd/main.go
	@echo "✅ Build completed: bin/$(BINARY_NAME)"

run: build
	@echo "🚀 Starting $(BINARY_NAME)..."
	@CONFIG_PATH=$(CONFIG_PATH) ./bin/$(BINARY_NAME) run

test:
	@echo "🧪 Running tests..."
	@go test -v -race ./...
	@echo "✅ Tests completed"

fmt:
	@echo "💅 Formatting code..."
	@gofumpt -l -w .
	@echo "✅ Code formatted"