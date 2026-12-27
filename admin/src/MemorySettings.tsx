import { BookOpen, Sparkles } from 'lucide-react';
import type { Settings } from './api';

type Policy = Settings['memory'];
type SwitchKey = 'enabled' | 'summary_enabled' | 'enhanced_vectors' | 'query_rewrite';
type Option = { key: SwitchKey; title: string; description: string; cost?: string };

const defaults: Option[] = [
  { key: 'enabled', title: '自动整理长期记忆', description: '每 5 轮整理一次。明确要求记住、更正或遗忘时立即处理。' },
  { key: 'summary_enabled', title: '保留长对话摘要', description: '用摘要接续较早的话题，保留目标、限制和未完成的事项。' },
];

const enhancements: Option[] = [
  { key: 'enhanced_vectors', title: '增强语义向量', description: '整理记忆时，AI 按需补充情境、偏好或关系线索。复用「功能模型 → 记忆向量化」的模型。', cost: '每条符合条件的记忆最多多算 1 个向量' },
  { key: 'query_rewrite', title: '语义深度理解', description: 'AI 结合前文理解追问，指代不清时先询问。涉及多个事件时分别查找。', cost: '复杂问题额外调用 1 次记忆模型，最多再算 1 个向量。多事件合计最多 4 个查询向量' },
];

export default function MemorySettings({ value, onChange }: { value: Policy; onChange: (value: Policy) => void }) {
  // 只更新用户操作的开关，保留配置文件中设置的预算、阈值和衰减参数。
  const option = ({ key, title, description, cost }: Option) => (
    <label className="admin-checkbox" key={key}>
      <input type="checkbox" checked={!!value[key]} onChange={event => onChange({ ...value, [key]: event.target.checked })} />
      <span><strong>{title}</strong><small>{description}</small></span>
      {cost && <span className="memory-cost">{cost}</span>}
    </label>
  );

  return <>
    <div className="admin-section-heading"><BookOpen size={21} /><div>
      <h2>记忆策略</h2>
      <p>关键词、别称、场景和向量的匹配结果统一去重、排序。可在「功能模型」配置向量和重排模型。</p>
    </div></div>
    <div className="memory-options">{defaults.map(option)}</div>
    <div className="admin-section-heading"><Sparkles size={20} /><div>
      <h3>语义增强</h3>
      <p>新安装默认开启，按需调用模型，可能产生额外费用。升级保留原有开关。</p>
    </div></div>
    <div className="memory-options">{enhancements.map(option)}</div>
    <p className="admin-footnote">可以在聊天客户端的「记忆」页查看、修正或忘记具体内容。</p>
  </>;
}
