# aws-infrastructure

The bootstrap. Everything that has to exist **before** Terraform can use a remote
backend, which in practice is the state bucket and nothing else.

## Why it is a directory of its own

It cannot store its state in the bucket it creates, so it runs on **local state** while
every other directory in the scenario uses the bucket. That one difference is the whole
reason it is not an environment like the others, and it is why this directory is applied
once, by hand, and then left alone.

## What is here

`state.tf` is the bucket: versioned, SSE-S3 with bucket keys, public access blocked,
`BucketOwnerEnforced`, a TLS-only bucket policy, `prevent_destroy`, and noncurrent
versions expiring after 90 days.

**No DynamoDB lock table.** `required_version` is `>= 1.10`, so the environments lock
through S3 natively with `use_lockfile = true` in their backend blocks.

## Before applying

`state_bucket_name` has no default — bucket names are globally unique. Copy
`terraform.tfvars.example` to `terraform.tfvars` and set it; the convention is
`<project>-tfstate-<account>-<region>`.

Decide what happens to the local state afterwards: either commit `terraform.tfstate`
for this directory, or migrate it into the bucket it just created. Pick one and say so
here, because the next person will ask.
