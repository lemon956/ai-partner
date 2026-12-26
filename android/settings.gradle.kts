pluginManagement { repositories { google(); mavenCentral(); gradlePluginPortal() } }
dependencyResolutionManagement {
    repositoriesMode.set(RepositoriesMode.FAIL_ON_PROJECT_REPOS)
    repositories {
        google()
        // 可选镜像只参与 Robolectric 测试依赖解析，日常构建仍走公共仓库。
        providers.gradleProperty("partnerTestMavenMirror").orNull?.let { mirror ->
            maven(mirror) { content { includeGroup("org.robolectric") } }
        }
        mavenCentral()
    }
}
rootProject.name = "PartnerAndroid"
include(":app")
