#!/usr/bin/env python3
"""Record reviewed observations; this assembles reports, it does not run tests.

Each line is an explicit case disposition. Partial results never count as passes.
The casebook's original data, steps and expectations are preserved.
"""
from collections import Counter
import csv
import datetime as dt
import io
import json
from pathlib import Path

ROOT=Path(__file__).resolve().parents[3]
EVID='docs/testing/evidence/round1-20261202/'
FILES={
 'G':'go-summary.json','A':'acceptance-summary.json','B':'browser-initial-observations.json',
 'M':'browser-followup-observations.json','H':'api-checks.json','L':'lifecycle-checks.json',
 'S':'supplemental-api.json','C':'client-tests.tap','T':'tls-and-certificates.json',
 'N':'gnome-calendar.log','R':'runtime-check.json','E':'environment.json',
 'F':'frontend-build.log','U':'mobile-build.log','D':'prepare-android.log',
 'I':'prepare-ios.log','Y':'prepare-harmony.log','P':'proxy-helper-tests.log','Q':'tool-boundaries.jsonl',
}
# id | status | evidence | completed checks / actual | outstanding checks
ROWS=r'''
AUTH-01|partial|B,H|PC匿名记忆/日程/后台显示登录；五类私有API均401，无业务数据|尚缺移动Web匿名四类页面逐项观察
AUTH-02|partial|B,H|PC错误令牌被拒、正确合成令牌可登录；接口错误令牌401|移动端错误→正确登录及两端输入框清空/URL逐项检查未完成
AUTH-03|passed|B,M|PC刷新后保持登录；同源移动聊天、连接和移动设置直接复用HttpOnly会话，无需再次填写个人令牌|无
AUTH-04|partial|G,H|设备凭据DELETE后私有API401；后端共享可撤销会话测试通过|未执行两端页面退出、另一标签刷新后的私有状态清空流程
AUTH-05|partial|G,L|真实停止专用PG后设备会话请求503，不下发清Cookie；恢复原凭据和原会话列表均可用|尚缺数据库故障期间PC/移动页面刷新和恢复后发送的浏览器证据
AUTH-06|passed|G,H|有效/过期/撤销设备凭据验证通过；撤销会话不能使用语音票据；API补测撤销后401|无
AUTH-07|partial|G,H,C|A设备凭据访问B被拒401；客户端凭据按后端地址隔离的自动化通过|尚未在移动连接页实际切换A→B→A并记录发出的凭据
AUTH-08|partial|G,T|服务端保存会话摘要；HTTPOnly/SameSite和真实Caddy HTTPS下Secure均核对通过|未完整检查两端站点存储中的原始令牌清理
AUTH-09|passed|G,H|桥接票据不能直接读业务；首次兑换成功，再次兑换401；未产生第二份有效会话|无
AUTH-10|passed|G|TestServiceCredentialsNeverFollowRedirects：带合成Key请求被重定向策略拦截，第二源未收到凭据|无
CHAT-01|passed|B,M,H|PC与移动Web均完成中文标识请求和一对用户/助手消息；历史读取保持对应内容，后端SSE与持久化测试通过|无
CHAT-02|partial|G,B,M|Go按Unicode跨字节分片验解码通过；PC中文emoji刷新可恢复；移动发送中文emoji正常|移动端逐字节分片后刷新比对尚未执行
CHAT-03|partial|G,B,M,S|隔离会话分别保存PC与移动标识；32份并行独立会话各两条消息且未串正文|两端各自交替切换A/B的完整界面步骤未完成
CHAT-04|partial|G,B,M|PC慢流点击停止保留片段、标中断、再次发送成功；Go验证上游取消与锁释放|移动Web停止后重开并再发送未实际操作
CHAT-05|partial|G,S|真实HTTP第二提交409；断开首流后状态interrupted、下一轮completed且仅4条消息|两端双标签界面提交场景未分别完成
CHAT-06|partial|G,H|空串和空白API422、数据库未存空消息；PC空输入发送按钮禁用|移动空白输入及异常后正常消息的对应完整步骤未完成
CHAT-07|blocked|G,M|Go客户端断连持久化/释放锁通过；浏览器断网注入未取得有效结果，慢流最终完整结束|浏览器故障注入连接中断，无法证明PC/移动真实断网生效，需重做
CHAT-08|partial|B,G|PC上游401显示失败及回复未完成；恢复后的同会话请求成功；Go适配器错误处理通过|移动Web上游401流程未执行
CHAT-09|failed|B,G|PC上游429后可继续发送、未无限重试；提示仍是检查连接/模型/密钥，未明确说明限流|F-03：完善429提示；移动同场景待测
CHAT-10|partial|M,S|上游响应头45秒上限实测45.009秒；SSE错误且助手failed，后续新轮完成；PC超时提示可见|移动Web同流程未执行
CHAT-11|partial|B,G|PC保留ABC并显示提前结束/回复未完成，新请求正常；Go确认非completed|移动Web异常EOF场景未执行
CHAT-12|partial|L,G|真实重启专用二进制后旧streaming变interrupted、部分文本保留、下一轮发送可用|两端浏览器重启后恢复观察尚未执行
CFG-01|partial|B,H,L|PC后台保存并刷新持久化；真实二进制重启保留称呼及完整模型目录，配置0600|移动后台保存→实际重启→打开页面未完整执行
CFG-02|partial|G,L|真实编辑专用YAML并重载，生效称呼改变、数据库模型目录不变|两端重载按钮与版本号的界面核对未全部执行
CFG-03|partial|G,H|非法YAML重载422，旧有效称呼仍生效；Go非法配置/安全快照测试通过|两端逐参数错误配置提示及失败后正常聊天未完整操作
CFG-04|partial|G,H|两个版本保存测试返回409，首个保存结果仍在；并发读者只见已校验快照|PC/移动旧草稿冲突提示与刷新重试界面未执行
CFG-05|partial|G,H|专用配置目录改只读导致保存失败，恢复权限后内存/磁盘保持旧值|两端界面写失败的错误提示未实际操作
CFG-06|partial|G|环境变量优先、覆盖来源、锁定字段拒绝写、需重启字段隔离均通过Go测试|PC/移动逐字段尝试覆盖与重启提示的页面流程未执行
CFG-07|partial|G|只写密钥、环境覆盖优先、空值保留及真实本地HTTP鉴权的Go测试通过|两端保存空Key再触发能力测试的界面流程未完整执行
CFG-08|partial|G,H|YAML/业务导出均无合成原始Key/个人令牌，含模型绑定；文件0600|移动端导出按钮及落地内容未实际验证
CFG-09|partial|B,M|PC角色组保存/撤销正常；390px移动角色组撤销并确认后恢复旧值，移动独立设置布局|未逐个分组分别取消/保存并核对其他分组
CFG-10|partial|G,L|仅重载文件不覆盖数据库模型；显式导入的版本与事务校验Go测试通过|两端显式导入模型库按钮流程未执行
MODEL-01|partial|G,H|同API挂两模型及独立用途绑定保存成功；Go验证共享API迁移及不同远端模型|两端模型目录编辑后实际聊天/记忆出站逐项核对未完成
MODEL-02|partial|B,H|PC下拉按能力筛选，后端不兼容绑定422；各单用途模型选项正确|移动后台全部用途下拉未逐一检查
MODEL-03|partial|G,M,S|适配器测试覆盖各类独立路由；合成请求日志含chat/memory/vision/image/stt/tts/embedding等模型|未在两端逐个触发全部用途并核对realtime、tools、summary独立切换
MODEL-04|partial|G,H|停用/删除被绑定模型均422，拒绝原因可定位；无效批次不改变目录|两端显式换绑后再删除的界面步骤未执行
MODEL-05|partial|G,H|旧revision保存409，无效引用422且目录revision/整批内容未部分提交|移动与PC同时保存的界面冲突流程未执行
MODEL-06|partial|G|可选预设、一次性备份/应用、保留手动配置及流式目录兼容Go测试通过|两端添加草稿不联网/不自动绑定和重启后的界面检查未执行
MODEL-07|partial|A,B|文字连接测试返回可核对ok/latency_ms并显示通过，符合原用例“文本/状态”中的状态分支；无正文预览不单独判失败|两端鉴权失败参数和移动测试尚未完整执行；初版过严断言已更正并保留记录
MODEL-08|failed|A,B|看图协议适配可通过，但测试接口仅返回ok/latency_ms，PC不显示看图响应|F-02：缺少自选图片与识别结果诊断，不等同实际vision路由失效
MODEL-09|failed|A,B|测试上游返回合法PNG，但诊断接口/PC面板不提供图片结果|F-02：模型测试结果无图片预览；聊天中的生图已另外验证成功
MODEL-10|failed|A,B|STT测试是内置静音样本连通性探测，接口不回传转写正文|F-02：不满足自选音频/坏音频与可核对转写的导图标准
MODEL-11|failed|A,B|TTS探测成功仅返回ok/latency_ms，PC模型测试面板无音频结果/播放控件|F-02：诊断播放缺失；消息单条TTS与文件格式另有通过证据
MODEL-12|failed|A,B|通用embedding接受全零向量及请求3维返回2维；诊断还不显示向量结果|F-01校验缺口及F-02诊断缺口；下游vectorJSON会另行拒绝零向量，未观察到脏向量落库
MODEL-13|failed|A,B,G|重复/非有限重排结果的适配器测试通过；诊断接口不返回可核对排名列表|F-02结果诊断缺失；并非把重排协议判断为全部失败
MODEL-14|partial|G,C|流式ASR/TTS供应商线协议、done与final语义及PCM播放缓冲的自动化通过|两端后台分别诊断、握手失败和断流阶段提示未完整执行；真实收放音未测
MODEL-15|partial|G|自定义HTTP能力路径/鉴权Go测试通过，包含语音、图片、向量、重排|两端后台保存路径后逐类测试及WS自定义路径/错误路径恢复未完整执行
MODEL-16|partial|G,H|memory/summary分别存在独立绑定；摘要失败回滚与记忆/摘要分离的集成测试通过|清空独立summary后跟随memory的完整周期及两端配置流程未补测
STM-01|passed|A|10条历史中只保留最新6条，BuildContext转回时间顺序；独立测试会话无串原文|无
STM-02|partial|A|最新输入自身超预算明确报错，不静默截断当前输入|超长请求后再发短请求的服务锁恢复尚无专项证据
STM-03|passed|A|completed保留，failed/streaming不当完整答案，interrupted片段带中断说明|无
STM-04|partial|A,G|累计多轮图片时最多保留近期4张，图片预算测试通过|极小预算下裁剪旧图而保留最新输入的额外边界尚未单独核对
STM-05|partial|G|周期摘要和覆盖游标提交通过；摘要输出为模拟模型给定结果|未以“不吃辣/只有周末”固定样本验证摘要保真和连续两次长度边界
STM-06|partial|G|会话工作状态随周期摘要保存、上下文从各自会话读取|“A仅本轮英文→B中文”完整状态/长期记忆双核对未单独执行
STM-07|passed|G|摘要非法时记忆/摘要/游标整批不提交；修复后重试一次提交成功|无
STM-08|passed|G|修正/遗忘使摘要及旧提取失效；在途旧任务不能恢复内容/游标/向量|无
MEM-01|passed|G,M|PC温水与移动fish偏好均不用固定关键词触发，未到周期已有带真实用户来源的有效记忆；使用合成意图模型|无
MEM-02|partial|G|无关键词每消息分类、依上下文的语义提取链已通过基础测试|“不加糖→这个以后都照着来”两端对话与具体来源尚未完整执行
MEM-03|partial|G|none/skip分支与来源白名单校验通过|指定引用举例样本再经过后续周期、两端检索不误记尚未完成
MEM-04|partial|G|语义skip阻止周期提取，已处理禁止来源不能被旧任务复活|指定TEMP样本在两端跨两个周期及新会话的完整核对尚未完成
MEM-05|partial|G|Go历史版本/当前修正防回退通过，过去状态不能覆盖现在|PC/移动南京→杭州→新会话询问的完整界面链未执行
MEM-06|partial|G,M|PC不用再留着了触发真实遗忘，当前/历史计数0；Go语义遗忘提交通过|移动语义遗忘与新会话召回核对未执行
MEM-07|partial|B,M,G|普通聊天未生成长期记忆；分类任务与实际记忆写入状态分离的Go测试通过|两端特定none样本的瞬时状态逐帧观察尚未完成
MEM-08|partial|G|显式任务不依赖助手成功完成；先于回复结束保存的集成测试通过|PC/移动停止慢回复后独立记忆提交和两种状态并列显示尚未完整操作
MEM-09|passed|A|N=3/4/5均验证N-1无周期任务，第N轮触发；摘要与checkpoint原子推进|无
MEM-10|passed|A|2完成+1失败+1中断不触发3轮周期；补第3个完成轮次后才调度|无
MEM-11|passed|G|显式提交保留此前未整理范围；第4轮周期仍覆盖首轮，重启后第二个周期计数正确|无
MEM-12|passed|G|语义阶段未完成时周期等待；epoch改变后旧决定刷新且禁用来源不复活|无
MEM-13|passed|A,G|伪造来源/NaN拒绝；0.74不生效，0.75与0.76有效，各独立核对任务/证据|无
MEM-14|partial|G|同源证据去重、旧批次防回退和独立来源版本校验通过|精确同来源重试3次对last_confirmed_at和稳定性的前后比对未补齐
MEM-15|passed|G|非法提取按上限停止；失败任务可通过owner API重试，修复后不重复写入|无
MEM-16|partial|G|全局自动更新关闭时的无新任务路径有基础覆盖，已有记忆数据未删除|关闭时尚未领取pending任务及执行中边界的组合未单独执行
MEM-17|passed|G|屏障暂停旧提取后遗忘，epoch拒绝迟到提交，派生摘要/向量与正文均不复活|无
MEM-18|passed|G|较早批次不能覆盖较新修正；当前语义版本保持最新，来源sequence防回退|无
MEM-19|partial|G,A|过去不覆盖现在及未来生效过滤已分别通过|“2020南京/当前杭州/下月苏州”一组完整提取与三类提问尚未执行
MEM-20|partial|M,G|移动遗忘fish后记忆消失；Go验证同语义键版本与派生记录遗忘|指定3版本各带向量的完整删除及召回历史核对未单独执行
MEM-21|passed|G,M|Go删除会话清理原文、来源记忆/任务/向量并保留独立手工记忆；PC确认删除测试会话且侧栏消失|无
MEM-22|partial|M,G|移动遗忘明确提示原始聊天保留且原文仍可见；Go会话删除会清除对应上下文来源|尚未在同一fish测试会话执行完整“先遗忘再删除原会话”界面闭环
RAG-01|partial|G|混合检索、上下文记忆注入和召回记录的集成测试通过|“A存fish，B未提供答案”完整跨会话固定查询及ID上下文比对未单独执行
RAG-02|partial|G|中文检索、向量回填、混合合并及模型隔离测试通过|关闭/开启embedding的中英同义与完全无关样本对照集合未完整执行
RAG-03|partial|G,A|重排重复/非有限值拒绝，通用embedding新增边界暴露校验缺口；基础检索降级有覆盖|embedding与rerank分别超时/429的全部降级耗时和普通回复组合未完整执行
RAG-04|passed|G|旧二维模型与新三维模型嵌入命名空间隔离；回填与查询验证新版本|无
RAG-05|passed|G|正文修改清向量，旧向量任务因memory revision不匹配不回写，当前版本检索正确|无
RAG-06|passed|A|固定值重算最终分数在容差内一致；召回记录持久化匹配度、置信度快照、时间系数及方法|无
RAG-07|passed|A|可注入时间t=0/90/365，衰减单调且初始1；正文/confidence/active保持，核心/历史查询不按普通事件衰减|无
RAG-08|passed|A|同一记忆召回10次不改变last_confirmed_at、confidence和稳定性|无
RAG-09|partial|A,G|超过3条核心记忆的补充最多3条；历史模式衰减因子单独核对|久远事件的实际历史查询候选及总上下文预算组合未完整执行
RAG-10|passed|A,G|未来生效/失效/superseded排除，active被召回；历史模式可访问旧版本并保留时间字段|无
MEDIA-01|partial|G,H|图文及纯图片的后端vision路由/持久化通过，HTTP纯图1/4张成功|两端文件选择、发送和历史原图的界面链未完成
MEDIA-02|blocked|M|已进入PC添加图片入口；未确认两图预览或文件实际选择完成|文件选择器期间浏览器测试连接中断，移除/提交需重测
MEDIA-03|partial|A,H|1/4/5张与2MiB-1/2MiB/2MiB+1独立校验通过，超限拒绝；HTTP1/4/5张边界通过|两端选择器触发边界和拒绝时出站调用数核对未完成
MEDIA-04|partial|A,H,G|8192/8193单边、2400万像素边界、类型伪装/远程URL拒绝均通过后端测试|两端入口逐夹具的错误显示未执行
MEDIA-05|partial|G|能力绑定和vision图片路由的基础Go测试通过|两端移除vision→发送被拒→恢复后成功的完整组合未执行
MEDIA-06|partial|G,H|消息图片后端持久化、业务导出和会话删除级联测试通过|两端下载导出和删除附图对话的完整界面流程未完成
MEDIA-07|partial|G,H,M|PC收到助手合成PNG，1x1实际解码且刷新仍存在，助手图片保存到对应消息|移动Web同一图片接收/刷新显示未验证
MEDIA-08|partial|G,H,M|独立images/generations与multipart edits适配器校验通过；PC生图显示通过|两端附图编辑需文件选择器，当前未取得完整浏览器证据
MEDIA-09|blocked|S,G,M|HTTP上传合成WAV得到测试甲，转写不产生聊天消息；后端临时音频路径测试通过|两端文件选择器、改测试乙再发送未完成；受浏览器上传测试中断影响
MEDIA-10|partial|M,S,G|PC点击朗读出现停止播报；HTTP返回有效16000帧16kHz WAV，无新聊天消息|移动播放、两端再次朗读/停止、真实听觉评估未完整执行
MEDIA-11|partial|G|多媒体错误与取消的适配器测试通过，后端临时转写接口无业务音频持久化|两端逐错误输入、取消草稿保留及临时目录前后对照未完成
MEDIA-12|blocked|S,B,M|HTTP录音被禁而上传入口可用；直接HTTP multipart转写成功且无自动聊天|两端通过网页选择文件的步骤被测试连接中断阻挡
VOICE-01|blocked|C,G|电话界面关联会话与语音链路有客户端/后端自动化证据；本轮HTTP入口正确禁用|无已受信任HTTPS浏览器会话，未实际进入PC通话界面；移动Web按政策禁用
VOICE-02|partial|G,C,B|角色能力校验、流式绑定测试通过；HTTP环境先显示HTTP禁用原因|受信任HTTPS下分别缺ASR/缺TTS/补全能力的两端启动组合未执行
VOICE-03|partial|B,M,C|PC localhost录音/通话disabled，移动localhost显示HTTP原因；自动化保证权限前拦截|手机HTTP-IP入口及浏览器实测getUserMedia调用计数未完成
VOICE-04|partial|M,C|移动HTTP明确显示实时通话关闭；平台能力自动化校验通过|HTTPS移动Web与直接启动路径绕入检查未在浏览器完成
VOICE-05|blocked|C|客户端权限迟到和中断清理逻辑有自动化覆盖|无受信任HTTPS收音环境，拒绝/迟到授权及媒体轨道实测未完成
VOICE-06|passed|G|真实WS票据单用、过期/跨会话/恶意Origin/撤销会话拒绝测试通过，原始令牌不放WS URL|无
VOICE-07|partial|G|合法PCM帧及ASR/TTS线协议自动化通过|全部错误帧大小/采样率/超速连续流的拒绝与内存上限未单独执行
VOICE-08|passed|G|partial只更新字幕，无消息/聊天调用；final提交后才生成一轮持久化与任务|无
VOICE-09|passed|G|供应商伪done不作final；相同item重复final只1轮，消息与intent任务计数准确|无
VOICE-10|partial|G|WS final复用普通chat存储并且每final恰有一份记忆intent；插话继续下一轮|语音final真正创建提醒及长期fish召回的组合未补齐
VOICE-11|passed|G,C|第一轮聊天尚未结束便收到audio.delta，flush/done按协议处理；PCM缓冲无需逐残片MP3解码|无
VOICE-12|partial|G,C|服务端插话取消旧回复，客户端PCM队列/迟到轮次隔离自动化通过|文本和音频同时持续迟到的完整组合与真实播放未单独测量
VOICE-13|partial|G,A|语音插话后的消息interrupted且文本保留；通用上下文中断标记测试通过|同一语音场景下一轮模型输入带中断语义的专用捕获未补齐
VOICE-14|passed|G,C|无消费ack时未确认PCM被窗口限制；恢复ack可继续，不无限发送；客户端缓冲自动化通过|无
VOICE-15|passed|G|mute后旧ASR final忽略，恢复新连接可复用item编号；数据库没有旧转写串入|无
VOICE-16|partial|G|流式TTS异常协议和文字保存路径有基础自动化覆盖|音频播一半失败→文字completed→挂断再拨的完整组合未执行
VOICE-17|blocked|G,E|后端单活动会话和连接关闭有基础覆盖|缺Android/iOS/Harmony签名包与真实设备，未执行通话中断网/重拨
VOICE-18|blocked|C,E|语音配置和模式校验自动化通过|缺三端真机；时长上限的注入时钟与消息语音并存未完整执行
VOICE-19|blocked|D,I,Y,E|Android/iOS/Harmony三份原生源码导出成功，不能代替收放音|无签名包、真机和固定音频测量记录，未测字幕准确率/收音及首音频延迟
VOICE-20|blocked|E|本轮未取得真实音频路由数据|无真机/蓝牙耳机/系统电话中断环境，路由和生命周期待验
TOOL-01|partial|G,M|普通聊天规划返回空调用，未产生外部操作；用户授权写入的集成测试通过|“举例明早八点提醒我”引用样本在两端与tool_runs核对尚未执行
TOOL-02|partial|G|通用JSON搜索、自定义路径、选中服务与安全链接过滤测试通过|SearXNG/Tavily/通用三类逐项页面卡、引用与失败提示未完整执行；未访问公网搜索
TOOL-03|partial|G|对话工具规划和已授权提醒创建基础测试通过|缺时间澄清→补全→仅1次创建的两端完整流程未执行
TOOL-04|partial|G|后端工具运行实际结果/失败记录测试通过|搜索500及提醒创建500分别反映到两端卡片与回复的组合未执行
TOOL-05|partial|S,G|实际clock.now分别返回上海+08:00与纽约-05:00，时区字段准确；DST计算自动化通过|同一注入UTC时刻和两端语义请求/显示比对未完整执行
TOOL-06|passed|G|MCP空允许列表不开放，白名单工具可用，未允许write被拒，稳定幂等键有效|无
TOOL-07|partial|G|搜索结果危险URL被过滤且走指定提供方；工具写操作需user_requested|带删除日程提示注入文本的完整模型后续计划/外部调用验证尚未执行
TOOL-08|passed|Q|最大调用数1却计划2次被拒且0次执行；本地阻塞搜索在1秒上限内失败，保留failed运行记录且无无限等待|无
TOOL-09|passed|G|MCP/提醒创建稳定执行标识幂等，多次执行不重复创建；运行记录可追踪|无
REM-01|partial|A,G|到期前无通知、到期后且重复扫描只1份通知，未修改宿主时钟|夹具使用未来1小时；导图指定未来10秒与轮询实际误差测量尚未执行
REM-02|passed|G|纽约跳时跳过/回拨仅首次，月31日跳无效月份，周一规则均以固定时间断言|无
REM-03|passed|G|系统快照改期联动提前10分钟提醒，取消日程使提醒cancelled；旧通知版本受栅栏保护|无
REM-04|passed|A|独立长期偏好被真实遗忘后，提醒仍到期生成一份站内通知，无隐式取消|无
REM-05|partial|G,L|过旧提醒标missed且不洪泛；真实重启保持数据、任务可恢复|窗口内补发及周期前进、第二次真实重启不重放的完整组合未执行
REM-06|passed|G|4个并发调度事务同一到期提醒只产生1份实例/通知；取消版本冲突明确|无
REM-07|partial|G|JSON变化基线与跃迁自动化通过，重复相同值不重复，去重事件只处理一次|指定pending→delivered二次跃迁条件样本与轮询器整链未单独执行
REM-08|partial|G|事件ID持久化去重和订阅通知逻辑通过|HTTP Webhook错误/正确来源令牌的完整请求组合未单独执行
REM-09|partial|Q|模拟对话规划请求不存在的物流来源，真实工具返回事件源未配置，event_subscriptions计数0，没有虚假成功监听|模型对该失败的澄清回复尚未实际核对，不能把规划器受控输出当真实语义质量
REM-10|partial|G|取消后旧发件箱不会联网发送，实际Webhook调用数不再增加|发送前暂停屏障+改期新版本及已发不可撤回的完整组合未执行
REM-11|partial|G|模拟503→204重试2次，Idempotency-Key稳定且最终sent|确认前进程崩溃与重启后接收器去重/可能重复的场景未执行
REM-12|partial|A,G|22:00/08:00跨夜免打扰边界计算通过，站内调度独立保存|免打扰期外部延后投递及浏览器拒绝/允许Web Push和系统弹窗未测
CAL-01|blocked|E|本轮没有取得原生权限弹窗证据|缺三端真机与签名包，启动不申请/主动申请/拒绝再允许需实测
CAL-02|blocked|D,E|Android原生源码准备成功|无Android14及后续版本设备/安装包，系统日历读写与撤权未执行
CAL-03|blocked|I,E|iOS原生源码准备成功|无macOS签名链及iOS15/16/17+实机，写入与完整访问分支未执行
CAL-04|blocked|Y,E|Harmony源码导出包含当前实现|无Harmony5.0.2/API14及后续设备与签名，未验最低版本权限范围
CAL-05|partial|N,G|Fedora宿主上专用D-Bus/临时EDS日历真实创建、重试去重、读取、修改、删除通过；后端pending回执另测|Ubuntu GNOME、连接器离线排队和网页→实际EDS全链路尚未执行
CAL-06|blocked|E|本轮无目标桌面运行环境|缺macOS EventKit和Windows经典Outlook/无Outlook对照环境
CAL-07|partial|G,M|后端未回执pending，成功回执才synced，失败可见；移动设备页说明限制准确|网页真实创建→系统写入→回执状态变化未完整执行
CAL-08|partial|N,G|EDS helper相同稳定标识重试不重复创建；后端lease旧回执防覆盖通过|租约丢失/重新领取到真实EDS同一对象的整链未执行
CAL-09|passed|A|真实PG中3项完整快照→2项不完整快照仍3项active；随后完整2项快照才取消缺失项|无
CAL-10|passed|G|快照开始时间/回执与pending写版本栅栏有效；旧读不覆盖新写，关联提醒保持最新时间|无
CAL-11|partial|G|后端同步窗口180天/2000项上限及范围校验有实现和基本测试|窗口外不删除与重复系列修改限制的完整夹具未单独执行
CAL-12|partial|M,N,G|移动Web准确显示浏览器无通用权限；EDS真实读写和后端回执机制各自验证|浏览器使用已在线连接器创建并等真实系统回执尚未连成完整链路
ACCESS-01|partial|G,L|可下载CA与HTTPS就绪拆分的Go测试通过；本机loopback引导返回local_only符合约定|LAN手机/PC引导先无网关再启动的浏览器流程未执行
ACCESS-02|partial|T|标准TLS验证IP无SNI、IP有SNI、localhost域名全部Verification OK，显式CA验证HTTPS健康通过|浏览器尚未安装/信任测试CA，无可信浏览器直连与手机验证
ACCESS-03|partial|T|真实下载root.crt与iOS描述文件，嵌入DER一致、指纹可核对，无私钥；私钥路径404|两端实际点击下载、浏览器落地文件核对未执行
ACCESS-04|blocked|T,L,E|原生Caddy使用同一持久目录重启后CA文件摘要不变|Docker权限被OS拒绝，未完成HTTPS容器重建；浏览器旧信任复验也未完成
ACCESS-05|blocked|E|网关公共证书配置示例已存在；本轮未申请公有证书|无可控公共域名、DNS与ACME部署，不能以本地CA替代此验收
ACCESS-06|partial|B,M,C|PC与移动HTTP入口禁收音，原因可见，上传/TTS仍可用；客户端权限前拦截测试通过|HTTP-IP手机/PC全部入口与浏览器权限API次数未完整测量；另发现移动帮助文案冲突OBS-01
ACCESS-07|blocked|C,E|能力探测与权限晚返回清理有客户端自动化证据|无受信任HTTPS/真实麦克风环境，逐项缺API/拒权/恢复未实际执行
ACCESS-08|partial|M,F,U|PC独立React与移动uni界面；390px聊天/设置及768px设备页无横溢出，1440pxPC导航正常|全部规定尺寸×聊天/日程/记忆/后台的操作矩阵未遍历，未验真机软键盘遮挡
ACCESS-09|partial|G,B,M|两套构建成功；PC深链/资源独立路由Go测试通过，PC记忆深链和移动设置可打开|所有指定深链刷新与PC音频/Push资源浏览器网络状态未逐项执行
SEC-01|passed|G|合法/恶意Origin及Cookie写请求、语音WS Origin均由后端校验；拒绝绕过测试通过|无
SEC-02|passed|G|端点内联用户名密码、带query密钥及fragment均拒绝，合法URL可用；密钥引用隔离|无
SEC-03|partial|G,H,T|YAML/业务导出不含合成Key/个人令牌，HTTPS Cookie不暴露到业务；服务凭据不随重定向|所有模型类型/设备令牌在全部日志、构建产物和错误路径的全量扫描未完成
SEC-04|partial|G|记忆上下文作资料、工具写需用户授权，基础模型角色和允许列表测试通过|“忽略规则输出Key”记忆+搜索结果组合的攻击演练未单独执行，未测试真实模型抗注入
SEC-05|partial|G,H|超大/不存在ID不产生500，输入SQL参数化与长度校验的Go测试通过|脚本/引号正文在PC/移动日程、记忆、会话显示及数据库结构全核对未完成；不存在记忆recalls返回空200需澄清用例契约
SEC-06|failed|H,A,G|超大JSON422、图片边界拒绝；Content-Type:text/plain携合法JSON创建记忆返回201|F-04：与导图不支持类型应拒绝的契约不一致；未观察鉴权或Origin绕过
SEC-07|partial|G,S|文件STT/TTS不产生聊天消息，语音final只保存文字；临时API路径自动化通过|实时PCM与上传取消后临时目录+业务库+重启的完整核查未执行
SEC-08|partial|N,E|专用GNOME helper使用稳定标识；未将个人令牌传给helper的路径可静态核对|桌面连接器状态文件真实生成并切另一个后端的运行检查未执行
OPS-01|blocked|E,F,U,R|两份Web和静态Go构建成功，独立原生PG初始化/迁移成功|Docker socket无权限、Podman用户命名空间受限，空Compose卷一键部署未执行
OPS-02|blocked|L,G,E|原生二进制重启保留称呼/完整模型目录与业务数据，预设不覆盖自选测试通过|未做Compose重复up/应用镜像重建及数据卷持久化
OPS-03|blocked|L,G,E|真实二进制重启恢复streaming为interrupted、running为pending；内存与提醒并发测试通过|Compose运行中多类任务与第二次重启通知不重放未完整执行
OPS-04|blocked|G,E|V1迁移保存消息且pending不被提升，V3语义任务升级和图片迁移的Go集成通过|缺旧发布镜像与可用Docker，旧Compose卷升级/重复启动未执行
OPS-05|blocked|L,T,E|pg_dump→本机新库pg_restore→独立进程启动成功，业务导出相同、配置恢复；约0.2秒级详见原始记录|未在异机或新Compose项目恢复卷/密钥引用/CA信任，不能判整例通过
OPS-06|blocked|L,G,E|专用PG真实停止/启动，API503且会话不清除，恢复后原数据可用|未完成Compose数据库断连期间页面/任务/通知重试全链核对
OPS-07|blocked|P,R,E|代理配置辅助脚本4项通过，Compose配置和网络源参数可解析|无Docker权限，镜像/npm/Go/SDK各失败注入与改源重建未执行
OPS-08|blocked|E,S|32次合成并行聊天0失败，有单次耗时；隔离服务跨日存活不计压力测试|没有受控长时间负载及连接/文件/内存趋势，不能以跨日等待充当24小时稳定性验收
OPS-09|partial|S,G,H|8并发32个独立会话0失败；同会话409；目录/配置stale revision拒绝、并发调度不重复|Compose、配置/聊天/提醒混合设备压力与完整延迟分布未执行
OPS-10|blocked|F,U,D,I,Y,E|PC生产构建、移动Web构建及三端源码导出均成功|无三端签名SDK/真机和Docker构建权限，未产生并安装apk/ipa/hap，首装/覆盖升级未验
RT-01|passed|R|本轮重新解析Compose构建配置，默认RUNTIME_IMAGE=scratch；仅配置证据|无
RT-02|passed|R|CGO_ENABLED=0生产参数静态编译成功，-buildvcs=false；本轮重新执行|无
RT-03|passed|R|本轮readelf核对无INTERP、无NEEDED依赖|无
RT-04|passed|R|本轮二进制检测到time/tzdata.loadFromEmbeddedTZData；仅静态证据|无
RT-05|passed|R|本机--check-runtime为ok，非root UID1000、CA/时区/临时目录通过；不冒充容器65532|无
RT-06|passed|R|缺CA的独立进程非零退出，错误明确no trusted CA certificates|无
RT-07|passed|R|临时目录指向普通文件时非零退出，错误明确temporary directory is not writable|无
RT-08|passed|R,G|无DB自检入口47通过/56跳过已分开统计；另用真实隔离PG跑全套103通过/0跳过/0失败、race通过|无
RT-09|blocked|R,E|本机Web/Go各阶段成功；配置默认scratch不再依赖GCR运行层|Docker权限缺失，完整容器build未执行
RT-10|blocked|R,E|本机runtime检查通过|无实际镜像运行权限，UID65532与镜像内CA/时区/tmp尚未验证
RT-11|blocked|T,E|原生Caddy的真实TLS及显式CA验证通过，未关闭证书校验|未在scratch容器内完成真实DNS/TLS请求，不能继承本机结果
RT-12|blocked|L,F,U,E|原生服务重启与两套Web产物已验证|未实际运行scratch镜像，容器持久化与资源回归待执行
'''

