ROOT_DIR    = $(shell pwd)
NAMESPACE   = "default"
DEPLOY_NAME = "admin"
DOCKER_NAME = "admin"

include ../../hack/hack-cli.mk
include ../../hack/hack.mk

# Run MySQL-backed HTTP integration tests. Starts an isolated MySQL 8 container
# unless TEST_DATABASE_DSN points at an existing server.
.PHONY: test-integration
test-integration:
	@bash ../../hack/test-integration.sh
