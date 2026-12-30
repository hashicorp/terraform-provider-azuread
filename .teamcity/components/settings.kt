/*
 * Copyright IBM Corp. 2014, 2025
 * SPDX-License-Identifier: MPL-2.0
 */

// specifies the default hour (UTC) at which tests should be triggered, if enabled
var defaultStartHour = 0

// specifies the default level of parallelism per-service-package
var defaultParallelism = 20

// specifies the default number of concurrent builds allowed per-service-package
var defaultMaxConcurrentBuilds = 3

// specifies the default number of concurrent builds allowed per-branch per-service-package
var defaultMaxConcurrentBuildsPerBranch = 1

// specifies the default build timeout in hours
var defaultTimeout = 12

// specifies the default version of Terraform Core which should be used for testing
var defaultTerraformCoreVersion = "1.11.2"

// A cron view of the days of the week tests run on: every day, as 1 is Sunday and 7 is Saturday.
const val defaultDaysOfWeek = "*"

// Cron value for any day of month
const val defaultDaysOfMonth = "*"

var locations = mapOf(
        "public" to LocationConfiguration("westeurope", "eastus2", "francecentral", false)
)

// specifies the list of Azure Environments where tests should be run nightly
var runNightly = mapOf(
        "public" to true
)

// specifies a list of services which should be run with a custom test configuration
var serviceTestConfigurationOverrides = mapOf<String, testConfiguration>()
