ROOT_DIR    = $(shell pwd)
NAMESPACE   = "default"
DEPLOY_NAME = "job"
DOCKER_NAME = "job"

include ../../hack/hack-cli.mk
include ../../hack/hack.mk

# Run the scheduler integration tests (claim loop, overlap policy, failure
# semantics). Starts an isolated MySQL 8 container unless TEST_DATABASE_DSN points
# at an existing server.
.PHONY: test-integration
test-integration:
	@bash ../../hack/test-integration.sh mysql ./app/job/integration

# Run the same suite against PostgreSQL. Starts an isolated PostgreSQL 17 container
# unless TEST_DATABASE_DSN points at an existing server.
.PHONY: test-integration-pg
test-integration-pg:
	@bash ../../hack/test-integration.sh postgres ./app/job/integration
