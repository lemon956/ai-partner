# 管理端抽屉交互测试页面

在项目根目录启动测试服务，用浏览器打开终端输出的地址。页面直接使用实际管理端组件，接口由本机合成服务提供，不读取 `.env`、数据库、真实密钥或云模型。

**Bash / Zsh · Fish**

```sh
npm --prefix admin run test:drawers:serve
```

测试状态和接口写入记录位于 `.build/drawer-browser-state.json`。默认每次启动恢复初始合成数据；需要继续上次状态时执行 `npm --prefix admin run test:drawers:serve -- --resume`。按 Ctrl+C 停止。

可验证服务/预设、模型、协议、人物生平和批量选择的关闭与保存流程。把已有模型名称改成 `TEST-保存失败` 后点击保存，会模拟HTTP 422，用于检查失败后保留编辑内容及再次保存。

逐条步骤和本轮执行结果见 [抽屉专项报告](../../../docs/testing/admin-drawers-20261211.md)。该页面用于UI验收，不能替代真实后端的数据一致性或云服务测试。
