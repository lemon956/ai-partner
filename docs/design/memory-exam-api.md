# 记忆实验室接口

[题库与评分](../memory-lab.md) · [运行评测](../memory-settings.md#用虚构对话测试)

## 接口与运行条件

批量接口位于 `/api/admin/memory-lab/exams`，需要管理权限。

1. 向 `POST /api/admin/memory-lab/exams/estimate` 提交 `{"suite":"all","mode":"full","sample":30}`。题量为 `0` 时运行全部。
2. 确认费用后向 `POST /api/admin/memory-lab/exams` 提交相同参数及预估返回的 `quote`、`confirm: true`、`limit`（1 至 30000 次）和可选 `budget`。修改题量、模型或报价后需重新预估。
3. 用 `GET /api/admin/memory-lab/exams` 获取目录和历史，追加 `?progress=1` 查询进度。用 `GET /api/admin/memory-lab/exams/{id}` 读取报告，`DELETE` 同一路径可停止运行中的任务。

单场景使用 `POST /api/admin/memory-lab/benchmark`，须指定题库和场景。自定义实验使用 `POST /api/admin/memory-lab/run`。两者均需 `mode: "full"` 和 `confirm: true`。未指定模式或使用已移除的模式会返回 HTTP 422。

每个后端实例同时执行一个实验。批量评测最长 6 小时，单场景和自定义实验最长 4 分钟。数据库需要 PostgreSQL、pgvector、TEMP 权限及固定会话连接。重启服务会中断正在执行的任务，已保存的历史报告仍可查阅。
