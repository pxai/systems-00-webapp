# The gates, one target per CI job body. The pipeline calls nothing but these names, so
# a gate runs the same way on a laptop and in a job, and directory discovery lives here
# rather than in the templates because it is what differs between repositories.
#
# POSIX sh and GNU make 3.81 only -- that is what macOS ships, and a Makefile that needs
# a newer make is one half the team cannot run.

TERRAFORM ?= terraform
TFLINT    ?= tflint
CHECKOV   ?= checkov

# tflint resolves a relative --config against the directory it lints, so every call has
# to name this file absolutely. Derived from the Makefile's own path rather than from
# $(CURDIR) so `make -C 00-webapp lint` finds the same config.
ROOT          := $(patsubst %/,%,$(dir $(abspath $(lastword $(MAKEFILE_LIST)))))
TFLINT_CONFIG := $(ROOT)/.tflint.hcl

# Match *.tf, never */. GNU make 3.81 returns plain files for $(wildcard */), so a
# directory glob silently discovers nothing and every gate below becomes a no-op that
# passes. The three depths cover aws-infrastructure/, terraform-modules/<module>/ and
# aws-environments/<env>/<stack>/.
TF_FILES := $(wildcard *.tf */*.tf */*/*.tf */*/*/*.tf)
TF_DIRS  := $(sort $(patsubst %/,%,$(dir $(TF_FILES))))

# `terraform test` is run from the module, not from its tests/ directory, so a test file
# found under tests/ names the directory above it.
TEST_FILES := $(wildcard *.tftest.hcl */*.tftest.hcl */*/*.tftest.hcl */*/*/*.tftest.hcl)
TEST_DIRS  := $(sort $(patsubst %/tests,%,$(patsubst %/,%,$(dir $(TEST_FILES)))))

.PHONY: dirs fmt-check validate lint scan test clean \
        emulator-build emulator-up emulator-down emulator-logs \
        go-build go-test integration-test

# What the discovery above actually resolved to. The first thing to run when a gate
# passes suspiciously fast.
dirs:
	@echo "terraform dirs:"; for d in $(TF_DIRS); do echo "  $$d"; done
	@echo "test dirs:";      for d in $(TEST_DIRS); do echo "  $$d"; done

fmt-check:
	$(TERRAFORM) fmt -check -recursive -diff .

# -backend=false: no gate talks to a state backend, and none has credentials to do it
# with. Failures accumulate so one broken directory does not hide the next.
validate:
	@rc=0; for d in $(TF_DIRS); do \
		echo "==> $$d"; \
		$(TERRAFORM) -chdir="$$d" init -backend=false -input=false -no-color || { rc=1; continue; }; \
		$(TERRAFORM) -chdir="$$d" validate -no-color || rc=1; \
	done; exit $$rc

lint:
	@$(TFLINT) --init --config="$(TFLINT_CONFIG)"
	@rc=0; for d in $(TF_DIRS); do \
		echo "==> $$d"; \
		$(TFLINT) --chdir="$$d" --config="$(TFLINT_CONFIG)" || rc=1; \
	done; exit $$rc

# Accepted findings are annotated in the Terraform with `checkov:skip=` and a reason.
# Add a skip with its justification rather than relaxing this target.
#
# test/fixtures/ is skipped because it is not infrastructure: it is the shape the
# integration suite applies to an emulator and destroys again. It mirrors
# aws-infrastructure/state.tf, so scanning it reports the same four accepted findings a
# second time, against a copy that would then need its own `checkov:skip=` comments
# kept in step with the originals. The configuration that is actually deployed is
# scanned; a fixture that lives for ninety seconds inside a container is not.
scan:
	$(CHECKOV) --directory . --framework terraform --download-external-modules false \
		--skip-path 'test/fixtures' --quiet --compact

# mock_provider only: no emulator, no network, no credentials. A tree with no test files
# is a no-op, which is why `make dirs` exists.
test:
	@rc=0; for d in $(TEST_DIRS); do \
		echo "==> $$d"; \
		$(TERRAFORM) -chdir="$$d" init -backend=false -input=false -no-color || { rc=1; continue; }; \
		$(TERRAFORM) -chdir="$$d" test -no-color || rc=1; \
	done; exit $$rc

# `validate` and `test` both init, and nothing here is applied from this repository, so
# the .terraform/ directories they leave are scratch.
clean:
	@find . -type d -name .terraform -prune -exec rm -rf {} +

# ── AWS Emulator ─────────────────────────────────────────────────────────────────
#
# The emulator runs natively only on Linux, so on macOS a container is the only way to
# run it at all. Running it the same way in CI means the gate that passes locally is
# the gate that runs in the pipeline.
#
# Nothing below reaches AWS. The emulator is published on loopback only and started
# with signature checking off, which is sound only because of that.

EMULATOR_DIR       := $(ROOT)/emulator
AWS_EMULATOR_PORT  ?= 9297
EMULATOR_STATE_DIR ?= $(HOME)/.aws/emulator/$(AWS_EMULATOR_PORT)
EMULATOR_ENDPOINT  ?= https://127.0.0.1:$(AWS_EMULATOR_PORT)
COMPOSE            ?= docker compose

# The emulator writes its CA as mode 0600 owned by whoever it runs as, so on Linux it
# has to run as the user who will read it -- a CI runner is typically 1001, the image's
# own user is 1000, and the mismatch surfaces as a TLS failure in every client rather
# than as a permission error anyone would recognise. On macOS, Docker Desktop
# translates ownership and the image's user is correct.
ifeq ($(shell uname -s),Linux)
EMULATOR_USER ?= $(shell id -u):$(shell id -g)
else
EMULATOR_USER ?= 1000:1000
endif

# Exported so compose and the suite agree on one port, one state directory and one
# user. The CA is read from disk at use: the emulator generates a new one at every
# start, so this is a path and never a file to cache or commit.
export AWS_EMULATOR_PORT
export EMULATOR_STATE_DIR
export EMULATOR_USER
EMULATOR_ENV := AWS_ENDPOINT_URL=$(EMULATOR_ENDPOINT) AWS_CA_BUNDLE=$(EMULATOR_STATE_DIR)/ca.pem

# --pull --no-cache, always: the image is built from LTS/latest and nothing in the URL
# is pinned, so a cached layer is the one way to end up on a stale emulator.
emulator-build:
	cd $(EMULATOR_DIR) && $(COMPOSE) build --pull --no-cache

# The state directory is created first on purpose. Docker would otherwise create the
# bind mount's source itself, owned by root, and nothing on the host could then read
# the ca.pem it needs to verify the connection.
emulator-up:
	@mkdir -p "$(EMULATOR_STATE_DIR)"
	cd $(EMULATOR_DIR) && $(COMPOSE) up -d
	@$(EMULATOR_ENV) $(EMULATOR_DIR)/wait-for-emulator.sh "$(EMULATOR_ENDPOINT)"

emulator-down:
	cd $(EMULATOR_DIR) && $(COMPOSE) down --remove-orphans

# Where a 501 NotImplemented, a refused region or a failed start is explained.
emulator-logs:
	cd $(EMULATOR_DIR) && $(COMPOSE) logs --no-log-prefix

# Compile the suite without running it, so a dependency or type error surfaces as a
# build failure rather than as a silent stretch inside the first apply.
go-build:
	cd $(ROOT)/test && go mod download && go test -run '^$$' ./...

# The emulator must already be up -- TestMain fails with instructions if it is not.
# Separate from integration-test so CI can start the emulator its own way and still
# call one target for the suite.
go-test:
	cd $(ROOT)/test && $(EMULATOR_ENV) go test ./... -v -timeout 30m

# The whole loop, for a laptop. `emulator-down` is deliberately NOT chained on: leaving
# it up is what makes the second run take seconds instead of a minute, and its state is
# in memory, so there is nothing to clean.
integration-test: emulator-up go-build go-test
