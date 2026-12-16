# 栖伴 · 原生鸿蒙

使用 DevEco Studio 打开本目录。包名 `io.partner.companion`，手机和平板 ARM64，最低 HarmonyOS 5.0.2 / API 14。

使用源码时，在仓库根目录执行以下命令准备模型。独立压缩包含已校验的模型。

**Bash / Zsh · Fish**

```sh
python3 scripts/prepare-voiceprint.py --harmony
```

[构建、签名、后端更新与真机清单](../docs/harmony-client.md)

配置签名时请保留本机生成的凭据，不要将个人签名配置发布到开源仓库。
