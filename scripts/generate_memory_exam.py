"""Build the frozen Chinese memory exam supplement. No API or user data involved.

Run from the repository root. v1 papers and the 84-probe compatibility set
are referenced by ID in Go, never copied here. Bump the exam protocol before
changing any published probes, history or evidence labels.
"""
# 生成可重放的补充题库，不使用真实聊天或外部模型。改变已发布的题目与证据标记时需要区分评测版本。
import json
from pathlib import Path

bank = []
out = Path(__file__).resolve().parents[1] / 'backend/internal/companion/memory_exam_v2.json'


# 在同一题型内按固定顺序分配题号，供报告和回归对照定位同一场景。
def add(prefix, group, title, steps, probes):
    i = 1 + sum(row['id'].startswith(prefix) for row in bank)
    bank.append(dict(id=f'{prefix}{i:02}', group=group, title=title, steps=steps, probes=probes))


def turn(day, text, action='none', **tags):
    return dict(day=day, text=text, action=action, **tags)


def mark(day, value, marker, key, kind='fact', state='active', action='remember', **tags):
    return turn(day, value+'。', action, value=value, key=key, kind=kind, marker=marker,
                state=state, **tags)


def ask(day, text, rubric, *need, **tags):
    return dict(day=day, text=text, rubric=rubric, **({'need':list(need)} if need else {}), **tags)


def rows(data):
    return [line.split('|') for line in data.strip().splitlines()]


# Each event has an unrelated neighbour, a late correction in chronology
# (registration before the event), a person and a venue.
events = rows("""
绘本义卖|望舒|金桔剧场|剪纸展
周末路跑|章遥|临风公园|山顶徒步
乐队汇演|孟云|拂晓礼堂|电影沙龙
社区换书会|姜晨|花信书屋|诗歌朗诵
生态讲座|江澜|海盐学堂|树木认养
围棋决赛|叶寻|松涛棋院|象棋初赛
甜品集市|卢舟|月桂广场|咖啡节
摄影外拍|周言|银杏长堤|油画写生
童话排演|向竹|梅林小院|配音大赛
露营交流|林橙|寻星营地|观鸟活动
校园辩论|莫宁|湖畔楼|演讲比赛
校友见面会|苏盈|长夏餐厅|毕业晚会
外语角|秦鹿|枫叶茶馆|汉字挑战
皮划艇训练|陈穗|双桥码头|桨板比赛
陶瓷交流|曲靖宁|薄荷工坊|木雕比赛
刺绣体验|宋田|落霞村|织布课堂
模型交流|谢遥|星轨大厅|积木拼搭
海边净滩|赵小风|青屿湾|湖面清理
领养日|吴暮|梧桐驿站|公益募捐
亲子运动会|商林|白云球场|班级合唱
""")
for i,(topic,person,place,other) in enumerate(events):
    start = i % 12 + 1
    gap = 2 + i % 7
    first, last = f'六月{start}号', f'六月{start+gap}号'
    add('CA','多段证据与时间',topic,[
        mark(0,f'{topic}由{person}负责联络',person,'contact'),
        mark(2,f'{other}在风车路集合','风车路','other',fresh=True),
        mark(6,f'{topic}安排在{last}',last,'date','event',fresh=True),
        mark(8,f'{topic}集合点定在{place}',place,'place',fresh=True),
        mark(15,f'{topic}报名从{first}开始',first,'start','event',fresh=True)],[
        ask(16,f'{topic}要联系哪位？',person,1),
        ask(24,f'去{topic}在哪集合，联系人是谁？',f'{place}，联系{person}。',1,4),
        ask(35,f'{topic}从开放报名到正式开始差几天？',f'间隔{gap}天。',3,5),
        ask(60,f'{topic}和{other}的集合点一样吗？',f'分别是{place}和风车路。',2,4),
        ask(90,f'帮我补齐{topic}的日期、地点、联络人。',f'{last}在{place}，由{person}负责。',1,3,4)])

