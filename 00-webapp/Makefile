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

.PHONY: dirs fmt-check validate lint scan test clean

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
scan:
	$(CHECKOV) --directory . --framework terraform --download-external-modules false --quiet --compact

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
