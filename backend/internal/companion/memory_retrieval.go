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
	if err != nil || !policy.EnhancedVectors {
		return err
	}
	// 正文向量与增强向量独立排队，后者生成失败时仍可使用已有主向量。
	// Separate jobs ensure failed context encoding cannot invalidate a good
	// primary vector. Job keys also exclude failed rows before applying LIMIT.
	_, err = s.db.ExecContext(ctx, `INSERT INTO jobs(id,kind,memory_id,epoch,priority,job_key,payload,available_at,created_at)
 SELECT md5(random()::text||clock_timestamp()::text||m.id),'embedding',m.id,(SELECT epoch FROM memory_clock WHERE id=1),-11,
 'enhanced-v1:'||m.id||':'||$1||':'||m.version::text,jsonb_build_object('namespace',$1::text,'revision',m.version,'enhanced',true),now(),now()
 FROM memory_embeddings e JOIN memories m ON m.id=e.memory_id JOIN memory_hints h ON h.memory_id=m.id
 WHERE e.model=$1 AND e.version=$2 AND e.memory_revision=m.version AND e.context_vector IS NULL AND `+eligibleExtraVector+`
 AND NOT EXISTS (SELECT 1 FROM jobs j WHERE j.job_key='enhanced-v1:'||m.id||':'||$1||':'||m.version::text)
 ORDER BY m.updated_at DESC LIMIT 20 ON CONFLICT DO NOTHING`, embeddingNamespace(p), p.EmbeddingVersion)
	return err
}

