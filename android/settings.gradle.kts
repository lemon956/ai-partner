pluginManagement { repositories { google(); mavenCentral(); gradlePluginPortal() } }
dependencyResolutionManagement {
    repositoriesMode.set(RepositoriesMode.FAIL_ON_PROJECT_REPOS)
    repositories {
        google()
        providers.gradleProperty("partnerTestMavenMirror").orNull?.let { mirror ->
            maven(mirror) { content { includeGroup("org.robolectric") } }
        }
        mavenCentral()
    }
}
rootProject.name = "PartnerAndroid"
include(":app")
