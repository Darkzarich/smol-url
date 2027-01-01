.PHONY: generate-mocks generate build run lint-install lint test test-functional

BINARY_NAME=smol-url
LOCAL_CONFIG_PATH=./config/local.yaml
CONFIG_PATH=$(LOCAL_CONFIG_PATH)
GOLANGCI_LINT_VERSION=v2.16.0
GOLANGCI_LINT_DIR=./bin/tools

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

ifeq ($(CONFIG_PATH),$(LOCAL_CONFIG_PATH))
run test-functional: | storage
endif

storage:
	@mkdir -p $@

run: build
	@echo "🚀 Starting $(BINARY_NAME)..."
	@CONFIG_PATH=$(CONFIG_PATH) ./bin/$(BINARY_NAME) run

lint-install:
	@installer=$$(mktemp) && \
		trap 'rm -f "$$installer"' EXIT && \
		curl -fsSL https://golangci-lint.run/install.sh -o "$$installer" && \
		sh "$$installer" -b "$(GOLANGCI_LINT_DIR)" "$(GOLANGCI_LINT_VERSION)"

lint:
	$(GOLANGCI_LINT_DIR)/golangci-lint run

test:
	@echo "🧪 Running tests..."
	@go test -v -race ./...
	@echo "✅ Tests completed"

test-functional: build
	@echo "🧪 Running functional tests..."
	@CONFIG_PATH=$(CONFIG_PATH) ./bin/$(BINARY_NAME) >/tmp/smol-url-functional.log 2>&1 & \
	server_pid=$$!; \
	trap 'kill $$server_pid 2>/dev/null || true; wait $$server_pid 2>/dev/null || true' EXIT; \
	for i in $$(seq 1 50); do \
		if ! kill -0 $$server_pid 2>/dev/null; then \
			echo "❌ Server failed to start:"; \
			cat /tmp/smol-url-functional.log; \
			exit 1; \
		fi; \
		curl -s -o /dev/null http://localhost:8080/ready && break; \
		sleep 0.1; \
	done; \
	go test -v -race -count=1 -tags=functional ./tests/...
	@echo "✅ Functional tests completed"

fmt:
	@echo "💅 Formatting code..."
	@gofumpt -l -w .
	@echo "✅ Code formatted"
