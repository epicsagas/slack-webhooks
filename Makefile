.PHONY: build clean deploy test lint install

# Variables
FUNCTION_NAME := slack-webhook-notifier
BINARY_NAME := bootstrap
REGION := ap-northeast-2
GOOS := linux
GOARCH := amd64

# Build the Lambda function
build:
	@echo "Building Lambda function..."
	GOOS=$(GOOS) GOARCH=$(GOARCH) CGO_ENABLED=0 go build -tags lambda.norpc -o $(BINARY_NAME) main.go
	@echo "Build complete: $(BINARY_NAME)"

# Build for ARM64 architecture (faster cold starts, lower cost)
build-arm64:
	@echo "Building Lambda function for ARM64..."
	GOOS=$(GOOS) GOARCH=arm64 CGO_ENABLED=0 go build -tags lambda.norpc -o $(BINARY_NAME) main.go
	@echo "Build complete: $(BINARY_NAME)"

# Create deployment package
package: build
	@echo "Creating deployment package..."
	zip -j deployment.zip $(BINARY_NAME)
	@echo "Package created: deployment.zip"

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	rm -f $(BINARY_NAME) deployment.zip
	rm -rf .aws-sam
	@echo "Clean complete"

# Install dependencies
install:
	@echo "Installing Go dependencies..."
	go mod download
	go mod verify
	@echo "Dependencies installed"

# Run tests
test:
	@echo "Running tests..."
	go test -v ./...

# Run linter
lint:
	@echo "Running linter..."
	@command -v golangci-lint >/dev/null 2>&1 || { echo "golangci-lint not installed. Run: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest"; exit 1; }
	golangci-lint run

# Format code
fmt:
	@echo "Formatting code..."
	go fmt ./...

# SAM build
sam-build:
	@echo "Building with SAM..."
	sam build

# SAM deploy (guided first time)
sam-deploy-guided: sam-build
	@echo "Deploying with SAM (guided)..."
	sam deploy --guided

# SAM deploy (using saved config)
sam-deploy: sam-build
	@echo "Deploying with SAM..."
	sam deploy

# Quick deploy (build and deploy)
deploy: sam-deploy

# Manual AWS CLI deployment
aws-deploy: package
	@echo "Checking if Lambda function exists..."
	@aws lambda get-function --function-name $(FUNCTION_NAME) --region $(REGION) >/dev/null 2>&1 && \
		echo "Updating existing function..." && \
		aws lambda update-function-code \
			--function-name $(FUNCTION_NAME) \
			--zip-file fileb://deployment.zip \
			--region $(REGION) || \
		echo "Function does not exist. Please create it first using SAM or AWS Console."

# Invoke function locally (requires SAM CLI)
invoke-local:
	@echo "Invoking function locally..."
	echo '{"message":"Test from local","channel":"alerts"}' | sam local invoke

# Tail CloudWatch logs
logs:
	@echo "Tailing CloudWatch logs..."
	sam logs -n $(FUNCTION_NAME) --stack-name slack-webhook-stack --tail

# Help command
help:
	@echo "Available commands:"
	@echo "  make install          - Install Go dependencies"
	@echo "  make build            - Build Lambda function (x86_64)"
	@echo "  make build-arm64      - Build Lambda function (ARM64)"
	@echo "  make package          - Create deployment ZIP"
	@echo "  make test             - Run tests"
	@echo "  make lint             - Run linter"
	@echo "  make fmt              - Format code"
	@echo "  make clean            - Remove build artifacts"
	@echo "  make sam-build        - Build with SAM"
	@echo "  make sam-deploy-guided - Deploy with SAM (guided setup)"
	@echo "  make sam-deploy       - Deploy with SAM (use saved config)"
	@echo "  make deploy           - Quick deploy (build + deploy)"
	@echo "  make aws-deploy       - Manual deploy with AWS CLI"
	@echo "  make invoke-local     - Test function locally"
	@echo "  make logs             - Tail CloudWatch logs"
	@echo "  make help             - Show this help message"
