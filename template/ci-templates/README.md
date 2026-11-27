# ci-templates

Reusable Terraform build tasks, vendored from `platform/ci-templates` @ `v4.0.0`
(`595eead`). Terraform tree only — the `service/` tree and the `common/` repo gates
(`secrets`, `lint_commit`) were left behind.

**Treat this as a vendored copy.** Fix things upstream and re-vendor; do not edit in
place. The one local change is the `local:` include paths, which are repo-absolute and
so carry this directory's location.

`common/base.gitlab-ci.yml` is here only because `terraform/base` includes it —
`stages` and `workflow` are single-valued per pipeline in GitLab. It is verbatim, so it
still declares `service_*` stages that nothing fills. GitLab skips an empty stage.

## Layout

```
common/base.gitlab-ci.yml        stages + workflow
terraform/
├── base.gitlab-ci.yml           variables, anchors
├── jobs/                        one file per job
├── static-checks.gitlab-ci.yml  fmt + validate + tflint + checkov
├── unit-tests.gitlab-ci.yml     terraform test
└── local-integration-tests.gitlab-ci.yml
                                 examples applied against AWS Emulator
scripts/wait-for-emulator.sh     emulator readiness probe
```

## Include

```yaml
include:
  - local: /template/ci-templates/terraform/static-checks.gitlab-ci.yml
  - local: /template/ci-templates/terraform/unit-tests.gitlab-ci.yml
  - local: /template/ci-templates/terraform/local-integration-tests.gitlab-ci.yml

variables:
  EMULATOR_WAIT_SCRIPT: ./template/ci-templates/scripts/wait-for-emulator.sh
```

`EMULATOR_WAIT_SCRIPT` is not optional: the template default is
`./scripts/wait-for-emulator.sh` at the repository root, and the probe lives here
instead. Every path above changes when this scenario is copied — see the root
`README.md`.

Include `terraform/jobs/validate-matrix.gitlab-ci.yml` *after* `static-checks` to run
`terraform_validate` over both ends of a `required_version` range. Before it, the
single-version job wins silently.

## What the scenario must provide

| What | For |
| ---- | --- |
| `Makefile` with `fmt-check`, `validate`, `lint`, `scan`, `test`, `dirs` | every static-check and unit-test job; the jobs call nothing else |
| `Makefile` with `go-build`, `go-test` | `local_integration_test` |
| `.tflint.hcl` at the repository root | `tflint`; `make lint` must pass it as an absolute path |
| an examples tree and a Go suite under `test/` with `go.sum` | `local_integration_test` |

Directory discovery belongs in the Makefile because it is what differs between
scenarios — match `*.tf`, not `*/`, and accumulate failures instead of aborting on the
first. Upstream `README.md` has the detail.

## The emulator

`local_integration_test` installs AWS Emulator in the job container (not a service
container: the CA it generates at every start has to be a file the job can read) and
starts it on `https://127.0.0.1:9297` with `-a off -t off`, bound to loopback, with
throwaway `test`/`test` credentials. Never replace those with real ones, and never pin
an emulator version.

Known limits that shape what a test can assert: state is in memory and gone at exit;
one region and one account per emulator, and every **opt-in** region is refused
(`eu-south-1`, `eu-south-2`, `af-south-1`, `ap-east-1`, `me-south-1`, `il-central-1`),
which is why the job runs `us-east-1`; resource policies are not evaluated, so the
state bucket's TLS-only policy cannot be proven here. A service the build does not
implement answers `NotImplemented` (501) — a coverage gap, not a misconfiguration. The
job prints the emulator log in `after_script` to say which call it was.
