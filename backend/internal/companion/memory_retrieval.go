package companion

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

// 向量命名空间描述生成向量所用的模型配置。即使维度相同，不同模型的坐标也未必可比较。
func embeddingNamespace(p Profile) string {
	if p.resolvedOperation == nil {
		if resolved, err := p.forOperation("embedding"); err == nil {
			p = resolved
		}
	}
	identity := p.ID + "\x00" + p.BaseURL + "\x00" + p.Model + "\x00" + p.EmbeddingVersion
	routing, _ := json.Marshal(struct {
		Connection     string
		Headers, Query map[string]string
	}{p.EndpointID, p.connectionHeaders, p.connectionQuery})
	identity += "\x00routing:" + string(routing)
	definition := p.definition()
	dialect, _ := json.Marshal(struct {
		Driver string
		Paths  map[string]string
		Wire   WireCompatibility
	}{definition.Driver, definition.Paths, definition.Wire})
	identity += "\x00dialect:" + string(dialect)
	operation := legacyOperation(p, "embedding")
	if p.resolvedOperation != nil {
		operation = *p.resolvedOperation
	}
	identity += fmt.Sprintf("\x00protocol:%s@%d", operation.Protocol, operation.Version)
	if p.EmbeddingDimensions > 0 {
		identity += fmt.Sprint("\x00dimensions:", p.EmbeddingDimensions)
	}
	sum := sha256.Sum256([]byte(identity))
	return hex.EncodeToString(sum[:])
}

func (w *MemoryWorker) media() *CompatibleProvider {
	if w.embeddingProvider != nil {
		return w.embeddingProvider
	}
	if p, ok := w.Provider.(*CompatibleProvider); ok {
		return p
	}
	p := NewCompatibleProvider()
	if w.Manager != nil {
		p.ResolveSecret = w.Manager.ResolveSecret
	}
	return p
}

func (s *Store) QueueEmbeddingJobs(ctx context.Context, p Profile) error {
	return s.queueEmbeddingJobs(ctx, p, MemoryPolicy{})
}

