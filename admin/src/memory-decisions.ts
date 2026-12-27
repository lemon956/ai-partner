// 链路追踪与实验共用相同的处理原因。只显示批内编号，不展示真实原话、消息主键或模型原始输出。
export type FactTrace = {
  id: string; index: number; excerpt?: string; turn?: number; attempt_turn?: number;
  status: string; attempts: number; retry?: boolean;
};

const results: Record<string, string> = {
  applied: '已写入', duplicate: '已有相同记录', temporary: '仅本次使用', ignore: '无需长期保留',
  retry_failed: '补充处理请求失败', missing: '未返回处理决定', conflict: '编号、目标或事实键重复', invalid: '字段或引用无效',
  deferred: '把握不足，等下一批', expired: '仍不明确，已停止整理', protected: '受隐私或关联限制',
  unauthorized: '缺少操作授权', no_target: '找不到允许修改的目标', stale: '已有更新版本',
  source_unavailable: '来源已不可用', write_failed: '写入失败，已单独回滚', skipped: '未写入',
};

export function decisionText(items?: FactTrace[], turn?: number) {
  return (items || []).filter(item => turn === undefined || item.turn === turn).map(item => {
    const suffix = item.retry ? (item.attempt_turn ? '第 ' + item.attempt_turn + ' 轮重试' : '跨批重试')
      : item.attempts > 1 ? '补充处理' : '';
    const label = item.excerpt ? item.id + '「' + item.excerpt + '」' : item.id;
    return label + ' ' + (results[item.status] || '未知结果') + (suffix ? '（' + suffix + '）' : '');
  }).join(' · ');
}
