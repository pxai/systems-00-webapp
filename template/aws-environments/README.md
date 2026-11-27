# aws-environments

The root configurations. One per environment, each owning its own state file and making
the decisions a module deliberately does not: which account, which region, what things
are called, how big they are.

## Expected layout

```
envs/<env>/          one root configuration: main.tf, backend.tf, terraform.tfvars
```

Each root declares its backend against the bucket from `aws-infrastructure`, with a key
of its own and `use_lockfile = true`:

```hcl
terraform {
  backend "s3" {
    bucket       = "<project>-tfstate-<account>-<region>"
    key          = "envs/<env>/terraform.tfstate"
    region       = "<region>"
    encrypt      = true
    use_lockfile = true
  }
}
```

A distinct `key` per environment is what keeps them from sharing a state file. Getting
that wrong is not caught by any gate in CI — nothing here talks to a backend.

## Rules

**Commit the lock files.** This directory applies, so it must have
`.terraform.lock.hcl` committed and must never set
`TF_PLUGIN_CACHE_MAY_BREAK_DEPENDENCY_LOCK_FILE`.

**Pin one Terraform version.** The `validate-matrix` job proves both ends of a
`required_version` range parse, which is a question a module repository has and this one
does not. Leave the single-version `terraform_validate` alone.

**Environments differ by input, not by shape.** If staging and production need different
resources rather than different numbers, that belongs in a module, behind a variable.
