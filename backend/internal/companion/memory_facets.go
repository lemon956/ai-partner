package companion

import (
	"context"
	"strings"
)

// Store typed search terms in the existing private hint index. Only phrases
// grounded in the canonical memory can contribute to an auxiliary vector.
// 整理索引词供不同检索视角使用，避免重复词项占用有限的候选空间。
func (h MemoryHints) indexTerms(text string) []string {
	var result []string
	for _, field := range []struct {
		name   string
		values []string
	}{
		{"entity", h.Entities}, {"condition", h.Conditions}, {"constraint", h.Constraints},
		{"related", []string{h.RelatedEvent}}, {"trigger", []string{h.Trigger}}, {"support", []string{h.Support}},
		{"avoid", []string{h.Avoid}}, {"helpful", []string{h.Helpful}}, {"initiative", []string{h.Initiative}},
	} {
		for _, v := range cleanCues(field.values, 3) {
			if strings.Contains(text, v) {
				result = append(result, field.name+":"+v)
			}
		}
	}
	return result
}

const eligibleFacet = `m.status='active' AND m.use_policy='normal' AND NOT m.sensitive AND m.scope<>'private' AND m.confidence>=0.80 AND m.kind IN ('preference','agreement','event','episode')`
const facetKind = `CASE WHEN m.kind IN ('event','episode') THEN 'event_vector'
 WHEN EXISTS(SELECT FROM unnest(h.scenes) x WHERE x ~ '^(support|trigger|avoid|helpful|initiative):')
 OR m.content ~ '(倾诉|压力|倾听|安慰|陪我|听我|放松|陪伴|心情|难受|焦虑|情绪)' THEN 'support_vector'
 ELSE 'constraint_vector' END`

// At most one specialized vector per eligible memory, separate from the
// primary and scene vectors. All share the same deletion and revision guards.
// 将派生内容的生成放入队列，和事实正文写入解耦。
func (s *Store) queueFacets(ctx context.Context, p Profile) error {
	_, err := s.db.ExecContext(ctx, `WITH eligible AS (
 SELECT m.id,m.version,m.updated_at,`+facetKind+` AS facet
 FROM memories m JOIN memory_hints h ON h.memory_id=m.id JOIN memory_embeddings base ON base.memory_id=m.id
 AND base.model=$1 AND base.version=$2 AND base.memory_revision=m.version WHERE `+eligibleFacet+`
 ) INSERT INTO jobs(id,kind,memory_id,epoch,priority,job_key,payload,available_at,created_at)
 SELECT md5(random()::text||clock_timestamp()::text||m.id),'embedding',m.id,(SELECT epoch FROM memory_clock WHERE id=1),-12,
 'facet:'||m.id||':'||$1||':'||m.version::text,jsonb_build_object('namespace',$1::text,'revision',m.version,'facet',m.facet),now(),now()
 FROM eligible m WHERE NOT EXISTS(SELECT FROM memory_embeddings e WHERE e.memory_id=m.id AND e.model=$1||':'||m.facet AND e.version=$2 AND e.memory_revision=m.version)
 AND NOT EXISTS(SELECT FROM jobs j WHERE j.job_key='facet:'||m.id||':'||$1||':'||m.version::text)
 ORDER BY m.updated_at DESC LIMIT 20 ON CONFLICT DO NOTHING`, embeddingNamespace(p), p.EmbeddingVersion)
	return err
}

func facetText(facet, content string, terms []string) string {
	label := map[string]string{"event_vector": "相关事件与经历", "constraint_vector": "适用条件与偏好限制", "support_vector": "遇到相关情境时的陪伴方式"}[facet]
	parts := []string{label + "：" + content}
	for _, x := range terms {
		k, v, _ := strings.Cut(x, ":")
		name := map[string]string{"entity": "对象", "condition": "条件", "constraint": "约束", "related": "事件", "trigger": "情境", "support": "希望", "avoid": "避免", "helpful": "有效", "initiative": "主动限制"}[k]
		if name != "" && strings.Contains(strings.ToLower(content), v) {
			parts = append(parts, name+"："+v)
		}
	}
	return strings.Join(parts, "。")
}
