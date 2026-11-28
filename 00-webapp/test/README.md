# test

The integration suite: Terratest applies Terraform against the containerised AWS
Emulator in `../emulator/`, then reads the result back through the S3 API.

```bash
make integration-test   # from 00-webapp/: start the emulator, compile, run
make go-test            # just the suite, against an emulator already up
```

## What this tier is for

`terraform test` with `mock_provider` proves what the configuration *resolves to*.
This proves what an API *accepts and returns*: an encryption rule the service actually
stores, a lifecycle rule it takes and hands back, a policy document it parses. Those
are different failures, and only the second kind reaches here.

It does **not** prove enforcement. The emulator does not evaluate resource policies and
runs with signature checking off, so nothing is ever denied. The policy subtest is
named `the TLS-only policy is stored` for that reason — read it literally.

## Layout

```
emulator_test.go                 endpoint, CA, clients, and the TestMain guard
state_bucket_test.go             one apply, six subtests
fixtures/state-bucket/main.tf    what gets applied
```

**One apply, many subtests.** The apply is the expensive part — the bucket's lifecycle
configuration alone takes most of a minute — and an assertion per apply would turn a
one-minute suite into a six-minute one for no extra coverage. The subtests only read.

**`TestMain` refuses to run without a reachable emulator.** Not politeness: a missing
`AWS_ENDPOINT_URL` is an apply against whatever credentials the environment happens to
hold, and the only safe time to catch that is before the first test.

**Bucket names are unique per run** (`random.UniqueId()`). The emulator holds one
account and one region, so two runs sharing a name collide, and a name left behind by a
crashed run fails the next apply on a bucket it did not create.

## Why the fixture is not `aws-infrastructure/`

Because the real root cannot be applied here at all: it pins the AWS provider at
`~> 6.0`, and provider 6 reads every bucket's tags through S3 Control, which this
emulator does not implement and whose endpoint the SDK makes unreachable anyway.
`../emulator/README.md` has the detail.

So `fixtures/state-bucket/` mirrors the real bucket's shape on provider 5.x, with no
`prevent_destroy` so the suite can destroy what it made. **Nothing checks that the two
stay in step.** Change `aws-infrastructure/state.tf` and you must change the fixture;
what this suite proves is that the emulator accepts this shape, not that the shape is
still the one that ships.

That is a real weakness, and the honest way out of it is for the integration suite to
point at `terraform-modules/examples/` once there are modules — which is where this
tier belongs, and what the GitLab template's `local_integration_test` expects.
