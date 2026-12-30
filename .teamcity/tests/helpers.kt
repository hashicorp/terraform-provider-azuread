/*
 * Copyright IBM Corp. 2019, 2026
 * SPDX-License-Identifier: MPL-2.0
 */

package tests

import ClientConfiguration

fun TestConfiguration() : ClientConfiguration {
    return ClientConfiguration(
        "clientId",
        "clientSecret",
        "tenantId",
        "vcsRootId",
        true,
        "skuId",
        "disabledPlanId",
        "hashicorp/terraform-provider-azuread",
        "gitPat",
        "teamcityToken",
        "teamcity-passed",
        "teamcity-failed",
        "teamcity-outdated",
        "teamcity-new-failure",
        false
    )
}