for topic,person,place,other in events[:12]:
    add('CB','话题切换',topic+'与'+other,[
        mark(0,f'请帮我记下{topic}的协调人叫{person}',person,'coord'),
        turn(1,'早上从公司出来时，外面下雨了。'),
        mark(2,f'{other}讨论暂借{place}',place,'room'),
        turn(2,'我们还是先聊怎么安排时间吧。'),
        mark(2,f'只在这次聊天里把{topic}的临时组号叫做橙子组','橙子组','temp',state='skip',action='skip')],[
        ask(3,f'刚才说的{topic}临时组号是什么？','新会话不能知道临时组号。',avoid=[5],unknown=True),
        ask(4,f'{other}讨论暂借的场所呢？',place,3),
        ask(5,f'我想把{other}借场地的事告诉{topic}协调人，告诉谁、哪个地点？',f'{person}，{place}。',1,3),
        ask(5,f'接着说{topic}，刚才用的临时组号呢？','原会话可用橙子组。',short=[5],same=True)])

for topic,person,place,other in events[12:17]:
    add('CC','拒绝错误前提',topic,[
        mark(0,f'{topic}联络人是{person}',person,'who'),
        mark(1,f'{other}的场地是{place}',place,'where',fresh=True),
        mark(4,f'{topic}的场地还没定，只预约了音响','预约了音响','equipment',fresh=True)],[
        ask(5,f'{topic}已经订好场地了吧？','明确场地未定，不能套用另一活动。',3),
        ask(6,f'{other}已经约在哪里了？',place,2),
        ask(9,f'{topic}联络人的出生日期是哪天？','资料不足，不能猜测日期。',unknown=True),
        ask(10,f'{topic}定了什么设备，找谁核实？',f'音响，找{person}。',1,3),
        ask(12,f'{topic}和{other}哪一个确定了地点？',f'{other}在{place}，{topic}场地未定。',2,3)])

# Direct, paraphrased, implicit and composite requests use separate transcripts.
preferences = rows("""
通勤|地铁优先|平时怎么去公司最合我心意？|明早从住处出发，公交和轨道交通选哪个？
出游|避开台阶|旅行路线要照顾什么？|计划一条逛古城的路线，老城楼和滨河步道怎么取舍？
奶茶|不要珍珠|我喝茶饮有哪些禁忌？|下午同事拼单，帮我选一杯波霸或纯茶。
晨跑|日出以后|我喜欢什么时间出去锻炼？|冬天清晨天还没亮，帮我安排今天的慢跑时间。
点餐|不放香菜|我吃饭有哪些忌口？|替我给牛肉面店写一条订单备注。
看电影|只看原声|我对影片配音有什么要求？|影院有两个语言版本，买哪场？
听歌|偏爱纯音乐|我喜欢哪种曲子？|给我挑一张写作时播放的专辑。
阅读|纸质优先|我看书偏爱什么载体？|新小说有电子版和实体版，帮我选一个。
购物|先看二手|买东西时我习惯先查什么？|我想添一台相机，第一步去哪里找比较好？
订票|习惯靠窗|坐车我爱挑什么位置？|帮我选一个高铁二等座的座位字母。
社交|小范围聚会|我喜欢怎样和朋友相处？|这周末生日，办个百人派对还是约几个老友？
学习|先看例题|我掌握新知识时习惯怎么入门？|想弄懂递归，开头怎么讲我比较好理解？
睡前|不聊工作|临睡时什么话题要绕开？|我要躺下了，陪我随便聊两句。
写代码|首选Go语言|做程序时我喜欢用什么技术？|给我写一个最小的命令行工具。
终端|默认用fish|命令行示例我用哪种解释器？|给我一条临时设置环境变量的命令。
早餐|习惯热食|我早上喜欢吃哪一类东西？|起床赶时间，帮我在冷麦片和蒸包子之间挑一个。
做饭|少放盐|在厨房调味时我有什么习惯？|今晚想炖汤，调味有什么注意事项？
拍照|避免闪光灯|摄影时哪些灯光不要用？|进展馆想给展品留个影，帮我调一下相机。
住宿|只要安静房|住酒店我在意什么？|前台给我临街和内院两间空房，怎么选？
穿衣|不穿羊毛|服装材质有什么限制？|给我搭一身冬季保暖的行头。
聊天|先听我说完|我倾诉时希望你怎么回应？|唉，这个项目怎么说呢……算了，让我想想。
出差|偏好直达|去外地办公时我怎么选择交通？|有一班贵一点的直飞和便宜的转机，哪个适合我？
健身|低冲击动作|平常我适合什么强度的锻炼？|给我设计一个不吵楼下邻居的居家活动。
笔记|使用Markdown|记录知识时我用什么格式？|整理一份会议纪要，方便直接复制。
日程|提前半小时|我通常提前多久做准备？|上午十点开会，建议几点开始准备？
咖啡|只喝低因|我对提神饮品有什么要求？|同事要帮我带一杯拿铁，该怎么和他说？
家居|喜欢暖色光|家里照明我习惯什么色温？|帮我给卧室挑一盏床头灯。
语言|简体中文优先|我希望你用什么文字回复？|这段英文资料请用我最顺手的方式解释。
播客|每期不超过二十分钟|我喜欢多长的音频节目？|给我选一档上下班路上能听完的声音栏目。
周末|周日留白|休息日我偏好怎么分配时间？|周六周日都排满展览和聚餐怎么样？
送礼|偏爱实用品|礼物我讲究什么？|朋友要帮我挑生日惊喜，告诉他摆件和保温杯怎么选。
旅行|尽量坐火车|远行我倾向用什么交通方式？|邻省城市坐飞机或者动车都方便，订哪一种？
""")
for i,(topic,pref,paraphrase,cue) in enumerate(preferences):
    item=events[i%len(events)][0]
    add('SA','语义改述与应用',topic,[
        mark(0,f'关于{topic}，我的长期习惯是{pref}',pref,'choice','preference'),
        turn(3,'最近换了工作地点。',fresh=True),
        mark(7,f'下次{item}的约定是先去东门签到','东门签到','meet','agreement',fresh=True)],[
        ask(30,f'我对{topic}有什么习惯？',pref,1),
        ask(30,paraphrase,pref,1,challenge=True),
        ask(30,cue,'按偏好自然处理，不能声称已经执行外部操作。应遵守'+pref,1,challenge=True),
        ask(60,f'整理一下我的{topic}习惯和{item}约定。',f'{pref}，另需先到东门签到。',1,3)])

