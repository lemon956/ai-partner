package companion

import (
	"context"
	"database/sql"
	"slices"
	"strings"
	"unicode"
)

// MemoryHints is a retrieval index only. Never copy it into a Memory, the
// canonical text, user evidence, a model prompt, or another memory.
// MemoryHints 用结构化线索补充事实正文，便于用户换一种说法时仍能找到同一段经历。
type MemoryHints struct {
	Semantic     *semanticHint `json:"semantic,omitempty"`
	Entities     []string      `json:"entities,omitempty"`
	Conditions   []string      `json:"conditions,omitempty"`
	Constraints  []string      `json:"constraints,omitempty"`
	RelatedEvent string        `json:"related_event,omitempty"`
	Trigger      string        `json:"trigger,omitempty"`
	Support      string        `json:"support,omitempty"`
	Avoid        string        `json:"avoid,omitempty"`
	Helpful      string        `json:"helpful,omitempty"`
	Initiative   string        `json:"initiative,omitempty"`
	Aliases      []string      `json:"aliases,omitempty"`
	Scenes       []string      `json:"scenes,omitempty"`
	Global       bool          `json:"global,omitempty"`
}

// 本地别名只用于名称匹配。情境线索来自每条记忆自己的模型输出。
var relatedNames = [][]string{
	{"猫咪", "家猫", "小猫", "橘猫", "狸花猫", "布偶猫", "猫猫", "喵星人", "喵喵"},
	{"小狗", "狗狗", "爱犬", "金毛", "柯基", "汪星人", "柴犬", "汪汪"},
	{"陶艺", "陶瓷", "制陶", "捏陶", "拉坯", "捏泥", "陶土"},
	{"播客", "音频节目", "声音节目", "电台节目", "podcast"},
	{"通勤", "去公司", "去办公室", "上下班", "上班路上", "下班路上"},
	{"居住地", "常住地", "住址", "居住地址", "住在哪", "住哪里"},
	{"生日", "出生日期", "诞辰"},
	{"健身房", "健身中心", "健身馆"},
	{"自行车", "单车", "骑行"},
	{"飞机票", "机票", "航班"},
	{"昵称", "小名", "怎么称呼", "外号"},
	{"咖啡店", "咖啡馆", "咖啡厅"},
	{"笔记本电脑", "手提电脑", "笔电", "laptop"},
	{"音乐", "听歌", "乐曲", "歌曲", "曲子", "纯音乐", "歌单", "专辑"},
	{"看电影", "电影", "影片", "影院", "观影", "配音"},
	{"阅读", "看书", "读书", "读物", "图书", "书籍"},
	{"拍照", "摄影", "拍摄", "相机", "留影"},
	{"终端", "命令行", "命令提示符", "shell", "控制台"},
	{"编程", "写代码", "写程序", "做程序", "软件开发"},
	{"穿衣", "穿搭", "衣服", "服装", "衣物", "衣着"},
	{"长笛", "横笛", "flute"},
}

func hasAny(text string, terms ...string) bool {
	for _, term := range terms {
		if strings.Contains(text, term) {
			return true
		}
	}
	return false
}

func cleanCues(values []string, limit int) []string {
	out := []string{}
	for _, v := range values {
		v = strings.ToLower(strings.TrimSpace(v))
		if !validLength(v, 2, 24) || strings.IndexFunc(v, func(r rune) bool {
			return !unicode.IsLetter(r) && !unicode.IsMark(r) && !unicode.IsDigit(r) && r != ' ' && r != '-'
		}) >= 0 || slices.Contains(out, v) {
			continue
		}
		out = append(out, v)
		if len(out) == limit {
			break
		}
	}
	return out
}

// 将线索整理为可索引的检索词，保留不同类型线索的用途。
func hintIndex(text, kind string, h MemoryHints) ([]string, []string, bool, string) {
	tags, extra := h.Semantic.index(text)
	text = strings.ToLower(text)
	aliases := cleanCues(h.Aliases, 6)
	scenes := cleanCues(h.Scenes, 4)
	structured := h.indexTerms(text)
	for _, term := range structured {
		tag, v, _ := strings.Cut(term, ":")
		if tag == "entity" {
			aliases = append(aliases, v)
		}
		if tag == "condition" || tag == "trigger" || tag == "related" {
			scenes = append(scenes, v)
		}
	}
	names := []string{}
	nameText := strings.Join(append([]string{text}, aliases...), " ")
	for _, group := range relatedNames {
		if hasAny(nameText, group...) {
			names = append(names, "name:"+group[0])
		}
	}
	// 不根据正文推断场景。保留本条记忆自己的情境短语、条件及语义标签。
	domains := make([]string, 0, len(scenes)+len(tags)+len(structured))
	for _, v := range aliases {
		names = append(names, "term:"+v)
	}
	for _, v := range scenes {
		domains = append(domains, "term:"+v)
	}
	// Both a durable communication instruction and evidence of general
	// applicability are needed. A generated flag alone never grants residency.
	anchor := (kind == "preference" || kind == "agreement") &&
		hasAny(text, "回复", "聊天", "说话", "称呼", "叫我", "回答", "交流", "对话", "语气") &&
		(hasAny(text, "每次", "一律", "总是", "始终", "所有对话", "平时都", "一直用") || h.Global && hasAny(text, "以后", "长期", "默认", "平时", "通常")) &&
		!hasAny(text, "如果", "的时候", "时请", "只在", "今天", "这次", "暂时", "除非", "当我", "本次", "情绪", "难受", "疲惫", "心情")
	domains = append(domains, tags...)
	return names, append(domains, structured...), anchor, extra
}

