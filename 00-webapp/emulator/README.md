# emulator

AWS Emulator in a container, for applying this scenario's Terraform without an AWS
account. `../test/` is the suite that uses it; this directory is how it runs.

```bash
make emulator-up        # build-if-needed, start, block until it answers
make integration-test   # the whole loop: up, compile, run the suite
make emulator-logs      # where a 501, a refused region or a failed start is explained
make emulator-down
```

## Why a container

The emulator runs natively only on Linux, so on macOS this is the only way to run it at
all. Running it the same way in CI is then free, and means the gate that passes on a
laptop is the gate the pipeline runs.

It is **not** a GitLab `services:` container or an Actions service container, and
cannot be. It serves HTTPS with a certificate authority it generates at every start and
writes inside itself, and a service container shares no filesystem with the job — there
is no way to hand the job that `ca.pem`. Disabling verification on the one job whose
entire purpose is to call an API is not an answer. As a container the job starts
itself, the CA is an ordinary file on a bind mount, and `AWS_CA_BUNDLE` points every
client at it.

## What is sharp here

**`-a off`.** Signature checking is off, so the suite can use throwaway `test`/`test`
keys that survive a restart. That is sound *only* because compose publishes the port on
`127.0.0.1` and nothing else can reach it. Never publish it as `9297:9297`, and never
put real credentials in anything that talks to it — a suite that can reach real AWS is
a suite that can create real infrastructure from a fixture.

**The container's uid decides who can read the CA.** The emulator writes `ca.pem` mode
`0600` owned by whoever it runs as. On macOS, Docker Desktop translates ownership and
the image's own user (1000) is right. On Linux — a CI runner is typically 1001 — a
mismatch means the host cannot read the CA at all, and that surfaces as a TLS failure
in every client rather than as anything resembling a permission error. The Makefile
works this out from `uname` and passes `EMULATOR_USER`; set it yourself if you drive
compose directly.

**Nothing is pinned, and nothing should be.** The image is built from
`LTS/latest`, and `make emulator-build` rebuilds with `--pull --no-cache` — in CI on
every run. Security fixes and new service coverage ship only in the latest package, and
a cached layer is exactly how a pipeline ends up testing against a months-old emulator
while reporting success. `docker compose logs` prints the version it got.

**The CA is per-start.** Never commit or cache `ca.pem`, `config` or
`emulator_credentials`; they are regenerated every time the container starts.

## Limits that shape what a test can assert

- **State is in memory.** It is gone when the container stops, and there is no reset
  route — restarting is the reset. That is why the suite does not need to clean up, and
  why it still destroys: so the next test starts from a known-empty account.
- **One region, one account.** `us-east-1`, because the emulator keeps nothing apart by
  region and refuses every opt-in region (`eu-south-1`, `eu-south-2`, `af-south-1`,
  `ap-east-1`, `me-south-1`, `il-central-1`) with an authentication error rather than a
  useful one. This scenario's real region is `eu-west-1`; a test that cares passes its
  own. Two suites in parallel need two emulators on two ports, not two prefixes.
- **Resource policies are not evaluated**, and with `-a off` nothing is ever denied. The
  state bucket's TLS-only policy can be proven *stored*, never *enforced*. That needs a
  real account.
- **Coverage is per build.** An unimplemented operation answers `NotImplemented`
  (HTTP 501), which SDKs do not retry. That is a gap in the build, not a
  misconfiguration.

## The one that bites: provider v6 cannot apply `aws_s3_bucket` here

`aws-infrastructure/` pins the AWS provider at `~> 6.0`, and **it cannot be applied
against this emulator**. On every `aws_s3_bucket`, provider 6 reads the bucket's tags
through S3 Control `ListTagsForResource`. The SDK prefixes the account id onto the
endpoint host — `https://000000000000.127.0.0.1:9297` — which does not resolve, is not
in the emulator's certificate (`localhost`, `127.0.0.1`, `::1`), and which this
emulator build answers `404` to in any case.

It is unconditional: it happens with `default_tags` removed entirely, and an explicit
`endpoints { s3control = ... }` override does not suppress the prefix. Provider 5.100
applies the same configuration cleanly, because it reads bucket tags through S3's own
`GetBucketTagging`.

So the suite applies its own fixture, pinned to 5.x, rather than the real root. See
`../test/fixtures/state-bucket/main.tf`, which says what it does and does not prove.
