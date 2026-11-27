# terraform-modules

Reusable components. **Nothing here is ever applied directly** — a module is called by
a root configuration in `aws-environments`, or by an example in this directory.

## Expected layout

```
modules/<name>/      the component: main.tf, variables.tf, outputs.tf
examples/<name>/     a root configuration that calls it, applied only by CI
tests/               terraform test files, with mock_provider
```

`examples/` earns its place twice: it is the only documentation of a module that cannot
go stale, and it is what `local_integration_test` applies against the emulator.

## Why modules and environments are separate

A module takes variables and makes no decisions about accounts, regions or naming. An
environment makes exactly those decisions and owns a state file. Keeping them apart is
what lets a module be called twice with different inputs without the second call
inheriting the first one's assumptions.

## Lock files

This directory never applies to a real account — its `init`s serve `fmt`, `validate`,
`terraform test` and the emulator suite. That makes it the one place where
`TF_PLUGIN_CACHE_MAY_BREAK_DEPENDENCY_LOCK_FILE` is defensible, in this scenario's
Makefile. It does not belong in the CI templates, and it must not be set anywhere that
applies.
