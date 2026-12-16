# Android 消息录音格式修复（0.2.2）

日期：2026-12-04。对应手机在聊天页点击麦克风、结束录音后出现“火山极速识别支持WAV、MP3、OGG”的错误。

## 原因与修复

原生客户端的消息麦克风使用MediaRecorder，生成MPEG-4容器内的AAC音频（M4A），上传MIME为`audio/mp4`。后端统一转写入口接受M4A，但当前火山极速识别适配器只接受WAV／MP3／OGG，因此在供应商适配阶段拒绝。连续通话已有PCM/WAV链路，未覆盖这条单条消息录音路径。

0.2.2改为使用已有AudioRecord采集16kHz、单声道、16位PCM，并以完整RIFF/WAVE头和实际PCM数据上传为`recording.wav`、`audio/wav`。音频源与消息录音缓冲分离，最大120秒／3,840,000字节PCM；少于250ms提示重录；取消、切换页面和进入后台会释放采集并丢弃未提交音频。停止时关闭采集并移除计时器，过期回调不能重复上传。音频焦点丢失提示改为同时适用于录音与通话的麦克风提示。

转写结果继续追加到可编辑草稿，由用户发送；导入已有文件仍保留所选STT供应商的格式限制。本次不修改Go后台、不切换模型、不涉及服务器重新部署。

实现文件：`NativeMedia.kt`、`audio/MessageAudioSource.kt`；公共PCM封装沿用`SegmentedVoice.wav`；回归测试为`MessageRecordingTest.kt`。

## 验证

一键发布构建`assembleRelease testDebugUnitTest lintRelease`通过，共15项测试（原有10项、新增5项），0失败、0跳过。Lint为0错误、8警告。APK v2签名与16KB ZIP对齐校验通过，包名`io.partner.companion`、版本`0.2.2／202`、minSdk34、targetSdk35，沿用原签名，可覆盖升级。

新增回归测试使用合成PCM、可替换的音频源与本地MockWebServer，检查实际POST `/api/voice/transcriptions` 的multipart文件名、MIME、RIFF/WAVE标记、PCM编码、采样率、位深、单声道、数据长度和逐字节负载，覆盖：

1. 结束消息录音只上传一次，保留原草稿并追加转写，不自动提交聊天消息。
2. 取消后丢弃排队回调，计时到期也不上传。
3. 过短或无效PCM被释放，不调用识别。
4. 120秒计时到期停止采集并转写已有音频。
5. 大块音频不能突破缓冲上限，尾部与旧回调不能二次提交。

测试没有开启真实麦克风、调用收费识别服务或读取正式聊天数据；实际设备采样和云端识别结果仍需要手机复测。详情见[构建统计](evidence/android-recording-format-20261204/build-summary.json)及同目录测试XML。

APK SHA256：`ac5142e1c38645e6615dfbc08ed2d3da307731450f06c35ecd5b4d057ad98575`。

证书SHA256：`97c5880f3fcf416addf0e7355cb6dce6afeee9e7546bac69f54f5d97692526ce`。
