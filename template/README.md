# template

The skeleton every scenario starts from. Copy it, do not reference it — a scenario is
meant to be readable start to finish without chasing a sibling.

```bash
cp -R template 01-my-scenario
grep -rl '/template/ci-templates/' 01-my-scenario \
  | xargs sed -i '' 's#/template/ci-templates/#/01-my-scenario/ci-templates/#g'
```

That `sed` is not optional. GitLab resolves `local:` includes from the repository
root, so the vendored CI tree carries its own path and a copy that skips this step
silently includes the template's files instead of its own.

Then: replace this README with what the scenario actually builds, set `project` and
`state_bucket_name` in `aws-infrastructure`, and start filling `terraform-modules`
and `aws-environments`.

## Layout

```
aws-infrastructure/    the state bucket — the one thing that exists before anything else
terraform-modules/     reusable components, never applied directly
aws-environments/      root configurations that compose the modules, one per environment
ci-templates/          vendored GitLab CI templates for the Terraform gates
```

Each directory has a README saying what belongs in it.

## What this skeleton does not carry

A `Makefile` and a `.tflint.hcl`. Both are the consumer side of the CI contract, and
both depend on a layout that does not exist until the scenario has modules and
environments in it — directory discovery is exactly the part that differs between
scenarios. `ci-templates/README.md` lists the target names they have to provide.
