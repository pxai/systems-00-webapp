# AGENTS.md

## What this repository is

A set of **system scenarios**: self-contained reference architectures, each in a
numbered top-level directory, each buildable on its own. They exist to be read and
compared, not to be deployed from here — nothing in this repository is wired to a real
AWS account.

One scenario per directory. A scenario never imports from a sibling; a pattern worth
sharing gets copied, not referenced, so each one can be read start to finish without
chasing the others.

| Directory | Scenario |
| --------- | -------- |
| `template/` | The skeleton a new scenario is copied from |
| `00-webapp/` | Simple web application on AWS |

`template/` is not a scenario and is never applied. Starting one means copying it to
`NN-name` and rewriting the `local:` include paths in its `ci-templates` tree, which
are repo-absolute — `template/README.md` has the command. A copy that skips that step
silently runs the template's CI files instead of its own.

## 00-webapp

A web application with the usual elements: domain, certificate, CloudFront, S3 for the
frontend, ECR, ECS, ElastiCache, and RDS MySQL with a replica.

```
00-webapp/
├── aws-infrastructure/    bootstrap: the Terraform state bucket
├── terraform-modules/     reusable components (empty)
├── aws-environments/      root configurations per environment (empty)
├── ci-templates/          GitLab CI templates for the Terraform gates
├── emulator/              AWS Emulator in a container, plus the readiness probe
├── test/                  Terratest: Terraform applied against that emulator
├── Makefile               the gates themselves: one target per job body
└── .tflint.hcl            tflint config; `make lint` passes it absolutely
```

The split is the point: `terraform-modules` holds components that are never applied
directly, `aws-environments` holds the roots that compose them, and
`aws-infrastructure` holds the one thing that has to exist before either can use a
remote backend.

### aws-infrastructure

The state bucket and nothing else. It runs on **local state** by design — it cannot
store its state in the bucket it creates. Versioned, SSE-S3, public access blocked,
`BucketOwnerEnforced`, TLS-only bucket policy, `prevent_destroy`, noncurrent versions
expiring after 90 days.

`state_bucket_name` has no default (globally unique). Convention is
`<project>-tfstate-<account>-<region>`; see `terraform.tfvars.example`.

**No DynamoDB lock table.** `required_version` is `>= 1.10`, so environments use S3
native locking (`use_lockfile = true`) in their backend blocks.

Defaults: region `eu-west-1`, project `webapp`, AWS provider `~> 6.0`.

### The gates

`Makefile` is where a gate is actually defined — `fmt-check`, `validate`, `lint`,
`scan`, `test` and `dirs`. Both pipelines call nothing but those names, so a check
cannot mean one thing locally and another in CI, and `make dirs` is how to see what the
discovery resolved to when a gate passes suspiciously fast.

Two pipelines run them:

- `ci-templates/` — the vendored GitLab templates, described below.
- `/.github/workflows/00-webapp.yml` — GitHub Actions, same job names, same pins,
  path-filtered to `00-webapp/**`. It is the pipeline that actually runs
  `local_integration_test`; the GitLab tree describes the same job but nothing in this
  repository runs GitLab CI. It sits at the repository root because GitHub reads
  workflows from `.github/workflows/` and nowhere else; it is the one piece of a
  scenario that cannot live in the scenario's directory, and a second scenario gets its
  own file rather than more jobs in this one.

`secrets` (gitleaks) is the exception to the Makefile rule, in both pipelines: it is
about the repository rather than about the Terraform in it.

### ci-templates

Vendored from `platform/ci-templates` v4.0.0 (`595eead`), Terraform tree only. **Treat
it as a vendored copy**: fix things upstream and re-vendor rather than editing in
place. The one local change is that `local:` include paths were rewritten from
`/terraform/...` to `/00-webapp/ci-templates/terraform/...`, since GitLab resolves them
from the repository root.

`common/base.gitlab-ci.yml` is here only because `terraform/base` includes it —
`stages` and `workflow` are single-valued per pipeline in GitLab. It is verbatim, so it
still declares `service_*` stages that nothing fills. That is harmless.

Every job body is a `make` target. The Makefile contract is the target **names**
(`fmt-check`, `validate`, `lint`, `scan`, `test`, `dirs`, and `go-build`/`go-test` for
the integration job); directory discovery stays local because it is what differs
between repositories. Match `*.tf`, not `*/` — GNU make 3.81, which macOS ships,
returns plain files for `$(wildcard modules/*/)`.

`ci-templates/README.md` has the include snippet and the full list of what is still
missing.

### The emulator and the integration suite

`emulator/` runs AWS Emulator in a container — the only way to run it on macOS, and the
same way in CI, so the local gate and the pipeline gate are one thing. `test/` is a
Terratest suite that applies Terraform against it and reads the result back through the
S3 API. `make integration-test` is the whole loop.

**Provider 6 cannot apply `aws_s3_bucket` against the emulator.** It reads bucket tags
through S3 Control `ListTagsForResource`; the SDK prefixes the account id onto the
endpoint host (`000000000000.127.0.0.1`), which does not resolve, is not in the
emulator's certificate, and which the emulator 404s regardless. It is unconditional —
removing `default_tags` and overriding `endpoints { s3control }` both change nothing.
Provider 5.100 applies the same configuration cleanly.

So `aws-infrastructure/` stays on `~> 6.0` and is **not** emulator-testable, and the
suite applies `test/fixtures/state-bucket/` — the same shape on 5.x, without
`prevent_destroy`. Nothing checks the two stay in step: change one, change the other.
When `terraform-modules/examples/` exists, the suite should point there instead, which
is where this tier belongs.

Other limits that shape what a test can assert:

- state is in memory and gone when the container stops;
- one region and one account per emulator, and every **opt-in** region is refused —
  which is why the suite runs `us-east-1` while `aws-infrastructure` targets
  `eu-west-1`;
- resource policies are not evaluated and `-a off` denies nothing, so the state
  bucket's TLS-only policy can be proven stored, never enforced;
- an unimplemented service answers `NotImplemented` (501). That is a coverage gap in
  the build, not a misconfiguration.

Never pin an emulator version — the image builds from `LTS/latest` and CI rebuilds with
`--no-cache` — and never give any job real AWS credentials.

## Conventions

- Terraform is formatted with `terraform fmt -recursive`; `terraform validate` passes
  in every directory.
- **Comments explain why, not what.** Do not annotate what the HCL already says.
- Do not leave `.terraform/` or `.terraform.lock.hcl` behind from an exploratory
  `init`. A directory that is applied commits its lock file; `aws-infrastructure` is
  not applied from here.