// 扫描缺失向量的记录并按任务键排队，后台分批补齐，避免在一次聊天请求中重建整个索引。
func (s *Store) queueEmbeddingJobs(ctx context.Context, p Profile, policy MemoryPolicy) error {
	if p.ID == "" || p.BaseURL == "" || p.missingModelIdentifier() {
		return nil
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO jobs(id,kind,memory_id,epoch,priority,job_key,payload,available_at,created_at)
 SELECT md5(random()::text||clock_timestamp()::text||m.id),'embedding',m.id,(SELECT epoch FROM memory_clock WHERE id=1),-10,
 'embedding:'||m.id||':'||$1||':'||m.version::text,jsonb_build_object('namespace',$1::text,'revision',m.version),now(),now()
 FROM memories m WHERE m.status='active' AND NOT EXISTS(SELECT 1 FROM memory_embeddings e WHERE e.memory_id=m.id AND e.model=$1 AND e.version=$2 AND e.memory_revision=m.version)
 AND NOT EXISTS (SELECT 1 FROM jobs j WHERE j.job_key='embedding:'||m.id||':'||$1||':'||m.version::text)
 ORDER BY m.updated_at DESC LIMIT 20 ON CONFLICT DO NOTHING`, embeddingNamespace(p), p.EmbeddingVersion)
	if err == nil && policy.SemanticFacets && policy.strategy() != "classic" {
		err = s.queueFacets(ctx, p)
	}
	if err != nil || !policy.ExtraVectors || policy.strategy() == "classic" {
		return err
	}
	// 主向量与上下文向量独立排队，后者生成失败时仍可使用已有主向量。
	// Separate jobs ensure failed context encoding cannot invalidate a good
	// primary vector. Job keys also exclude failed rows before applying LIMIT.
	_, err = s.db.ExecContext(ctx, `INSERT INTO jobs(id,kind,memory_id,epoch,priority,job_key,payload,available_at,created_at)
 SELECT md5(random()::text||clock_timestamp()::text||m.id),'embedding',m.id,(SELECT epoch FROM memory_clock WHERE id=1),-11,
 'context-vector:'||m.id||':'||$1||':'||m.version::text,jsonb_build_object('namespace',$1::text,'revision',m.version,'context',true),now(),now()
 FROM memory_embeddings e JOIN memories m ON m.id=e.memory_id JOIN memory_hints h ON h.memory_id=m.id
 WHERE e.model=$1 AND e.version=$2 AND e.memory_revision=m.version AND e.context_vector IS NULL AND `+eligibleExtraVector+`
 AND NOT EXISTS (SELECT 1 FROM jobs j WHERE j.job_key='context-vector:'||m.id||':'||$1||':'||m.version::text)
 ORDER BY m.importance DESC,m.updated_at DESC LIMIT 20 ON CONFLICT DO NOTHING`, embeddingNamespace(p), p.EmbeddingVersion)
	return err
}

const eligibleExtraVector = `m.status='active' AND m.use_policy='normal' AND NOT m.sensitive AND m.scope<>'private'
 AND h.vector_text<>'' AND m.confidence>=0.8 AND (m.kind IN ('preference','agreement') OR (m.kind IN ('event','episode') AND m.importance>=0.7))`

// 进入数据库前检查向量数据，避免异常值或维度问题传播到相似度计算。
func vectorJSON(vector []float32) (string, error) {
	if len(vector) == 0 || len(vector) > 16000 {
		return "", errors.New("向量维度无效")
	}
	nonzero := false
	for _, v := range vector {
		if !finite(float64(v)) {
			return "", errors.New("向量含非有限数")
		}
		nonzero = nonzero || v != 0
	}
	if !nonzero {
		return "", errors.New("向量不能全部为零")
	}
	raw, err := json.Marshal(vector)
	return string(raw), err
}

// 实验室使用隔离的搜索路径，只对向量扩展类型和操作符补充所属模式名。
// The lab has a private search_path. Qualify only pgvector's type and operator.
func (s *Store) vectorSQL(query string) string {
	if s.vectorSchema == "" {
		return query
	}
	return strings.NewReplacer("::vector", "::"+s.vectorSchema+".vector", " <=> ", " OPERATOR("+s.vectorSchema+".<=>) ").Replace(query)
}

// 在后台生成并保存向量。异步请求期间原始记忆可能被编辑，写回时需要核对任务对应的版本。
func (w *MemoryWorker) runEmbeddingJob(ctx context.Context, job Job, settings Settings) error {
	p := settings.Profile("embedding")
	var payload struct {
		Namespace string `json:"namespace"`
		Revision  int    `json:"revision"`
		Context   bool   `json:"context"`
		Facet     string `json:"facet"`
	}
	if err := json.Unmarshal(job.Payload, &payload); err != nil {
		return err
	}
	if p.ID == "" || embeddingNamespace(p) != payload.Namespace {
		return w.Store.CompleteJob(ctx, job.ID, "")
	}
	var content string
	var revision int
	lookup := "SELECT content,version FROM memories WHERE id=$1 AND status='active'"
	if payload.Context {
		if !settings.Memory.ExtraVectors || settings.Memory.strategy() == "classic" {
			_, err := w.Store.db.ExecContext(ctx, "DELETE FROM jobs WHERE id=$1 AND kind='embedding'", job.ID)
			return err
		}
		lookup = "SELECT h.vector_text,m.version FROM memories m JOIN memory_hints h ON h.memory_id=m.id WHERE m.id=$1 AND " + eligibleExtraVector
	}
	var err error
	if payload.Facet != "" {
		if !settings.Memory.SemanticFacets || settings.Memory.strategy() == "classic" {
			_, err := w.Store.db.ExecContext(ctx, "DELETE FROM jobs WHERE id=$1 AND kind='embedding'", job.ID)
			return err
		}
		var raw []byte
		err = w.Store.db.QueryRowContext(ctx, `SELECT m.content,m.version,to_json(h.scenes) FROM memories m JOIN memory_hints h ON m.id=h.memory_id WHERE m.id=$1 AND (`+facetKind+`)=$2 AND `+eligibleFacet, job.MemoryID, payload.Facet).Scan(&content, &revision, &raw)
		if err == nil {
			var terms []string
			if err = json.Unmarshal(raw, &terms); err != nil {
				return err
			}
			content = facetText(payload.Facet, content, terms)
			payload.Namespace += ":" + payload.Facet
		}
	} else {
		err = w.Store.db.QueryRowContext(ctx, lookup, job.MemoryID).Scan(&content, &revision)
	}
	if errors.Is(err, sql.ErrNoRows) || err == nil && revision != payload.Revision {
		return w.Store.CompleteJob(ctx, job.ID, "")
	}
	if err != nil {
		return err
	}
	var conversation string
	_ = w.Store.db.QueryRowContext(ctx, "SELECT COALESCE(u.conversation_id,'') FROM memories m LEFT JOIN messages u ON u.id=m.source_message_id WHERE m.id=$1", job.MemoryID).Scan(&conversation)
	media := w.media()
	if media.exam != nil {
		stage := "index"
		if payload.Context {
			stage = "context_vector"
		} else if payload.Facet != "" {
			stage = payload.Facet
		}
		ctx = examStage(ctx, stage)
	}
	batch, err := media.Embed(usageConversation(ctx, conversation), p, []string{content})
	encoded := ""
	if err == nil {
		encoded, err = vectorJSON(batch.Vectors[0])
	}
	if err != nil {
		return w.Store.CompleteJob(context.WithoutCancel(ctx), job.ID, "记忆向量化失败，请检查嵌入模型与输出维度。")
	}
	return w.Store.transaction(ctx, func(tx *sql.Tx) error {
		if payload.Context {
			_, err := tx.ExecContext(ctx, w.Store.vectorSQL(`UPDATE memory_embeddings e SET context_vector=$5::vector
      FROM memories m JOIN memory_hints h ON h.memory_id=m.id WHERE m.id=$1 AND e.memory_id=m.id
      AND e.model=$2 AND e.version=$3 AND e.memory_revision=$4 AND m.version=$4 AND h.vector_text=$6 AND `+eligibleExtraVector), job.MemoryID, payload.Namespace, p.EmbeddingVersion, revision, encoded, content)
			if err != nil {
				return err
			}
			return finishMemoryJob(ctx, tx, job.ID, 0, "context_embedded")
		}
		guard := ""
		if payload.Facet != "" {
			guard = " AND " + eligibleFacet
		}
		if _, err := tx.ExecContext(ctx, w.Store.vectorSQL(`INSERT INTO memory_embeddings(memory_id,model,version,dimensions,embedding,memory_revision)
   SELECT id,$2,$3,$4,$5::vector,version FROM memories m WHERE id=$1 AND version=$6 AND status='active'`+guard+`
   ON CONFLICT(memory_id,model,version) DO UPDATE SET dimensions=excluded.dimensions,embedding=excluded.embedding,memory_revision=excluded.memory_revision,context_vector=NULL`), job.MemoryID, payload.Namespace, p.EmbeddingVersion, batch.Dimensions, encoded, revision); err != nil {
			return err
		}
		return finishMemoryJob(ctx, tx, job.ID, 0, "embedded")
	})
}

// 时间只影响召回优先级，不改变事实置信度。检索命中也不算用户再次确认。
// Decay changes salience only. Reading a memory never updates evidence or confirmation time.
func memoryDecay(m Memory, policy MemoryPolicy, at time.Time, historical bool) float64 {
	if m.Pinned || historical {
		return 1
	}
	confirmed, err := time.Parse(time.RFC3339Nano, m.LastConfirmedAt)
	if err != nil {
		return 1
	}
	// 从最近一次确认开始计算间隔。稳定期越长，同样天数下衰减越慢，指数控制曲线陡缓。
	days := math.Max(0, at.Sub(confirmed).Hours()/24)
	stability := m.StabilityDays
	if stability <= 0 {
		stability = policy.EventStabilityDays
	}
	if stability <= 0 {
		stability = 90
	}
	beta := policy.DecayBeta
	if beta <= 0 {
		beta = .6
	}
	return math.Pow(1+days/stability, -beta)
}
func historicalQuery(q string) bool { return historicalQueryAt(q, time.Now()) }

// 先区分回顾历史、比较新旧与要求忽略旧信息的问法，决定是否允许历史状态参与召回。
func historicalQueryAt(q string, at time.Time) bool {
	// A prohibition such as “不要把以前的地址当作当前地址” is not a
	// request for historical candidates. Keep independent comparison clauses.
	for _, clause := range strings.FieldsFunc(strings.ToLower(q), func(r rune) bool {
		return strings.ContainsRune("，。！？；,.!?;\n", r)
	}) {
		excluded := false
		for _, term := range []string{"不要把", "别把", "不要看", "别看", "不要查", "不要回顾", "不要提", "不要用", "不用", "无需", "不必", "不是问", "不问", "排除", "忽略", "exclude", "ignore", "don't use", "do not use", "don't include", "do not include"} {
			excluded = excluded || strings.Contains(clause, term)
		}
		if excluded {
			continue
		}
		for _, term := range []string{"去年", "前年", "以前", "过去", "上次", "当时", "那次", "历史", "最初", "原来", "之前", "last year", "used to", "back then"} {
			if strings.Contains(clause, term) {
				return true
			}
		}
		for y := 1900; y < at.Year(); y++ {
			if strings.Contains(clause, fmt.Sprint(y)) {
				return true
			}
		}
	}
	return false
}

// 结合问题词项覆盖率与双方重合度，避免一个很短的片段因恰好命中就获得满分。
func lexicalRelevance(query, content string) float64 {
	q, m := searchTokens(query), searchTokens(content)
	if len(q) == 0 || len(m) == 0 {
		return 0
	}
	terms := map[string]bool{}
	for _, v := range m {
		terms[v] = true
	}
	n := 0
	for _, v := range q {
		if terms[v] {
			n++
		}
	}
	// A short fragment matching only part of the query must not score 1.
	// Retain some tolerance for conversational filler in long questions.
	coverage := float64(n) / float64(len(q))
	overlap := float64(n) / float64(min(len(q), len(m)))
	return math.Sqrt(coverage * overlap)
}

type recallCandidate struct {
	Memory    Memory
	Relevance float64
	Fusion    float64
	Method    string
	scores    map[string]float64
	reason    string
	reserve   bool
}

// RecallRanked 是多路召回入口。先限定时间和可见范围，再合并关键词、线索和向量候选，
// 最后重排、检查使用边界并按语义去重。
func (s *Store) RecallRanked(ctx context.Context, settings Settings, conversationID, query string, provider *CompatibleProvider) (recalled []Memory, retErr error) {
	ctx, recall := beginAgentSpan(ctx, "recall")
	info := spanFields{"strategy": settings.Memory.strategy()}
	defer func() { info["selected"] = len(recalled); recall.finish(retErr, info) }()
	started := time.Now()
	at := s.clockNow()
	historical := historicalQueryAt(query, at)
	status := "active"
	if historical {
		status = "all"
	}
	a, err := s.memoryAudience(ctx, conversationID)
	if err != nil {
		return nil, err
	}
	current, _, _ := strings.Cut(query, "\n当前会话话题：")
	lexCtx, lex := beginAgentSpan(ctx, "lexical")
	lexical, err := s.searchMemories(lexCtx, query, status, &at, a)
	lex.finish(err, spanFields{"hits": len(lexical)})
	if err != nil {
		return nil, err
	}
	candidates := map[string]*recallCandidate{}
	strategy := settings.Memory.strategy()
	classic := strategy == "classic"
	weights := routeWeights(current, strategy)
	trace := traceFor(ctx)
	if trace != nil {
		*trace = retrievalTrace{Strategy: strategy, Embedding: "not_configured", Rerank: "not_configured", Dropped: map[string]int{}, Lanes: map[string]int{}}
		if !classic {
			trace.Weights = weights
		}
		defer trace.finish(candidates, started)
	}
	type tie struct {
		lane  string
		score float64
	}
	ties := map[tie]int{}
	// 同一记忆可以从多条路径进入候选集。以记录标识归并，保留各路径的相关度和名次。
	add := func(m Memory, relevance float64, rank int, method string) {
		if !classic && (m.Kind == "preference" || m.Kind == "agreement") && !historical && incompatibleConditions(current, m.Content) ||
			restrictedMemory(m) && !directMemoryQuestion(current, m) || m.Status == "pending" || m.Status == "archived" && !historical {
			if trace != nil {
				trace.Dropped["boundary"]++
			}
			return
		}
		v := candidates[m.ID]
		if v == nil {
			v = &recallCandidate{Memory: m, scores: map[string]float64{}, reason: "threshold"}
			candidates[m.ID] = v
		}
		if _, ok := v.scores[method]; ok {
			return
		}
		if trace != nil {
			trace.Lanes[method]++
		}
		v.scores[method] = relevance
		switch method {
		case "keyword":
			v.Memory.keywordMatch = &relevance
		case "vector":
			v.Memory.vectorSimilarity = m.vectorSimilarity
		}
		v.Relevance = math.Max(v.Relevance, relevance)
		weight := 1.0
		if !classic {
			// 相同相关度共享名次，避免数据库返回顺序无意中压过置信度和稳定性。
			// Equal relevance shares a rank. SQL insertion order must not
			// overpower stability or confidence for otherwise equal hits.
			key := tie{method, relevance}
			if first := ties[key]; first > 0 {
				rank = first
			} else {
				ties[key] = rank
			}
			weight = weights[method]
		}
		// 按加权倒数排名融合，各来源的贡献与名次加上平滑常数后的倒数成正比。
		// 这样无需把关键词匹配度和向量相似度当成同一量纲直接相加。
		v.Fusion += weight / (60 + float64(rank))
		if v.Method != "" {
			v.Method += "+"
		}
		v.Method += method
	}
	for i, m := range lexical {
		add(m, lexicalRelevance(query, m.Content), i+1, "keyword")
	}
	// 省略主语的追问可借助近期话题补充线索，敏感信息的授权仍以用户原始表达为准。
	// May incorporate the active topic for elliptical follow-ups. Restricted
	// memories still require authorization from the unexpanded utterance.
	if !classic {
		if err := s.hintCandidates(ctx, query, a.bot, strategy, at, add); err != nil {
			return nil, err
		}
	}
	embed := settings.Profile("embedding")
	hasVectors := false
	if embed.BaseURL != "" && !embed.missingModelIdentifier() {
		if err := s.db.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM memory_embeddings WHERE model=$1 AND version=$2)", embeddingNamespace(embed), embed.EmbeddingVersion).Scan(&hasVectors); err != nil {
			return nil, err
		}
	}
	if trace != nil && embed.BaseURL != "" && !embed.missingModelIdentifier() {
		trace.Embedding = "no_index"
		if hasVectors {
			trace.Embedding = "unavailable"
		}
	}
	info["vector_index"] = hasVectors
	if provider != nil && hasVectors && embed.BaseURL != "" && !embed.missingModelIdentifier() {
		// 查询向量可在兼容的检索路径中复用，减少同一问题的重复编码。
		vecCtx, vec := beginAgentSpan(ctx, "vector")
		callCtx, cancel := context.WithTimeout(vecCtx, 4*time.Second)
		batch, e := provider.Embed(callCtx, embed, []string{query})
		cancel()
		if e == nil && len(batch.Vectors) == 0 {
			e = ProviderError("向量结果为空")
		}
		if e == nil {
			var encoded string
			encoded, e = vectorJSON(batch.Vectors[0])
			if e == nil {
				if trace != nil {
					trace.Embedding = "ok"
				}
				if err := s.vectorCandidates(vecCtx, embed, encoded, batch.Dimensions, historical, at, a.bot, "vector", add); err != nil {
					vec.finish(err, nil)
					return nil, err
				}
				if !classic && settings.Memory.SemanticFacets {
					for _, lane := range []string{"constraint_vector", "support_vector", "event_vector"} {
						if err := s.vectorCandidates(vecCtx, embed, encoded, batch.Dimensions, historical, at, a.bot, lane, add); err != nil {
							vec.finish(err, nil)
							return nil, err
						}
					}
				}
				if !classic && settings.Memory.ExtraVectors {
					if err := s.vectorCandidates(vecCtx, embed, encoded, batch.Dimensions, historical, at, a.bot, "context_vector", add); err != nil {
						vec.finish(err, nil)
						return nil, err
					}
				}
			}
		}
		vec.finish(e, spanFields{"dimensions": batch.Dimensions})
	}
	if strategy == "adaptive" {
		for _, part := range questionParts(current) {
			matches, err := s.searchMemories(ctx, part, status, &at, a)
			if err != nil {
				return nil, err
			}
			for i, m := range matches {
				if !restrictedMemory(m) {
					add(m, lexicalRelevance(part, m.Content), i+1, "clause")
				}
			}
		}
		if err := s.expandQuery(ctx, settings, provider, current, a, at, candidates, hasVectors, add); err != nil {
			return nil, err
		}
	}
	rerank := settings.Profile("rerank")
	canRank := provider != nil && rerank.BaseURL != "" && !rerank.missingModelIdentifier()
	if trace != nil && canRank {
		trace.Rerank = "too_few"
	}
	list := make([]*recallCandidate, 0, len(candidates))
	for _, v := range candidates {
		v.Relevance = math.Min(1, v.Relevance)
		if v.Relevance >= settings.Memory.RecallThreshold || (!classic && canRank && !restrictedMemory(v.Memory) && v.Relevance > 0) {
			list = append(list, v)
		}
	}
	list = shortlist(list, classic)
	// 先缩小需要重排的候选范围，控制送往外部模型的内容量和调用开销。
	rankable := make([]*recallCandidate, 0, len(list))
	for _, candidate := range list {
		// 受限记忆与仅作锚点的候选不进入外部重排请求，在本地继续按原有信号参与判断。
		if !restrictedMemory(candidate.Memory) && candidate.scores["anchor"] == 0 {
			rankable = append(rankable, candidate)
		}
	}
	if canRank && (len(rankable) > 1 || !classic && len(rankable) == 1 && rankable[0].Relevance < settings.Memory.RecallThreshold) {
		if trace != nil {
			trace.Rerank = "unavailable"
		}
		documents := make([]string, len(rankable))
		for i, v := range rankable {
			documents[i] = v.Memory.Content
		}
		rankCtx, rank := beginAgentSpan(ctx, "rerank")
		callCtx, cancel := context.WithTimeout(rankCtx, 4*time.Second)
		scores, e := provider.Rerank(callCtx, rerank, query, documents)
		cancel()
		if e == nil && len(scores) != len(rankable) {
			e = ProviderError("重排结果数量不匹配")
		}
		rank.finish(e, spanFields{"candidates": len(rankable)})
		if e == nil {
			if trace != nil {
				trace.Rerank = "ok"
			}
			// 所有候选得到相同分数时没有新的排序信息，保留原排序信号以免丢失精确匹配。
			// A uniform passing grade carries no ranking signal. Replacing all
			// scores would let even a tiny age difference erase an exact match.
			uniform := true
			for _, score := range scores {
				if score != scores[0] {
					uniform = false
					break
				}
			}
			for i, score := range scores {
				rankable[i].Memory.rerankScore = &score
				if len(scores) > 1 && uniform && score >= settings.Memory.RecallThreshold {
					rankable[i].Method += "+rerank_tied"
				} else {
					rankable[i].Relevance = score
					rankable[i].Method += "+rerank"
				}
			}
		}
	}
	for _, v := range list {
		m := &v.Memory
		m.Relevance = v.Relevance
		m.Decay = memoryDecay(*m, settings.Memory, at, historical)
		// 相关度作为乘数，置信度、重要性和时间衰减在其基础上调节顺序。
		// 即使长期未确认，时间项也只影响本次评分，不会重写数据库中的事实。
		m.RecallScore = m.Relevance * (.5 + .25*m.Confidence + .15*m.Importance + .1*m.Decay)
	}
	sort.SliceStable(list, func(i, j int) bool {
		return list[i].Memory.RecallScore*list[i].factor(classic) > list[j].Memory.RecallScore*list[j].factor(classic)
	})
	// 总条数预算内优先保证问题相关结果，再为合格的通用沟通偏好预留有限位置。
	// Preserve room for the user's actual question, then for at most two
	// qualified, unconditional communication preferences. All share one cap.
	if strategy == "adaptive" && settings.Memory.MaxRecalled > 1 {
		slots := min(2, settings.Memory.MaxRecalled-1)
		for _, v := range list {
			if v.scores["anchor"] > 0 && v.Relevance >= settings.Memory.RecallThreshold && slots > 0 {
				v.reserve = true
				slots--
			}
		}
	}
	recent, err := s.recentUses(ctx, a.bot)
	if err != nil {
		return nil, err
	}
	due := map[string]bool{}
	if settings.Followup.Enabled && len(list) > 0 {
		events, err := s.lifeEvents(ctx, ` AND (m.scope='personal' OR m.companion_id=$1) AND `+proactiveFilter+` AND e.status='open' AND e.followup_enabled AND e.followup_sent_at IS NULL AND e.followup_at BETWEEN $2 AND $3`, a.bot, at.AddDate(0, 0, -settings.Followup.ExpiryDays), at)
		if err != nil {
			return nil, err
		}
		for _, e := range events {
			due[e.ID] = true
		}
	}
	result := []Memory{}
	reserved := 0
	for _, v := range list {
		if v.reserve {
			reserved++
		}
	}
	seen := map[string]bool{}
	for _, v := range list {
		if v.Relevance < settings.Memory.RecallThreshold {
			if v.Memory.rerankScore != nil {
				v.reason = "rerank"
			}
			continue
		}
		// 命中相关内容后还要决定能否主动提起、仅用于调整语气或完全忽略。
		v.Memory.Decision = memoryDecision(v.Memory, current, recent[v.Memory.ID], due[v.Memory.ID])
		if v.supportOnly() && v.Memory.Decision == "explicit" && !directMemoryQuestion(current, v.Memory) {
			v.Memory.Decision = "implicit"
		}
		if v.Memory.Decision == "ignore" {
			v.reason = "boundary"
			continue
		}
		// 去重键同时包含范围和机器人身份。回顾历史时允许保留同一事实的新旧版本，用来比较变化。
		key := v.Memory.SemanticKey
		if key != "" {
			key = v.Memory.Scope + "\x00" + v.Memory.CompanionID + "\x00" + key
		}
		if key != "" && seen[key] && !historical {
			v.reason = "duplicate"
			continue
		}
		if v.reserve {
			reserved--
		}
		if len(result)+reserved >= settings.Memory.MaxRecalled {
			v.reason = "limit"
			continue
		}
		v.reason = "selected"
		seen[key] = true
		result = append(result, v.Memory)

	}
	info["candidates"] = len(candidates)
	// 召回记录使用问题摘要值关联同一输入，另存当时的分数和命中方式，便于日后解释排序。
	sum := sha256.Sum256([]byte(query))
	hash := hex.EncodeToString(sum[:])
	for _, m := range result {
		method := candidates[m.ID].Method
		_, _ = s.db.ExecContext(ctx, `INSERT INTO memory_recalls(memory_id,conversation_id,query_hash,relevance,confidence,decay,score,method) VALUES($1,$2,$3,$4,$5,$6,$7,$8)`, m.ID, conversationID, hash, m.Relevance, m.Confidence, m.Decay, m.RecallScore, method)
	}
	return result, nil
}

// 向量查询需同时限制模型空间、维度、时间和所属机器人，避免跨索引比较或跨角色召回。
func (s *Store) vectorCandidates(ctx context.Context, embed Profile, encoded string, dim int, historical bool, at time.Time, bot string, lane string, add addCandidate) error {
	column, namespace, condition := "e.embedding", embeddingNamespace(embed), ""
	if lane != "vector" && lane != "context_vector" {
		namespace += ":" + lane
		condition = " AND " + eligibleFacet
	}
	if lane == "context_vector" {
		column, lane = "e.context_vector", "context_vector"
		condition = " AND e.context_vector IS NOT NULL AND NOT m.sensitive AND m.scope<>'private' AND m.use_policy='normal' AND m.status='active'"
	}
	rows, err := s.db.QueryContext(ctx, s.vectorSQL(`SELECT `+memoryColumns+`,1-(`+column+` <=> $1::vector) FROM memory_embeddings e JOIN memories m ON m.id=e.memory_id LEFT JOIN messages s ON s.id=m.source_message_id
 WHERE (m.scope='personal' OR m.companion_id=$7) AND e.model=$2 AND e.version=$3 AND e.dimensions=$4 AND e.memory_revision=m.version AND m.status IN ('active','superseded')
 AND ($5 OR (m.status='active' AND (m.valid_from IS NULL OR m.valid_from<=$6) AND (m.valid_to IS NULL OR m.valid_to>$6)))`+condition+` ORDER BY `+column+` <=> $1::vector,m.id LIMIT 40`), encoded, namespace, embed.EmbeddingVersion, dim, historical, at, bot)
	if err != nil {
		return err
	}
	defer rows.Close()
	rank := 0
	for rows.Next() {
		var sim float64
		m, err := scanMemory(memorySimilarityScanner{rows, &sim})
		if err != nil {
			return err
		}
		rank++
		if lane == "vector" {
			m.vectorSimilarity = &sim
		}
		add(m, math.Max(0, (sim-.25)/.75), rank, lane)
	}
	return rows.Err()
}

type memorySimilarityScanner struct {
	scanner    scanner
	similarity *float64
}

func (s memorySimilarityScanner) Scan(args ...any) error {
	return s.scanner.Scan(append(args, s.similarity)...)
}

func (p *CompatibleProvider) legacyRerank(ctx context.Context, profile Profile, query string, documents []string) ([]float64, error) {
	if err := requireAdapter(profile, "rerank"); err != nil {
		return nil, err
	}
	if profile.Adapter == "volcengine_ark" {
		return p.llmRerank(ctx, profile, query, documents)
	}
	body, _ := json.Marshal(map[string]any{"model": profile.Model, "query": query, "documents": documents, "top_n": len(documents)})
	raw, err := p.call(ctx, profile, profile.apiPath("rerank"), "application/json", bytes.NewReader(body), 1<<20)
	if err != nil {
		return nil, err
	}
	var result struct {
		Results []struct {
			Index int     `json:"index"`
			Score float64 `json:"relevance_score"`
		} `json:"results"`
	}
	if json.Unmarshal(raw, &result) != nil || len(result.Results) != len(documents) {
		return nil, ProviderError("重排接口结果无效")
	}
	scores := make([]float64, len(documents))
	seen := map[int]bool{}
	for _, r := range result.Results {
		if r.Index < 0 || r.Index >= len(documents) || seen[r.Index] || !finite(r.Score) || r.Score < 0 || r.Score > 1 {
			return nil, ProviderError("重排分值或序号无效")
		}
		seen[r.Index] = true
		scores[r.Index] = r.Score
	}
	return scores, nil
}

// UTF-8 byte count is a deliberately conservative estimate, not a model tokenizer.
func estimatedTokens(text string) int { return len([]byte(text)) + 8 }
