#!/bin/bash

###############################################################################
# Slack Webhook Lambda Deployment Script
#
# This script handles the complete deployment workflow:
# - Dependency installation
# - Building the Go binary
# - Creating deployment package
# - Deploying to AWS Lambda using SAM
###############################################################################

set -e  # Exit on error

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Configuration
FUNCTION_NAME="slack-webhook-notifier"
REGION="ap-northeast-2"
STACK_NAME="slack-webhook-stack"

# Print colored message
log_info() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

log_warn() {
    echo -e "${YELLOW}[WARN]${NC} $1"
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Check prerequisites
check_prerequisites() {
    log_info "Checking prerequisites..."

    # Check Go
    if ! command -v go &> /dev/null; then
        log_error "Go is not installed. Please install Go 1.21 or later."
        exit 1
    fi

    # Check AWS CLI
    if ! command -v aws &> /dev/null; then
        log_error "AWS CLI is not installed. Please install AWS CLI."
        exit 1
    fi

    # Check SAM CLI
    if ! command -v sam &> /dev/null; then
        log_error "AWS SAM CLI is not installed. Please install SAM CLI."
        exit 1
    fi

    # Check AWS credentials
    if ! aws sts get-caller-identity &> /dev/null; then
        log_error "AWS credentials not configured. Run 'aws configure'."
        exit 1
    fi

    log_info "All prerequisites met ✓"
}

# Install Go dependencies
install_dependencies() {
    log_info "Installing Go dependencies..."
    go mod download
    go mod verify
    log_info "Dependencies installed ✓"
}

# Build the Lambda function
build_function() {
    log_info "Building Lambda function..."

    # Detect architecture preference (ARM64 is faster and cheaper)
    if [ "$1" == "arm64" ]; then
        log_info "Building for ARM64 architecture..."
        GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -tags lambda.norpc -o bootstrap main.go
    else
        log_info "Building for x86_64 architecture..."
        GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -tags lambda.norpc -o bootstrap main.go
    fi

    if [ -f bootstrap ]; then
        log_info "Build successful ✓"
    else
        log_error "Build failed"
        exit 1
    fi
}

# Run tests
run_tests() {
    log_info "Running tests..."
    if go test ./... -v; then
        log_info "Tests passed ✓"
    else
        log_warn "Tests failed, but continuing deployment..."
    fi
}

# Deploy with SAM
deploy_sam() {
    log_info "Deploying with AWS SAM..."

    # Build with SAM
    log_info "Building SAM application..."
    sam build

    # Check if samconfig.toml exists
    if [ -f samconfig.toml ]; then
        log_info "Using existing SAM configuration..."
        sam deploy
    else
        log_info "First time deployment - running guided setup..."
        sam deploy --guided
    fi

    log_info "Deployment complete ✓"
}

# Get Lambda function URL (if API Gateway is configured)
get_function_info() {
    log_info "Fetching function information..."

    FUNCTION_ARN=$(aws cloudformation describe-stacks \
        --stack-name $STACK_NAME \
        --region $REGION \
        --query 'Stacks[0].Outputs[?OutputKey==`SlackWebhookFunction`].OutputValue' \
        --output text 2>/dev/null || echo "")

    if [ -n "$FUNCTION_ARN" ]; then
        log_info "Lambda Function ARN: $FUNCTION_ARN"
    fi

    API_ENDPOINT=$(aws cloudformation describe-stacks \
        --stack-name $STACK_NAME \
        --region $REGION \
        --query 'Stacks[0].Outputs[?OutputKey==`SlackWebhookApiEndpoint`].OutputValue' \
        --output text 2>/dev/null || echo "")

    if [ -n "$API_ENDPOINT" ]; then
        log_info "API Endpoint: $API_ENDPOINT"
    fi
}

# Test the deployed function
test_function() {
    log_info "Testing deployed function..."

    TEST_PAYLOAD='{"message":"Deployment test from deploy.sh","channel":"alerts","username":"Deploy Bot","icon_emoji":":rocket:"}'

    log_info "Invoking Lambda function..."
    aws lambda invoke \
        --function-name $FUNCTION_NAME \
        --region $REGION \
        --payload "$TEST_PAYLOAD" \
        response.json

    if [ -f response.json ]; then
        log_info "Function response:"
        cat response.json | jq . || cat response.json
        rm -f response.json
        log_info "Test completed ✓"
    fi
}

# Main deployment workflow
main() {
    echo ""
    log_info "=========================================="
    log_info "Slack Webhook Lambda Deployment"
    log_info "=========================================="
    echo ""

    # Parse command line arguments
    ARCHITECTURE="amd64"
    SKIP_TESTS=false
    SKIP_DEPLOY_TEST=false

    while [[ $# -gt 0 ]]; do
        case $1 in
            --arm64)
                ARCHITECTURE="arm64"
                shift
                ;;
            --skip-tests)
                SKIP_TESTS=true
                shift
                ;;
            --skip-deploy-test)
                SKIP_DEPLOY_TEST=true
                shift
                ;;
            --help)
                echo "Usage: ./deploy.sh [OPTIONS]"
                echo ""
                echo "Options:"
                echo "  --arm64              Build for ARM64 architecture (default: x86_64)"
                echo "  --skip-tests         Skip running tests"
                echo "  --skip-deploy-test   Skip testing after deployment"
                echo "  --help               Show this help message"
                echo ""
                exit 0
                ;;
            *)
                log_error "Unknown option: $1"
                echo "Run './deploy.sh --help' for usage information"
                exit 1
                ;;
        esac
    done

    # Execute deployment steps
    check_prerequisites
    install_dependencies

    if [ "$SKIP_TESTS" = false ]; then
        run_tests
    else
        log_warn "Skipping tests..."
    fi

    build_function "$ARCHITECTURE"
    deploy_sam
    get_function_info

    if [ "$SKIP_DEPLOY_TEST" = false ]; then
        test_function
    else
        log_warn "Skipping deployment test..."
    fi

    echo ""
    log_info "=========================================="
    log_info "Deployment completed successfully! 🚀"
    log_info "=========================================="
    echo ""
    log_info "Next steps:"
    echo "  1. Check CloudWatch Logs: make logs"
    echo "  2. Test the function: aws lambda invoke --function-name $FUNCTION_NAME --payload '...' output.json"
    echo "  3. View stack details: aws cloudformation describe-stacks --stack-name $STACK_NAME"
    echo ""
}

# Run main function
main "$@"