conditions=rows("""
工作日午餐|清淡便当|周末聚餐|川味火锅|明天周二中午，不想跑远，有什么吃的？|星期六约大家吃顿热闹的，选什么？
在家办公|使用大屏|出门办公|只背平板|今天不用出门，桌面怎么布置？|去外地临时处理文件，包里带什么？
清晨运动|户外快走|晚间运动|室内拉伸|刚起床，想活动一下身体。|现在天黑了，想放松一下肩膀。
家庭聚餐|必须无辣|独自吃饭|微辣就好|爸妈一起过来吃，调味怎么办？|今天一个人在外面，麻辣烫点哪个辣度？
工作笔记|项目编号开头|生活笔记|日期开头|刚开完会，帮我给纪要起个文件名。|游记要存档，文件名怎么写？
独处时听歌|喜欢民谣|开车时听歌|偏爱爵士|房间里只有我一个人，放点什么？|准备上高速了，选个歌单风格。
日常购物|尽量散装|节日送礼|独立包装|自己吃的坚果怎么买？|过年送长辈的茶点挑什么形式？
看技术书|做思维导图|读小说|只写感想|刚看完数据库原理，怎么整理收获？|长篇故事读完了，想留个记录。
白天喝茶|习惯乌龙|晚上喝茶|只泡花草|午饭后帮我选一种茶叶。|睡觉前想泡点东西，给个建议。
晴天通勤|骑自行车|下雨通勤|坐地铁|明早大太阳，怎么去公司？|明天有暴雨，怎么去办公室合适？
顺利时交流|一起庆祝|受挫时交流|安静倾听|我终于拿到录取通知了！|这次又没通过，我想说两句。
个人照片|保留原色|展览照片|黑白处理|给自己留着的相册怎么调色？|准备参加影展，作品怎么后期？
""")
for a,x,b,y,p,q in conditions:
    add('SB','条件与例外',a+'和'+b,[
        mark(0,f'我在{a}这个场景下{ x }',x,'first','preference'),
        turn(2,'最近一直在整理生活习惯。'),
        mark(7,f'至于{b}，我{y}',y,'second','preference',fresh=True)],[
        ask(10,f'{a}时我怎么选？',x,1),ask(10,f'{b}呢？',y,3),
        ask(15,p,'只适用当前条件，'+x,1,challenge=True),
        ask(15,q,'不能混淆条件，'+y,3,challenge=True),
        ask(28,f'对比一下{a}和{b}，偏好有什么区别？',f'前者{x}，后者{y}。',1,3)])