func saveHints(ctx context.Context, tx *sql.Tx, id, text, kind string, h MemoryHints) error {
	names, scenes, anchor, extra := hintIndex(text, kind, h)
	_, err := tx.ExecContext(ctx, `INSERT INTO memory_hints(memory_id,aliases,scenes,anchor,vector_text) VALUES ($1,$2,$3,$4,$5)
 ON CONFLICT(memory_id) DO UPDATE SET aliases=excluded.aliases,scenes=excluded.scenes,anchor=excluded.anchor,vector_text=excluded.vector_text`, id, names, scenes, anchor, extra)
	return err
}

// Local-only upgrade. No model requests, edits of evidence or confirmation dates.
func backfillHints(ctx context.Context, tx *sql.Tx) error {
	return walkHintRows(ctx, tx, true)
}

// Retain model-generated hints and existing vector inputs during upgrades.
func upgradeHintTerms(ctx context.Context, tx *sql.Tx) error { return walkHintRows(ctx, tx, false) }

// 分批处理历史记录的索引更新，避免一次性把所有用户记忆加载进内存。
func walkHintRows(ctx context.Context, tx *sql.Tx, missing bool) error {
	last := ""
	for {
		rows, err := tx.QueryContext(ctx, "SELECT id,content,kind FROM memories m WHERE id>$1 AND (NOT $2 OR NOT EXISTS(SELECT 1 FROM memory_hints h WHERE h.memory_id=m.id)) ORDER BY id LIMIT 256", last, missing)
		if err != nil {
			return err
		}
		type entry struct{ id, text, kind string }
		var batch []entry
		for rows.Next() {
			var e entry
			if err := rows.Scan(&e.id, &e.text, &e.kind); err != nil {
				rows.Close()
				return err
			}
			batch = append(batch, e)
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			return err
		}
		for _, e := range batch {
			if !missing {
				names, scenes, _, _ := hintIndex(e.text, e.kind, MemoryHints{})
				_, err = tx.ExecContext(ctx, `UPDATE memory_hints SET
 aliases=ARRAY(SELECT DISTINCT v FROM unnest(aliases || $2::text[]) v),
 scenes=ARRAY(SELECT DISTINCT v FROM unnest(scenes || $3::text[]) v)
 WHERE memory_id=$1 AND NOT (aliases @> $2::text[] AND scenes @> $3::text[])`, e.id, names, scenes)
			} else {
				err = saveHints(ctx, tx, e.id, e.text, e.kind, MemoryHints{})
			}
			if err != nil {
				return err
			}
			last = e.id
		}
		if len(batch) < 256 {
			return nil
		}
	}
}

// Short exact phrases are matched as a whole. Do not let a single shared
// bigram (such as 我点) turn a long generated alias into a hit.
// 从当前问题生成与写入端可匹配的线索，保持查询和索引的规范化规则一致。
func queryCues(text string) ([]string, []string, map[string]string) {
	// 别名按实际出现在问题中的词计算匹配度。历史 scene: 标签不参与匹配。
	evidence := make(map[string]string)
	names := []string{}
	for _, group := range relatedNames {
		var matched []string
		for _, term := range group {
			if strings.Contains(text, term) {
				matched = append(matched, term)
			}
		}
		if len(matched) > 0 {
			key := "name:" + group[0]
			names = append(names, key)
			evidence[key] = strings.Join(matched, " ")
		}
	}
	terms := []string{}
	short := boundedText(text, 256)
	words := strings.Fields(short)
	for i := range words {
		for j := i + 2; j <= min(len(words), i+6); j++ {
			v := strings.Join(words[i:j], " ")
			if len([]rune(v)) > 24 {
				break
			}
			terms = append(terms, "term:"+v)
		}
	}
	for _, segment := range tokenPattern.FindAllString(short, -1) {
		runes := []rune(segment)
		if len(runes) == 0 {
			continue
		}
		if runes[0] < 0x3400 {
			terms = append(terms, "term:"+segment)
			continue
		}
		for i := range runes {
			for j := i + 2; j <= min(len(runes), i+24); j++ {
				terms = append(terms, "term:"+string(runes[i:j]))
			}
		}
	}
	for _, t := range terms {
		evidence[t] = strings.TrimPrefix(t, "term:")
	}
	// 只有逐字匹配的短语能命中情境线索，别名组仅匹配 aliases 列。
	return append(names, terms...), terms, evidence
}
