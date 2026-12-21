/*
 * Copyright IBM Corp. 2019, 2026
 * SPDX-License-Identifier: MPL-2.0
 */

package tests

import AzureAD
import jetbrains.buildServer.configs.kotlin.buildSteps.ScriptBuildStep
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test
import serviceTestConfigurationOverrides
import useTeamCityGoTest

class ConfigurationTests {
    @Test
    fun buildShouldFailOnError() {
        val project = AzureAD("public", TestConfiguration())
        project.buildTypes.forEach { bt ->
            if (bt.type == jetbrains.buildServer.configs.kotlin.BuildTypeSettings.Type.COMPOSITE) {
                return@forEach
            }
            assertTrue("Build '${bt.id}' should fail on errors!", bt.failureConditions.errorMessage)
        }
    }

    @Test
    fun buildShouldHaveGoTestFeature() {
        val project = AzureAD("public", TestConfiguration())
        project.buildTypes.forEach{ bt ->
            if (bt.type == jetbrains.buildServer.configs.kotlin.BuildTypeSettings.Type.COMPOSITE || bt.id.toString().contains("CACHE") || bt.id.toString().contains("GITHUB_REPORTER")) {
                return@forEach
            }
            var exists = false
            bt.features.items.forEach { f ->
                if (f.type == "golang") {
                    exists = true
                }
            }

            if (useTeamCityGoTest) {
                assertTrue("Build %s doesn't have Go Test Json enabled".format(bt.name), exists)
            }
        }
    }

    @Test
    fun buildShouldHaveTrigger() {
        val project = AzureAD("public", TestConfiguration())
        var exists = false
        project.buildTypes.forEach{ bt ->
            bt.triggers.items.forEach { t ->
                if (t.type == "schedulingTrigger") {
                    exists = true
                }
            }
        }
        assertTrue("The Build Configuration should have a Trigger", exists)
    }

    @Test
    fun buildChainShouldBeCompositeAndHaveDependencies() {
        val config = TestConfiguration()
        val project = AzureAD("public", config)

        val buildChain = project.buildTypes.find { it.name.contains("All Services Build Chain") }
        assertTrue("Build chain must exist", buildChain != null)
        assertTrue("Build chain must be a COMPOSITE build", buildChain!!.type == jetbrains.buildServer.configs.kotlin.BuildTypeSettings.Type.COMPOSITE)
        assertTrue("Build chain must have snapshot dependencies", buildChain.dependencies.items.isNotEmpty())

        val isNightlyParam = buildChain.params.findRawParam("reverse.dep.*.env.IS_NIGHTLY_RUN")?.value
        assertTrue("Build chain must pass down reverse.dep.*.env.IS_NIGHTLY_RUN parameter", isNightlyParam == "true")
    }

