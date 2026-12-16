/*
 * Copyright IBM Corp. 2014, 2025
 * SPDX-License-Identifier: MPL-2.0
 */

import jetbrains.buildServer.configs.kotlin.AbsoluteId
import jetbrains.buildServer.configs.kotlin.BuildType
import jetbrains.buildServer.configs.kotlin.Project
import jetbrains.buildServer.configs.kotlin.BuildTypeSettings
import jetbrains.buildServer.configs.kotlin.FailureAction

const val providerName = "azuread"
var enableTestTriggersGlobally = false

fun AzureAD(environment: String, configuration : ClientConfiguration) : Project {
    return Project{
        // this flag enables/disables all triggers, allowing a migration between CI servers
        enableTestTriggersGlobally = configuration.enableTestTriggersGlobally

        var pullRequestBuildConfig = pullRequestBuildConfiguration(environment, configuration)
        buildType(pullRequestBuildConfig)

        var cacheBuildConfig = buildConfigurationForCache(environment, configuration)
        buildType(cacheBuildConfig)

        var buildConfigs = buildConfigurationsForServices(services, providerName, environment, configuration)
        buildConfigs.forEach { buildConfiguration ->
            buildType(buildConfiguration)
        }

        var buildChain = AcceptanceTestsBuildChain(providerName, environment, configuration, buildConfigs)
        buildType(buildChain)

        var githubReporter = githubReporterBuildConfiguration(providerName, environment, configuration, listOf(pullRequestBuildConfig) + buildConfigs)
        buildType(githubReporter)
    }
}

fun buildConfigurationsForServices(services: Map<String, String>, providerName : String, environment: String, config : ClientConfiguration): List<BuildType> {
    var list = ArrayList<BuildType>()
    var locationsForEnv = locations[environment]!!

    services.forEach { (serviceName, displayName) ->
        var defaultTestConfig = testConfiguration()
        var testConfig = serviceTestConfigurationOverrides.getOrDefault(serviceName, defaultTestConfig)
        var locationsToUse = if (testConfig.locationOverride.primary != "") testConfig.locationOverride else locationsForEnv
        var runNightly = runNightly.getOrDefault(environment, false)

        var service = serviceDetails(serviceName, displayName, environment, config.vcsRootId)
        var buildConfig = service.buildConfiguration(providerName, runNightly, testConfig.parallelism, testConfig.maxConcurrentBuilds, testConfig.maxConcurrentBuildsPerBranch, testConfig.daysOfWeek, testConfig.daysOfMonth, testConfig.timeout, testConfig.disableTriggers)

        buildConfig.params.ConfigureAzureSpecificTestParameters(environment, config, locationsToUse)

        list.add(buildConfig)
    }

    return list
}

fun pullRequestBuildConfiguration(environment: String, config: ClientConfiguration) : BuildType {
    var locationsForEnv = locations.get(environment)!!
    var pullRequest = pullRequest("! Run Pull Request", environment, config.vcsRootId)
    var buildConfiguration = pullRequest.buildConfiguration(providerName)
    buildConfiguration.params.ConfigureAzureSpecificTestParameters(environment, config, locationsForEnv)
    return buildConfiguration
}

fun buildConfigurationForCache(environment: String, config: ClientConfiguration) : BuildType {
    return buildCacheConfiguration(environment, config.vcsRootId).buildConfiguration(providerName)
}

class testConfiguration(parallelism: Int = defaultParallelism, maxConcurrentBuilds: Int = defaultMaxConcurrentBuilds, maxConcurrentBuildsPerBranch: Int = defaultMaxConcurrentBuildsPerBranch, daysOfWeek: String = defaultDaysOfWeek, daysOfMonth: String = defaultDaysOfMonth, timeout: Int = defaultTimeout, locationOverride: LocationConfiguration = LocationConfiguration("","","", false), disableTriggers: Boolean = false) {
    var parallelism = parallelism
    var maxConcurrentBuilds = maxConcurrentBuilds
    var maxConcurrentBuildsPerBranch = maxConcurrentBuildsPerBranch
    var daysOfWeek = daysOfWeek
    var daysOfMonth = daysOfMonth
    var timeout = timeout
    var locationOverride = locationOverride
    var disableTriggers = disableTriggers
}

fun AcceptanceTestsBuildChain(providerName: String, environment: String, config: ClientConfiguration, buildConfigs: List<BuildType>): BuildType {
    return BuildType {
        id("%s_BUILDCHAIN_%s".format(providerName.uppercase(), environment.uppercase()))
        name = "Acceptance Tests - All Services Build Chain"

        type = BuildTypeSettings.Type.COMPOSITE

        vcs {
            root(rootId = AbsoluteId(config.vcsRootId))
            cleanCheckout = true
        }

        // Trigger all builds nightly via this composite build
        var runNightlyEnv = runNightly.getOrDefault(environment, false)
        triggers {
            RunNightly(runNightlyEnv, defaultStartHour, defaultDaysOfWeek, defaultDaysOfMonth, false)
        }

        // Snapshot depend on all service configurations
        dependencies {
            buildConfigs.forEach { buildConfig ->
                snapshot(buildConfig) {
                    onDependencyFailure = FailureAction.IGNORE
                    onDependencyCancel = FailureAction.IGNORE
                }
            }
        }

        params {
            // This parameter is passed down to all dependencies in the chain.
            // If a service test is triggered directly (e.g. via GitHub Chat-Ops),
            // it will not receive this parameter and can bypass schedule constraints.
            // specifically any daysOfWeek overrides.
            text("reverse.dep.*.env.IS_NIGHTLY_RUN", "true")
        }
    }
}