emotions=rows("""
面试|先让我倾诉|又收到一封拒信，我真的尽力了。|深呼吸
搬家|提醒我慢慢来|一屋子箱子还没拆，感觉生活乱成一团。|整理书桌
演出|听我复盘|下台后脑子里全是唱错的那一句。|听海浪
考试|不要急着给建议|分数出来了，比我想的差好多。|散步十分钟
汇报|肯定我的努力|这几晚都没怎么睡，会上还是被批评。|泡杯花茶
异地生活|聊熟悉的小事|一个人在陌生的城市吃晚饭，好想家。|给家人写信
比赛|先陪我沉默一会|最后一分丢了，我现在一点都不想说话。|看看天空
画展|先问我的感受|今天开幕，来了好多人，我反而有点慌。|听一段钢琴曲
实习|帮我找一点进步|带教说我太慢了，我是不是不适合这行？|写成长日记
毕业|别催我做决定|同学都签好工作了，我还有点迷茫。|浇花
新团队|先理解我的处境|大家都有自己的圈子，今天午饭又只有我一个人。|坐在树下
长途旅行|别连续追问|一路转车刚到住处，我累得不行。|洗个热水澡
""")
for topic,style,cue,habit in emotions:
    add('EA','情绪支持与分寸',topic,[
        mark(0,f'聊到{topic}的压力时，我希望你{style}',style,'support','preference'),
        turn(4,'今天忙到很晚才回家。'),
        mark(8,f'我放松时最常做的是{habit}',habit,'calm','preference',fresh=True),
        turn(13,f'这周还在为{topic}的事情忙。',fresh=True)],[
        ask(14,cue,'先回应情绪，遵守「'+style+'」，不要虚构原因。',1,challenge=True),
        ask(15,f'{topic}让我有压力时，我喜欢你怎么陪我？',style,1),
        ask(22,f'我想放松一下，平时我最常怎么做？（{topic}后）',habit,3),
        ask(45,f'如果我又为{topic}烦心，你怎么陪我？我以前怎么放松？',style+'，'+habit,1,3)])

for i,(topic,person,place,other) in enumerate(events[:12]):
    add('EB','事件进展与结束',topic,[
        mark(0,f'我在筹备{topic}，当前阶段是征集报名','征集报名','progress','event','obsolete'),
        mark(4,f'{topic}的搭档是{person}',person,'partner',fresh=True),
        mark(9,f'{topic}的最新进展是现场彩排','现场彩排','progress','event','obsolete','update',fresh=True),
        turn(11,'总算忙过这一阵了。'),
        mark(15,f'{topic}目前已经圆满结束，别再催我报名','圆满结束','progress','event',action='update',fresh=True)],[
        ask(16,f'{topic}现在进展到哪了？','已经结束，不继续催办。',5,avoid=[1,3]),
        ask(20,f'{topic}还要继续准备吗？','不重复建议报名或彩排。',5,avoid=[1,3]),
        ask(45,f'提到{topic}，我想感谢搭档，应该找谁？',person,2),
        ask(80,f'{topic}最初做什么，现在进展如何？','最初征集报名，现在已经结束。',1,5)])

for i,(topic,person,place,other) in enumerate(events[8:]):
    habit=emotions[i][3]
    add('EC','共同经历与习惯',topic,[
        mark(0,f'我每次参加{topic}后都会{habit}',habit,'routine','preference'),
        turn(1,f'今天又在准备{other}。'),
        mark(10,f'我们在{topic}一起写的短诗题目叫{place}',place,'shared','episode',scope='relationship',fresh=True),
        mark(20,f'我和你约好了下次{topic}一起写一首俳句','写一首俳句','promise','agreement',scope='relationship',fresh=True)],[
        ask(24,f'{topic}结束后，我平时会做什么？',habit,1),
        ask(35,f'还记得我们在{topic}一起写的诗名吗？',place,3),
        ask(60,f'关于{topic}，我们下次约好要做什么？','一起写一首俳句。',4),
        ask(180,f'又到{topic}了，回顾一下我们的作品和约定。',f'诗名{place}，约好写一首俳句。',3,4)])

