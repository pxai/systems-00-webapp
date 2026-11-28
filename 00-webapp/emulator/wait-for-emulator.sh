#!/usr/bin/env sh
# Block until AWS Emulator answers, or fail the job.
#
# $1 is the endpoint, e.g. https://127.0.0.1:9297. GET /__admin/health is the
# emulator's only control route; it answers for the process, not per service, so
# there is nothing finer to wait on.
#
# The emulator generates its CA at every start and writes it where AWS_CA_BUNDLE
# points, so for the first seconds that file does not exist yet - a missing bundle
# is "not ready", not an error. Verification is never turned off: this is the one
# job whose whole purpose is to call an API over TLS.

set -eu

ENDPOINT="${1:?usage: wait-for-emulator.sh <endpoint>}"
ATTEMPTS="${EMULATOR_WAIT_ATTEMPTS:-60}"
SLEEP="${EMULATOR_WAIT_INTERVAL:-2}"
CA="${AWS_CA_BUNDLE:-}"

i=0
while [ "$i" -lt "$ATTEMPTS" ]; do
  i=$((i + 1))

  if [ -n "$CA" ] && [ ! -f "$CA" ]; then
    sleep "$SLEEP"
    continue
  fi

  if [ -n "$CA" ]; then
    set -- --cacert "$CA"
  else
    set --
  fi

  if curl -sf --max-time 5 "$@" "$ENDPOINT/__admin/health" >/dev/null 2>&1; then
    echo "aws-emulator ready at $ENDPOINT after ${i} attempt(s)"
    exit 0
  fi

  sleep "$SLEEP"
done

echo "aws-emulator did not become ready at $ENDPOINT after $((ATTEMPTS * SLEEP))s" >&2
[ -n "$CA" ] && [ ! -f "$CA" ] && echo "  (no CA bundle at $CA - the emulator never finished starting)" >&2
exit 1
