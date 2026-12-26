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
	Entities     []string `json:"entities,omitempty"`
	Conditions   []string `json:"conditions,omitempty"`
	Constraints  []string `json:"constraints,omitempty"`
	RelatedEvent string   `json:"related_event,omitempty"`
	Trigger      string   `json:"trigger,omitempty"`
	Support      string   `json:"support,omitempty"`
	Avoid        string   `json:"avoid,omitempty"`
	Helpful      string   `json:"helpful,omitempty"`
	Initiative   string   `json:"initiative,omitempty"`
	Aliases      []string `json:"aliases,omitempty"`
	Scenes       []string `json:"scenes,omitempty"`
	Global       bool     `json:"global,omitempty"`
}

// Conservative offline seeds for manual entries, migrations and outages.
// Equivalent names can retrieve facts. Broader situations can only activate
// a relevant preference, agreement or open event, never arbitrary facts.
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
var situationTerms = [][]string{
	{"出行", "交通", "路线", "参观", "游览", "步行", "换乘", "乘车", "地铁", "导航", "行程", "无障碍", "楼梯", "电梯", "景点", "旅行攻略", "出游", "出差", "远行", "交通方式", "台阶", "坐车", "高铁", "大巴", "动车", "转机", "直飞"},
	{"情绪倾诉", "想说两句", "听我说", "听我讲", "不想说话", "倾听", "倾诉", "心情", "烦躁", "没力气", "撑不住", "精疲力尽", "筋疲力尽", "太累", "好累", "很累", "疲惫", "委屈", "焦虑", "沮丧", "压力大", "难受", "心累", "发泄", "安慰"},
	{"饮品", "奶茶", "饮料", "下午茶", "喝点", "咖啡", "甜度", "无糖", "少糖", "点杯", "果汁", "茶饮", "一杯", "喝茶", "茶叶", "咖啡因", "喝东西"},
	{"用餐", "吃饭", "餐厅", "早餐", "午餐", "晚餐", "外卖", "点菜", "菜谱", "忌口", "不吃", "过敏", "做饭", "聚餐", "点餐", "调味", "厨房", "晚饭", "午饭", "早饭", "餐馆"},
	{"运动", "锻炼", "晨跑", "慢跑", "健身", "跑步", "游泳", "球场", "训练", "骑车", "骑行"},
	{"住宿", "住店", "酒店", "宾馆", "民宿", "订房", "过夜", "住处", "客房", "空房", "旅馆"},
	{"学习", "新知识", "学会", "弄懂", "入门", "上课", "备考", "复习", "考试", "作业", "课程", "读书计划"},
	{"求职", "招聘", "面试", "投简历", "找工作", "入职", "应聘", "拒信", "录取", "实习"},
	{"购物", "选购", "下单", "挑选", "买东西", "网购"},
	{"休息", "睡觉", "入睡", "睡眠", "睡前", "临睡", "躺下", "作息", "熬夜", "起床"},
	{"社交", "聚会", "派对", "聚一聚", "聚餐", "和朋友相处"},
	{"交通订票", "订票", "车票", "机票", "坐车", "列车", "高铁", "座位", "车厢"},
	{"现场表演", "演出", "上台", "登台", "下台", "谢幕", "排练", "舞台"},
	{"学习评价", "分数", "考试", "成绩", "挂科", "考场", "查分"},
	{"迁居", "搬家", "搬迁", "新居", "打包行李", "搬东西"},
	{"陪伴反馈", "怎么陪", "希望你怎么", "支持方式", "怎么安慰", "如何安慰"},
	{"放松", "放松", "解压", "舒缓", "减压", "缓解压力"},
	{"交流方式", "聊天方式", "回复风格", "说话方式", "如何称呼", "叫我", "称呼我"},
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
		if !validLength(v, 2, 24) || strings.IndexFunc(v, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != ' ' && r != '-' }) >= 0 || slices.Contains(out, v) {
			continue
		}
		out = append(out, v)
		if len(out) == limit {
			break
		}
	}
	return out
}
func cueTerms(tag string, text string, groups [][]string) []string {
	terms := []string{}
	for _, g := range groups {
		if hasAny(text, g...) {
			terms = append(terms, tag+g[0])
		}
	}
	return terms
}

// 将线索整理为可索引的检索词，保留不同类型线索的用途。
func hintIndex(text, kind string, h MemoryHints) ([]string, []string, bool, string) {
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
	names := cueTerms("name:", strings.Join(append([]string{text}, aliases...), " "), relatedNames)
	domains := cueTerms("scene:", strings.Join(append([]string{text}, scenes...), " "), situationTerms)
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
	// Auxiliary vector input is derived only from the current fact. The
	// source text remains the only text available for answering.
	terms := append(aliases, scenes...)
	for _, d := range domains {
		if v, ok := strings.CutPrefix(d, "scene:"); ok && !slices.Contains(terms, v) {
			terms = append(terms, v)
		}
	}
	extra := ""
	if len(terms) > 0 {
		extra = "适用场景与同义表达：" + strings.Join(terms, "、") + "。" + boundedText(text, 240)
	}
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
func queryCues(text string, withScenes bool) ([]string, []string) {
	text = strings.ToLower(text)
	terms := cueTerms("name:", text, relatedNames)
	scenes := []string{}
	if withScenes {
		scenes = cueTerms("scene:", text, situationTerms)
	}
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
	if withScenes {
		for _, t := range terms {
			if strings.HasPrefix(t, "term:") {
				scenes = append(scenes, t)
			}
		}
	}
	return terms, scenes
}

func (p MemoryPolicy) strategy() string {
	if p.RetrievalStrategy == "" {
		return "adaptive"
	}
	return p.RetrievalStrategy
}
