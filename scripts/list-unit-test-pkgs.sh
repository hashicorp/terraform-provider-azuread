#!/usr/bin/env bash
# Copyright IBM Corp. 2019, 2026
# SPDX-License-Identifier: MPL-2.0

# Lists the Go packages that have at least one unit test, benchmark, example or fuzz target, so a unit test run does not build a full-provider test
# binary for every package that only holds acceptance tests.

set -euo pipefail

exec go run ./internal/tools/test-pkg-filter -mode=unit -path=.
