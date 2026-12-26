// 在根项目统一锁定 Android 与 Kotlin 插件版本，应用模块按需启用。
plugins {
    id("com.android.application") version "8.10.1" apply false
    id("org.jetbrains.kotlin.android") version "2.1.21" apply false
}