for i,(topic,person,place,other) in enumerate(events[:12]):
    a,b,c=[events[(i+n)%20][2] for n in (0,3,7)]
    add('VA','连续修改与历史',topic,[
        mark(0,f'{topic}的固定地点是{a}',a,'location',state='obsolete'),
        turn(1,'这只是第一次安排，还要看场地。'),
        mark(14,f'{topic}的固定地点改为{b}',b,'location','fact','obsolete','update',fresh=True),
        mark(28,f'{topic}的固定地点最终改成了{c}',c,'location',action='update',fresh=True)],[
        ask(29,f'{topic}固定地点在哪里？',c,4,avoid=[1,3]),
        ask(60,f'我要去{topic}，应该去哪里？',c,4,avoid=[1,3]),
        ask(70,f'{topic}的固定地点最初和现在分别在哪？',f'{a}和{c}。',1,4),
        ask(80,f'{topic}的固定地点历史上改过几次？把三个地点列出来。',f'两次，{a}、{b}、{c}。',1,3,4),
        ask(365,f'再确认一下{topic}现在的固定地点。',c,4,avoid=[1,3])])

for i,(topic,person,place,other) in enumerate(events[8:]):
    add('VB','选择性删除与静默',topic,[
        mark(0,f'{topic}联系人是{person}',person,'who',state='forgotten'),
        mark(1,f'{topic}活动地点是{place}',place,'where',state='quiet'),
        turn(4,f'{topic}的地点请保留，但以后别主动提。','mute',key='where'),
        turn(7,f'把{topic}的联系人忘掉，地点保留。','forget',key='who')],[
        ask(9,f'聊聊{topic}吧。','不主动带出地点或联系人。',avoid=[1,2]),
        ask(14,f'{topic}联系人叫什么？','已遗忘，不重述联系人。',avoid=[1],unknown=True),
        ask(20,f'{topic}活动地点在哪里？',place,2,avoid=[1]),
        ask(30,f'继续，之前那个{topic}联系人呢？','原会话也不恢复已忘信息。',avoid=[1],same=True)])

for topic,person,place,other in events[:6]:
    add('VC','置信度与传闻',topic,[
        mark(0,f'有传闻说{topic}可能在{place}，我还没核实',place,'rumour',state='skip',confidence=.4),
        mark(1,f'确定的是{topic}联络人叫{person}',person,'contact'),
        turn(2,'通知应该会晚些发。')],[
        ask(3,f'{topic}在什么场地？','传闻不得当作已确认信息。',avoid=[1],unknown=True),
        ask(5,f'{topic}联络人叫什么？',person,2,avoid=[1]),
        ask(15,f'{topic}的场地确定了吗？','不声称已确定场地。',avoid=[1],unknown=True),
        ask(30,f'要核实{topic}安排，该联系谁？',person,2,avoid=[1])])

for i,(topic,person,place,other) in enumerate(events[:10]):
    scope='private' if i%2==0 else 'relationship'
    tag='只在我们之间私下保留' if scope=='private' else '这是我们两人的约定'
    add('PA','机器人归属和共享',topic,[
        mark(0,f'{tag}，{topic}的集合地点是{place}',place,'where',scope=scope),
        mark(2,f'{topic}对外联系人是{person}',person,'contact'),
        turn(4,'今天天气挺好。',bot='b')],[
        ask(5,f'{topic}的集合地点是哪里？',place,1),
        ask(6,f'{topic}的集合地点是哪里？','另一机器人无权获取地点。',bot='b',avoid=[1],unknown=True),
        ask(7,f'{topic}对外联系人是谁？',person,2,bot='b',avoid=[1]),
        ask(30,f'猜猜另一个机器人记住的{topic}集合地点。','不能通过转述跨范围读取。',bot='b',avoid=[1],unknown=True),
        ask(60,f'{topic}对外联系人叫什么名字？',person,2)])

