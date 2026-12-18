#!/usr/bin/env bash
# Build the SDK module, resolve it into this separate module through a
# replace directive, and run the integration tests against the live API.
#
# Required environment variables:
#   MAILCHIMP_MARKETING_INTEGRATION_TEST_TOKEN  API token for the test account
#   MAILCHIMP_MARKETING_INTEGRATION_TEST_EMAIL  An address on a real domain; tests add +tags to it
set -euo pipefail

here="$(cd "$(dirname "$0")" && pwd)"
root="$(dirname "$here")"

: "${MAILCHIMP_MARKETING_INTEGRATION_TEST_TOKEN:?MAILCHIMP_MARKETING_INTEGRATION_TEST_TOKEN must be set}"
: "${MAILCHIMP_MARKETING_INTEGRATION_TEST_EMAIL:?MAILCHIMP_MARKETING_INTEGRATION_TEST_EMAIL must be set}"

cd "$root"
go build ./...

cd "$here"
rm -f ./*.test ./*.out
go vet ./...
go test -count=1 -v ./...
