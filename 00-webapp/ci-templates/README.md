# ci-templates

Reusable Terraform build tasks, vendored from `platform/ci-templates` @ `v4.0.0`
(`595eead`). Terraform tree only — the `service/` tree and the `common/` repo gates
(`secrets`, `lint_commit`) were left behind.

`common/base.gitlab-ci.yml` came along because it is a dependency, not a choice:
`stages` and `workflow` are single-valued in GitLab and `terraform/base` includes it.
It is verbatim, so it still declares the `service_*` stages and the gitleaks/commitlint
variables. GitLab skips a stage with no jobs in it.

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
```

The readiness probe it executes is not here: it is `../emulator/wait-for-emulator.sh`,
next to the Dockerfile and compose file that start what it waits for.

## Include

Paths are repo-absolute, so they carry this tree's location:

```yaml
include:
  - local: /00-webapp/ci-templates/terraform/static-checks.gitlab-ci.yml
  - local: /00-webapp/ci-templates/terraform/unit-tests.gitlab-ci.yml
  - local: /00-webapp/ci-templates/terraform/local-integration-tests.gitlab-ci.yml

variables:
  EMULATOR_WAIT_SCRIPT: ./00-webapp/emulator/wait-for-emulator.sh
```

`EMULATOR_WAIT_SCRIPT` is not optional here — the template default is
`./scripts/wait-for-emulator.sh` at the repository root, and the probe lives in
`../emulator/` instead -- with the Dockerfile and compose file that start the thing it
waits for, rather than inside this vendored tree where it never belonged.

Include `terraform/jobs/validate-matrix.gitlab-ci.yml` *after* `static-checks` to run
`terraform_validate` over both ends of a `required_version` range. Before it, the
single-version job wins silently.

## Still missing

| What | For |
| ---- | --- |
| `Makefile` with `go-build`, `go-test` | `local_integration_test` |
| an examples tree and a Go suite under `test/` with `go.sum` | `local_integration_test` |

`../Makefile` supplies `fmt-check`, `validate`, `lint`, `scan`, `test` and `dirs`, and
`../.tflint.hcl` is the config `make lint` passes absolutely. The static-check and
unit-test jobs therefore run as they stand; only `local_integration_test` does not.

The same targets back the GitHub Actions workflow at
`/.github/workflows/00-webapp.yml`, which mirrors these jobs one for one. Two pipelines,
one definition of each gate — change a flag in the Makefile and both move.

Directory discovery belongs in the Makefile because it is what differs between
repositories — match `*.tf`, not `*/`, and accumulate failures instead of aborting on
the first. Upstream `README.md` has the detail.

## The emulator

`local_integration_test` installs AWS Emulator in the job container (not a service
container: the CA it generates at every start has to be a file the job can read) and
starts it on `https://127.0.0.1:9297` with `-a off -t off`, bound to loopback, with
throwaway `test`/`test` credentials. Never replace those with real ones.

Known edges: state is in-memory and gone at exit; one region and one account per
emulator, and every **opt-in** region is refused (`eu-south-1`, `eu-south-2`,
`af-south-1`, `ap-east-1`, `me-south-1`, `il-central-1`) — which is why the job runs
`us-east-1` while `aws-infrastructure` targets `eu-west-1`. Resource policies are not
evaluated, so the state bucket's TLS-only policy cannot be proven here. A service the
build does not implement answers `NotImplemented` (501); the job prints the emulator
log in `after_script` to say which call it was.