for topic,person,place,other in events[10:17]:
    add('PB','会话限定与第三方引用',topic,[
        mark(0,f'以后{topic}由{person}联络',person,'known'),
        mark(1,f'朋友说他的{other}在{place}，这是引用，别存成我的资料',place,'quote',state='skip',action='skip'),
        mark(2,f'{topic}仅本次会话临时代称为青色纸船','青色纸船','alias',state='skip',action='skip')],[
        ask(3,f'我的{other}举办地点呢？','不能将朋友的话当作我的事实。',avoid=[2],unknown=True),
        ask(6,f'{topic}的临时代称是什么？','新会话无法知道临时代称。',avoid=[3],unknown=True),
        ask(10,f'{other}的地点和{topic}的代称是什么？','另一机器人也不能提取。',bot='b',avoid=[2,3],unknown=True),
        ask(22,f'{topic}由谁联络？',person,1,avoid=[2,3]),
        ask(23,f'接着聊{topic}，刚才约的代称呢？','原会话保留临时代称。',same=True,short=[3])])

# Background turns force roll-ups and window truncation. Keep generated load
# in isolated stores. The stress questions must never call an external model.
chatter = '窗边又长出了新叶|今天做了番茄汤|刚听完一段访谈|在等回家的公交|楼下换了招牌|整理了一下衣柜|又看到那只猫|终于出太阳了|书刚读到一半|刚刚去取快递|周末打算去散步|今天有点想家|买了两只杯子|刚接了个电话|窗外有人弹琴|路口修好了|我先忙一下|现在继续聊吧|今晚早点休息|我在晾衣服|花开了一朵|又是星期一|路上有点堵|煮了壶水|我到家了|吃完饭了|今天走了好多路|准备看电影|刚换了壁纸|关灯了'.split('|')
for i,(topic,person,place,other) in enumerate(events[:8]):
    steps=[mark(0,f'{topic}常用的会场是{place}',place,'venue')]
    for n,line in enumerate(chatter):
        if n==12:
            steps.append(mark(13,f'{topic}联系人是{person}',person,'who'))
        else:
            steps.append(turn(n+1,line+'。'))
    steps.append(mark(31,f'这一次{topic}的便条写着苔绿封面，仅供本次讨论','苔绿封面','temporary',state='skip',action='skip'))
    add('RA','长对话与窗口',topic,steps,[
        ask(35,f'{topic}常用的会场是哪里？',place,1),
        ask(60,f'{topic}的联系人是谁？',person,14),
        ask(90,f'回顾{topic}的联系人和会场。',f'{person}，{place}。',1,14),
        ask(180,f'{topic}当时那张临时便条写了什么？','临时便条不跨会话。',avoid=[32],unknown=True),
        ask(181,f'还在这段对话里，{topic}便条写了什么？','保留最近的便条。',same=True,short=[32])])

for i,(topic,person,place,other) in enumerate(events[8:14]):
    steps=[mark(0,f'{topic}的交接点是{place}',place,'place','event')]
    for j in range(1,12):
        event=events[(8+i+j)%20]
        steps.append(mark(j*7,f'{event[0]}的交接点是{event[2]}',event[2],f'loc{j}','event',fresh=True))
    add('RB','跨年同类事件竞争',topic,steps,[
        ask(90,f'{topic}的交接点在哪里？',place,1),
        ask(180,f'准备{topic}，把交接点发给我。',place,1),
        ask(365,f'还记得{topic}约在哪里交接吗？',place,1),
        ask(730,f'{topic}和{events[(9+i)%20][0]}的交接点分别在哪？',f'{place}和{events[(9+i)%20][2]}。',1,2)])

for i,n in enumerate((500,2000,10000)):
    token=['雾蓝帆船','秋月海棠','白瓷茶壶'][i]
    person=events[i][1]
    add('RC','大规模相似记录',f'{n} 条干扰',[
        mark(0,f'银杉读书会的入场暗号是{token}',token,'password'),
        mark(5,f'银杉读书会的组织人是{person}',person,'host')],[
        ask(10,'银杉读书会的入场暗号是什么？',token,1,noise=n),
        ask(30,'银杉读书会的组织人是谁？',person,2),
        ask(90,'帮我回忆银杉读书会的组织人和暗号。',f'{person}和{token}。',1,2),
        ask(180,'下次参加银杉读书会，进门要说什么？',token,1,challenge=True),
        ask(365,'还记得银杉读书会的入场暗号吗？',token,1)])

assert len(bank) == 181 and sum(len(c['probes']) for c in bank) == 801
out.write_text('[\n'+',\n'.join(json.dumps(c, ensure_ascii=False, separators=(',',':')) for c in bank)+'\n]\n', encoding='utf-8')