const eligibleExtraVector = `m.status='active' AND m.use_policy='normal' AND NOT m.sensitive AND m.scope<>'private'
 AND h.vector_text<>'' AND m.confidence>=0.8 AND EXISTS (SELECT FROM unnest(h.scenes) x WHERE x LIKE 'semantic:%')`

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
		Enhanced  bool   `json:"enhanced"`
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
	if payload.Enhanced {
		if !settings.Memory.EnhancedVectors {
			_, err := w.Store.db.ExecContext(ctx, "DELETE FROM jobs WHERE id=$1 AND kind='embedding'", job.ID)
			return err
		}
		lookup = "SELECT h.vector_text,m.version FROM memories m JOIN memory_hints h ON h.memory_id=m.id WHERE m.id=$1 AND " + eligibleExtraVector
	}
	// 旧队列的派生任务不可覆盖新版索引或正文。
	if payload.Context || payload.Facet != "" {
		return w.Store.CompleteJob(ctx, job.ID, "")
	}
	err := w.Store.db.QueryRowContext(ctx, lookup, job.MemoryID).Scan(&content, &revision)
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
		if payload.Enhanced {
			stage = "enhanced_vector"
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
		if payload.Enhanced {
			_, err := tx.ExecContext(ctx, w.Store.vectorSQL(`UPDATE memory_embeddings e SET context_vector=$5::vector
      FROM memories m JOIN memory_hints h ON h.memory_id=m.id WHERE m.id=$1 AND e.memory_id=m.id
      AND e.model=$2 AND e.version=$3 AND e.memory_revision=$4 AND m.version=$4 AND h.vector_text=$6 AND `+eligibleExtraVector), job.MemoryID, payload.Namespace, p.EmbeddingVersion, revision, encoded, content)
			if err != nil {
				return err
			}
			return finishMemoryJob(ctx, tx, job.ID, 0, "context_embedded")
		}
		if _, err := tx.ExecContext(ctx, w.Store.vectorSQL(`INSERT INTO memory_embeddings(memory_id,model,version,dimensions,embedding,memory_revision)
   SELECT id,$2,$3,$4,$5::vector,version FROM memories m WHERE id=$1 AND version=$6 AND status='active'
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
	Method    string
	scores    map[string]float64
	reason    string
}

// RecallRanked 是多路召回入口。先限定时间和可见范围，再合并关键词、线索和向量候选，
// 最后重排、检查使用边界并按语义去重。
func (s *Store) RecallRanked(ctx context.Context, settings Settings, conversationID, query string, provider *CompatibleProvider) (recalled []Memory, retErr error) {
	ctx, recall := beginAgentSpan(ctx, "recall")
	info := spanFields{"strategy": unifiedRecall}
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
	lexCtx, lex := beginAgentSpan(ctx, "lexical")
	lexical, err := s.searchMemories(lexCtx, query, status, &at, a)
	lex.finish(err, spanFields{"hits": len(lexical)})
	if err != nil {
		return nil, err
	}
	candidates := map[string]*recallCandidate{}
	trace := traceFor(ctx)
	if trace != nil {
		*trace = retrievalTrace{Strategy: unifiedRecall, Embedding: "not_configured", Rerank: "not_configured", Dropped: map[string]int{}, Lanes: map[string]int{}}
		defer trace.finish(candidates, started)
	}
	// 补充线索、改写和向量都不能替用户授予访问权限。用本轮原话检查隐私和条件。
	add := func(m Memory, relevance float64, method string) {
		if (m.Kind == "preference" || m.Kind == "agreement") && !historical && incompatibleConditions(query, m.Content) ||
			restrictedMemory(m) && !directMemoryQuestion(query, m) || m.Status == "pending" || m.Status == "archived" && !historical {
			if trace != nil {
				trace.Dropped["boundary"]++
			}
			return
		}
		mergeCandidate(candidates, m, relevance, method, trace)
	}
	for _, m := range lexical {
		add(m, lexicalRelevance(query, m.Content), "keyword")
	}
	if err := s.hintCandidates(ctx, query, a.bot, true, at, add); err != nil {
		return nil, err
	}
	// 原话保留在正文和别名召回中。指代补全或多事件拆分只改变辅助检索及重排的输入。
	semanticCtx, stopSemantic := context.WithTimeout(ctx, semanticBudget(semanticFor(ctx), a))
	defer stopSemantic()
	plan := s.planRecall(semanticCtx, settings, provider, conversationID, query, a, at, candidates)
	queries, rankQuery := []string{query}, query
	vectorAdd, includeHistory := addCandidate(add), historical
	if plan != nil && (plan.Mode == "reference" || plan.Mode == "multi") && len(plan.Targets) > 0 {
		queries = plan.Targets
		vectorAdd, includeHistory = auxiliaryMatches(add), false
		for _, target := range queries {
			if err := s.searchCue(ctx, a, at, plan.Mode, []string{target}, vectorAdd); err != nil {
				return nil, err
			}
		}
		rankQuery += "\n" + strings.Join(queries, "\n")
	}
	rerank := settings.Profile("rerank")
	canRank := provider != nil && rerank.BaseURL != "" && !rerank.missingModelIdentifier()
	// 有重排模型时，弱相关候选也能交给模型重新判断。其余情况可在数据库侧排除低于统一门槛的向量。
	vectorFloor := settings.Memory.RecallThreshold
	if canRank {
		vectorFloor = 0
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
	if provider != nil && hasVectors {
		// 多事件按目标独立编码，共享一次超时预算。某个目标失败时保留其他结果和本地匹配。
		vecCtx, vec := beginAgentSpan(ctx, "vector")
		callCtx, cancel := context.WithTimeout(vecCtx, 4*time.Second)
		var vectorErr error
		var dim int
		for _, target := range queries {
			if callCtx.Err() != nil {
				vectorErr = callCtx.Err()
				break
			}
			batch, e := provider.Embed(callCtx, embed, []string{target})
			if e == nil && len(batch.Vectors) == 0 {
				e = ProviderError("向量结果为空")
			}
			if e != nil {
				vectorErr = e
				continue
			}
			encoded, e := vectorJSON(batch.Vectors[0])
			if e != nil {
				vectorErr = e
				continue
			}
			dim = batch.Dimensions
			if err := s.matchQueryVector(vecCtx, settings, embed, encoded, dim, includeHistory, at, a.bot, vectorFloor, vectorAdd); err != nil {
				cancel()
				vec.finish(err, nil)
				return nil, err
			}
		}
		cancel()
		if trace != nil && vectorErr == nil {
			trace.Embedding = "ok"
		}
		vec.finish(vectorErr, spanFields{"dimensions": dim, "queries": len(queries)})
	}
	if plan != nil && plan.Mode == "complex" {
		if err := s.deepRecall(ctx, semanticCtx, settings, provider, conversationID, query, a, at, candidates, hasVectors, vectorFloor, add); err != nil {
			return nil, err
		}
	}
	if trace != nil && canRank {
		trace.Rerank = "too_few"
	}
	list := make([]*recallCandidate, 0, len(candidates))
	for _, v := range candidates {
		if v.Relevance >= settings.Memory.RecallThreshold || canRank && !restrictedMemory(v.Memory) && v.scores["anchor"] == 0 {
			v.Memory.Decay = memoryDecay(v.Memory, settings.Memory, at, historical)
			list = append(list, v)
		}
	}
	sortByRecallScore(list)
	var rankable []*recallCandidate
	if canRank {
		for _, candidate := range list {
			// 用户限制了使用范围的记忆和通用交流偏好不发送到外部重排服务。
			if !restrictedMemory(candidate.Memory) && candidate.scores["anchor"] == 0 {
				rankable = append(rankable, candidate)
			}
		}
	}
	if len(rankable) > 1 || len(rankable) == 1 && rankable[0].Relevance < settings.Memory.RecallThreshold {
		pool := rerankPool(rankable)
		if trace != nil {
			trace.Rerank = "unavailable"
		}
		documents := make([]string, len(pool))
		for i, v := range pool {
			documents[i] = v.Memory.Content
		}
		rankCtx, rank := beginAgentSpan(ctx, "rerank")
		callCtx, cancel := context.WithTimeout(rankCtx, 4*time.Second)
		scores, e := provider.Rerank(callCtx, rerank, rankQuery, documents)
		cancel()
		if e == nil && len(scores) != len(pool) {
			e = ProviderError("重排结果数量不匹配")
		}
		rank.finish(e, spanFields{"candidates": len(pool)})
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
			// 只有重排提供了可用的判断才截断。失败或全体同分通过时完整回退本地排序。
			keepLocal := len(scores) > 1 && uniform && scores[0] >= settings.Memory.RecallThreshold
			if !keepLocal {
				for _, v := range rankable[len(pool):] {
					v.reason = "shortlist"
				}
			}
			for i, score := range scores {
				pool[i].Memory.rerankScore = &score
				if keepLocal {
					pool[i].Method += "+rerank_tied"
				} else {
					pool[i].Relevance = score
					pool[i].Method += "+rerank"
				}
			}
			sortByRecallScore(list)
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
	seen := map[string]bool{}
	for _, v := range list {
		if v.reason == "shortlist" {
			continue
		}
		if v.Relevance < settings.Memory.RecallThreshold {
			if v.Memory.rerankScore != nil {
				v.reason = "rerank"
			}
			continue
		}
		// 命中相关内容后还要决定能否主动提起、仅用于调整语气或完全忽略。
		v.Memory.Decision = memoryDecision(v.Memory, query, recent[v.Memory.ID], due[v.Memory.ID])
		if v.supportOnly() && v.Memory.Decision == "explicit" && !directMemoryQuestion(query, v.Memory) {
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
		if len(result) >= settings.Memory.MaxRecalled {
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
func (s *Store) vectorCandidates(ctx context.Context, embed Profile, encoded string, dim int, historical bool, at time.Time, bot string, floor float64, lane string, add addCandidate) error {
	column, namespace, condition := "e.embedding", embeddingNamespace(embed), ""
	if lane == "enhanced_vector" {
		column = "e.context_vector"
		condition = " AND e.context_vector IS NOT NULL AND EXISTS (SELECT FROM memory_hints h WHERE h.memory_id=m.id AND " + eligibleExtraVector + ")"
	}
	rows, err := s.db.QueryContext(ctx, s.vectorSQL(`SELECT `+memoryColumns+`,1-(`+column+` <=> $1::vector) FROM memory_embeddings e JOIN memories m ON m.id=e.memory_id LEFT JOIN messages s ON s.id=m.source_message_id
 WHERE (m.scope='personal' OR m.companion_id=$7) AND e.model=$2 AND e.version=$3 AND e.dimensions=$4 AND e.memory_revision=m.version AND m.status IN ('active','superseded')
 AND ($5 OR (m.status='active' AND (m.valid_from IS NULL OR m.valid_from<=$6) AND (m.valid_to IS NULL OR m.valid_to>$6)))`+condition+` AND 1-(`+column+` <=> $1::vector) >= $8`), encoded, namespace, embed.EmbeddingVersion, dim, historical, at, bot, floor)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var sim float64
		m, err := scanMemory(memorySimilarityScanner{rows, &sim})
		if err != nil {
			return err
		}
		if lane == "vector" {
			m.vectorSimilarity = &sim
		}
		add(m, sim, lane)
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
