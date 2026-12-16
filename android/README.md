# 栖伴原生 Android 客户端

这是独立的Kotlin / Android SDK工程。界面使用Android原生View，网络使用OkHttp，语音使用AudioRecord / AudioTrack，日历使用Calendar Provider。没有WebView、UTS、DCloud运行时或AppID依赖。PC Web、独立服务管理后台及Go后端继续使用现有工程。

最低Android 14 / API34；编译和目标API35，JDK17或21，Gradle Wrapper固定8.11.1。用Android Studio打开本目录，SDK Manager安装Android SDK Platform35和Build Tools35.0.0，即可开发。

从仓库根目录运行（fish可直接调用）：

```fish
python3 scripts/generate-android-signing.py
./android/gradlew -p android assembleRelease testDebugUnitTest lintRelease
# 或使用包含产物归档的一条命令：
bash scripts/build-native-android.sh
```

SDK目录可通过`ANDROID_HOME`或本目录不入库的`local.properties`指定。签名由`.signing/signing.properties`加载，缺少签名时release打包失败；脚本生成随机密码和RSA3072私钥，不替换已有签名、不输出密码。请备份仓库外的安全副本，后续升级沿用同一签名。`.signing`不会进入Git、Docker或公开源码包。

APK：`app/build/outputs/apk/release/app-release.apk`；归档脚本另复制到`.build/android-native/partner-release.apk`。原生工程源码压缩包不含SDK、Gradle缓存、设备凭据或发布密钥。

完整连接、功能、权限、构建与验收范围见[Android文档](../docs/android-client.md)。