    @Test
    fun serviceConfigurationOverridesPropagated() {
        val config = TestConfiguration()
        val project = AzureAD("public", config)

        serviceTestConfigurationOverrides.forEach { (serviceName, testConfig) ->
            val bt = project.buildTypes.find { it.id.toString().endsWith("_SERVICE_PUBLIC_${serviceName.uppercase()}") }
            if (bt != null) {
                assertEquals(
                    "Service '$serviceName' should have PARALLELISM set to ${testConfig.parallelism}",
                    testConfig.parallelism.toString(),
                    bt.params.findRawParam("PARALLELISM")?.value
                )
                assertEquals(
                    "Service '$serviceName' should have TIMEOUT set to ${testConfig.timeout}",
                    testConfig.timeout.toString(),
                    bt.params.findRawParam("TIMEOUT")?.value
                )
                assertEquals(
                    "Service '$serviceName' should have executionTimeoutMin set to ${60 * testConfig.timeout}",
                    60 * testConfig.timeout,
                    bt.failureConditions.executionTimeoutMin
                )
                assertEquals(
                    "Service '$serviceName' should have maxRunningBuilds set to ${testConfig.maxConcurrentBuilds}",
                    testConfig.maxConcurrentBuilds,
                    bt.maxRunningBuilds
                )
                assertEquals(
                    "Service '$serviceName' should have maxRunningBuildsPerBranch set to *:${testConfig.maxConcurrentBuildsPerBranch}",
                    "*:%d".format(testConfig.maxConcurrentBuildsPerBranch),
                    bt.maxRunningBuildsPerBranch
                )
                assertEquals(
                    "Service '$serviceName' should have DAYS_OF_WEEK set to ${testConfig.daysOfWeek}",
                    testConfig.daysOfWeek,
                    bt.params.findRawParam("DAYS_OF_WEEK")?.value
                )
                assertEquals(
                    "Service '$serviceName' should have DISABLE_TRIGGERS set to ${testConfig.disableTriggers}",
                    testConfig.disableTriggers.toString(),
                    bt.params.findRawParam("DISABLE_TRIGGERS")?.value
                )

                if (testConfig.locationOverride.primary != "") {
                    assertEquals(
                        "Service '$serviceName' should have ARM_TEST_LOCATION overridden to ${testConfig.locationOverride.primary}",
                        testConfig.locationOverride.primary,
                        bt.params.findRawParam("env.ARM_TEST_LOCATION")?.value
                    )
                    assertEquals(
                        "Service '$serviceName' should have ARM_TEST_LOCATION_ALT overridden to ${testConfig.locationOverride.secondary}",
                        testConfig.locationOverride.secondary,
                        bt.params.findRawParam("env.ARM_TEST_LOCATION_ALT")?.value
                    )
                    assertEquals(
                        "Service '$serviceName' should have ARM_TEST_LOCATION_ALT2 overridden to ${testConfig.locationOverride.tertiary}",
                        testConfig.locationOverride.tertiary,
                        bt.params.findRawParam("env.ARM_TEST_LOCATION_ALT2")?.value
                    )
                    assertEquals(
                        "Service '$serviceName' should have ARM_PROVIDER_DYNAMIC_TEST overridden to ${testConfig.locationOverride.rotate}",
                        testConfig.locationOverride.rotate.toString(),
                        bt.params.findRawParam("env.ARM_PROVIDER_DYNAMIC_TEST")?.value
                    )
                }
            }
        }
    }

    @Test
    fun gitHubAndTeamCityTokensIsolatedToReporterBuild() {
        val project = AzureAD("public", TestConfiguration())
        val reporter = project.buildTypes.find { it.id.toString() == "AZUREAD_GITHUB_REPORTER_PUBLIC" }
        assertTrue("Expected AZUREAD_GITHUB_REPORTER_PUBLIC build config to exist", reporter != null)
        assertTrue("Reporter must not attach VCS roots", reporter!!.vcs.entries.isEmpty())
        assertTrue("Reporter must have env.GIT_PAT", reporter.params.findRawParam("env.GIT_PAT") != null)
        assertTrue("Reporter must have env.TEAMCITY_TOKEN", reporter.params.findRawParam("env.TEAMCITY_TOKEN") != null)
        assertTrue(
            "Reporter must have finishBuildTriggers for PR and service builds",
            reporter.triggers.items.any { it.type == "buildDependencyTrigger" }
        )

        project.buildTypes.forEach { bt ->
            if (bt.id.toString().contains("GITHUB_REPORTER")) {
                return@forEach
            }
            assertTrue(
                "Build '${bt.id}' must not expose env.GIT_PAT to untrusted PR code",
                bt.params.findRawParam("env.GIT_PAT") == null
            )
            assertTrue(
                "Build '${bt.id}' must not expose env.TEAMCITY_TOKEN to untrusted PR code",
                bt.params.findRawParam("env.TEAMCITY_TOKEN") == null
            )
            assertTrue(
                "Build '${bt.id}' must not run PostTestResultsToGitHubPullRequest directly",
                bt.steps.items.none { it.name == "Post Test Results to GitHub Pull Request" }
            )
        }
    }

    // TeamCity swaps a parameter written into a script for its value before the shell reads it, so anyone able to start a build could have
    // it run commands of their own and print the build's credentials. Nothing else stops a new script or step from doing that again.
    @Test
    fun scriptsShouldReadParametersFromTheEnvironment() {
        val project = AzureAD("public", TestConfiguration())
        val buildTypes = project.buildTypes + project.subProjects.flatMap { it.buildTypes }
        val pastedParameter = Regex("%[A-Za-z][A-Za-z0-9_.]*%")

        buildTypes.forEach { bt ->
            bt.steps.items.filterIsInstance<ScriptBuildStep>().forEach { step ->
                val found = pastedParameter.find(step.scriptContent ?: "")?.value

                assertTrue("Step '${step.name}' of build '${bt.id}' writes $found into its script, which should read it from the environment", found == null)
            }
        }
    }
}
