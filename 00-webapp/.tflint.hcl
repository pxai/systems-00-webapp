# tflint configuration for this scenario. `make lint` passes it absolutely, because
# tflint resolves a relative --config against the directory it is linting.

config {
  # Every directory here is linted on its own by `make lint`, so the recursive walk
  # would lint each one twice and report each finding twice.
  call_module_type = "local"
}

# Bundled with tflint: no `tflint --init` download, nothing to pin, no GitHub rate
# limit in a job. The preset covers the checks that are about Terraform itself --
# unused declarations, deprecated syntax, naming, a missing `type` or `description` on
# a variable.
plugin "terraform" {
  enabled = true
  preset  = "recommended"
}

# The AWS ruleset -- invalid instance types, malformed ARNs, rules about real resource
# arguments -- is deliberately NOT enabled here. It is a separate plugin that
# `tflint --init` downloads from GitHub releases on every job, so turning it on means
# pinning a version that has to be bumped by hand and giving the job a GITHUB_TOKEN to
# stay under the anonymous rate limit. Worth doing once this scenario has modules that
# name real AWS resource attributes; not worth it for a state bucket.
#
# plugin "aws" {
#   enabled = true
#   version = "<pin it>"
#   source  = "github.com/terraform-linters/tflint-ruleset-aws"
# }
