import java.util.Properties

plugins { id("com.android.application"); id("org.jetbrains.kotlin.android") }
// 区分使用本机发布密钥与仅构建未签名包的流程，后者可交给独立的发布步骤处理签名。
val signingFile = rootProject.file("../.signing/signing.properties")
val unsignedRelease = providers.gradleProperty("partnerUnsignedRelease").orNull == "true"
val useLocalKey = !unsignedRelease && signingFile.exists()
val signingValues = Properties().apply { if (useLocalKey) signingFile.inputStream().use { load(it) } }
android {
    namespace = "io.partner.companion"
    compileSdk = 35
    defaultConfig { applicationId = "io.partner.companion"; minSdk = 34; targetSdk = 35; versionCode = 900; versionName = "0.8.10"; testInstrumentationRunner = "android.test.InstrumentationTestRunner" }
    signingConfigs {
        if (useLocalKey) create("localRelease") {
            storeFile = signingFile.parentFile.resolve(signingValues.getProperty("storeFile"))
            storeType = "PKCS12"
            storePassword = signingValues.getProperty("storePassword")
            keyAlias = signingValues.getProperty("keyAlias")
            keyPassword = signingValues.getProperty("keyPassword")
        }
    }
    buildTypes {
        release { isMinifyEnabled = false; signingConfig = signingConfigs.findByName("localRelease") }
        debug { applicationIdSuffix = ".debug"; versionNameSuffix = "-debug" }
    }
    compileOptions { sourceCompatibility = JavaVersion.VERSION_17; targetCompatibility = JavaVersion.VERSION_17 }
    kotlinOptions { jvmTarget = "17" }
    sourceSets.getByName("main").assets.srcDir(rootProject.file("../.build/call-assets"))
    sourceSets.getByName("main").assets.srcDir(rootProject.file("../.build/native-model-assets"))
    packaging { jniLibs { useLegacyPackaging = true; excludes += setOf("**/libsherpa-onnx-c-api.so", "**/libsherpa-onnx-cxx-api.so") } }
    buildFeatures { buildConfig = true }
    testOptions {
        unitTests.isIncludeAndroidResources = true
        unitTests.all {
            it.maxHeapSize = "2g"
            it.systemProperty("partner.ui.output",rootProject.file("../.build/android-native/ui-previews").absolutePath)
            it.systemProperty("maven.repo.local",rootProject.file("../.build/robolectric-cache").absolutePath)
            it.systemProperty("robolectric.dependency.repo.url",System.getProperty("robolectric.dependency.repo.url","https://repo.maven.apache.org/maven2"))
            it.jvmArgs(
                "--add-opens=java.base/java.lang=ALL-UNNAMED",
                "--add-opens=java.base/java.util=ALL-UNNAMED",
                "--add-opens=java.base/java.io=ALL-UNNAMED",
                "--add-opens=java.base/java.net=ALL-UNNAMED",
                "--add-opens=java.base/java.security=ALL-UNNAMED",
                "--add-opens=java.base/java.text=ALL-UNNAMED",
                "--add-opens=java.base/jdk.internal.access=ALL-UNNAMED",
                "--add-opens=java.desktop/java.awt.font=ALL-UNNAMED",
                "--add-opens=jdk.compiler/com.sun.tools.javac.api=ALL-UNNAMED"
            )
        }
    }
    lint { abortOnError = true }
}
tasks.matching { it.name == "assembleRelease" || it.name == "bundleRelease" }.configureEach {
    doFirst { check(unsignedRelease || useLocalKey) { "缺少签名文件，请先运行 python3 scripts/generate-android-signing.py" } }
}
dependencies {
    implementation(files(rootProject.file("../.build/native-deps/sherpa-onnx-2.0.4.aar")))
    implementation("com.squareup.okhttp3:okhttp:4.12.0")
    testImplementation("junit:junit:4.13.2")
    testImplementation("com.squareup.okhttp3:mockwebserver:4.12.0")
    testImplementation("org.robolectric:robolectric:4.18")
}

// 编译移动端共用的形象渲染资源，避免在设备运行时从外部网站获取渲染脚本。
val prepareCallAvatar by tasks.registering(Exec::class) {
    val repo = rootProject.file("..")
    workingDir(repo)
    commandLine("node", "scripts/prepare-call-avatar.mjs")
    inputs.file(repo.resolve("scripts/prepare-call-avatar.mjs"))
    inputs.file(repo.resolve("frontend/package-lock.json"))
    inputs.dir(repo.resolve("frontend/src/avatar"))
    outputs.dir(repo.resolve(".build/call-assets/portrait"))
}
tasks.named("preBuild").configure {
    dependsOn(prepareCallAvatar)
    doFirst {
        check(rootProject.file("../.build/native-deps/sherpa-onnx-2.0.4.aar").isFile && rootProject.file("../.build/native-model-assets/speaker/campplus.onnx").isFile) {
            "请先运行 python3 scripts/prepare-voiceprint.py"
        }
    }
}