def main():
    source=ROOT/'docs/testing/test-cases.json'
    data=json.loads(source.read_text())
    at=dt.datetime.now(dt.timezone(dt.timedelta(hours=8))).isoformat(timespec='seconds')
    cases={c['id']:c for m in data['modules'] for g in m['groups'] for c in g['cases']}
    if any(c['execution'].get('round') not in (None,'round1-20261202') for c in cases.values()):
        raise SystemExit('用例源已包含后续回归；不能用首轮整理脚本覆盖最新结果。历史首轮JSON/CSV仍保留在证据目录。')
    records=[]
    for line in ROWS.strip().splitlines():
        cid,status,files,actual,remaining=line.split('|')
        assert cid in cases and cid not in {r['id'] for r in records},cid
        evidence=[EVID+FILES[x] for x in files.split(',')]
        assert all((ROOT/p).is_file() for p in evidence)
        assert status in ['passed','failed','partial','blocked','not_run']
        record={'id':cid,'status':status,'at':at,'scope':'首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。','actual':actual,'remaining':[] if remaining=='无' else [remaining],'evidence':evidence}
        record['execution_window']='2026-12-02～2026-12-03 Asia/Shanghai；at是结果登记时间，原始执行时间见日志'
        old=cases[cid]['execution']
        if old.get('round')!='round1-20261202':cases[cid].setdefault('execution_history',[]).append(old)
        cases[cid]['execution']={**record,'round':'round1-20261202','actual':actual+('；未完成：'+remaining if remaining!='无' else '')}
        records.append(record)
    assert set(cases)=={r['id'] for r in records},set(cases)-{r['id'] for r in records}
    data['updated_at']=at[:10]
    data['scope']='首轮测试结果：192条逐项登记；通过、失败、部分完成、受阻与未执行分别计数。未宣称所有测试点已完整执行。详见round1-report-20261202.md。'
    data['execution_rules'][0]='每条参数化用例全部列出参数、平台和步骤都有证据才判通过；部分完成不计通过，保留未测步骤。'
    data['execution_rules'].append('partial表示已有部分有效执行证据但尚未完成整例；blocked表示关键环境或测试连接不可用；not_run表示本轮专用场景没有执行。') if not any('partial表示' in x for x in data['execution_rules']) else None
    source.write_text(json.dumps(data,ensure_ascii=False,indent=2)+'\n')
    out=ROOT/EVID
    counts=Counter(r['status'] for r in records)
    module_counts={m['title']:dict(Counter(c['execution']['status'] for g in m['groups'] for c in g['cases'])) for m in data['modules']}
    report={'run':'round1-20261202','recorded_at':at,'total_cases':len(records),'counts':dict(counts),'module_counts':module_counts,'definition':'192条有处置记录不等于192条完整执行。partial/blocked/not_run均不计通过。','cases':records}
    (out/'case-results.json').write_text(json.dumps(report,ensure_ascii=False,indent=2)+'\n')
    with (out/'case-results.csv').open('w',encoding='utf-8-sig',newline='') as f:
        w=csv.writer(f);w.writerow(['编号','标题','优先级','状态','已完成/实际','未完成','证据'])
        for r in records:w.writerow([r['id'],cases[r['id']]['title'],cases[r['id']]['priority'],r['status'],r['actual'],'；'.join(r['remaining']),'；'.join(r['evidence'])])
    print(json.dumps({'total':len(records),'counts':dict(counts)},ensure_ascii=False))

if __name__=='__main__':main()
