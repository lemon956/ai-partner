<?xml version='1.0' encoding='utf-8'?>
<map version="1.0.1">
  <node TEXT="个人陪伴助手 · 详细测试用例" ID="TEST_CASES_ROOT">
    <node TEXT="阅读与执行规则" ID="N_2" FOLDED="true">
      <node TEXT="每条参数化用例全部列出参数、平台和步骤都有证据才判通过；部分完成不计通过，保留未测步骤。" ID="N_3" />
      <node TEXT="记录构建标识/环境/时间/输入/实际输出/证据，区分模拟上游、本机、容器与实机。" ID="N_4" />
      <node TEXT="历史P0结果仅作参考；细化用例含额外条件时不继承整项通过。" ID="N_5" />
      <node TEXT="破坏性、故障注入、时间推进和并发场景使用隔离环境；此文件没有授权改动正式数据。" ID="N_6" />
      <node TEXT="真实性能/语义/音质用固定样本报告原始测量；没有测量的数据不填虚构阈值。" ID="N_7" />
      <node TEXT="partial表示已有部分有效执行证据但尚未完成整例；blocked表示关键环境或测试连接不可用；not_run表示本轮专用场景没有执行。" ID="N_8" />
      <node TEXT="waived表示用户明确豁免且验收接受；单独统计，不等于执行后实测通过。仅限记录的用例和范围，不扩展到其他未测点。" ID="N_9" />
      <node TEXT="deferred表示用户明确要求后续单独验收；与缺少外部条件的blocked分开统计，不等于通过或用户豁免。" ID="N_10" />
      <node TEXT="2026-12-11 起旧 uni-app x 及移动 Web 工程已退役；带该环境的既有用例保留当时执行事实，不代表当前 Android 原生 UI 通过。新增 ANDUI 专项只覆盖明确记录的离屏原生环境。" ID="N_11" />
      <node TEXT="pc_web：独立React桌面界面；可信HTTPS或安全本机回环HTTP可录音/通话，局域网HTTP禁止收音；仍检查模型、权限和音频API。" ID="N_12" />
      <node TEXT="mobile_web：2026-12-11 已删除 uni-app x 移动 Web；旧 /client/ 返回 410，历史用例和结果只用于追溯。当前不提供独立移动网页。" ID="N_13" />
      <node TEXT="native：当前 Kotlin 原生 Android14/API34 起；旧 iOS/鸿蒙 uni-app x 工程已移除，当前无对应客户端；硬件权限/音频另行实机验收。" ID="N_14" />
      <node TEXT="desktop_calendar：GNOME重点；macOS helper与Windows经典Outlook按实际能力验收；浏览器无通用OS日历权限。" ID="N_15" />
    </node>
    <node TEXT="访问认证与设备凭据（10例）" ID="N_16" FOLDED="true" POSITION="right">
      <node TEXT="登录、共享会话和退出" ID="N_17" FOLDED="true">
        <node TEXT="[P0] AUTH-01 匿名页面与接口隔离 · 部分完成" ID="CASE_AUTH-01" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_19" />
          <node TEXT="前置条件" ID="N_20" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_21" />
            <node TEXT="2. 准备正确/错误测试令牌，浏览器清除本测试站点登录态。" ID="N_22" />
          </node>
          <node TEXT="操作步骤" ID="N_23" FOLDED="true">
            <node TEXT="1. 匿名依次打开四类页面" ID="N_24" />
            <node TEXT="2. 直接请求对应受保护 API" ID="N_25" />
          </node>
          <node TEXT="预期结果" ID="N_26" FOLDED="true">
            <node TEXT="1. 要求身份验证且无私有内容" ID="N_27" />
            <node TEXT="2. 受保护接口返回 401，错误体不带历史消息或密钥" ID="N_28" />
          </node>
          <node TEXT="证据要求" ID="N_29" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_30" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_31" />
          </node>
          <node TEXT="测试数据：聊天、记忆、日程、后台及对应 API" ID="N_32" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_33" />
          <node TEXT="执行记录：部分完成" ID="N_34" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_35" />
            <node TEXT="实际结果：PC匿名记忆/日程/后台显示登录；五类私有API均401，无业务数据；未完成：尚缺移动Web匿名四类页面逐项观察" ID="N_36" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_37" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/browser-initial-observations.json" ID="N_38" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/api-checks.json" ID="N_39" />
            <node TEXT="历史参考（非本例完整通过）：P0-A01" ID="N_40" />
          </node>
        </node>
        <node TEXT="[P0] AUTH-02 错误令牌后可正常登录 · 部分完成" ID="CASE_AUTH-02" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_42" />
          <node TEXT="前置条件" ID="N_43" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_44" />
            <node TEXT="2. 准备正确/错误测试令牌，浏览器清除本测试站点登录态。" ID="N_45" />
          </node>
          <node TEXT="操作步骤" ID="N_46" FOLDED="true">
            <node TEXT="1. 先提交错误令牌" ID="N_47" />
            <node TEXT="2. 再提交正确令牌并检查输入框与地址栏" ID="N_48" />
          </node>
          <node TEXT="预期结果" ID="N_49" FOLDED="true">
            <node TEXT="1. 错误令牌被拒绝" ID="N_50" />
            <node TEXT="2. 正确令牌可登录，输入值清空且不进入 URL" ID="N_51" />
          </node>
          <node TEXT="证据要求" ID="N_52" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_53" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_54" />
          </node>
          <node TEXT="测试数据：错误值 wrong-test-token 与正确测试令牌" ID="N_55" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_56" />
          <node TEXT="执行记录：部分完成" ID="N_57" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_58" />
            <node TEXT="实际结果：PC错误令牌被拒、正确合成令牌可登录；接口错误令牌401；未完成：移动端错误→正确登录及两端输入框清空/URL逐项检查未完成" ID="N_59" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_60" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/browser-initial-observations.json" ID="N_61" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/api-checks.json" ID="N_62" />
            <node TEXT="历史参考（非本例完整通过）：P0-A02" ID="N_63" />
          </node>
        </node>
        <node TEXT="[P0] AUTH-03 同源 PC 与移动 Web 复用会话 · 通过" ID="CASE_AUTH-03" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_65" />
          <node TEXT="前置条件" ID="N_66" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_67" />
            <node TEXT="2. 准备正确/错误测试令牌，浏览器清除本测试站点登录态。" ID="N_68" />
          </node>
          <node TEXT="操作步骤" ID="N_69" FOLDED="true">
            <node TEXT="1. PC 登录后刷新并新开标签" ID="N_70" />
            <node TEXT="2. 进入移动 Web 和后台再回聊天" ID="N_71" />
          </node>
          <node TEXT="预期结果" ID="N_72" FOLDED="true">
            <node TEXT="1. 有效期内保持登录" ID="N_73" />
            <node TEXT="2. 不重复要求原始访问令牌，私有数据可正常加载" ID="N_74" />
          </node>
          <node TEXT="证据要求" ID="N_75" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_76" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_77" />
          </node>
          <node TEXT="测试数据：同源 /、/admin、/client/" ID="N_78" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_79" />
          <node TEXT="执行记录：通过" ID="N_80" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_81" />
            <node TEXT="实际结果：PC刷新后保持登录；同源移动聊天、连接和移动设置直接复用HttpOnly会话，无需再次填写个人令牌" ID="N_82" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_83" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/browser-initial-observations.json" ID="N_84" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/browser-followup-observations.json" ID="N_85" />
            <node TEXT="历史参考（非本例完整通过）：P0-A03" ID="N_86" />
          </node>
        </node>
        <node TEXT="[P0] AUTH-04 退出撤销当前会话 · 通过" ID="CASE_AUTH-04" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_88" />
          <node TEXT="前置条件" ID="N_89" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_90" />
            <node TEXT="2. 准备正确/错误测试令牌，浏览器清除本测试站点登录态。" ID="N_91" />
          </node>
          <node TEXT="操作步骤" ID="N_92" FOLDED="true">
            <node TEXT="1. 标签 A 退出" ID="N_93" />
            <node TEXT="2. 标签 B 刷新并再次请求私有 API" ID="N_94" />
          </node>
          <node TEXT="预期结果" ID="N_95" FOLDED="true">
            <node TEXT="1. 该会话后端失效且接口 401" ID="N_96" />
            <node TEXT="2. 客户端私有状态清空并要求重新验证" ID="N_97" />
          </node>
          <node TEXT="证据要求" ID="N_98" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_99" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_100" />
          </node>
          <node TEXT="测试数据：两个标签共享同一登录 Cookie" ID="N_101" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_102" />
          <node TEXT="执行记录：通过" ID="N_103" FOLDED="true">
            <node TEXT="2026-12-03补测；业务API/PG为实际partner-web-test容器，合成网桥上游；修复后PC/移动Web使用本机新构建资源，非移动实机。整例通过包含历史已验证步骤。" ID="N_104" />
            <node TEXT="实际结果：PC退出后另一PC/移动标签刷新清空私有内容并要求登录；重新登录后移动退出、PC刷新同样失效。匿名私有API401。共享会话撤销后端验证承接历史测试。" ID="N_105" />
            <node TEXT="执行时间：2026-12-03T22:47:19.943741+08:00" ID="N_106" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_107" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/api-checks.json" ID="N_108" />
            <node TEXT="证据：docs/testing/evidence/web-exceptions-20261203/browser-after-fix.json" ID="N_109" />
            <node TEXT="证据：docs/testing/evidence/web-exceptions-20261203/persisted-browser-turns.json" ID="N_110" />
            <node TEXT="证据：docs/testing/evidence/web-exceptions-20261203/database-status-checks.json" ID="N_111" />
            <node TEXT="历史参考（非本例完整通过）：P0-A04" ID="N_112" />
          </node>
        </node>
        <node TEXT="[P0] AUTH-05 数据库故障不伪装成令牌失效 · 部分完成" ID="CASE_AUTH-05" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_114" />
          <node TEXT="前置条件" ID="N_115" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_116" />
            <node TEXT="2. 准备正确/错误测试令牌，浏览器清除本测试站点登录态。" ID="N_117" />
          </node>
          <node TEXT="操作步骤" ID="N_118" FOLDED="true">
            <node TEXT="1. 停止隔离数据库并刷新" ID="N_119" />
            <node TEXT="2. 恢复数据库后刷新和发送消息" ID="N_120" />
          </node>
          <node TEXT="预期结果" ID="N_121" FOLDED="true">
            <node TEXT="1. 故障呈现服务暂不可用/503而不是凭据错误" ID="N_122" />
            <node TEXT="2. 不清除有效 Cookie，恢复后能继续访问原数据" ID="N_123" />
          </node>
          <node TEXT="证据要求" ID="N_124" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_125" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_126" />
          </node>
          <node TEXT="测试数据：已登录 Cookie、可停止的独立数据库" ID="N_127" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_128" />
          <node TEXT="执行记录：部分完成" ID="N_129" FOLDED="true">
            <node TEXT="用户本机终端执行固定partner-web-test运维脚本；助手核对落盘结果并只读检查健康、清理及两套Web主脚本哈希。非本工具Docker执行，未重跑故障注入或浏览器交互。" ID="N_130" />
            <node TEXT="实际结果：承接先前专用PG故障验证；本批用户在实际Compose测试数据库停止期间，以原设备会话请求私有API得到503而非401，恢复后原凭据读取原记忆成功。" ID="N_131" />
            <node TEXT="执行时间：2026-12-04T01:35:35.193407+08:00" ID="N_132" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_133" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/lifecycle-checks.json" ID="N_134" />
            <node TEXT="证据：docs/testing/evidence/web-test-ops/results.json" ID="N_135" />
            <node TEXT="证据：docs/testing/evidence/web-test-ops-20261204/execution-audit.json" ID="N_136" />
            <node TEXT="证据：docs/testing/evidence/web-test-ops-20261204/post-run-verification.json" ID="N_137" />
            <node TEXT="历史参考（非本例完整通过）：P0-D04" ID="N_138" />
          </node>
        </node>
      </node>
      <node TEXT="设备凭据生命周期" ID="N_139" FOLDED="true">
        <node TEXT="[P0] AUTH-06 凭据过期与撤销 · 通过" ID="CASE_AUTH-06" FOLDED="true">
          <node TEXT="环境：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对" ID="N_141" />
          <node TEXT="前置条件" ID="N_142" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_143" />
            <node TEXT="2. 使用可控时钟和两个独立服务地址，准备测试设备凭据。" ID="N_144" />
          </node>
          <node TEXT="操作步骤" ID="N_145" FOLDED="true">
            <node TEXT="1. 分别请求私有 API" ID="N_146" />
            <node TEXT="2. 用被撤销凭据申请语音票据" ID="N_147" />
          </node>
          <node TEXT="预期结果" ID="N_148" FOLDED="true">
            <node TEXT="1. 仅有效凭据成功" ID="N_149" />
            <node TEXT="2. 过期/撤销请求失败，不能继续新建通话" ID="N_150" />
          </node>
          <node TEXT="证据要求" ID="N_151" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_152" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_153" />
          </node>
          <node TEXT="测试数据：有效、过期、已撤销设备会话各一份" ID="N_154" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_155" />
          <node TEXT="执行记录：通过" ID="N_156" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_157" />
            <node TEXT="实际结果：有效/过期/撤销设备凭据验证通过；撤销会话不能使用语音票据；API补测撤销后401" ID="N_158" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_159" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_160" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/api-checks.json" ID="N_161" />
          </node>
        </node>
        <node TEXT="[P1] AUTH-07 切换后端不串用凭据 · 部分完成" ID="CASE_AUTH-07" FOLDED="true">
          <node TEXT="环境：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对" ID="N_163" />
          <node TEXT="前置条件" ID="N_164" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_165" />
            <node TEXT="2. 使用可控时钟和两个独立服务地址，准备测试设备凭据。" ID="N_166" />
          </node>
          <node TEXT="操作步骤" ID="N_167" FOLDED="true">
            <node TEXT="1. 在 A 登录后切换到 B" ID="N_168" />
            <node TEXT="2. 查看请求目标与凭据并切回 A" ID="N_169" />
          </node>
          <node TEXT="预期结果" ID="N_170" FOLDED="true">
            <node TEXT="1. A 的凭据不发送给 B" ID="N_171" />
            <node TEXT="2. 两个服务的登录和数据状态按地址隔离" ID="N_172" />
          </node>
          <node TEXT="证据要求" ID="N_173" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_174" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_175" />
          </node>
          <node TEXT="测试数据：服务 A、B 使用不同令牌" ID="N_176" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_177" />
          <node TEXT="执行记录：部分完成" ID="N_178" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_179" />
            <node TEXT="实际结果：A设备凭据访问B被拒401；客户端凭据按后端地址隔离的自动化通过；未完成：尚未在移动连接页实际切换A→B→A并记录发出的凭据" ID="N_180" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_181" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_182" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/api-checks.json" ID="N_183" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/client-tests.tap" ID="N_184" />
          </node>
        </node>
        <node TEXT="[P0] AUTH-08 原始令牌不持久保存 · 部分完成" ID="CASE_AUTH-08" FOLDED="true">
          <node TEXT="环境：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对" ID="N_186" />
          <node TEXT="前置条件" ID="N_187" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_188" />
            <node TEXT="2. 使用可控时钟和两个独立服务地址，准备测试设备凭据。" ID="N_189" />
          </node>
          <node TEXT="操作步骤" ID="N_190" FOLDED="true">
            <node TEXT="1. 完成登录并查看站点存储与 Cookie 属性" ID="N_191" />
            <node TEXT="2. 检查后端会话记录" ID="N_192" />
          </node>
          <node TEXT="预期结果" ID="N_193" FOLDED="true">
            <node TEXT="1. 浏览器不把原始令牌写入 localStorage/URL" ID="N_194" />
            <node TEXT="2. Cookie 为 HttpOnly/SameSite，可信 HTTPS 下为 Secure，服务端仅保存会话摘要" ID="N_195" />
          </node>
          <node TEXT="证据要求" ID="N_196" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_197" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_198" />
          </node>
          <node TEXT="测试数据：同源浏览器登录及原生设备注册" ID="N_199" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_200" />
          <node TEXT="执行记录：部分完成" ID="N_201" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_202" />
            <node TEXT="实际结果：服务端保存会话摘要；HTTPOnly/SameSite和真实Caddy HTTPS下Secure均核对通过；未完成：未完整检查两端站点存储中的原始令牌清理" ID="N_203" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_204" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_205" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/tls-and-certificates.json" ID="N_206" />
          </node>
        </node>
        <node TEXT="[P1] AUTH-09 一次性设备桥接令牌 · 通过" ID="CASE_AUTH-09" FOLDED="true">
          <node TEXT="环境：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对" ID="N_208" />
          <node TEXT="前置条件" ID="N_209" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_210" />
            <node TEXT="2. 使用可控时钟和两个独立服务地址，准备测试设备凭据。" ID="N_211" />
          </node>
          <node TEXT="操作步骤" ID="N_212" FOLDED="true">
            <node TEXT="1. 成功兑换一次设备会话" ID="N_213" />
            <node TEXT="2. 重放同一桥接请求" ID="N_214" />
          </node>
          <node TEXT="预期结果" ID="N_215" FOLDED="true">
            <node TEXT="1. 首次取得绑定设备的会话" ID="N_216" />
            <node TEXT="2. 重复兑换被拒绝，不签发第二份有效会话" ID="N_217" />
          </node>
          <node TEXT="证据要求" ID="N_218" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_219" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_220" />
          </node>
          <node TEXT="测试数据：一份有效桥接凭据" ID="N_221" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_222" />
          <node TEXT="执行记录：通过" ID="N_223" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_224" />
            <node TEXT="实际结果：桥接票据不能直接读业务；首次兑换成功，再次兑换401；未产生第二份有效会话" ID="N_225" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_226" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_227" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/api-checks.json" ID="N_228" />
          </node>
        </node>
        <node TEXT="[P0] AUTH-10 认证信息不随跨站重定向泄露 · 通过" ID="CASE_AUTH-10" FOLDED="true">
          <node TEXT="环境：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对" ID="N_230" />
          <node TEXT="前置条件" ID="N_231" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_232" />
            <node TEXT="2. 使用可控时钟和两个独立服务地址，准备测试设备凭据。" ID="N_233" />
          </node>
          <node TEXT="操作步骤" ID="N_234" FOLDED="true">
            <node TEXT="1. 使用带测试密钥的服务请求触发重定向" ID="N_235" />
            <node TEXT="2. 核对第二源收到的请求" ID="N_236" />
          </node>
          <node TEXT="预期结果" ID="N_237" FOLDED="true">
            <node TEXT="1. 请求按策略拒绝跳转或不携带凭据" ID="N_238" />
            <node TEXT="2. 第二源未收到访问令牌或模型 Key" ID="N_239" />
          </node>
          <node TEXT="证据要求" ID="N_240" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_241" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_242" />
          </node>
          <node TEXT="测试数据：模拟服务返回到另一测试源的 302" ID="N_243" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_244" />
          <node TEXT="执行记录：通过" ID="N_245" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_246" />
            <node TEXT="实际结果：TestServiceCredentialsNeverFollowRedirects：带合成Key请求被重定向策略拦截，第二源未收到凭据" ID="N_247" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_248" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_249" />
          </node>
        </node>
      </node>
    </node>
    <node TEXT="文字聊天与流式消息（12例）" ID="N_250" FOLDED="true" POSITION="right">
      <node TEXT="消息生命周期" ID="N_251" FOLDED="true">
        <node TEXT="[P0] CHAT-01 正常 SSE 全链路 · 通过" ID="CASE_CHAT-01" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_253" />
          <node TEXT="前置条件" ID="N_254" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_255" />
            <node TEXT="2. 模拟聊天服务可输出固定文本、慢流和异常流；为每例新建测试会话。" ID="N_256" />
          </node>
          <node TEXT="操作步骤" ID="N_257" FOLDED="true">
            <node TEXT="1. 新建会话并发送标识" ID="N_258" />
            <node TEXT="2. 等待完成后核对历史和数据库" ID="N_259" />
          </node>
          <node TEXT="预期结果" ID="N_260" FOLDED="true">
            <node TEXT="1. 一条用户消息对应一条助手消息" ID="N_261" />
            <node TEXT="2. 状态 completed，页面可继续发送，无重复消息" ID="N_262" />
          </node>
          <node TEXT="证据要求" ID="N_263" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_264" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_265" />
          </node>
          <node TEXT="测试数据：唯一标识 TEST-MAP-CHAT-A，固定回复 你好甲" ID="N_266" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_267" />
          <node TEXT="执行记录：通过" ID="N_268" FOLDED="true">
            <node TEXT="用户启动的独立Compose测试栈，实际容器服务、本机合成模型；当前仅Web，非全量192例重跑。" ID="N_269" />
            <node TEXT="实际结果：实际测试容器上的PC/移动Web均收到中文emoji的一对消息，SSE delta/completed与持久化回归通过；PC刷新历史保持。" ID="N_270" />
            <node TEXT="执行时间：2026-12-03T20:13:50+08:00" ID="N_271" />
            <node TEXT="证据：docs/testing/evidence/web-continuation-20261203/browser-observations.json" ID="N_272" />
            <node TEXT="证据：docs/testing/evidence/web-continuation-20261203/deployed-api-checks.json" ID="N_273" />
            <node TEXT="历史参考（非本例完整通过）：P0-C01" ID="N_274" />
          </node>
        </node>
        <node TEXT="[P0] CHAT-02 Unicode 跨分片解码 · 通过" ID="CASE_CHAT-02" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_276" />
          <node TEXT="前置条件" ID="N_277" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_278" />
            <node TEXT="2. 模拟聊天服务可输出固定文本、慢流和异常流；为每例新建测试会话。" ID="N_279" />
          </node>
          <node TEXT="操作步骤" ID="N_280" FOLDED="true">
            <node TEXT="1. 发送请求并逐字节返回 SSE" ID="N_281" />
            <node TEXT="2. 刷新重新打开该会话" ID="N_282" />
          </node>
          <node TEXT="预期结果" ID="N_283" FOLDED="true">
            <node TEXT="1. 中文与 emoji 无乱码或丢字" ID="N_284" />
            <node TEXT="2. 历史正文与流式完成正文完全相同" ID="N_285" />
          </node>
          <node TEXT="证据要求" ID="N_286" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_287" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_288" />
          </node>
          <node TEXT="测试数据：中文、emoji、换行按 UTF-8 字节拆片" ID="N_289" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_290" />
          <node TEXT="执行记录：通过" ID="N_291" FOLDED="true">
            <node TEXT="2026-12-03补测；业务API/PG为实际partner-web-test容器，合成网桥上游；修复后PC/移动Web使用本机新构建资源，非移动实机。整例通过包含历史已验证步骤。" ID="N_292" />
            <node TEXT="实际结果：两端SSE以1字节HTTP块传输中文/emoji，流式与刷新历史正文完全相同，无重复或乱码；字节级边界/换行解析测试承接历史证据。" ID="N_293" />
            <node TEXT="执行时间：2026-12-03T22:47:19.943741+08:00" ID="N_294" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_295" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/browser-initial-observations.json" ID="N_296" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/browser-followup-observations.json" ID="N_297" />
            <node TEXT="证据：docs/testing/evidence/web-exceptions-20261203/browser-after-fix.json" ID="N_298" />
            <node TEXT="证据：docs/testing/evidence/web-exceptions-20261203/persisted-browser-turns.json" ID="N_299" />
            <node TEXT="证据：docs/testing/evidence/web-exceptions-20261203/database-status-checks.json" ID="N_300" />
            <node TEXT="历史参考（非本例完整通过）：P0-C02" ID="N_301" />
          </node>
        </node>
        <node TEXT="[P0] CHAT-03 会话隔离 · 部分完成" ID="CASE_CHAT-03" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_303" />
          <node TEXT="前置条件" ID="N_304" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_305" />
            <node TEXT="2. 模拟聊天服务可输出固定文本、慢流和异常流；为每例新建测试会话。" ID="N_306" />
          </node>
          <node TEXT="操作步骤" ID="N_307" FOLDED="true">
            <node TEXT="1. 交替发送和切换 A/B" ID="N_308" />
            <node TEXT="2. 核对两份原始历史" ID="N_309" />
          </node>
          <node TEXT="预期结果" ID="N_310" FOLDED="true">
            <node TEXT="1. 消息只出现在对应会话" ID="N_311" />
            <node TEXT="2. 长期记忆共享不被误判为原始消息串会话" ID="N_312" />
          </node>
          <node TEXT="证据要求" ID="N_313" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_314" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_315" />
          </node>
          <node TEXT="测试数据：A/B 会话分别输入唯一暗号" ID="N_316" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_317" />
          <node TEXT="执行记录：部分完成" ID="N_318" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_319" />
            <node TEXT="实际结果：隔离会话分别保存PC与移动标识；32份并行独立会话各两条消息且未串正文；未完成：两端各自交替切换A/B的完整界面步骤未完成" ID="N_320" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_321" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_322" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/browser-initial-observations.json" ID="N_323" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/browser-followup-observations.json" ID="N_324" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/supplemental-api.json" ID="N_325" />
            <node TEXT="历史参考（非本例完整通过）：P0-C03" ID="N_326" />
          </node>
        </node>
        <node TEXT="[P0] CHAT-04 停止长回复并再次发送 · 通过" ID="CASE_CHAT-04" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_328" />
          <node TEXT="前置条件" ID="N_329" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_330" />
            <node TEXT="2. 模拟聊天服务可输出固定文本、慢流和异常流；为每例新建测试会话。" ID="N_331" />
          </node>
          <node TEXT="操作步骤" ID="N_332" FOLDED="true">
            <node TEXT="1. 收到部分文本时点击停止" ID="N_333" />
            <node TEXT="2. 重开会话后发送正常短消息" ID="N_334" />
          </node>
          <node TEXT="预期结果" ID="N_335" FOLDED="true">
            <node TEXT="1. 部分文本保留并标记 interrupted" ID="N_336" />
            <node TEXT="2. 上游取消、发送锁释放，下一轮能完成" ID="N_337" />
          </node>
          <node TEXT="证据要求" ID="N_338" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_339" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_340" />
          </node>
          <node TEXT="测试数据：持续 60 秒的慢流" ID="N_341" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_342" />
          <node TEXT="执行记录：通过" ID="N_343" FOLDED="true">
            <node TEXT="2026-12-03补测；业务API/PG为实际partner-web-test容器，合成网桥上游；修复后PC/移动Web使用本机新构建资源，非移动实机。整例通过包含历史已验证步骤。" ID="N_344" />
            <node TEXT="实际结果：两端60秒慢流收到部分正文后点击停止，重开/刷新保留片段并显示已停止，下一轮成功；上游取消/锁释放承接历史Go验证。" ID="N_345" />
            <node TEXT="执行时间：2026-12-03T22:47:19.943741+08:00" ID="N_346" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_347" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/browser-initial-observations.json" ID="N_348" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/browser-followup-observations.json" ID="N_349" />
            <node TEXT="证据：docs/testing/evidence/web-exceptions-20261203/browser-after-fix.json" ID="N_350" />
            <node TEXT="证据：docs/testing/evidence/web-exceptions-20261203/persisted-browser-turns.json" ID="N_351" />
            <node TEXT="证据：docs/testing/evidence/web-exceptions-20261203/database-status-checks.json" ID="N_352" />
            <node TEXT="历史参考（非本例完整通过）：P0-C04、P0-C05" ID="N_353" />
          </node>
        </node>
        <node TEXT="[P0] CHAT-05 同会话并发提交 · 通过" ID="CASE_CHAT-05" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_355" />
          <node TEXT="前置条件" ID="N_356" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_357" />
            <node TEXT="2. 模拟聊天服务可输出固定文本、慢流和异常流；为每例新建测试会话。" ID="N_358" />
          </node>
          <node TEXT="操作步骤" ID="N_359" FOLDED="true">
            <node TEXT="1. 阻塞第一个流" ID="N_360" />
            <node TEXT="2. 第二个标签提交后释放第一个流" ID="N_361" />
          </node>
          <node TEXT="预期结果" ID="N_362" FOLDED="true">
            <node TEXT="1. 后端返回冲突 409 而不是并发生成" ID="N_363" />
            <node TEXT="2. 不会多写一份重复用户轮次或永久占锁" ID="N_364" />
          </node>
          <node TEXT="证据要求" ID="N_365" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_366" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_367" />
          </node>
          <node TEXT="测试数据：两个标签同时向一个会话发送" ID="N_368" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_369" />
          <node TEXT="执行记录：通过" ID="N_370" FOLDED="true">
            <node TEXT="2026-12-03补测；业务API/PG为实际partner-web-test容器，合成网桥上游；修复后PC/移动Web使用本机新构建资源，非移动实机。整例通过包含历史已验证步骤。" ID="N_371" />
            <node TEXT="实际结果：PC双标签和PC占用+移动提交均拒绝并发，原文保留，取消首流后手动重试成功。持久化仅各1条用户消息，无重复或永久锁；F-06界面误标停止已修复并复测。" ID="N_372" />
            <node TEXT="执行时间：2026-12-03T22:47:19.943741+08:00" ID="N_373" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_374" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/supplemental-api.json" ID="N_375" />
            <node TEXT="证据：docs/testing/evidence/web-exceptions-20261203/browser-after-fix.json" ID="N_376" />
            <node TEXT="证据：docs/testing/evidence/web-exceptions-20261203/persisted-browser-turns.json" ID="N_377" />
            <node TEXT="证据：docs/testing/evidence/web-exceptions-20261203/database-status-checks.json" ID="N_378" />
          </node>
        </node>
        <node TEXT="[P1] CHAT-06 空内容校验 · 部分完成" ID="CASE_CHAT-06" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_380" />
          <node TEXT="前置条件" ID="N_381" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_382" />
            <node TEXT="2. 模拟聊天服务可输出固定文本、慢流和异常流；为每例新建测试会话。" ID="N_383" />
          </node>
          <node TEXT="操作步骤" ID="N_384" FOLDED="true">
            <node TEXT="1. 分别点击发送或直接调用消息 API" ID="N_385" />
            <node TEXT="2. 再提交正常文字" ID="N_386" />
          </node>
          <node TEXT="预期结果" ID="N_387" FOLDED="true">
            <node TEXT="1. 空输入被明确拒绝" ID="N_388" />
            <node TEXT="2. 不产生空消息或模型调用，之后正常发送可用" ID="N_389" />
          </node>
          <node TEXT="证据要求" ID="N_390" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_391" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_392" />
          </node>
          <node TEXT="测试数据：空串、纯空白、无图片" ID="N_393" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_394" />
          <node TEXT="执行记录：部分完成" ID="N_395" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_396" />
            <node TEXT="实际结果：空串和空白API422、数据库未存空消息；PC空输入发送按钮禁用；未完成：移动空白输入及异常后正常消息的对应完整步骤未完成" ID="N_397" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_398" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_399" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/api-checks.json" ID="N_400" />
          </node>
        </node>
      </node>
      <node TEXT="异常、恢复与状态真实性" ID="N_401" FOLDED="true">
        <node TEXT="[P0] CHAT-07 真实断网后恢复 · 部分完成" ID="CASE_CHAT-07" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_403" />
          <node TEXT="前置条件" ID="N_404" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_405" />
            <node TEXT="2. 在隔离浏览器中注入故障，保留上下游请求计数与消息状态。" ID="N_406" />
          </node>
          <node TEXT="操作步骤" ID="N_407" FOLDED="true">
            <node TEXT="1. 只断开被测页面的网络" ID="N_408" />
            <node TEXT="2. 恢复网络并重新打开历史" ID="N_409" />
          </node>
          <node TEXT="预期结果" ID="N_410" FOLDED="true">
            <node TEXT="1. 显示中断/失败而非假成功" ID="N_411" />
            <node TEXT="2. 已保存内容可恢复，没有自动重复发送用户消息" ID="N_412" />
          </node>
          <node TEXT="证据要求" ID="N_413" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_414" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_415" />
          </node>
          <node TEXT="测试数据：慢流已输出部分内容" ID="N_416" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_417" />
          <node TEXT="执行记录：部分完成" ID="N_418" FOLDED="true">
            <node TEXT="2026-12-03补测；业务API/PG为实际partner-web-test容器，合成网桥上游；修复后PC/移动Web使用本机新构建资源，非移动实机。整例通过包含历史已验证步骤。" ID="N_419" />
            <node TEXT="实际结果：本轮对活动SSE在首个delta后物理切断TCP；F-05修复后两端同步已受理消息/部分正文和中断状态，草稿为空，不自动重发；续聊和刷新成功。尚未执行页面全部API长期离线/恢复。" ID="N_420" />
            <node TEXT="执行时间：2026-12-03T22:47:19.943741+08:00" ID="N_421" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_422" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/browser-followup-observations.json" ID="N_423" />
            <node TEXT="证据：docs/testing/evidence/web-exceptions-20261203/browser-after-fix.json" ID="N_424" />
            <node TEXT="证据：docs/testing/evidence/web-exceptions-20261203/persisted-browser-turns.json" ID="N_425" />
            <node TEXT="证据：docs/testing/evidence/web-exceptions-20261203/database-status-checks.json" ID="N_426" />
            <node TEXT="证据：docs/testing/evidence/web-exceptions-20261203/proxy-events.jsonl" ID="N_427" />
            <node TEXT="证据：docs/testing/evidence/web-exceptions-20261203/browser-before-fix.json" ID="N_428" />
            <node TEXT="历史参考（非本例完整通过）：P0-C06" ID="N_429" />
          </node>
        </node>
        <node TEXT="[P0] CHAT-08 上游 401 · 通过" ID="CASE_CHAT-08" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_431" />
          <node TEXT="前置条件" ID="N_432" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_433" />
            <node TEXT="2. 在隔离浏览器中注入故障，保留上下游请求计数与消息状态。" ID="N_434" />
          </node>
          <node TEXT="操作步骤" ID="N_435" FOLDED="true">
            <node TEXT="1. 发送消息并观察错误" ID="N_436" />
            <node TEXT="2. 修复隔离 Key 后再次发送" ID="N_437" />
          </node>
          <node TEXT="预期结果" ID="N_438" FOLDED="true">
            <node TEXT="1. 错误可识别且消息非 completed" ID="N_439" />
            <node TEXT="2. 发送锁释放，新请求成功" ID="N_440" />
          </node>
          <node TEXT="证据要求" ID="N_441" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_442" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_443" />
          </node>
          <node TEXT="测试数据：模拟模型拒绝测试 Key" ID="N_444" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_445" />
          <node TEXT="执行记录：通过" ID="N_446" FOLDED="true">
            <node TEXT="2026-12-03补测；业务API/PG为实际partner-web-test容器，合成网桥上游；修复后PC/移动Web使用本机新构建资源，非移动实机。整例通过包含历史已验证步骤。" ID="N_447" />
            <node TEXT="实际结果：PC/移动上游401提示配置问题、助手失败，同会话恢复输入完成。API逐对核对状态。" ID="N_448" />
            <node TEXT="执行时间：2026-12-03T22:47:19.943741+08:00" ID="N_449" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/browser-initial-observations.json" ID="N_450" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_451" />
            <node TEXT="证据：docs/testing/evidence/web-exceptions-20261203/browser-after-fix.json" ID="N_452" />
            <node TEXT="证据：docs/testing/evidence/web-exceptions-20261203/persisted-browser-turns.json" ID="N_453" />
            <node TEXT="证据：docs/testing/evidence/web-exceptions-20261203/database-status-checks.json" ID="N_454" />
            <node TEXT="历史参考（非本例完整通过）：P0-F01" ID="N_455" />
          </node>
        </node>
        <node TEXT="[P0] CHAT-09 上游 429 · 通过" ID="CASE_CHAT-09" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_457" />
          <node TEXT="前置条件" ID="N_458" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_459" />
            <node TEXT="2. 在隔离浏览器中注入故障，保留上下游请求计数与消息状态。" ID="N_460" />
          </node>
          <node TEXT="操作步骤" ID="N_461" FOLDED="true">
            <node TEXT="1. 发送请求并核对调用计数" ID="N_462" />
            <node TEXT="2. 恢复上游后再次提交" ID="N_463" />
          </node>
          <node TEXT="预期结果" ID="N_464" FOLDED="true">
            <node TEXT="1. 明确显示限流失败" ID="N_465" />
            <node TEXT="2. 无无限自动重试或重复回复，下一轮可用" ID="N_466" />
          </node>
          <node TEXT="证据要求" ID="N_467" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_468" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_469" />
          </node>
          <node TEXT="测试数据：模拟限流响应" ID="N_470" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_471" />
          <node TEXT="执行记录：通过" ID="N_472" FOLDED="true">
            <node TEXT="用户启动的独立Compose测试栈，实际容器服务、本机合成模型；当前仅Web，非全量192例重跑。" ID="N_473" />
            <node TEXT="实际结果：PC与移动Web主动触发429均显示明确错误和未完成，下一轮恢复；合成上游聊天/看图总23次严格等于7次诊断+16次业务请求，没有额外请求。" ID="N_474" />
            <node TEXT="执行时间：2026-12-03T20:13:50+08:00" ID="N_475" />
            <node TEXT="证据：docs/testing/evidence/web-continuation-20261203/browser-observations.json" ID="N_476" />
            <node TEXT="证据：docs/testing/evidence/web-continuation-20261203/deployed-api-checks.json" ID="N_477" />
            <node TEXT="证据：docs/testing/evidence/web-continuation-20261203/provider-call-summary.json" ID="N_478" />
            <node TEXT="历史参考（非本例完整通过）：P0-F02" ID="N_479" />
          </node>
        </node>
        <node TEXT="[P0] CHAT-10 响应头超时 · 通过" ID="CASE_CHAT-10" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_481" />
          <node TEXT="前置条件" ID="N_482" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_483" />
            <node TEXT="2. 在隔离浏览器中注入故障，保留上下游请求计数与消息状态。" ID="N_484" />
          </node>
          <node TEXT="操作步骤" ID="N_485" FOLDED="true">
            <node TEXT="1. 提交请求并记录单调时钟" ID="N_486" />
            <node TEXT="2. 超时后恢复模型再发送" ID="N_487" />
          </node>
          <node TEXT="预期结果" ID="N_488" FOLDED="true">
            <node TEXT="1. 在配置上限和合理调度误差内结束" ID="N_489" />
            <node TEXT="2. 提示超时，消息失败且锁释放" ID="N_490" />
          </node>
          <node TEXT="证据要求" ID="N_491" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_492" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_493" />
          </node>
          <node TEXT="测试数据：上游超过配置的连接/响应头等待时间不响应" ID="N_494" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_495" />
          <node TEXT="执行记录：通过" ID="N_496" FOLDED="true">
            <node TEXT="2026-12-03补测；业务API/PG为实际partner-web-test容器，合成网桥上游；修复后PC/移动Web使用本机新构建资源，非移动实机。整例通过包含历史已验证步骤。" ID="N_497" />
            <node TEXT="实际结果：两端响应头超时提示明确，消息失败，下一轮成功。实际容器API单调时钟45.042秒，在45秒配置及44～49秒验收窗口内。" ID="N_498" />
            <node TEXT="执行时间：2026-12-03T22:47:19.943741+08:00" ID="N_499" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/browser-followup-observations.json" ID="N_500" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/supplemental-api.json" ID="N_501" />
            <node TEXT="证据：docs/testing/evidence/web-exceptions-20261203/browser-after-fix.json" ID="N_502" />
            <node TEXT="证据：docs/testing/evidence/web-exceptions-20261203/persisted-browser-turns.json" ID="N_503" />
            <node TEXT="证据：docs/testing/evidence/web-exceptions-20261203/database-status-checks.json" ID="N_504" />
            <node TEXT="证据：docs/testing/evidence/web-exceptions-20261203/timeout-timing.json" ID="N_505" />
            <node TEXT="历史参考（非本例完整通过）：P0-F03" ID="N_506" />
          </node>
        </node>
        <node TEXT="[P0] CHAT-11 部分文本后异常 EOF · 通过" ID="CASE_CHAT-11" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_508" />
          <node TEXT="前置条件" ID="N_509" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_510" />
            <node TEXT="2. 在隔离浏览器中注入故障，保留上下游请求计数与消息状态。" ID="N_511" />
          </node>
          <node TEXT="操作步骤" ID="N_512" FOLDED="true">
            <node TEXT="1. 观察页面直至请求结束" ID="N_513" />
            <node TEXT="2. 检查持久化助手消息" ID="N_514" />
          </node>
          <node TEXT="预期结果" ID="N_515" FOLDED="true">
            <node TEXT="1. 保留 ABC 并显示不完整" ID="N_516" />
            <node TEXT="2. 不标 completed，不触发完成轮数统计" ID="N_517" />
          </node>
          <node TEXT="证据要求" ID="N_518" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_519" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_520" />
          </node>
          <node TEXT="测试数据：上游输出 ABC 后不发终止标记而断开" ID="N_521" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_522" />
          <node TEXT="执行记录：通过" ID="N_523" FOLDED="true">
            <node TEXT="2026-12-03补测；业务API/PG为实际partner-web-test容器，合成网桥上游；修复后PC/移动Web使用本机新构建资源，非移动实机。整例通过包含历史已验证步骤。" ID="N_524" />
            <node TEXT="实际结果：两端异常EOF保留ABC、显示回复未完成；持久化failed，数据库确认失败/中断未计入完成用户轮数。" ID="N_525" />
            <node TEXT="执行时间：2026-12-03T22:47:19.943741+08:00" ID="N_526" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/browser-initial-observations.json" ID="N_527" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_528" />
            <node TEXT="证据：docs/testing/evidence/web-exceptions-20261203/browser-after-fix.json" ID="N_529" />
            <node TEXT="证据：docs/testing/evidence/web-exceptions-20261203/persisted-browser-turns.json" ID="N_530" />
            <node TEXT="证据：docs/testing/evidence/web-exceptions-20261203/database-status-checks.json" ID="N_531" />
            <node TEXT="历史参考（非本例完整通过）：P0-F04" ID="N_532" />
          </node>
        </node>
        <node TEXT="[P0] CHAT-12 服务重启时的生成恢复 · 部分完成" ID="CASE_CHAT-12" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_534" />
          <node TEXT="前置条件" ID="N_535" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_536" />
            <node TEXT="2. 在隔离浏览器中注入故障，保留上下游请求计数与消息状态。" ID="N_537" />
          </node>
          <node TEXT="操作步骤" ID="N_538" FOLDED="true">
            <node TEXT="1. 在隔离环境停止并启动 Go" ID="N_539" />
            <node TEXT="2. 重新打开会话后发消息" ID="N_540" />
          </node>
          <node TEXT="预期结果" ID="N_541" FOLDED="true">
            <node TEXT="1. 旧 streaming 被恢复为 interrupted" ID="N_542" />
            <node TEXT="2. 内容保留，旧锁不妨碍新一轮" ID="N_543" />
          </node>
          <node TEXT="证据要求" ID="N_544" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_545" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_546" />
          </node>
          <node TEXT="测试数据：一条 streaming 消息" ID="N_547" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_548" />
          <node TEXT="执行记录：部分完成" ID="N_549" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_550" />
            <node TEXT="实际结果：真实重启专用二进制后旧streaming变interrupted、部分文本保留、下一轮发送可用；未完成：两端浏览器重启后恢复观察尚未执行" ID="N_551" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_552" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/lifecycle-checks.json" ID="N_553" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_554" />
          </node>
        </node>
      </node>
    </node>
    <node TEXT="管理后台与配置文件（22例）" ID="N_555" FOLDED="true" POSITION="right">
      <node TEXT="文件与管理页一致性" ID="N_556" FOLDED="true">
        <node TEXT="[P0] CFG-01 后台保存后重启持久化 · 部分完成" ID="CASE_CFG-01" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_558" />
          <node TEXT="前置条件" ID="N_559" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_560" />
            <node TEXT="2. 配置使用独立可写目录；环境变量与模型库版本可控制。" ID="N_561" />
          </node>
          <node TEXT="操作步骤" ID="N_562" FOLDED="true">
            <node TEXT="1. 后台修改并保存称呼" ID="N_563" />
            <node TEXT="2. 检查文件后重启隔离后端并重新打开" ID="N_564" />
          </node>
          <node TEXT="预期结果" ID="N_565" FOLDED="true">
            <node TEXT="1. 原子保存的 YAML 和页面值一致" ID="N_566" />
            <node TEXT="2. 重启后仍保留，其他分组值不丢失" ID="N_567" />
          </node>
          <node TEXT="证据要求" ID="N_568" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_569" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_570" />
          </node>
          <node TEXT="测试数据：测试人格称呼 TEST-MAP-NAME" ID="N_571" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_572" />
          <node TEXT="执行记录：部分完成" ID="N_573" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_574" />
            <node TEXT="实际结果：PC后台保存并刷新持久化；真实二进制重启保留称呼及完整模型目录，配置0600；未完成：移动后台保存→实际重启→打开页面未完整执行" ID="N_575" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_576" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/browser-initial-observations.json" ID="N_577" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/api-checks.json" ID="N_578" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/lifecycle-checks.json" ID="N_579" />
            <node TEXT="历史参考（非本例完整通过）：P0-D01" ID="N_580" />
          </node>
        </node>
        <node TEXT="[P0] CFG-02 直接编辑配置并重载 · 部分完成" ID="CASE_CFG-02" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_582" />
          <node TEXT="前置条件" ID="N_583" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_584" />
            <node TEXT="2. 配置使用独立可写目录；环境变量与模型库版本可控制。" ID="N_585" />
          </node>
          <node TEXT="操作步骤" ID="N_586" FOLDED="true">
            <node TEXT="1. 手改隔离 YAML" ID="N_587" />
            <node TEXT="2. 后台校验重载后刷新" ID="N_588" />
          </node>
          <node TEXT="预期结果" ID="N_589" FOLDED="true">
            <node TEXT="1. 新值通过校验才生效" ID="N_590" />
            <node TEXT="2. 页面显示生效值和新版本，模型库不被隐式覆盖" ID="N_591" />
          </node>
          <node TEXT="证据要求" ID="N_592" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_593" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_594" />
          </node>
          <node TEXT="测试数据：合法人格字段和记忆周期值" ID="N_595" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_596" />
          <node TEXT="执行记录：部分完成" ID="N_597" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_598" />
            <node TEXT="实际结果：真实编辑专用YAML并重载，生效称呼改变、数据库模型目录不变；未完成：两端重载按钮与版本号的界面核对未全部执行" ID="N_599" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_600" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_601" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/lifecycle-checks.json" ID="N_602" />
          </node>
        </node>
        <node TEXT="[P0] CFG-03 非法配置保留上一份快照 · 部分完成" ID="CASE_CFG-03" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_604" />
          <node TEXT="前置条件" ID="N_605" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_606" />
            <node TEXT="2. 配置使用独立可写目录；环境变量与模型库版本可控制。" ID="N_607" />
          </node>
          <node TEXT="操作步骤" ID="N_608" FOLDED="true">
            <node TEXT="1. 分别写入错误文件并请求重载" ID="N_609" />
            <node TEXT="2. 发送一条正常聊天" ID="N_610" />
          </node>
          <node TEXT="预期结果" ID="N_611" FOLDED="true">
            <node TEXT="1. 返回明确校验原因" ID="N_612" />
            <node TEXT="2. 旧有效配置继续工作，不部分应用错误内容" ID="N_613" />
          </node>
          <node TEXT="证据要求" ID="N_614" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_615" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_616" />
          </node>
          <node TEXT="测试数据：YAML 缩进错误、范围外周期值" ID="N_617" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_618" />
          <node TEXT="执行记录：部分完成" ID="N_619" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_620" />
            <node TEXT="实际结果：非法YAML重载422，旧有效称呼仍生效；Go非法配置/安全快照测试通过；未完成：两端逐参数错误配置提示及失败后正常聊天未完整操作" ID="N_621" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_622" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_623" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/api-checks.json" ID="N_624" />
          </node>
        </node>
        <node TEXT="[P0] CFG-04 两端并发编辑冲突 · 部分完成" ID="CASE_CFG-04" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_626" />
          <node TEXT="前置条件" ID="N_627" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_628" />
            <node TEXT="2. 配置使用独立可写目录；环境变量与模型库版本可控制。" ID="N_629" />
          </node>
          <node TEXT="操作步骤" ID="N_630" FOLDED="true">
            <node TEXT="1. A 保存新称呼" ID="N_631" />
            <node TEXT="2. B 使用旧版本保存另一项" ID="N_632" />
          </node>
          <node TEXT="预期结果" ID="N_633" FOLDED="true">
            <node TEXT="1. B 收到版本冲突而非静默覆盖" ID="N_634" />
            <node TEXT="2. A 的修改仍在，B 可刷新后重试" ID="N_635" />
          </node>
          <node TEXT="证据要求" ID="N_636" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_637" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_638" />
          </node>
          <node TEXT="测试数据：A/B 同时打开相同配置版本" ID="N_639" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_640" />
          <node TEXT="执行记录：部分完成" ID="N_641" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_642" />
            <node TEXT="实际结果：两个版本保存测试返回409，首个保存结果仍在；并发读者只见已校验快照；未完成：PC/移动旧草稿冲突提示与刷新重试界面未执行" ID="N_643" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_644" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_645" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/api-checks.json" ID="N_646" />
          </node>
        </node>
        <node TEXT="[P0] CFG-05 文件写入失败回滚 · 部分完成" ID="CASE_CFG-05" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_648" />
          <node TEXT="前置条件" ID="N_649" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_650" />
            <node TEXT="2. 配置使用独立可写目录；环境变量与模型库版本可控制。" ID="N_651" />
          </node>
          <node TEXT="操作步骤" ID="N_652" FOLDED="true">
            <node TEXT="1. 后台提交更改" ID="N_653" />
            <node TEXT="2. 恢复可写后读取当前值" ID="N_654" />
          </node>
          <node TEXT="预期结果" ID="N_655" FOLDED="true">
            <node TEXT="1. 清楚显示保存失败" ID="N_656" />
            <node TEXT="2. 内存与磁盘仍为上一有效值，不显示虚假成功" ID="N_657" />
          </node>
          <node TEXT="证据要求" ID="N_658" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_659" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_660" />
          </node>
          <node TEXT="测试数据：配置目录临时只读/模拟写入失败" ID="N_661" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_662" />
          <node TEXT="执行记录：部分完成" ID="N_663" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_664" />
            <node TEXT="实际结果：专用配置目录改只读导致保存失败，恢复权限后内存/磁盘保持旧值；未完成：两端界面写失败的错误提示未实际操作" ID="N_665" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_666" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_667" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/api-checks.json" ID="N_668" />
          </node>
        </node>
        <node TEXT="[P0] CFG-06 环境变量优先级及重启边界 · 部分完成" ID="CASE_CFG-06" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_670" />
          <node TEXT="前置条件" ID="N_671" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_672" />
            <node TEXT="2. 配置使用独立可写目录；环境变量与模型库版本可控制。" ID="N_673" />
          </node>
          <node TEXT="操作步骤" ID="N_674" FOLDED="true">
            <node TEXT="1. 启动并查看对应字段" ID="N_675" />
            <node TEXT="2. 尝试修改环境覆盖项和监听地址" ID="N_676" />
          </node>
          <node TEXT="预期结果" ID="N_677" FOLDED="true">
            <node TEXT="1. 生效值为 B且页面说明覆盖来源" ID="N_678" />
            <node TEXT="2. 覆盖项不被后台假改成功，需重启的项明确标识" ID="N_679" />
          </node>
          <node TEXT="证据要求" ID="N_680" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_681" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_682" />
          </node>
          <node TEXT="测试数据：文件值 A、环境变量值 B" ID="N_683" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_684" />
          <node TEXT="执行记录：部分完成" ID="N_685" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_686" />
            <node TEXT="实际结果：环境变量优先、覆盖来源、锁定字段拒绝写、需重启字段隔离均通过Go测试；未完成：PC/移动逐字段尝试覆盖与重启提示的页面流程未执行" ID="N_687" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_688" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_689" />
          </node>
        </node>
      </node>
      <node TEXT="密钥、导出和页面组织" ID="N_690" FOLDED="true">
        <node TEXT="[P0] CFG-07 密钥只写与空值保留 · 部分完成" ID="CASE_CFG-07" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_692" />
          <node TEXT="前置条件" ID="N_693" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_694" />
            <node TEXT="2. 准备仅含测试密钥的配置，记录当前文件版本和目录权限。" ID="N_695" />
          </node>
          <node TEXT="操作步骤" ID="N_696" FOLDED="true">
            <node TEXT="1. 保存测试 Key 后刷新" ID="N_697" />
            <node TEXT="2. 不填新值再次保存并触发模拟调用" ID="N_698" />
          </node>
          <node TEXT="预期结果" ID="N_699" FOLDED="true">
            <node TEXT="1. 响应和页面不回显明文" ID="N_700" />
            <node TEXT="2. 空白保存保留旧 Key，模拟上游仍能鉴权" ID="N_701" />
          </node>
          <node TEXT="证据要求" ID="N_702" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_703" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_704" />
          </node>
          <node TEXT="测试数据：测试 Key test-secret-map，随后空白输入" ID="N_705" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_706" />
          <node TEXT="执行记录：部分完成" ID="N_707" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_708" />
            <node TEXT="实际结果：只写密钥、环境覆盖优先、空值保留及真实本地HTTP鉴权的Go测试通过；未完成：两端保存空Key再触发能力测试的界面流程未完整执行" ID="N_709" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_710" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_711" />
          </node>
        </node>
        <node TEXT="[P0] CFG-08 脱敏导出与敏感权限 · 部分完成" ID="CASE_CFG-08" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_713" />
          <node TEXT="前置条件" ID="N_714" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_715" />
            <node TEXT="2. 准备仅含测试密钥的配置，记录当前文件版本和目录权限。" ID="N_716" />
          </node>
          <node TEXT="操作步骤" ID="N_717" FOLDED="true">
            <node TEXT="1. 下载两个导出并搜索测试密钥" ID="N_718" />
            <node TEXT="2. 检查配置文件模式" ID="N_719" />
          </node>
          <node TEXT="预期结果" ID="N_720" FOLDED="true">
            <node TEXT="1. 导出无原始密钥、访问令牌或 Cookie" ID="N_721" />
            <node TEXT="2. 配置文件为 0600，导出包含生效模型绑定" ID="N_722" />
          </node>
          <node TEXT="证据要求" ID="N_723" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_724" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_725" />
          </node>
          <node TEXT="测试数据：后台导出 YAML 和业务快照" ID="N_726" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_727" />
          <node TEXT="执行记录：部分完成" ID="N_728" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_729" />
            <node TEXT="实际结果：YAML/业务导出均无合成原始Key/个人令牌，含模型绑定；文件0600；未完成：移动端导出按钮及落地内容未实际验证" ID="N_730" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_731" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_732" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/api-checks.json" ID="N_733" />
          </node>
        </node>
        <node TEXT="[P1] CFG-09 PC 和移动端分组操作 · 部分完成" ID="CASE_CFG-09" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_735" />
          <node TEXT="前置条件" ID="N_736" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_737" />
            <node TEXT="2. 准备仅含测试密钥的配置，记录当前文件版本和目录权限。" ID="N_738" />
          </node>
          <node TEXT="操作步骤" ID="N_739" FOLDED="true">
            <node TEXT="1. 两端逐组打开并取消一次编辑" ID="N_740" />
            <node TEXT="2. 保存一组后查看其他分组" ID="N_741" />
          </node>
          <node TEXT="预期结果" ID="N_742" FOLDED="true">
            <node TEXT="1. 按钮作用范围明确且取消不保存" ID="N_743" />
            <node TEXT="2. PC 为独立桌面布局，移动端不嵌 PC 后台" ID="N_744" />
          </node>
          <node TEXT="证据要求" ID="N_745" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_746" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_747" />
          </node>
          <node TEXT="测试数据：人格、模型、记忆、语音、工具、安全访问" ID="N_748" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_749" />
          <node TEXT="执行记录：部分完成" ID="N_750" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_751" />
            <node TEXT="实际结果：PC角色组保存/撤销正常；390px移动角色组撤销并确认后恢复旧值，移动独立设置布局；未完成：未逐个分组分别取消/保存并核对其他分组" ID="N_752" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_753" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/browser-initial-observations.json" ID="N_754" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/browser-followup-observations.json" ID="N_755" />
          </node>
        </node>
        <node TEXT="[P1] CFG-10 导入模型库需显式操作 · 部分完成" ID="CASE_CFG-10" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_757" />
          <node TEXT="前置条件" ID="N_758" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_759" />
            <node TEXT="2. 准备仅含测试密钥的配置，记录当前文件版本和目录权限。" ID="N_760" />
          </node>
          <node TEXT="操作步骤" ID="N_761" FOLDED="true">
            <node TEXT="1. 重载 YAML 并查看模型库" ID="N_762" />
            <node TEXT="2. 显式导入后再查看" ID="N_763" />
          </node>
          <node TEXT="预期结果" ID="N_764" FOLDED="true">
            <node TEXT="1. 仅重载不把 B 覆盖成 A" ID="N_765" />
            <node TEXT="2. 导入经整批校验和版本检查后才变更数据库模型" ID="N_766" />
          </node>
          <node TEXT="证据要求" ID="N_767" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_768" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_769" />
          </node>
          <node TEXT="测试数据：YAML 中模型 A，数据库模型 B" ID="N_770" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_771" />
          <node TEXT="执行记录：部分完成" ID="N_772" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_773" />
            <node TEXT="实际结果：仅重载文件不覆盖数据库模型；显式导入的版本与事务校验Go测试通过；未完成：两端显式导入模型库按钮流程未执行" ID="N_774" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_775" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_776" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/lifecycle-checks.json" ID="N_777" />
          </node>
        </node>
      </node>
      <node TEXT="抽屉关闭、未保存保护与新增保存" ID="N_778" FOLDED="true">
        <node TEXT="[P1] DRAWER-01 无修改点击遮罩关闭 · 通过" ID="CASE_DRAWER-01" FOLDED="true">
          <node TEXT="环境：Linux、Codex内置浏览器、实际管理端React组件与本机合成API；无正式服务或数据库" ID="N_780" />
          <node TEXT="前置条件" ID="N_781" FOLDED="true">
            <node TEXT="1. 启动admin/tests/drawers的隔离页面，只使用TEST-MAP合成数据。" ID="N_782" />
            <node TEXT="2. 准备目录写入计数和快照；密钥输入仅使用明确的假值。" ID="N_783" />
          </node>
          <node TEXT="操作步骤" ID="N_784" FOLDED="true">
            <node TEXT="1. 打开已保存服务，不修改任何字段。" ID="N_785" />
            <node TEXT="2. 点击抽屉外部，检查关闭、焦点和写入记录。" ID="N_786" />
          </node>
          <node TEXT="预期结果" ID="N_787" FOLDED="true">
            <node TEXT="1. 直接关闭并返回编辑入口。" ID="N_788" />
            <node TEXT="2. 没有弹出未保存确认，也没有保存请求。" ID="N_789" />
          </node>
          <node TEXT="证据要求" ID="N_790" FOLDED="true">
            <node TEXT="1. 记录页面名称、输入、提示、关闭或保存后的列表状态。" ID="N_791" />
            <node TEXT="2. 核对合成接口写入记录，区分UI合成验证与真实后端验收。" ID="N_792" />
          </node>
          <node TEXT="测试数据：TEST-服务、TEST-模型、TEST-协议、TEST-人物生平及TEST-MAP假密钥。" ID="N_793" />
          <node TEXT="清理：停止本轮本机测试服务，关闭测试页；保存去敏快照和接口计数，不修改正式服务。" ID="N_794" />
          <node TEXT="执行记录：通过" ID="N_795" FOLDED="true">
            <node TEXT="本轮管理端抽屉专项，浏览器操作实际组件、合成API；不扩大为真实数据库、云模型或全部后台功能验收。" ID="N_796" />
            <node TEXT="实际结果：已保存服务未修改时点击外部直接关闭，焦点回到编辑连接；无接口写入。" ID="N_797" />
            <node TEXT="执行时间：2026-12-11T18:15:06+08:00" ID="N_798" />
            <node TEXT="证据：docs/testing/evidence/admin-drawers-20261211.json#DRAWER-01" ID="N_799" />
            <node TEXT="证据：docs/testing/admin-drawers-20261211.md" ID="N_800" />
          </node>
        </node>
        <node TEXT="[P0] DRAWER-02 三种关闭入口统一保护 · 通过" ID="CASE_DRAWER-02" FOLDED="true">
          <node TEXT="环境：Linux、Codex内置浏览器、实际管理端React组件与本机合成API；无正式服务或数据库" ID="N_802" />
          <node TEXT="前置条件" ID="N_803" FOLDED="true">
            <node TEXT="1. 启动admin/tests/drawers的隔离页面，只使用TEST-MAP合成数据。" ID="N_804" />
            <node TEXT="2. 准备目录写入计数和快照；密钥输入仅使用明确的假值。" ID="N_805" />
          </node>
          <node TEXT="操作步骤" ID="N_806" FOLDED="true">
            <node TEXT="1. 在新增服务或其他编辑区产生未保存内容。" ID="N_807" />
            <node TEXT="2. 分别通过遮罩、关闭按钮和Esc尝试关闭。" ID="N_808" />
          </node>
          <node TEXT="预期结果" ID="N_809" FOLDED="true">
            <node TEXT="1. 三种入口均提示有未保存的修改。" ID="N_810" />
            <node TEXT="2. 确认前输入保留，抽屉没有直接丢弃内容。" ID="N_811" />
          </node>
          <node TEXT="证据要求" ID="N_812" FOLDED="true">
            <node TEXT="1. 记录页面名称、输入、提示、关闭或保存后的列表状态。" ID="N_813" />
            <node TEXT="2. 核对合成接口写入记录，区分UI合成验证与真实后端验收。" ID="N_814" />
          </node>
          <node TEXT="测试数据：TEST-服务、TEST-模型、TEST-协议、TEST-人物生平及TEST-MAP假密钥。" ID="N_815" />
          <node TEXT="清理：停止本轮本机测试服务，关闭测试页；保存去敏快照和接口计数，不修改正式服务。" ID="N_816" />
          <node TEXT="执行记录：通过" ID="N_817" FOLDED="true">
            <node TEXT="本轮管理端抽屉专项，浏览器操作实际组件、合成API；不扩大为真实数据库、云模型或全部后台功能验收。" ID="N_818" />
            <node TEXT="实际结果：遮罩、新增模型关闭按钮、服务Esc及批量模型关闭均出现相同确认框。" ID="N_819" />
            <node TEXT="执行时间：2026-12-11T18:15:06+08:00" ID="N_820" />
            <node TEXT="证据：docs/testing/evidence/admin-drawers-20261211.json#DRAWER-02" ID="N_821" />
            <node TEXT="证据：docs/testing/admin-drawers-20261211.md" ID="N_822" />
          </node>
        </node>
        <node TEXT="[P1] DRAWER-03 继续编辑与确认框焦点 · 通过" ID="CASE_DRAWER-03" FOLDED="true">
          <node TEXT="环境：Linux、Codex内置浏览器、实际管理端React组件与本机合成API；无正式服务或数据库" ID="N_824" />
          <node TEXT="前置条件" ID="N_825" FOLDED="true">
            <node TEXT="1. 启动admin/tests/drawers的隔离页面，只使用TEST-MAP合成数据。" ID="N_826" />
            <node TEXT="2. 准备目录写入计数和快照；密钥输入仅使用明确的假值。" ID="N_827" />
          </node>
          <node TEXT="操作步骤" ID="N_828" FOLDED="true">
            <node TEXT="1. 填写名称、假密钥或勾选模型后触发关闭确认。" ID="N_829" />
            <node TEXT="2. 选择继续编辑，核对原输入；重新打开确认并检查最终布局及焦点。" ID="N_830" />
          </node>
          <node TEXT="预期结果" ID="N_831" FOLDED="true">
            <node TEXT="1. 继续编辑保留名称、输入和选择。" ID="N_832" />
            <node TEXT="2. 确认框尺寸正常且默认聚焦继续编辑。" ID="N_833" />
          </node>
          <node TEXT="证据要求" ID="N_834" FOLDED="true">
            <node TEXT="1. 记录页面名称、输入、提示、关闭或保存后的列表状态。" ID="N_835" />
            <node TEXT="2. 核对合成接口写入记录，区分UI合成验证与真实后端验收。" ID="N_836" />
          </node>
          <node TEXT="测试数据：TEST-服务、TEST-模型、TEST-协议、TEST-人物生平及TEST-MAP假密钥。" ID="N_837" />
          <node TEXT="清理：停止本轮本机测试服务，关闭测试页；保存去敏快照和接口计数，不修改正式服务。" ID="N_838" />
          <node TEXT="执行记录：通过" ID="N_839" FOLDED="true">
            <node TEXT="本轮管理端抽屉专项，浏览器操作实际组件、合成API；不扩大为真实数据库、云模型或全部后台功能验收。" ID="N_840" />
            <node TEXT="实际结果：继续编辑后名称、假密钥与批量勾选仍在；最终确认框居中紧凑，焦点为继续编辑。" ID="N_841" />
            <node TEXT="执行时间：2026-12-11T18:15:06+08:00" ID="N_842" />
            <node TEXT="证据：docs/testing/evidence/admin-drawers-20261211.json#DRAWER-03" ID="N_843" />
            <node TEXT="证据：docs/testing/admin-drawers-20261211.md" ID="N_844" />
          </node>
        </node>
        <node TEXT="[P0] DRAWER-04 新服务与假密钥放弃 · 通过" ID="CASE_DRAWER-04" FOLDED="true">
          <node TEXT="环境：Linux、Codex内置浏览器、实际管理端React组件与本机合成API；无正式服务或数据库" ID="N_846" />
          <node TEXT="前置条件" ID="N_847" FOLDED="true">
            <node TEXT="1. 启动admin/tests/drawers的隔离页面，只使用TEST-MAP合成数据。" ID="N_848" />
            <node TEXT="2. 准备目录写入计数和快照；密钥输入仅使用明确的假值。" ID="N_849" />
          </node>
          <node TEXT="操作步骤" ID="N_850" FOLDED="true">
            <node TEXT="1. 新建服务，填写合成名称与TEST-MAP假密钥。" ID="N_851" />
            <node TEXT="2. 触发关闭，确认放弃，再核对服务数量、待保存密钥及接口记录。" ID="N_852" />
          </node>
          <node TEXT="预期结果" ID="N_853" FOLDED="true">
            <node TEXT="1. 未保存的新服务不进入列表。" ID="N_854" />
            <node TEXT="2. 当前假密钥输入一并撤回，不产生密钥提交或保存。" ID="N_855" />
          </node>
          <node TEXT="证据要求" ID="N_856" FOLDED="true">
            <node TEXT="1. 记录页面名称、输入、提示、关闭或保存后的列表状态。" ID="N_857" />
            <node TEXT="2. 核对合成接口写入记录，区分UI合成验证与真实后端验收。" ID="N_858" />
          </node>
          <node TEXT="测试数据：TEST-服务、TEST-模型、TEST-协议、TEST-人物生平及TEST-MAP假密钥。" ID="N_859" />
          <node TEXT="清理：停止本轮本机测试服务，关闭测试页；保存去敏快照和接口计数，不修改正式服务。" ID="N_860" />
          <node TEXT="执行记录：通过" ID="N_861" FOLDED="true">
            <node TEXT="本轮管理端抽屉专项，浏览器操作实际组件、合成API；不扩大为真实数据库、云模型或全部后台功能验收。" ID="N_862" />
            <node TEXT="实际结果：放弃后服务数不变，待保存密钥归零，没有相应保存请求。" ID="N_863" />
            <node TEXT="执行时间：2026-12-11T18:15:06+08:00" ID="N_864" />
            <node TEXT="证据：docs/testing/evidence/admin-drawers-20261211.json#DRAWER-04" ID="N_865" />
            <node TEXT="证据：docs/testing/admin-drawers-20261211.md" ID="N_866" />
          </node>
        </node>
        <node TEXT="[P0] DRAWER-05 新服务显式保存 · 通过" ID="CASE_DRAWER-05" FOLDED="true">
          <node TEXT="环境：Linux、Codex内置浏览器、实际管理端React组件与本机合成API；无正式服务或数据库" ID="N_868" />
          <node TEXT="前置条件" ID="N_869" FOLDED="true">
            <node TEXT="1. 启动admin/tests/drawers的隔离页面，只使用TEST-MAP合成数据。" ID="N_870" />
            <node TEXT="2. 准备目录写入计数和快照；密钥输入仅使用明确的假值。" ID="N_871" />
          </node>
          <node TEXT="操作步骤" ID="N_872" FOLDED="true">
            <node TEXT="1. 添加服务，填写合成名称和有效示例地址。" ID="N_873" />
            <node TEXT="2. 点击保存，核对抽屉关闭、服务列表及成功请求。" ID="N_874" />
          </node>
          <node TEXT="预期结果" ID="N_875" FOLDED="true">
            <node TEXT="1. 添加按钮只开启编辑，不直接加入列表。" ID="N_876" />
            <node TEXT="2. 保存成功后新增卡片，且只发生一次目录保存。" ID="N_877" />
          </node>
          <node TEXT="证据要求" ID="N_878" FOLDED="true">
            <node TEXT="1. 记录页面名称、输入、提示、关闭或保存后的列表状态。" ID="N_879" />
            <node TEXT="2. 核对合成接口写入记录，区分UI合成验证与真实后端验收。" ID="N_880" />
          </node>
          <node TEXT="测试数据：TEST-服务、TEST-模型、TEST-协议、TEST-人物生平及TEST-MAP假密钥。" ID="N_881" />
          <node TEXT="清理：停止本轮本机测试服务，关闭测试页；保存去敏快照和接口计数，不修改正式服务。" ID="N_882" />
          <node TEXT="执行记录：通过" ID="N_883" FOLDED="true">
            <node TEXT="本轮管理端抽屉专项，浏览器操作实际组件、合成API；不扩大为真实数据库、云模型或全部后台功能验收。" ID="N_884" />
            <node TEXT="实际结果：TEST-已保存服务在显式保存后出现，计数由1个服务变为2个，抽屉关闭。" ID="N_885" />
            <node TEXT="执行时间：2026-12-11T18:15:06+08:00" ID="N_886" />
            <node TEXT="证据：docs/testing/evidence/admin-drawers-20261211.json#DRAWER-05" ID="N_887" />
            <node TEXT="证据：docs/testing/admin-drawers-20261211.md" ID="N_888" />
          </node>
        </node>
        <node TEXT="[P1] DRAWER-06 预设及其关联模型放弃 · 通过" ID="CASE_DRAWER-06" FOLDED="true">
          <node TEXT="环境：Linux、Codex内置浏览器、实际管理端React组件与本机合成API；无正式服务或数据库" ID="N_890" />
          <node TEXT="前置条件" ID="N_891" FOLDED="true">
            <node TEXT="1. 启动admin/tests/drawers的隔离页面，只使用TEST-MAP合成数据。" ID="N_892" />
            <node TEXT="2. 准备目录写入计数和快照；密钥输入仅使用明确的假值。" ID="N_893" />
          </node>
          <node TEXT="操作步骤" ID="N_894" FOLDED="true">
            <node TEXT="1. 从合成预设打开服务编辑。" ID="N_895" />
            <node TEXT="2. Esc关闭后确认放弃，再查看服务及模型列表。" ID="N_896" />
          </node>
          <node TEXT="预期结果" ID="N_897" FOLDED="true">
            <node TEXT="1. 预设及其模型均仅暂存于编辑区。" ID="N_898" />
            <node TEXT="2. 放弃后两类列表均不增加，正式配置不变。" ID="N_899" />
          </node>
          <node TEXT="证据要求" ID="N_900" FOLDED="true">
            <node TEXT="1. 记录页面名称、输入、提示、关闭或保存后的列表状态。" ID="N_901" />
            <node TEXT="2. 核对合成接口写入记录，区分UI合成验证与真实后端验收。" ID="N_902" />
          </node>
          <node TEXT="测试数据：TEST-服务、TEST-模型、TEST-协议、TEST-人物生平及TEST-MAP假密钥。" ID="N_903" />
          <node TEXT="清理：停止本轮本机测试服务，关闭测试页；保存去敏快照和接口计数，不修改正式服务。" ID="N_904" />
          <node TEXT="执行记录：通过" ID="N_905" FOLDED="true">
            <node TEXT="本轮管理端抽屉专项，浏览器操作实际组件、合成API；不扩大为真实数据库、云模型或全部后台功能验收。" ID="N_906" />
            <node TEXT="实际结果：预设放弃后服务仍为2个，模型仍为原有一条，无新增预设模型。" ID="N_907" />
            <node TEXT="执行时间：2026-12-11T18:15:06+08:00" ID="N_908" />
            <node TEXT="证据：docs/testing/evidence/admin-drawers-20261211.json#DRAWER-06" ID="N_909" />
            <node TEXT="证据：docs/testing/admin-drawers-20261211.md" ID="N_910" />
          </node>
        </node>
        <node TEXT="[P0] DRAWER-07 新建条目、撤销与手动模型保存 · 通过" ID="CASE_DRAWER-07" FOLDED="true">
          <node TEXT="环境：Linux、Codex内置浏览器、实际管理端React组件与本机合成API；无正式服务或数据库" ID="N_912" />
          <node TEXT="前置条件" ID="N_913" FOLDED="true">
            <node TEXT="1. 启动admin/tests/drawers的隔离页面，只使用TEST-MAP合成数据。" ID="N_914" />
            <node TEXT="2. 准备目录写入计数和快照；密钥输入仅使用明确的假值。" ID="N_915" />
          </node>
          <node TEXT="操作步骤" ID="N_916" FOLDED="true">
            <node TEXT="1. 新建模型后关闭并放弃，核对表格无残留。" ID="N_917" />
            <node TEXT="2. 重新新建，填写协议及模型ID后保存。" ID="N_918" />
            <node TEXT="3. 新建服务输入名称后撤销，再关闭并放弃。" ID="N_919" />
          </node>
          <node TEXT="预期结果" ID="N_920" FOLDED="true">
            <node TEXT="1. 模型只在保存后进入列表。" ID="N_921" />
            <node TEXT="2. 撤销返回当前新表单初始值，不切换到其他已有条目。" ID="N_922" />
            <node TEXT="3. 仍未保存的新增表单关闭时继续提示。" ID="N_923" />
          </node>
          <node TEXT="证据要求" ID="N_924" FOLDED="true">
            <node TEXT="1. 记录页面名称、输入、提示、关闭或保存后的列表状态。" ID="N_925" />
            <node TEXT="2. 核对合成接口写入记录，区分UI合成验证与真实后端验收。" ID="N_926" />
          </node>
          <node TEXT="测试数据：TEST-服务、TEST-模型、TEST-协议、TEST-人物生平及TEST-MAP假密钥。" ID="N_927" />
          <node TEXT="清理：停止本轮本机测试服务，关闭测试页；保存去敏快照和接口计数，不修改正式服务。" ID="N_928" />
          <node TEXT="执行记录：通过" ID="N_929" FOLDED="true">
            <node TEXT="本轮管理端抽屉专项，浏览器操作实际组件、合成API；不扩大为真实数据库、云模型或全部后台功能验收。" ID="N_930" />
            <node TEXT="实际结果：新增模型放弃无残留，手动模型保存后出现；新服务撤销恢复默认名称且仍在当前编辑区，Esc仍提示。" ID="N_931" />
            <node TEXT="执行时间：2026-12-11T18:15:06+08:00" ID="N_932" />
            <node TEXT="证据：docs/testing/evidence/admin-drawers-20261211.json#DRAWER-07" ID="N_933" />
            <node TEXT="证据：docs/testing/admin-drawers-20261211.md" ID="N_934" />
          </node>
        </node>
        <node TEXT="[P0] DRAWER-08 保存失败、关闭保护及修正重试 · 通过" ID="CASE_DRAWER-08" FOLDED="true">
          <node TEXT="环境：Linux、Codex内置浏览器、实际管理端React组件与本机合成API；无正式服务或数据库" ID="N_936" />
          <node TEXT="前置条件" ID="N_937" FOLDED="true">
            <node TEXT="1. 启动admin/tests/drawers的隔离页面，只使用TEST-MAP合成数据。" ID="N_938" />
            <node TEXT="2. 准备目录写入计数和快照；密钥输入仅使用明确的假值。" ID="N_939" />
          </node>
          <node TEXT="操作步骤" ID="N_940" FOLDED="true">
            <node TEXT="1. 把已有模型名称改为TEST-保存失败，点击保存模拟422。" ID="N_941" />
            <node TEXT="2. 关闭时检查提示，继续编辑并改为有效名称，再保存。" ID="N_942" />
          </node>
          <node TEXT="预期结果" ID="N_943" FOLDED="true">
            <node TEXT="1. 失败后抽屉、名称及错误消息保留。" ID="N_944" />
            <node TEXT="2. 关闭仍检查未保存内容；修正后成功更新列表。" ID="N_945" />
          </node>
          <node TEXT="证据要求" ID="N_946" FOLDED="true">
            <node TEXT="1. 记录页面名称、输入、提示、关闭或保存后的列表状态。" ID="N_947" />
            <node TEXT="2. 核对合成接口写入记录，区分UI合成验证与真实后端验收。" ID="N_948" />
          </node>
          <node TEXT="测试数据：TEST-服务、TEST-模型、TEST-协议、TEST-人物生平及TEST-MAP假密钥。" ID="N_949" />
          <node TEXT="清理：停止本轮本机测试服务，关闭测试页；保存去敏快照和接口计数，不修改正式服务。" ID="N_950" />
          <node TEXT="执行记录：通过" ID="N_951" FOLDED="true">
            <node TEXT="本轮管理端抽屉专项，浏览器操作实际组件、合成API；不扩大为真实数据库、云模型或全部后台功能验收。" ID="N_952" />
            <node TEXT="实际结果：422后名称与错误保留，继续编辑可修正为TEST-模型已修改并成功保存。" ID="N_953" />
            <node TEXT="执行时间：2026-12-11T18:15:06+08:00" ID="N_954" />
            <node TEXT="证据：docs/testing/evidence/admin-drawers-20261211.json#DRAWER-08" ID="N_955" />
            <node TEXT="证据：docs/testing/admin-drawers-20261211.md" ID="N_956" />
          </node>
        </node>
        <node TEXT="[P1] DRAWER-09 协议新增保存与无效JSON关闭 · 通过" ID="CASE_DRAWER-09" FOLDED="true">
          <node TEXT="环境：Linux、Codex内置浏览器、实际管理端React组件与本机合成API；无正式服务或数据库" ID="N_958" />
          <node TEXT="前置条件" ID="N_959" FOLDED="true">
            <node TEXT="1. 启动admin/tests/drawers的隔离页面，只使用TEST-MAP合成数据。" ID="N_960" />
            <node TEXT="2. 准备目录写入计数和快照；密钥输入仅使用明确的假值。" ID="N_961" />
          </node>
          <node TEXT="操作步骤" ID="N_962" FOLDED="true">
            <node TEXT="1. 新增协议并修改名称，保存后检查列表。" ID="N_963" />
            <node TEXT="2. 编辑原协议，输入无效JSON后关闭并放弃。" ID="N_964" />
          </node>
          <node TEXT="预期结果" ID="N_965" FOLDED="true">
            <node TEXT="1. 只有保存后才新增协议列表条目。" ID="N_966" />
            <node TEXT="2. 无法解析的原始输入也触发关闭保护，放弃后原协议保持。" ID="N_967" />
          </node>
          <node TEXT="证据要求" ID="N_968" FOLDED="true">
            <node TEXT="1. 记录页面名称、输入、提示、关闭或保存后的列表状态。" ID="N_969" />
            <node TEXT="2. 核对合成接口写入记录，区分UI合成验证与真实后端验收。" ID="N_970" />
          </node>
          <node TEXT="测试数据：TEST-服务、TEST-模型、TEST-协议、TEST-人物生平及TEST-MAP假密钥。" ID="N_971" />
          <node TEXT="清理：停止本轮本机测试服务，关闭测试页；保存去敏快照和接口计数，不修改正式服务。" ID="N_972" />
          <node TEXT="执行记录：通过" ID="N_973" FOLDED="true">
            <node TEXT="本轮管理端抽屉专项，浏览器操作实际组件、合成API；不扩大为真实数据库、云模型或全部后台功能验收。" ID="N_974" />
            <node TEXT="实际结果：新协议保存后显示；原协议输入{invalid后关闭出现确认，放弃后原协议未改。" ID="N_975" />
            <node TEXT="执行时间：2026-12-11T18:15:06+08:00" ID="N_976" />
            <node TEXT="证据：docs/testing/evidence/admin-drawers-20261211.json#DRAWER-09" ID="N_977" />
            <node TEXT="证据：docs/testing/admin-drawers-20261211.md" ID="N_978" />
          </node>
        </node>
        <node TEXT="[P1] DRAWER-10 人物生平新增放弃与保存 · 通过" ID="CASE_DRAWER-10" FOLDED="true">
          <node TEXT="环境：Linux、Codex内置浏览器、实际管理端React组件与本机合成API；无正式服务或数据库" ID="N_980" />
          <node TEXT="前置条件" ID="N_981" FOLDED="true">
            <node TEXT="1. 启动admin/tests/drawers的隔离页面，只使用TEST-MAP合成数据。" ID="N_982" />
            <node TEXT="2. 准备目录写入计数和快照；密钥输入仅使用明确的假值。" ID="N_983" />
          </node>
          <node TEXT="操作步骤" ID="N_984" FOLDED="true">
            <node TEXT="1. 手动新建生平后关闭并放弃。" ID="N_985" />
            <node TEXT="2. 再次新建，填写角色姓名并保存草稿，核对列表和启用状态。" ID="N_986" />
          </node>
          <node TEXT="预期结果" ID="N_987" FOLDED="true">
            <node TEXT="1. 放弃不留下新卡片。" ID="N_988" />
            <node TEXT="2. 保存后新增一份，原生平保留且不自动启用。" ID="N_989" />
          </node>
          <node TEXT="证据要求" ID="N_990" FOLDED="true">
            <node TEXT="1. 记录页面名称、输入、提示、关闭或保存后的列表状态。" ID="N_991" />
            <node TEXT="2. 核对合成接口写入记录，区分UI合成验证与真实后端验收。" ID="N_992" />
          </node>
          <node TEXT="测试数据：TEST-服务、TEST-模型、TEST-协议、TEST-人物生平及TEST-MAP假密钥。" ID="N_993" />
          <node TEXT="清理：停止本轮本机测试服务，关闭测试页；保存去敏快照和接口计数，不修改正式服务。" ID="N_994" />
          <node TEXT="执行记录：通过" ID="N_995" FOLDED="true">
            <node TEXT="本轮管理端抽屉专项，浏览器操作实际组件、合成API；不扩大为真实数据库、云模型或全部后台功能验收。" ID="N_996" />
            <node TEXT="实际结果：放弃后仍为1份；保存草稿后为2份，原合成人物保留，active_id为空。" ID="N_997" />
            <node TEXT="执行时间：2026-12-11T18:15:06+08:00" ID="N_998" />
            <node TEXT="证据：docs/testing/evidence/admin-drawers-20261211.json#DRAWER-10" ID="N_999" />
            <node TEXT="证据：docs/testing/admin-drawers-20261211.md" ID="N_1000" />
          </node>
        </node>
        <node TEXT="[P1] DRAWER-11 连接参数的未提交原始输入 · 通过" ID="CASE_DRAWER-11" FOLDED="true">
          <node TEXT="环境：Linux、Codex内置浏览器、实际管理端React组件与本机合成API；无正式服务或数据库" ID="N_1002" />
          <node TEXT="前置条件" ID="N_1003" FOLDED="true">
            <node TEXT="1. 启动admin/tests/drawers的隔离页面，只使用TEST-MAP合成数据。" ID="N_1004" />
            <node TEXT="2. 准备目录写入计数和快照；密钥输入仅使用明确的假值。" ID="N_1005" />
          </node>
          <node TEXT="操作步骤" ID="N_1006" FOLDED="true">
            <node TEXT="1. 打开已有服务的自定义Header编辑。" ID="N_1007" />
            <node TEXT="2. 只填写参数名称，不点添加参数，关闭并确认放弃。" ID="N_1008" />
          </node>
          <node TEXT="预期结果" ID="N_1009" FOLDED="true">
            <node TEXT="1. 未形成结构化参数的输入也需提示。" ID="N_1010" />
            <node TEXT="2. 放弃后原连接与Headers保持不变。" ID="N_1011" />
          </node>
          <node TEXT="证据要求" ID="N_1012" FOLDED="true">
            <node TEXT="1. 记录页面名称、输入、提示、关闭或保存后的列表状态。" ID="N_1013" />
            <node TEXT="2. 核对合成接口写入记录，区分UI合成验证与真实后端验收。" ID="N_1014" />
          </node>
          <node TEXT="测试数据：TEST-服务、TEST-模型、TEST-协议、TEST-人物生平及TEST-MAP假密钥。" ID="N_1015" />
          <node TEXT="清理：停止本轮本机测试服务，关闭测试页；保存去敏快照和接口计数，不修改正式服务。" ID="N_1016" />
          <node TEXT="执行记录：通过" ID="N_1017" FOLDED="true">
            <node TEXT="本轮管理端抽屉专项，浏览器操作实际组件、合成API；不扩大为真实数据库、云模型或全部后台功能验收。" ID="N_1018" />
            <node TEXT="实际结果：填写X-Test-Header后关闭出现确认；放弃后原服务未改。" ID="N_1019" />
            <node TEXT="执行时间：2026-12-11T18:15:06+08:00" ID="N_1020" />
            <node TEXT="证据：docs/testing/evidence/admin-drawers-20261211.json#DRAWER-11" ID="N_1021" />
            <node TEXT="证据：docs/testing/admin-drawers-20261211.md" ID="N_1022" />
          </node>
        </node>
        <node TEXT="[P1] DRAWER-12 批量模型勾选与显式保存 · 通过" ID="CASE_DRAWER-12" FOLDED="true">
          <node TEXT="环境：Linux、Codex内置浏览器、实际管理端React组件与本机合成API；无正式服务或数据库" ID="N_1024" />
          <node TEXT="前置条件" ID="N_1025" FOLDED="true">
            <node TEXT="1. 启动admin/tests/drawers的隔离页面，只使用TEST-MAP合成数据。" ID="N_1026" />
            <node TEXT="2. 准备目录写入计数和快照；密钥输入仅使用明确的假值。" ID="N_1027" />
          </node>
          <node TEXT="操作步骤" ID="N_1028" FOLDED="true">
            <node TEXT="1. 探测合成模型并勾选，尝试关闭。" ID="N_1029" />
            <node TEXT="2. 选择继续编辑，核对勾选后点击保存选中模型。" ID="N_1030" />
          </node>
          <node TEXT="预期结果" ID="N_1031" FOLDED="true">
            <node TEXT="1. 探测和勾选不直接写入模型列表。" ID="N_1032" />
            <node TEXT="2. 关闭有提示且继续编辑保留选择；只有保存调用导入。" ID="N_1033" />
          </node>
          <node TEXT="证据要求" ID="N_1034" FOLDED="true">
            <node TEXT="1. 记录页面名称、输入、提示、关闭或保存后的列表状态。" ID="N_1035" />
            <node TEXT="2. 核对合成接口写入记录，区分UI合成验证与真实后端验收。" ID="N_1036" />
          </node>
          <node TEXT="测试数据：TEST-服务、TEST-模型、TEST-协议、TEST-人物生平及TEST-MAP假密钥。" ID="N_1037" />
          <node TEXT="清理：停止本轮本机测试服务，关闭测试页；保存去敏快照和接口计数，不修改正式服务。" ID="N_1038" />
          <node TEXT="执行记录：通过" ID="N_1039" FOLDED="true">
            <node TEXT="本轮管理端抽屉专项，浏览器操作实际组件、合成API；不扩大为真实数据库、云模型或全部后台功能验收。" ID="N_1040" />
            <node TEXT="实际结果：勾选关闭有提示，继续编辑保留1项选择；保存后一次导入并出现TEST-探测模型。" ID="N_1041" />
            <node TEXT="执行时间：2026-12-11T18:15:06+08:00" ID="N_1042" />
            <node TEXT="证据：docs/testing/evidence/admin-drawers-20261211.json#DRAWER-12" ID="N_1043" />
            <node TEXT="证据：docs/testing/admin-drawers-20261211.md" ID="N_1044" />
          </node>
        </node>
      </node>
    </node>
    <node TEXT="模型目录、能力绑定与服务测试（103例）" ID="N_1045" FOLDED="true" POSITION="right">
      <node TEXT="模型目录与绑定" ID="N_1046" FOLDED="true">
        <node TEXT="[P0] MODEL-01 一套 API 复用多个模型 · 部分完成" ID="CASE_MODEL-01" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_1048" />
          <node TEXT="前置条件" ID="N_1049" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_1050" />
            <node TEXT="2. 建立两个测试 API，模拟端点记录路径、模型名、鉴权和参数。" ID="N_1051" />
          </node>
          <node TEXT="操作步骤" ID="N_1052" FOLDED="true">
            <node TEXT="1. 保存并刷新模型目录" ID="N_1053" />
            <node TEXT="2. 分别发送聊天与记忆提取请求" ID="N_1054" />
          </node>
          <node TEXT="预期结果" ID="N_1055" FOLDED="true">
            <node TEXT="1. 模型关联相同 API 但远端 model 分别正确" ID="N_1056" />
            <node TEXT="2. 后台可单独编辑模型参数而不复制密钥" ID="N_1057" />
          </node>
          <node TEXT="证据要求" ID="N_1058" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_1059" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_1060" />
          </node>
          <node TEXT="测试数据：API-A 下配置 chat-a、memory-a 两模型" ID="N_1061" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_1062" />
          <node TEXT="执行记录：部分完成" ID="N_1063" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_1064" />
            <node TEXT="实际结果：同API挂两模型及独立用途绑定保存成功；Go验证共享API迁移及不同远端模型；未完成：两端模型目录编辑后实际聊天/记忆出站逐项核对未完成" ID="N_1065" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_1066" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_1067" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/api-checks.json" ID="N_1068" />
          </node>
        </node>
        <node TEXT="[P0] MODEL-02 下拉列表按能力筛选 · 部分完成" ID="CASE_MODEL-02" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_1070" />
          <node TEXT="前置条件" ID="N_1071" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_1072" />
            <node TEXT="2. 建立两个测试 API，模拟端点记录路径、模型名、鉴权和参数。" ID="N_1073" />
          </node>
          <node TEXT="操作步骤" ID="N_1074" FOLDED="true">
            <node TEXT="1. 逐个打开用途绑定下拉" ID="N_1075" />
            <node TEXT="2. 直接提交能力不匹配绑定" ID="N_1076" />
          </node>
          <node TEXT="预期结果" ID="N_1077" FOLDED="true">
            <node TEXT="1. 列表只包含兼容模型" ID="N_1078" />
            <node TEXT="2. 后端也拒绝不兼容绑定，不能只靠 UI 限制" ID="N_1079" />
          </node>
          <node TEXT="证据要求" ID="N_1080" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_1081" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_1082" />
          </node>
          <node TEXT="测试数据：chat-only、vision-only、stt-only、tts-only" ID="N_1083" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_1084" />
          <node TEXT="执行记录：部分完成" ID="N_1085" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_1086" />
            <node TEXT="实际结果：PC下拉按能力筛选，后端不兼容绑定422；各单用途模型选项正确；未完成：移动后台全部用途下拉未逐一检查" ID="N_1087" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_1088" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/browser-initial-observations.json" ID="N_1089" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/api-checks.json" ID="N_1090" />
            <node TEXT="历史参考（非本例完整通过）：P0-D01" ID="N_1091" />
          </node>
        </node>
        <node TEXT="[P0] MODEL-03 各用途独立路由 · 部分完成" ID="CASE_MODEL-03" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_1093" />
          <node TEXT="前置条件" ID="N_1094" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_1095" />
            <node TEXT="2. 建立两个测试 API，模拟端点记录路径、模型名、鉴权和参数。" ID="N_1096" />
          </node>
          <node TEXT="操作步骤" ID="N_1097" FOLDED="true">
            <node TEXT="1. 逐类触发一个操作" ID="N_1098" />
            <node TEXT="2. 检查模拟服务的实际目标模型" ID="N_1099" />
          </node>
          <node TEXT="预期结果" ID="N_1100" FOLDED="true">
            <node TEXT="1. 各请求使用对应用途模型" ID="N_1101" />
            <node TEXT="2. 修改一个用途不静默修改其他绑定" ID="N_1102" />
          </node>
          <node TEXT="证据要求" ID="N_1103" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_1104" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_1105" />
          </node>
          <node TEXT="测试数据：chat/memory/summary/vision/image/stt/tts/embedding/rerank/tools/realtime 各设置不同测试标识" ID="N_1106" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_1107" />
          <node TEXT="执行记录：部分完成" ID="N_1108" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_1109" />
            <node TEXT="实际结果：适配器测试覆盖各类独立路由；合成请求日志含chat/memory/vision/image/stt/tts/embedding等模型；未完成：未在两端逐个触发全部用途并核对realtime、tools、summary独立切换" ID="N_1110" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_1111" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_1112" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/browser-followup-observations.json" ID="N_1113" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/supplemental-api.json" ID="N_1114" />
          </node>
        </node>
        <node TEXT="[P0] MODEL-04 被引用模型停用或删除 · 部分完成" ID="CASE_MODEL-04" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_1116" />
          <node TEXT="前置条件" ID="N_1117" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_1118" />
            <node TEXT="2. 建立两个测试 API，模拟端点记录路径、模型名、鉴权和参数。" ID="N_1119" />
          </node>
          <node TEXT="操作步骤" ID="N_1120" FOLDED="true">
            <node TEXT="1. 尝试停用/删除" ID="N_1121" />
            <node TEXT="2. 换绑 chat-b 后再删除" ID="N_1122" />
          </node>
          <node TEXT="预期结果" ID="N_1123" FOLDED="true">
            <node TEXT="1. 存在引用时拒绝并说明原因" ID="N_1124" />
            <node TEXT="2. 显式换绑后可删除，不自动挑选未知模型" ID="N_1125" />
          </node>
          <node TEXT="证据要求" ID="N_1126" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_1127" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_1128" />
          </node>
          <node TEXT="测试数据：已绑定的 chat-a" ID="N_1129" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_1130" />
          <node TEXT="执行记录：部分完成" ID="N_1131" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_1132" />
            <node TEXT="实际结果：停用/删除被绑定模型均422，拒绝原因可定位；无效批次不改变目录；未完成：两端显式换绑后再删除的界面步骤未执行" ID="N_1133" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_1134" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_1135" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/api-checks.json" ID="N_1136" />
          </node>
        </node>
        <node TEXT="[P1] MODEL-05 目录并发与事务性 · 部分完成" ID="CASE_MODEL-05" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_1138" />
          <node TEXT="前置条件" ID="N_1139" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_1140" />
            <node TEXT="2. 建立两个测试 API，模拟端点记录路径、模型名、鉴权和参数。" ID="N_1141" />
          </node>
          <node TEXT="操作步骤" ID="N_1142" FOLDED="true">
            <node TEXT="1. 同时保存不同版本" ID="N_1143" />
            <node TEXT="2. 整批提交含无效引用的数据" ID="N_1144" />
          </node>
          <node TEXT="预期结果" ID="N_1145" FOLDED="true">
            <node TEXT="1. 旧版本产生冲突" ID="N_1146" />
            <node TEXT="2. 无效整批不部分写入 API/模型/绑定" ID="N_1147" />
          </node>
          <node TEXT="证据要求" ID="N_1148" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_1149" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_1150" />
          </node>
          <node TEXT="测试数据：两个编辑器和一项无效绑定" ID="N_1151" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_1152" />
          <node TEXT="执行记录：部分完成" ID="N_1153" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_1154" />
            <node TEXT="实际结果：旧revision保存409，无效引用422且目录revision/整批内容未部分提交；未完成：移动与PC同时保存的界面冲突流程未执行" ID="N_1155" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_1156" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_1157" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/api-checks.json" ID="N_1158" />
          </node>
        </node>
        <node TEXT="[P1] MODEL-06 预设可选且不覆盖自选 · 部分完成" ID="CASE_MODEL-06" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_1160" />
          <node TEXT="前置条件" ID="N_1161" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_1162" />
            <node TEXT="2. 建立两个测试 API，模拟端点记录路径、模型名、鉴权和参数。" ID="N_1163" />
          </node>
          <node TEXT="操作步骤" ID="N_1164" FOLDED="true">
            <node TEXT="1. 添加预设草稿后查看绑定" ID="N_1165" />
            <node TEXT="2. 首次应用方案并再次启动" ID="N_1166" />
          </node>
          <node TEXT="预期结果" ID="N_1167" FOLDED="true">
            <node TEXT="1. 添加草稿不自动绑定或联网" ID="N_1168" />
            <node TEXT="2. 方案备份/应用只执行一次，重启保留手动修改" ID="N_1169" />
          </node>
          <node TEXT="证据要求" ID="N_1170" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_1171" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_1172" />
          </node>
          <node TEXT="测试数据：已有手动绑定，未应用的服务预设" ID="N_1173" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_1174" />
          <node TEXT="执行记录：部分完成" ID="N_1175" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_1176" />
            <node TEXT="实际结果：可选预设、一次性备份/应用、保留手动配置及流式目录兼容Go测试通过；未完成：两端添加草稿不联网/不自动绑定和重启后的界面检查未执行" ID="N_1177" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_1178" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_1179" />
          </node>
        </node>
      </node>
      <node TEXT="每种模型能力的测试入口" ID="N_1180" FOLDED="true">
        <node TEXT="[P0] MODEL-07 文字模型测试 · 部分完成" ID="CASE_MODEL-07" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_1182" />
          <node TEXT="前置条件" ID="N_1183" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_1184" />
            <node TEXT="2. 使用可控模拟服务及测试文件；需要真实服务评估时另记费用、模型版本和测试样本。" ID="N_1185" />
          </node>
          <node TEXT="操作步骤" ID="N_1186" FOLDED="true">
            <node TEXT="1. 点击该模型测试" ID="N_1187" />
            <node TEXT="2. 让模拟服务改为鉴权失败再测试" ID="N_1188" />
          </node>
          <node TEXT="预期结果" ID="N_1189" FOLDED="true">
            <node TEXT="1. 成功结果含可核对文本/状态" ID="N_1190" />
            <node TEXT="2. 失败有原因，不因 HTTP 外壳 200 判为成功" ID="N_1191" />
          </node>
          <node TEXT="证据要求" ID="N_1192" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_1193" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_1194" />
          </node>
          <node TEXT="测试数据：已保存 chat 模型，返回固定文本" ID="N_1195" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_1196" />
          <node TEXT="执行记录：部分完成" ID="N_1197" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_1198" />
            <node TEXT="实际结果：文字连接测试返回可核对ok/latency_ms并显示通过，符合原用例“文本/状态”中的状态分支；无正文预览不单独判失败；未完成：两端鉴权失败参数和移动测试尚未完整执行；初版过严断言已更正并保留记录" ID="N_1199" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_1200" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/acceptance-summary.json" ID="N_1201" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/browser-initial-observations.json" ID="N_1202" />
          </node>
        </node>
        <node TEXT="[P0] MODEL-08 看图能力测试 · 用户豁免（验收接受）" ID="CASE_MODEL-08" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_1204" />
          <node TEXT="前置条件" ID="N_1205" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_1206" />
            <node TEXT="2. 使用可控模拟服务及测试文件；需要真实服务评估时另记费用、模型版本和测试样本。" ID="N_1207" />
          </node>
          <node TEXT="操作步骤" ID="N_1208" FOLDED="true">
            <node TEXT="1. 提交测试图片并点击能力测试" ID="N_1209" />
            <node TEXT="2. 检查出站多模态消息" ID="N_1210" />
          </node>
          <node TEXT="预期结果" ID="N_1211" FOLDED="true">
            <node TEXT="1. 实际包含可解码图片与指定模型" ID="N_1212" />
            <node TEXT="2. 结果显示看图响应，失败不伪装成文字能力通过" ID="N_1213" />
          </node>
          <node TEXT="证据要求" ID="N_1214" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_1215" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_1216" />
          </node>
          <node TEXT="测试数据：合成红蓝色块 PNG，vision 模型" ID="N_1217" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_1218" />
          <node TEXT="执行记录：用户豁免（验收接受）" ID="N_1219" FOLDED="true">
            <node TEXT="用户启动的独立Compose测试栈，实际容器服务、本机合成模型；当前仅Web，非全量192例重跑。" ID="N_1220" />
            <node TEXT="实际结果：用户明确决定文件选择器不可测试则免测并验收接受。相关接口既有验证保留；文件选择及依赖流程本轮未执行，不作为实测通过。" ID="N_1221" />
            <node TEXT="执行时间：2026-12-03T20:13:50+08:00" ID="N_1222" />
            <node TEXT="证据：docs/testing/evidence/web-continuation-20261203/acceptance-decisions.json" ID="N_1223" />
          </node>
        </node>
        <node TEXT="[P1] MODEL-09 生图能力测试 · 通过" ID="CASE_MODEL-09" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_1225" />
          <node TEXT="前置条件" ID="N_1226" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_1227" />
            <node TEXT="2. 使用可控模拟服务及测试文件；需要真实服务评估时另记费用、模型版本和测试样本。" ID="N_1228" />
          </node>
          <node TEXT="操作步骤" ID="N_1229" FOLDED="true">
            <node TEXT="1. 执行生图测试" ID="N_1230" />
            <node TEXT="2. 验证返回图片字节与显示" ID="N_1231" />
          </node>
          <node TEXT="预期结果" ID="N_1232" FOLDED="true">
            <node TEXT="1. 实际使用 image 绑定和协议" ID="N_1233" />
            <node TEXT="2. 图片可解码且显示，不能仅用文本成功替代" ID="N_1234" />
          </node>
          <node TEXT="证据要求" ID="N_1235" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_1236" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_1237" />
          </node>
          <node TEXT="测试数据：固定提示词和返回 PNG 的 image 模型" ID="N_1238" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_1239" />
          <node TEXT="执行记录：通过" ID="N_1240" FOLDED="true">
            <node TEXT="2026-12-03针对性Web修复回归，真实隔离PG、可控上游；不代表全部平台/参数重跑。" ID="N_1241" />
            <node TEXT="实际结果：F-02已修复：PC和移动Web分别点击生图诊断，使用image-r1/Images协议；真实PNG字节返回并显示，浏览器两端naturalWidth/height=1且complete=true。" ID="N_1242" />
            <node TEXT="执行时间：2026-12-03T17:42:06+08:00" ID="N_1243" />
            <node TEXT="证据：docs/testing/evidence/fixes-20261203/go-summary.json" ID="N_1244" />
            <node TEXT="证据：docs/testing/evidence/fixes-20261203/browser-observations.json" ID="N_1245" />
            <node TEXT="证据：docs/testing/evidence/fixes-20261203/api-checks.json" ID="N_1246" />
          </node>
        </node>
        <node TEXT="[P0] MODEL-10 STT 能力测试 · 用户豁免（验收接受）" ID="CASE_MODEL-10" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_1248" />
          <node TEXT="前置条件" ID="N_1249" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_1250" />
            <node TEXT="2. 使用可控模拟服务及测试文件；需要真实服务评估时另记费用、模型版本和测试样本。" ID="N_1251" />
          </node>
          <node TEXT="操作步骤" ID="N_1252" FOLDED="true">
            <node TEXT="1. 上传并执行 STT 测试" ID="N_1253" />
            <node TEXT="2. 改为坏音频后再测" ID="N_1254" />
          </node>
          <node TEXT="预期结果" ID="N_1255" FOLDED="true">
            <node TEXT="1. 转写正文可核对且未自动发送聊天" ID="N_1256" />
            <node TEXT="2. 坏音频有明确错误，不遗留临时文件" ID="N_1257" />
          </node>
          <node TEXT="证据要求" ID="N_1258" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_1259" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_1260" />
          </node>
          <node TEXT="测试数据：合成 2 秒 WAV、预期转写 测试录音甲" ID="N_1261" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_1262" />
          <node TEXT="执行记录：用户豁免（验收接受）" ID="N_1263" FOLDED="true">
            <node TEXT="用户启动的独立Compose测试栈，实际容器服务、本机合成模型；当前仅Web，非全量192例重跑。" ID="N_1264" />
            <node TEXT="实际结果：用户明确决定文件选择器不可测试则免测并验收接受。相关接口既有验证保留；文件选择及依赖流程本轮未执行，不作为实测通过。" ID="N_1265" />
            <node TEXT="执行时间：2026-12-03T20:13:50+08:00" ID="N_1266" />
            <node TEXT="证据：docs/testing/evidence/web-continuation-20261203/acceptance-decisions.json" ID="N_1267" />
          </node>
        </node>
        <node TEXT="[P0] MODEL-11 TTS 能力测试 · 部分完成" ID="CASE_MODEL-11" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_1269" />
          <node TEXT="前置条件" ID="N_1270" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_1271" />
            <node TEXT="2. 使用可控模拟服务及测试文件；需要真实服务评估时另记费用、模型版本和测试样本。" ID="N_1272" />
          </node>
          <node TEXT="操作步骤" ID="N_1273" FOLDED="true">
            <node TEXT="1. 执行 TTS 测试并点击播放" ID="N_1274" />
            <node TEXT="2. 检查音频格式和播放结束" ID="N_1275" />
          </node>
          <node TEXT="预期结果" ID="N_1276" FOLDED="true">
            <node TEXT="1. 返回音频可解码播放" ID="N_1277" />
            <node TEXT="2. 响应不是 JSON 错误被误存成音频" ID="N_1278" />
          </node>
          <node TEXT="证据要求" ID="N_1279" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_1280" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_1281" />
          </node>
          <node TEXT="测试数据：测试句 你好甲、返回 WAV/MP3" ID="N_1282" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_1283" />
          <node TEXT="执行记录：部分完成" ID="N_1284" FOLDED="true">
            <node TEXT="2026-12-03针对性Web修复回归，真实隔离PG、可控上游；不代表全部平台/参数重跑。" ID="N_1285" />
            <node TEXT="实际结果：F-02已修复：两套Web可播放返回WAV；PC readyState4/duration1/paused=false/error=null，移动Web显示停止按钮后自然结束；JSON错误音频拒绝测试通过。 未完成：MP3在两套Web的播放/结束矩阵尚未完整执行；音质未评估。" ID="N_1286" />
            <node TEXT="执行时间：2026-12-03T17:42:06+08:00" ID="N_1287" />
            <node TEXT="证据：docs/testing/evidence/fixes-20261203/go-summary.json" ID="N_1288" />
            <node TEXT="证据：docs/testing/evidence/fixes-20261203/browser-observations.json" ID="N_1289" />
            <node TEXT="证据：docs/testing/evidence/fixes-20261203/api-checks.json" ID="N_1290" />
          </node>
        </node>
        <node TEXT="[P0] MODEL-12 向量能力测试 · 部分完成" ID="CASE_MODEL-12" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_1292" />
          <node TEXT="前置条件" ID="N_1293" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_1294" />
            <node TEXT="2. 使用可控模拟服务及测试文件；需要真实服务评估时另记费用、模型版本和测试样本。" ID="N_1295" />
          </node>
          <node TEXT="操作步骤" ID="N_1296" FOLDED="true">
            <node TEXT="1. 调用 embedding 测试" ID="N_1297" />
            <node TEXT="2. 核对维度、数量与有限数值" ID="N_1298" />
          </node>
          <node TEXT="预期结果" ID="N_1299" FOLDED="true">
            <node TEXT="1. 每条输入都有向量且维度一致" ID="N_1300" />
            <node TEXT="2. 空向量、NaN 或维度错误不能判成功" ID="N_1301" />
          </node>
          <node TEXT="证据要求" ID="N_1302" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_1303" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_1304" />
          </node>
          <node TEXT="测试数据：两段相似短句、一段无关文本" ID="N_1305" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_1306" />
          <node TEXT="执行记录：部分完成" ID="N_1307" FOLDED="true">
            <node TEXT="2026-12-03补测；业务API/PG为实际partner-web-test容器，合成网桥上游；修复后PC/移动Web使用本机新构建资源，非移动实机。整例通过包含历史已验证步骤。" ID="N_1308" />
            <node TEXT="实际结果：F-01/F-02已修复：请求3维返回2维、全零向量拒绝；两套Web显示3条3维及完整向量，通用和方舟边界回归通过。 未完成：所有空向量/非有限数值/坏维度在两端界面的组合未逐个操作。；实际方舟2048维模型3输入返回维度正确，相关性排序合理；界面空/非法向量矩阵仍未补齐。" ID="N_1309" />
            <node TEXT="执行时间：2026-12-03T22:47:19.943741+08:00" ID="N_1310" />
            <node TEXT="证据：docs/testing/evidence/fixes-20261203/go-summary.json" ID="N_1311" />
            <node TEXT="证据：docs/testing/evidence/fixes-20261203/browser-observations.json" ID="N_1312" />
            <node TEXT="证据：docs/testing/evidence/fixes-20261203/api-checks.json" ID="N_1313" />
            <node TEXT="证据：docs/testing/evidence/web-exceptions-20261203/live-model-samples.json" ID="N_1314" />
            <node TEXT="证据：docs/testing/evidence/web-exceptions-20261203/live-model-tests.log" ID="N_1315" />
          </node>
        </node>
        <node TEXT="[P1] MODEL-13 重排能力测试 · 部分完成" ID="CASE_MODEL-13" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_1317" />
          <node TEXT="前置条件" ID="N_1318" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_1319" />
            <node TEXT="2. 使用可控模拟服务及测试文件；需要真实服务评估时另记费用、模型版本和测试样本。" ID="N_1320" />
          </node>
          <node TEXT="操作步骤" ID="N_1321" FOLDED="true">
            <node TEXT="1. 执行 rerank 测试" ID="N_1322" />
            <node TEXT="2. 注入重复 index/越界/非有限分值" ID="N_1323" />
          </node>
          <node TEXT="预期结果" ID="N_1324" FOLDED="true">
            <node TEXT="1. 合法排名结果可核对" ID="N_1325" />
            <node TEXT="2. 非法结果被拒绝或降级，不能破坏普通聊天" ID="N_1326" />
          </node>
          <node TEXT="证据要求" ID="N_1327" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_1328" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_1329" />
          </node>
          <node TEXT="测试数据：查询及三个已知候选，模拟固定排名" ID="N_1330" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_1331" />
          <node TEXT="执行记录：部分完成" ID="N_1332" FOLDED="true">
            <node TEXT="2026-12-03针对性Web修复回归，真实隔离PG、可控上游；不代表全部平台/参数重跑。" ID="N_1333" />
            <node TEXT="实际结果：F-02已修复：两套Web显示候选文本和0.9/0.1实际排名分值；非法排名适配器测试通过。 未完成：固定3候选及重复/越界/非有限值在两套界面的全部错误组合尚未逐项操作。" ID="N_1334" />
            <node TEXT="执行时间：2026-12-03T17:42:06+08:00" ID="N_1335" />
            <node TEXT="证据：docs/testing/evidence/fixes-20261203/go-summary.json" ID="N_1336" />
            <node TEXT="证据：docs/testing/evidence/fixes-20261203/browser-observations.json" ID="N_1337" />
            <node TEXT="证据：docs/testing/evidence/fixes-20261203/api-checks.json" ID="N_1338" />
          </node>
        </node>
        <node TEXT="[P0] MODEL-14 流式 ASR/TTS 测试 · 部分完成" ID="CASE_MODEL-14" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_1340" />
          <node TEXT="前置条件" ID="N_1341" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_1342" />
            <node TEXT="2. 使用可控模拟服务及测试文件；需要真实服务评估时另记费用、模型版本和测试样本。" ID="N_1343" />
          </node>
          <node TEXT="操作步骤" ID="N_1344" FOLDED="true">
            <node TEXT="1. 分别测试 realtime_stt 和 realtime_tts" ID="N_1345" />
            <node TEXT="2. 注入握手失败和中途断流" ID="N_1346" />
          </node>
          <node TEXT="预期结果" ID="N_1347" FOLDED="true">
            <node TEXT="1. 两种用途分别检查且报实际阶段" ID="N_1348" />
            <node TEXT="2. 只连通 URL 不算识别或播放能力通过" ID="N_1349" />
          </node>
          <node TEXT="证据要求" ID="N_1350" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_1351" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_1352" />
          </node>
          <node TEXT="测试数据：模拟 WebSocket 上游分别发识别帧与 PCM" ID="N_1353" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_1354" />
          <node TEXT="执行记录：部分完成" ID="N_1355" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_1356" />
            <node TEXT="实际结果：流式ASR/TTS供应商线协议、done与final语义及PCM播放缓冲的自动化通过；未完成：两端后台分别诊断、握手失败和断流阶段提示未完整执行；真实收放音未测" ID="N_1357" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_1358" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_1359" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/client-tests.tap" ID="N_1360" />
          </node>
        </node>
        <node TEXT="[P1] MODEL-15 自定义兼容路径 · 部分完成" ID="CASE_MODEL-15" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_1362" />
          <node TEXT="前置条件" ID="N_1363" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_1364" />
            <node TEXT="2. 使用可控模拟服务及测试文件；需要真实服务评估时另记费用、模型版本和测试样本。" ID="N_1365" />
          </node>
          <node TEXT="操作步骤" ID="N_1366" FOLDED="true">
            <node TEXT="1. 逐类触发测试并记录 URL" ID="N_1367" />
            <node TEXT="2. 恢复默认路径再测" ID="N_1368" />
          </node>
          <node TEXT="预期结果" ID="N_1369" FOLDED="true">
            <node TEXT="1. 使用已保存的自定义路径和正确鉴权" ID="N_1370" />
            <node TEXT="2. 错误路径显示服务错误，不回退到其他供应商" ID="N_1371" />
          </node>
          <node TEXT="证据要求" ID="N_1372" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_1373" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_1374" />
          </node>
          <node TEXT="测试数据：每种能力的 paths 配置为 /test/custom/..." ID="N_1375" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_1376" />
          <node TEXT="执行记录：部分完成" ID="N_1377" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_1378" />
            <node TEXT="实际结果：自定义HTTP能力路径/鉴权Go测试通过，包含语音、图片、向量、重排；未完成：两端后台保存路径后逐类测试及WS自定义路径/错误路径恢复未完整执行" ID="N_1379" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_1380" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_1381" />
          </node>
        </node>
        <node TEXT="[P0] MODEL-16 记忆和摘要使用强模型独立配置 · 部分完成" ID="CASE_MODEL-16" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_1383" />
          <node TEXT="前置条件" ID="N_1384" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_1385" />
            <node TEXT="2. 使用可控模拟服务及测试文件；需要真实服务评估时另记费用、模型版本和测试样本。" ID="N_1386" />
          </node>
          <node TEXT="操作步骤" ID="N_1387" FOLDED="true">
            <node TEXT="1. 触发一次即时记忆和一次周期摘要" ID="N_1388" />
            <node TEXT="2. 清空独立 summary 后再次整理" ID="N_1389" />
          </node>
          <node TEXT="预期结果" ID="N_1390" FOLDED="true">
            <node TEXT="1. 提取走 memory-strong，摘要走 summary-b" ID="N_1391" />
            <node TEXT="2. 未独立绑定摘要时按约定跟随 memory，而非误用 chat-a" ID="N_1392" />
          </node>
          <node TEXT="证据要求" ID="N_1393" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_1394" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_1395" />
          </node>
          <node TEXT="测试数据：chat-a、memory-strong、summary-b 三个不同标识" ID="N_1396" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_1397" />
          <node TEXT="执行记录：部分完成" ID="N_1398" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_1399" />
            <node TEXT="实际结果：memory/summary分别存在独立绑定；摘要失败回滚与记忆/摘要分离的集成测试通过；未完成：清空独立summary后跟随memory的完整周期及两端配置流程未补测" ID="N_1400" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_1401" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_1402" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/api-checks.json" ID="N_1403" />
          </node>
        </node>
      </node>
      <node TEXT="协议重构：配置与迁移" ID="N_1404" FOLDED="true">
        <node TEXT="[P0] PROTO-01 已保存适配器迁移、重复迁移 · 通过" ID="CASE_PROTO-01" FOLDED="true">
          <node TEXT="环境：Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。" ID="N_1406" />
          <node TEXT="前置条件" ID="N_1407" FOLDED="true">
            <node TEXT="1. 使用本轮合成数据；正式服务、真实账号和模型分配不参与此例。" ID="N_1408" />
            <node TEXT="2. 已构建本轮代码；具备可连接的隔离测试数据库；上游只使用本地模拟。" ID="N_1409" />
          </node>
          <node TEXT="操作步骤" ID="N_1410" FOLDED="true">
            <node TEXT="1. 将旧版服务、模型与绑定转换为操作配置" ID="N_1411" />
            <node TEXT="2. 重复迁移，并放入不对应的域名/模型名检查是否发生猜测" ID="N_1412" />
          </node>
          <node TEXT="预期结果" ID="N_1413" FOLDED="true">
            <node TEXT="1. 原协议显式映射；再次迁移不改变配置，不根据域名或模型名猜协议" ID="N_1414" />
            <node TEXT="2. 不得把模拟结果扩展为真实云端权限、准确率、音质或移动安装包通过。" ID="N_1415" />
          </node>
          <node TEXT="证据要求" ID="N_1416" FOLDED="true">
            <node TEXT="1. 保存本例输入、输出/状态或界面观察。" ID="N_1417" />
            <node TEXT="2. 记录是否为模拟供应商及隔离数据库；附件不得包含真实密钥。" ID="N_1418" />
          </node>
          <node TEXT="测试数据：TEST-MAP-PROTOCOL；合成文字/图片/静音 WAV、示例音频 URL与测试密钥引用，具体数据见对应自动化测试。" ID="N_1419" />
          <node TEXT="清理：临时数据库 schema 由测试删除；合成后台状态只保留在 .build 验收夹具；本轮不改正式模型绑定。" ID="N_1420" />
          <node TEXT="执行记录：通过" ID="N_1421" FOLDED="true">
            <node TEXT="Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。" ID="N_1422" />
            <node TEXT="实际结果：原协议显式映射；再次迁移不改变配置，不根据域名或模型名猜协议" ID="N_1423" />
            <node TEXT="执行时间：2026-12-05T15:48:05.537773263+08:00" ID="N_1424" />
            <node TEXT="证据：docs/testing/protocol-adapters-20261205.md" ID="N_1425" />
            <node TEXT="证据：docs/testing/evidence/protocol-adapters-20261205/case-evidence.json" ID="N_1426" />
          </node>
        </node>
        <node TEXT="[P0] PROTO-02 六种类型与参数隔离 · 通过" ID="CASE_PROTO-02" FOLDED="true">
          <node TEXT="环境：Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。" ID="N_1428" />
          <node TEXT="前置条件" ID="N_1429" FOLDED="true">
            <node TEXT="1. 使用本轮合成数据；正式服务、真实账号和模型分配不参与此例。" ID="N_1430" />
            <node TEXT="2. 已构建本轮代码；具备可连接的隔离测试数据库；上游只使用本地模拟。" ID="N_1431" />
          </node>
          <node TEXT="操作步骤" ID="N_1432" FOLDED="true">
            <node TEXT="1. 导入六种类型的示例并在隔离数据库往返保存" ID="N_1433" />
            <node TEXT="2. 构造类型、能力与专用参数的交叉错配" ID="N_1434" />
          </node>
          <node TEXT="预期结果" ID="N_1435" FOLDED="true">
            <node TEXT="1. 不兼容的模型类型、能力与参数被拒绝；七个示例模型可以导入并往返保存" ID="N_1436" />
            <node TEXT="2. 不得把模拟结果扩展为真实云端权限、准确率、音质或移动安装包通过。" ID="N_1437" />
          </node>
          <node TEXT="证据要求" ID="N_1438" FOLDED="true">
            <node TEXT="1. 保存本例输入、输出/状态或界面观察。" ID="N_1439" />
            <node TEXT="2. 记录是否为模拟供应商及隔离数据库；附件不得包含真实密钥。" ID="N_1440" />
          </node>
          <node TEXT="测试数据：TEST-MAP-PROTOCOL；合成文字/图片/静音 WAV、示例音频 URL与测试密钥引用，具体数据见对应自动化测试。" ID="N_1441" />
          <node TEXT="清理：临时数据库 schema 由测试删除；合成后台状态只保留在 .build 验收夹具；本轮不改正式模型绑定。" ID="N_1442" />
          <node TEXT="执行记录：通过" ID="N_1443" FOLDED="true">
            <node TEXT="Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。" ID="N_1444" />
            <node TEXT="实际结果：不兼容的模型类型、能力与参数被拒绝；七个示例模型可以导入并往返保存" ID="N_1445" />
            <node TEXT="执行时间：2026-12-05T15:48:05.537773263+08:00" ID="N_1446" />
            <node TEXT="证据：docs/testing/protocol-adapters-20261205.md" ID="N_1447" />
            <node TEXT="证据：docs/testing/evidence/protocol-adapters-20261205/case-evidence.json" ID="N_1448" />
          </node>
        </node>
        <node TEXT="[P0] PROTO-03 未知协议、版本、调用方式 · 通过" ID="CASE_PROTO-03" FOLDED="true">
          <node TEXT="环境：Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。" ID="N_1450" />
          <node TEXT="前置条件" ID="N_1451" FOLDED="true">
            <node TEXT="1. 使用本轮合成数据；正式服务、真实账号和模型分配不参与此例。" ID="N_1452" />
            <node TEXT="2. 已构建本轮代码；具备可连接的隔离测试数据库；上游只使用本地模拟。" ID="N_1453" />
          </node>
          <node TEXT="操作步骤" ID="N_1454" FOLDED="true">
            <node TEXT="1. 分别修改协议 ID、版本及调用方式" ID="N_1455" />
            <node TEXT="2. 执行目录和操作校验并检查拒绝结果" ID="N_1456" />
          </node>
          <node TEXT="预期结果" ID="N_1457" FOLDED="true">
            <node TEXT="1. 保存校验拒绝不存在或不支持的组合" ID="N_1458" />
            <node TEXT="2. 不得把模拟结果扩展为真实云端权限、准确率、音质或移动安装包通过。" ID="N_1459" />
          </node>
          <node TEXT="证据要求" ID="N_1460" FOLDED="true">
            <node TEXT="1. 保存本例输入、输出/状态或界面观察。" ID="N_1461" />
            <node TEXT="2. 记录是否为模拟供应商及隔离数据库；附件不得包含真实密钥。" ID="N_1462" />
          </node>
          <node TEXT="测试数据：TEST-MAP-PROTOCOL；合成文字/图片/静音 WAV、示例音频 URL与测试密钥引用，具体数据见对应自动化测试。" ID="N_1463" />
          <node TEXT="清理：临时数据库 schema 由测试删除；合成后台状态只保留在 .build 验收夹具；本轮不改正式模型绑定。" ID="N_1464" />
          <node TEXT="执行记录：通过" ID="N_1465" FOLDED="true">
            <node TEXT="Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。" ID="N_1466" />
            <node TEXT="实际结果：保存校验拒绝不存在或不支持的组合" ID="N_1467" />
            <node TEXT="执行时间：2026-12-05T15:48:05.537773263+08:00" ID="N_1468" />
            <node TEXT="证据：docs/testing/protocol-adapters-20261205.md" ID="N_1469" />
            <node TEXT="证据：docs/testing/evidence/protocol-adapters-20261205/case-evidence.json" ID="N_1470" />
          </node>
        </node>
        <node TEXT="[P0] PROTO-04 连接选择、鉴权、Header/Query · 通过" ID="CASE_PROTO-04" FOLDED="true">
          <node TEXT="环境：Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。" ID="N_1472" />
          <node TEXT="前置条件" ID="N_1473" FOLDED="true">
            <node TEXT="1. 使用本轮合成数据；正式服务、真实账号和模型分配不参与此例。" ID="N_1474" />
            <node TEXT="2. 已构建本轮代码；具备可连接的隔离测试数据库；上游只使用本地模拟。" ID="N_1475" />
          </node>
          <node TEXT="操作步骤" ID="N_1476" FOLDED="true">
            <node TEXT="1. 给两个连接设置不同地址、Header、Query 与鉴权引用" ID="N_1477" />
            <node TEXT="2. 选择第二连接调用模拟接口，再提交换行 Header 和凭据查询参数" ID="N_1478" />
          </node>
          <node TEXT="预期结果" ID="N_1479" FOLDED="true">
            <node TEXT="1. 操作使用所选连接；凭据 Header 与普通参数到达对应模拟接口；注入字段被拒绝" ID="N_1480" />
            <node TEXT="2. 不得把模拟结果扩展为真实云端权限、准确率、音质或移动安装包通过。" ID="N_1481" />
          </node>
          <node TEXT="证据要求" ID="N_1482" FOLDED="true">
            <node TEXT="1. 保存本例输入、输出/状态或界面观察。" ID="N_1483" />
            <node TEXT="2. 记录是否为模拟供应商及隔离数据库；附件不得包含真实密钥。" ID="N_1484" />
          </node>
          <node TEXT="测试数据：TEST-MAP-PROTOCOL；合成文字/图片/静音 WAV、示例音频 URL与测试密钥引用，具体数据见对应自动化测试。" ID="N_1485" />
          <node TEXT="清理：临时数据库 schema 由测试删除；合成后台状态只保留在 .build 验收夹具；本轮不改正式模型绑定。" ID="N_1486" />
          <node TEXT="执行记录：通过" ID="N_1487" FOLDED="true">
            <node TEXT="Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。" ID="N_1488" />
            <node TEXT="实际结果：操作使用所选连接；凭据 Header 与普通参数到达对应模拟接口；注入字段被拒绝" ID="N_1489" />
            <node TEXT="执行时间：2026-12-05T15:48:05.537773263+08:00" ID="N_1490" />
            <node TEXT="证据：docs/testing/protocol-adapters-20261205.md" ID="N_1491" />
            <node TEXT="证据：docs/testing/evidence/protocol-adapters-20261205/case-evidence.json" ID="N_1492" />
          </node>
        </node>
        <node TEXT="[P0] PROTO-05 多个同能力操作与用途跟随 · 通过" ID="CASE_PROTO-05" FOLDED="true">
          <node TEXT="环境：Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。" ID="N_1494" />
          <node TEXT="前置条件" ID="N_1495" FOLDED="true">
            <node TEXT="1. 使用本轮合成数据；正式服务、真实账号和模型分配不参与此例。" ID="N_1496" />
            <node TEXT="2. 已构建本轮代码；具备可连接的隔离测试数据库；上游只使用本地模拟。" ID="N_1497" />
          </node>
          <node TEXT="操作步骤" ID="N_1498" FOLDED="true">
            <node TEXT="1. 配置两个不同 ID 的同能力操作，先不指定绑定" ID="N_1499" />
            <node TEXT="2. 显式选择后再验证工具与摘要的跟随行为" ID="N_1500" />
          </node>
          <node TEXT="预期结果" ID="N_1501" FOLDED="true">
            <node TEXT="1. 未明确选择时拒绝歧义；工具跟随聊天操作、摘要跟随记忆操作" ID="N_1502" />
            <node TEXT="2. 不得把模拟结果扩展为真实云端权限、准确率、音质或移动安装包通过。" ID="N_1503" />
          </node>
          <node TEXT="证据要求" ID="N_1504" FOLDED="true">
            <node TEXT="1. 保存本例输入、输出/状态或界面观察。" ID="N_1505" />
            <node TEXT="2. 记录是否为模拟供应商及隔离数据库；附件不得包含真实密钥。" ID="N_1506" />
          </node>
          <node TEXT="测试数据：TEST-MAP-PROTOCOL；合成文字/图片/静音 WAV、示例音频 URL与测试密钥引用，具体数据见对应自动化测试。" ID="N_1507" />
          <node TEXT="清理：临时数据库 schema 由测试删除；合成后台状态只保留在 .build 验收夹具；本轮不改正式模型绑定。" ID="N_1508" />
          <node TEXT="执行记录：通过" ID="N_1509" FOLDED="true">
            <node TEXT="Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。" ID="N_1510" />
            <node TEXT="实际结果：未明确选择时拒绝歧义；工具跟随聊天操作、摘要跟随记忆操作" ID="N_1511" />
            <node TEXT="执行时间：2026-12-05T15:48:05.537773263+08:00" ID="N_1512" />
            <node TEXT="证据：docs/testing/protocol-adapters-20261205.md" ID="N_1513" />
            <node TEXT="证据：docs/testing/evidence/protocol-adapters-20261205/case-evidence.json" ID="N_1514" />
          </node>
        </node>
        <node TEXT="[P0] PROTO-06 PostgreSQL / YAML 往返兼容 · 通过" ID="CASE_PROTO-06" FOLDED="true">
          <node TEXT="环境：Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。" ID="N_1516" />
          <node TEXT="前置条件" ID="N_1517" FOLDED="true">
            <node TEXT="1. 使用本轮合成数据；正式服务、真实账号和模型分配不参与此例。" ID="N_1518" />
            <node TEXT="2. 已构建本轮代码；具备可连接的隔离测试数据库；上游只使用本地模拟。" ID="N_1519" />
          </node>
          <node TEXT="操作步骤" ID="N_1520" FOLDED="true">
            <node TEXT="1. 保存自定义路径、预设模型和明确操作绑定" ID="N_1521" />
            <node TEXT="2. 导出脱敏 YAML 并重新导入，比较保存前后的配置" ID="N_1522" />
          </node>
          <node TEXT="预期结果" ID="N_1523" FOLDED="true">
            <node TEXT="1. 自定义路径、密钥引用、操作与绑定保留；导出不包含密钥值" ID="N_1524" />
            <node TEXT="2. 不得把模拟结果扩展为真实云端权限、准确率、音质或移动安装包通过。" ID="N_1525" />
          </node>
          <node TEXT="证据要求" ID="N_1526" FOLDED="true">
            <node TEXT="1. 保存本例输入、输出/状态或界面观察。" ID="N_1527" />
            <node TEXT="2. 记录是否为模拟供应商及隔离数据库；附件不得包含真实密钥。" ID="N_1528" />
          </node>
          <node TEXT="测试数据：TEST-MAP-PROTOCOL；合成文字/图片/静音 WAV、示例音频 URL与测试密钥引用，具体数据见对应自动化测试。" ID="N_1529" />
          <node TEXT="清理：临时数据库 schema 由测试删除；合成后台状态只保留在 .build 验收夹具；本轮不改正式模型绑定。" ID="N_1530" />
          <node TEXT="执行记录：通过" ID="N_1531" FOLDED="true">
            <node TEXT="Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。" ID="N_1532" />
            <node TEXT="实际结果：自定义路径、密钥引用、操作与绑定保留；导出不包含密钥值" ID="N_1533" />
            <node TEXT="执行时间：2026-12-05T15:48:05.537773263+08:00" ID="N_1534" />
            <node TEXT="证据：docs/testing/protocol-adapters-20261205.md" ID="N_1535" />
            <node TEXT="证据：docs/testing/evidence/protocol-adapters-20261205/case-evidence.json" ID="N_1536" />
          </node>
        </node>
        <node TEXT="[P1] PROTO-07 向量协议与索引隔离 · 通过" ID="CASE_PROTO-07" FOLDED="true">
          <node TEXT="环境：Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。" ID="N_1538" />
          <node TEXT="前置条件" ID="N_1539" FOLDED="true">
            <node TEXT="1. 使用本轮合成数据；正式服务、真实账号和模型分配不参与此例。" ID="N_1540" />
            <node TEXT="2. 已构建本轮代码；具备可连接的隔离测试数据库；上游只使用本地模拟。" ID="N_1541" />
          </node>
          <node TEXT="操作步骤" ID="N_1542" FOLDED="true">
            <node TEXT="1. 为相同模型配置两个 embedding 协议" ID="N_1543" />
            <node TEXT="2. 比较索引命名空间，并运行原有向量回归" ID="N_1544" />
          </node>
          <node TEXT="预期结果" ID="N_1545" FOLDED="true">
            <node TEXT="1. 改变 embedding 协议会产生独立命名空间，避免复用旧向量" ID="N_1546" />
            <node TEXT="2. 不得把模拟结果扩展为真实云端权限、准确率、音质或移动安装包通过。" ID="N_1547" />
          </node>
          <node TEXT="证据要求" ID="N_1548" FOLDED="true">
            <node TEXT="1. 保存本例输入、输出/状态或界面观察。" ID="N_1549" />
            <node TEXT="2. 记录是否为模拟供应商及隔离数据库；附件不得包含真实密钥。" ID="N_1550" />
          </node>
          <node TEXT="测试数据：TEST-MAP-PROTOCOL；合成文字/图片/静音 WAV、示例音频 URL与测试密钥引用，具体数据见对应自动化测试。" ID="N_1551" />
          <node TEXT="清理：临时数据库 schema 由测试删除；合成后台状态只保留在 .build 验收夹具；本轮不改正式模型绑定。" ID="N_1552" />
          <node TEXT="执行记录：通过" ID="N_1553" FOLDED="true">
            <node TEXT="Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。" ID="N_1554" />
            <node TEXT="实际结果：改变 embedding 协议会产生独立命名空间，避免复用旧向量" ID="N_1555" />
            <node TEXT="执行时间：2026-12-05T15:48:05.537773263+08:00" ID="N_1556" />
            <node TEXT="证据：docs/testing/protocol-adapters-20261205.md" ID="N_1557" />
            <node TEXT="证据：docs/testing/evidence/protocol-adapters-20261205/case-evidence.json" ID="N_1558" />
          </node>
        </node>
      </node>
      <node TEXT="协议重构：生成协议" ID="N_1559" FOLDED="true">
        <node TEXT="[P1] PROTO-08 Chat Completions · 通过" ID="CASE_PROTO-08" FOLDED="true">
          <node TEXT="环境：Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。" ID="N_1561" />
          <node TEXT="前置条件" ID="N_1562" FOLDED="true">
            <node TEXT="1. 使用本轮合成数据；正式服务、真实账号和模型分配不参与此例。" ID="N_1563" />
            <node TEXT="2. 已构建本轮代码；具备可连接的隔离测试数据库；上游只使用本地模拟。" ID="N_1564" />
          </node>
          <node TEXT="操作步骤" ID="N_1565" FOLDED="true">
            <node TEXT="1. 向 JSON 同步接口发送文字和图片" ID="N_1566" />
            <node TEXT="2. 运行已有 Chat Completions SSE 与异常回归" ID="N_1567" />
          </node>
          <node TEXT="预期结果" ID="N_1568" FOLDED="true">
            <node TEXT="1. JSON 完整响应通过；原有 SSE、图文与错误处理回归通过" ID="N_1569" />
            <node TEXT="2. 不得把模拟结果扩展为真实云端权限、准确率、音质或移动安装包通过。" ID="N_1570" />
          </node>
          <node TEXT="证据要求" ID="N_1571" FOLDED="true">
            <node TEXT="1. 保存本例输入、输出/状态或界面观察。" ID="N_1572" />
            <node TEXT="2. 记录是否为模拟供应商及隔离数据库；附件不得包含真实密钥。" ID="N_1573" />
          </node>
          <node TEXT="测试数据：TEST-MAP-PROTOCOL；合成文字/图片/静音 WAV、示例音频 URL与测试密钥引用，具体数据见对应自动化测试。" ID="N_1574" />
          <node TEXT="清理：临时数据库 schema 由测试删除；合成后台状态只保留在 .build 验收夹具；本轮不改正式模型绑定。" ID="N_1575" />
          <node TEXT="执行记录：通过" ID="N_1576" FOLDED="true">
            <node TEXT="Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。" ID="N_1577" />
            <node TEXT="实际结果：JSON 完整响应通过；原有 SSE、图文与错误处理回归通过" ID="N_1578" />
            <node TEXT="执行时间：2026-12-05T15:48:05.537773263+08:00" ID="N_1579" />
            <node TEXT="证据：docs/testing/protocol-adapters-20261205.md" ID="N_1580" />
            <node TEXT="证据：docs/testing/evidence/protocol-adapters-20261205/case-evidence.json" ID="N_1581" />
          </node>
        </node>
        <node TEXT="[P1] PROTO-09 Responses · 通过" ID="CASE_PROTO-09" FOLDED="true">
          <node TEXT="环境：Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。" ID="N_1583" />
          <node TEXT="前置条件" ID="N_1584" FOLDED="true">
            <node TEXT="1. 使用本轮合成数据；正式服务、真实账号和模型分配不参与此例。" ID="N_1585" />
            <node TEXT="2. 已构建本轮代码；具备可连接的隔离测试数据库；上游只使用本地模拟。" ID="N_1586" />
          </node>
          <node TEXT="操作步骤" ID="N_1587" FOLDED="true">
            <node TEXT="1. 分别选择 Responses 完整响应和输出流" ID="N_1588" />
            <node TEXT="2. 比较 input_image、输出文本与归一化用量" ID="N_1589" />
          </node>
          <node TEXT="预期结果" ID="N_1590" FOLDED="true">
            <node TEXT="1. JSON / 类型化 SSE、图文输入、文本与用量归一化通过" ID="N_1591" />
            <node TEXT="2. 不得把模拟结果扩展为真实云端权限、准确率、音质或移动安装包通过。" ID="N_1592" />
          </node>
          <node TEXT="证据要求" ID="N_1593" FOLDED="true">
            <node TEXT="1. 保存本例输入、输出/状态或界面观察。" ID="N_1594" />
            <node TEXT="2. 记录是否为模拟供应商及隔离数据库；附件不得包含真实密钥。" ID="N_1595" />
          </node>
          <node TEXT="测试数据：TEST-MAP-PROTOCOL；合成文字/图片/静音 WAV、示例音频 URL与测试密钥引用，具体数据见对应自动化测试。" ID="N_1596" />
          <node TEXT="清理：临时数据库 schema 由测试删除；合成后台状态只保留在 .build 验收夹具；本轮不改正式模型绑定。" ID="N_1597" />
          <node TEXT="执行记录：通过" ID="N_1598" FOLDED="true">
            <node TEXT="Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。" ID="N_1599" />
            <node TEXT="实际结果：JSON / 类型化 SSE、图文输入、文本与用量归一化通过" ID="N_1600" />
            <node TEXT="执行时间：2026-12-05T15:48:05.537773263+08:00" ID="N_1601" />
            <node TEXT="证据：docs/testing/protocol-adapters-20261205.md" ID="N_1602" />
            <node TEXT="证据：docs/testing/evidence/protocol-adapters-20261205/case-evidence.json" ID="N_1603" />
          </node>
        </node>
        <node TEXT="[P1] PROTO-10 Claude Messages · 通过" ID="CASE_PROTO-10" FOLDED="true">
          <node TEXT="环境：Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。" ID="N_1605" />
          <node TEXT="前置条件" ID="N_1606" FOLDED="true">
            <node TEXT="1. 使用本轮合成数据；正式服务、真实账号和模型分配不参与此例。" ID="N_1607" />
            <node TEXT="2. 已构建本轮代码；具备可连接的隔离测试数据库；上游只使用本地模拟。" ID="N_1608" />
          </node>
          <node TEXT="操作步骤" ID="N_1609" FOLDED="true">
            <node TEXT="1. 分别选择 Claude JSON 和 content-block SSE" ID="N_1610" />
            <node TEXT="2. 核对 system、base64 图片、版本 Header 与用量" ID="N_1611" />
          </node>
          <node TEXT="预期结果" ID="N_1612" FOLDED="true">
            <node TEXT="1. system/图片块、版本 Header、JSON / content-block SSE 与用量通过" ID="N_1613" />
            <node TEXT="2. 不得把模拟结果扩展为真实云端权限、准确率、音质或移动安装包通过。" ID="N_1614" />
          </node>
          <node TEXT="证据要求" ID="N_1615" FOLDED="true">
            <node TEXT="1. 保存本例输入、输出/状态或界面观察。" ID="N_1616" />
            <node TEXT="2. 记录是否为模拟供应商及隔离数据库；附件不得包含真实密钥。" ID="N_1617" />
          </node>
          <node TEXT="测试数据：TEST-MAP-PROTOCOL；合成文字/图片/静音 WAV、示例音频 URL与测试密钥引用，具体数据见对应自动化测试。" ID="N_1618" />
          <node TEXT="清理：临时数据库 schema 由测试删除；合成后台状态只保留在 .build 验收夹具；本轮不改正式模型绑定。" ID="N_1619" />
          <node TEXT="执行记录：通过" ID="N_1620" FOLDED="true">
            <node TEXT="Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。" ID="N_1621" />
            <node TEXT="实际结果：system/图片块、版本 Header、JSON / content-block SSE 与用量通过" ID="N_1622" />
            <node TEXT="执行时间：2026-12-05T15:48:05.537773263+08:00" ID="N_1623" />
            <node TEXT="证据：docs/testing/protocol-adapters-20261205.md" ID="N_1624" />
            <node TEXT="证据：docs/testing/evidence/protocol-adapters-20261205/case-evidence.json" ID="N_1625" />
          </node>
        </node>
        <node TEXT="[P1] PROTO-11 Gemini generateContent · 通过" ID="CASE_PROTO-11" FOLDED="true">
          <node TEXT="环境：Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。" ID="N_1627" />
          <node TEXT="前置条件" ID="N_1628" FOLDED="true">
            <node TEXT="1. 使用本轮合成数据；正式服务、真实账号和模型分配不参与此例。" ID="N_1629" />
            <node TEXT="2. 已构建本轮代码；具备可连接的隔离测试数据库；上游只使用本地模拟。" ID="N_1630" />
          </node>
          <node TEXT="操作步骤" ID="N_1631" FOLDED="true">
            <node TEXT="1. 分别调用 generateContent 与 streamGenerateContent" ID="N_1632" />
            <node TEXT="2. 核对 action 路径、inlineData、文本和用量" ID="N_1633" />
          </node>
          <node TEXT="预期结果" ID="N_1634" FOLDED="true">
            <node TEXT="1. 模型 action 路径、inlineData、JSON / SSE 与用量通过" ID="N_1635" />
            <node TEXT="2. 不得把模拟结果扩展为真实云端权限、准确率、音质或移动安装包通过。" ID="N_1636" />
          </node>
          <node TEXT="证据要求" ID="N_1637" FOLDED="true">
            <node TEXT="1. 保存本例输入、输出/状态或界面观察。" ID="N_1638" />
            <node TEXT="2. 记录是否为模拟供应商及隔离数据库；附件不得包含真实密钥。" ID="N_1639" />
          </node>
          <node TEXT="测试数据：TEST-MAP-PROTOCOL；合成文字/图片/静音 WAV、示例音频 URL与测试密钥引用，具体数据见对应自动化测试。" ID="N_1640" />
          <node TEXT="清理：临时数据库 schema 由测试删除；合成后台状态只保留在 .build 验收夹具；本轮不改正式模型绑定。" ID="N_1641" />
          <node TEXT="执行记录：通过" ID="N_1642" FOLDED="true">
            <node TEXT="Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。" ID="N_1643" />
            <node TEXT="实际结果：模型 action 路径、inlineData、JSON / SSE 与用量通过" ID="N_1644" />
            <node TEXT="执行时间：2026-12-05T15:48:05.537773263+08:00" ID="N_1645" />
            <node TEXT="证据：docs/testing/protocol-adapters-20261205.md" ID="N_1646" />
            <node TEXT="证据：docs/testing/evidence/protocol-adapters-20261205/case-evidence.json" ID="N_1647" />
          </node>
        </node>
        <node TEXT="[P1] PROTO-12 Ollama · 通过" ID="CASE_PROTO-12" FOLDED="true">
          <node TEXT="环境：Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。" ID="N_1649" />
          <node TEXT="前置条件" ID="N_1650" FOLDED="true">
            <node TEXT="1. 使用本轮合成数据；正式服务、真实账号和模型分配不参与此例。" ID="N_1651" />
            <node TEXT="2. 已构建本轮代码；具备可连接的隔离测试数据库；上游只使用本地模拟。" ID="N_1652" />
          </node>
          <node TEXT="操作步骤" ID="N_1653" FOLDED="true">
            <node TEXT="1. 分别读取 Ollama JSON 与 NDJSON" ID="N_1654" />
            <node TEXT="2. 核对图片数组、done 标记和用量" ID="N_1655" />
          </node>
          <node TEXT="预期结果" ID="N_1656" FOLDED="true">
            <node TEXT="1. 图片数组、JSON / NDJSON、结束标识与用量通过" ID="N_1657" />
            <node TEXT="2. 不得把模拟结果扩展为真实云端权限、准确率、音质或移动安装包通过。" ID="N_1658" />
          </node>
          <node TEXT="证据要求" ID="N_1659" FOLDED="true">
            <node TEXT="1. 保存本例输入、输出/状态或界面观察。" ID="N_1660" />
            <node TEXT="2. 记录是否为模拟供应商及隔离数据库；附件不得包含真实密钥。" ID="N_1661" />
          </node>
          <node TEXT="测试数据：TEST-MAP-PROTOCOL；合成文字/图片/静音 WAV、示例音频 URL与测试密钥引用，具体数据见对应自动化测试。" ID="N_1662" />
          <node TEXT="清理：临时数据库 schema 由测试删除；合成后台状态只保留在 .build 验收夹具；本轮不改正式模型绑定。" ID="N_1663" />
          <node TEXT="执行记录：通过" ID="N_1664" FOLDED="true">
            <node TEXT="Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。" ID="N_1665" />
            <node TEXT="实际结果：图片数组、JSON / NDJSON、结束标识与用量通过" ID="N_1666" />
            <node TEXT="执行时间：2026-12-05T15:48:05.537773263+08:00" ID="N_1667" />
            <node TEXT="证据：docs/testing/protocol-adapters-20261205.md" ID="N_1668" />
            <node TEXT="证据：docs/testing/evidence/protocol-adapters-20261205/case-evidence.json" ID="N_1669" />
          </node>
        </node>
        <node TEXT="[P1] PROTO-13 错误事件、中断、取消 · 通过" ID="CASE_PROTO-13" FOLDED="true">
          <node TEXT="环境：Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。" ID="N_1671" />
          <node TEXT="前置条件" ID="N_1672" FOLDED="true">
            <node TEXT="1. 使用本轮合成数据；正式服务、真实账号和模型分配不参与此例。" ID="N_1673" />
            <node TEXT="2. 已构建本轮代码；具备可连接的隔离测试数据库；上游只使用本地模拟。" ID="N_1674" />
          </node>
          <node TEXT="操作步骤" ID="N_1675" FOLDED="true">
            <node TEXT="1. 返回非法 JSON、失败事件和没有终止的事件流" ID="N_1676" />
            <node TEXT="2. 取消正在等待的请求并检查调用结果" ID="N_1677" />
          </node>
          <node TEXT="预期结果" ID="N_1678" FOLDED="true">
            <node TEXT="1. 非法 JSON、缺少结束事件与失败事件不被报为成功；调用取消生效" ID="N_1679" />
            <node TEXT="2. 不得把模拟结果扩展为真实云端权限、准确率、音质或移动安装包通过。" ID="N_1680" />
          </node>
          <node TEXT="证据要求" ID="N_1681" FOLDED="true">
            <node TEXT="1. 保存本例输入、输出/状态或界面观察。" ID="N_1682" />
            <node TEXT="2. 记录是否为模拟供应商及隔离数据库；附件不得包含真实密钥。" ID="N_1683" />
          </node>
          <node TEXT="测试数据：TEST-MAP-PROTOCOL；合成文字/图片/静音 WAV、示例音频 URL与测试密钥引用，具体数据见对应自动化测试。" ID="N_1684" />
          <node TEXT="清理：临时数据库 schema 由测试删除；合成后台状态只保留在 .build 验收夹具；本轮不改正式模型绑定。" ID="N_1685" />
          <node TEXT="执行记录：通过" ID="N_1686" FOLDED="true">
            <node TEXT="Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。" ID="N_1687" />
            <node TEXT="实际结果：非法 JSON、缺少结束事件与失败事件不被报为成功；调用取消生效" ID="N_1688" />
            <node TEXT="执行时间：2026-12-05T15:48:05.537773263+08:00" ID="N_1689" />
            <node TEXT="证据：docs/testing/protocol-adapters-20261205.md" ID="N_1690" />
            <node TEXT="证据：docs/testing/evidence/protocol-adapters-20261205/case-evidence.json" ID="N_1691" />
          </node>
        </node>
      </node>
      <node TEXT="协议重构：异步任务" ID="N_1692" FOLDED="true">
        <node TEXT="[P1] PROTO-14 录音转文字：异步任务提交格式 · 通过" ID="CASE_PROTO-14" FOLDED="true">
          <node TEXT="环境：Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。" ID="N_1694" />
          <node TEXT="前置条件" ID="N_1695" FOLDED="true">
            <node TEXT="1. 使用本轮合成数据；正式服务、真实账号和模型分配不参与此例。" ID="N_1696" />
            <node TEXT="2. 已构建本轮代码；具备可连接的隔离测试数据库；上游只使用本地模拟。" ID="N_1697" />
          </node>
          <node TEXT="操作步骤" ID="N_1698" FOLDED="true">
            <node TEXT="1. 分别提交 WAV、MP3、OGG 格式与指定语言" ID="N_1699" />
            <node TEXT="2. 捕获模拟请求并核对 audio.format、资源、UUID 和查询 Header" ID="N_1700" />
          </node>
          <node TEXT="预期结果" ID="N_1701" FOLDED="true">
            <node TEXT="1. WAV / MP3 / OGG 格式、语言、资源、UUID 与提交/查询 Header 通过" ID="N_1702" />
            <node TEXT="2. 不得把模拟结果扩展为真实云端权限、准确率、音质或移动安装包通过。" ID="N_1703" />
          </node>
          <node TEXT="证据要求" ID="N_1704" FOLDED="true">
            <node TEXT="1. 保存本例输入、输出/状态或界面观察。" ID="N_1705" />
            <node TEXT="2. 记录是否为模拟供应商及隔离数据库；附件不得包含真实密钥。" ID="N_1706" />
          </node>
          <node TEXT="测试数据：TEST-MAP-PROTOCOL；合成文字/图片/静音 WAV、示例音频 URL与测试密钥引用，具体数据见对应自动化测试。" ID="N_1707" />
          <node TEXT="清理：临时数据库 schema 由测试删除；合成后台状态只保留在 .build 验收夹具；本轮不改正式模型绑定。" ID="N_1708" />
          <node TEXT="执行记录：通过" ID="N_1709" FOLDED="true">
            <node TEXT="Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。" ID="N_1710" />
            <node TEXT="实际结果：WAV / MP3 / OGG 格式、语言、资源、UUID 与提交/查询 Header 通过" ID="N_1711" />
            <node TEXT="执行时间：2026-12-05T15:48:05.537773263+08:00" ID="N_1712" />
            <node TEXT="证据：docs/testing/protocol-adapters-20261205.md" ID="N_1713" />
            <node TEXT="证据：docs/testing/evidence/protocol-adapters-20261205/case-evidence.json" ID="N_1714" />
          </node>
        </node>
        <node TEXT="[P0] PROTO-15 任务去重 · 通过" ID="CASE_PROTO-15" FOLDED="true">
          <node TEXT="环境：Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。" ID="N_1716" />
          <node TEXT="前置条件" ID="N_1717" FOLDED="true">
            <node TEXT="1. 使用本轮合成数据；正式服务、真实账号和模型分配不参与此例。" ID="N_1718" />
            <node TEXT="2. 已构建本轮代码；具备可连接的隔离测试数据库；上游只使用本地模拟。" ID="N_1719" />
          </node>
          <node TEXT="操作步骤" ID="N_1720" FOLDED="true">
            <node TEXT="1. 连续提交同配置与同一段合成录音" ID="N_1721" />
            <node TEXT="2. 比较任务 ID 并统计上游提交次数" ID="N_1722" />
          </node>
          <node TEXT="预期结果" ID="N_1723" FOLDED="true">
            <node TEXT="1. 同配置和同录音复用任务，提交仅一次" ID="N_1724" />
            <node TEXT="2. 不得把模拟结果扩展为真实云端权限、准确率、音质或移动安装包通过。" ID="N_1725" />
          </node>
          <node TEXT="证据要求" ID="N_1726" FOLDED="true">
            <node TEXT="1. 保存本例输入、输出/状态或界面观察。" ID="N_1727" />
            <node TEXT="2. 记录是否为模拟供应商及隔离数据库；附件不得包含真实密钥。" ID="N_1728" />
          </node>
          <node TEXT="测试数据：TEST-MAP-PROTOCOL；合成文字/图片/静音 WAV、示例音频 URL与测试密钥引用，具体数据见对应自动化测试。" ID="N_1729" />
          <node TEXT="清理：临时数据库 schema 由测试删除；合成后台状态只保留在 .build 验收夹具；本轮不改正式模型绑定。" ID="N_1730" />
          <node TEXT="执行记录：通过" ID="N_1731" FOLDED="true">
            <node TEXT="Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。" ID="N_1732" />
            <node TEXT="实际结果：同配置和同录音复用任务，提交仅一次" ID="N_1733" />
            <node TEXT="执行时间：2026-12-05T15:48:05.537773263+08:00" ID="N_1734" />
            <node TEXT="证据：docs/testing/protocol-adapters-20261205.md" ID="N_1735" />
            <node TEXT="证据：docs/testing/evidence/protocol-adapters-20261205/case-evidence.json" ID="N_1736" />
          </node>
        </node>
        <node TEXT="[P0] PROTO-16 任务恢复和排队状态 · 通过" ID="CASE_PROTO-16" FOLDED="true">
          <node TEXT="环境：Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。" ID="N_1738" />
          <node TEXT="前置条件" ID="N_1739" FOLDED="true">
            <node TEXT="1. 使用本轮合成数据；正式服务、真实账号和模型分配不参与此例。" ID="N_1740" />
            <node TEXT="2. 已构建本轮代码；具备可连接的隔离测试数据库；上游只使用本地模拟。" ID="N_1741" />
          </node>
          <node TEXT="操作步骤" ID="N_1742" FOLDED="true">
            <node TEXT="1. 提交后重新创建不含内存状态的 Provider" ID="N_1743" />
            <node TEXT="2. 由保存的快照先查询排队，再读取完成结果" ID="N_1744" />
          </node>
          <node TEXT="预期结果" ID="N_1745" FOLDED="true">
            <node TEXT="1. 新 Provider 实例只凭数据库快照恢复；先排队后完成，远端 ID 不变" ID="N_1746" />
            <node TEXT="2. 不得把模拟结果扩展为真实云端权限、准确率、音质或移动安装包通过。" ID="N_1747" />
          </node>
          <node TEXT="证据要求" ID="N_1748" FOLDED="true">
            <node TEXT="1. 保存本例输入、输出/状态或界面观察。" ID="N_1749" />
            <node TEXT="2. 记录是否为模拟供应商及隔离数据库；附件不得包含真实密钥。" ID="N_1750" />
          </node>
          <node TEXT="测试数据：TEST-MAP-PROTOCOL；合成文字/图片/静音 WAV、示例音频 URL与测试密钥引用，具体数据见对应自动化测试。" ID="N_1751" />
          <node TEXT="清理：临时数据库 schema 由测试删除；合成后台状态只保留在 .build 验收夹具；本轮不改正式模型绑定。" ID="N_1752" />
          <node TEXT="执行记录：通过" ID="N_1753" FOLDED="true">
            <node TEXT="Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。" ID="N_1754" />
            <node TEXT="实际结果：新 Provider 实例只凭数据库快照恢复；先排队后完成，远端 ID 不变" ID="N_1755" />
            <node TEXT="执行时间：2026-12-05T15:48:05.537773263+08:00" ID="N_1756" />
            <node TEXT="证据：docs/testing/protocol-adapters-20261205.md" ID="N_1757" />
            <node TEXT="证据：docs/testing/evidence/protocol-adapters-20261205/case-evidence.json" ID="N_1758" />
          </node>
        </node>
        <node TEXT="[P0] PROTO-17 取消与延迟结果竞态 · 通过" ID="CASE_PROTO-17" FOLDED="true">
          <node TEXT="环境：Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。" ID="N_1760" />
          <node TEXT="前置条件" ID="N_1761" FOLDED="true">
            <node TEXT="1. 使用本轮合成数据；正式服务、真实账号和模型分配不参与此例。" ID="N_1762" />
            <node TEXT="2. 已构建本轮代码；具备可连接的隔离测试数据库；上游只使用本地模拟。" ID="N_1763" />
          </node>
          <node TEXT="操作步骤" ID="N_1764" FOLDED="true">
            <node TEXT="1. 停止已提交任务，再尝试推进" ID="N_1765" />
            <node TEXT="2. 在另一任务查询返回前取消，随后放行晚到的成功响应" ID="N_1766" />
          </node>
          <node TEXT="预期结果" ID="N_1767" FOLDED="true">
            <node TEXT="1. 已取消任务不再推进；查询中的晚到成功结果也不能覆盖取消状态" ID="N_1768" />
            <node TEXT="2. 不得把模拟结果扩展为真实云端权限、准确率、音质或移动安装包通过。" ID="N_1769" />
          </node>
          <node TEXT="证据要求" ID="N_1770" FOLDED="true">
            <node TEXT="1. 保存本例输入、输出/状态或界面观察。" ID="N_1771" />
            <node TEXT="2. 记录是否为模拟供应商及隔离数据库；附件不得包含真实密钥。" ID="N_1772" />
          </node>
          <node TEXT="测试数据：TEST-MAP-PROTOCOL；合成文字/图片/静音 WAV、示例音频 URL与测试密钥引用，具体数据见对应自动化测试。" ID="N_1773" />
          <node TEXT="清理：临时数据库 schema 由测试删除；合成后台状态只保留在 .build 验收夹具；本轮不改正式模型绑定。" ID="N_1774" />
          <node TEXT="执行记录：通过" ID="N_1775" FOLDED="true">
            <node TEXT="Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。" ID="N_1776" />
            <node TEXT="实际结果：已取消任务不再推进；查询中的晚到成功结果也不能覆盖取消状态" ID="N_1777" />
            <node TEXT="执行时间：2026-12-05T15:48:05.537773263+08:00" ID="N_1778" />
            <node TEXT="证据：docs/testing/protocol-adapters-20261205.md" ID="N_1779" />
            <node TEXT="证据：docs/testing/evidence/protocol-adapters-20261205/case-evidence.json" ID="N_1780" />
          </node>
        </node>
        <node TEXT="[P1] PROTO-18 失败/取消后的新尝试 · 通过" ID="CASE_PROTO-18" FOLDED="true">
          <node TEXT="环境：Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。" ID="N_1782" />
          <node TEXT="前置条件" ID="N_1783" FOLDED="true">
            <node TEXT="1. 使用本轮合成数据；正式服务、真实账号和模型分配不参与此例。" ID="N_1784" />
            <node TEXT="2. 已构建本轮代码；具备可连接的隔离测试数据库；上游只使用本地模拟。" ID="N_1785" />
          </node>
          <node TEXT="操作步骤" ID="N_1786" FOLDED="true">
            <node TEXT="1. 提交任务并停止它" ID="N_1787" />
            <node TEXT="2. 重新提交相同输入，检查新尝试及旧状态" ID="N_1788" />
          </node>
          <node TEXT="预期结果" ID="N_1789" FOLDED="true">
            <node TEXT="1. 取消后重新提交生成新本地任务，不被旧缓存永久阻断" ID="N_1790" />
            <node TEXT="2. 不得把模拟结果扩展为真实云端权限、准确率、音质或移动安装包通过。" ID="N_1791" />
          </node>
          <node TEXT="证据要求" ID="N_1792" FOLDED="true">
            <node TEXT="1. 保存本例输入、输出/状态或界面观察。" ID="N_1793" />
            <node TEXT="2. 记录是否为模拟供应商及隔离数据库；附件不得包含真实密钥。" ID="N_1794" />
          </node>
          <node TEXT="测试数据：TEST-MAP-PROTOCOL；合成文字/图片/静音 WAV、示例音频 URL与测试密钥引用，具体数据见对应自动化测试。" ID="N_1795" />
          <node TEXT="清理：临时数据库 schema 由测试删除；合成后台状态只保留在 .build 验收夹具；本轮不改正式模型绑定。" ID="N_1796" />
          <node TEXT="执行记录：通过" ID="N_1797" FOLDED="true">
            <node TEXT="Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。" ID="N_1798" />
            <node TEXT="实际结果：取消后重新提交生成新本地任务，不被旧缓存永久阻断" ID="N_1799" />
            <node TEXT="执行时间：2026-12-05T15:48:05.537773263+08:00" ID="N_1800" />
            <node TEXT="证据：docs/testing/protocol-adapters-20261205.md" ID="N_1801" />
            <node TEXT="证据：docs/testing/evidence/protocol-adapters-20261205/case-evidence.json" ID="N_1802" />
          </node>
        </node>
        <node TEXT="[P0] PROTO-19 临时故障与重复提交风险 · 通过" ID="CASE_PROTO-19" FOLDED="true">
          <node TEXT="环境：Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。" ID="N_1804" />
          <node TEXT="前置条件" ID="N_1805" FOLDED="true">
            <node TEXT="1. 使用本轮合成数据；正式服务、真实账号和模型分配不参与此例。" ID="N_1806" />
            <node TEXT="2. 已构建本轮代码；具备可连接的隔离测试数据库；上游只使用本地模拟。" ID="N_1807" />
          </node>
          <node TEXT="操作步骤" ID="N_1808" FOLDED="true">
            <node TEXT="1. 让提交接口返回 503，让第一次查询返回 429" ID="N_1809" />
            <node TEXT="2. 恢复查询成功并统计总提交次数" ID="N_1810" />
          </node>
          <node TEXT="预期结果" ID="N_1811" FOLDED="true">
            <node TEXT="1. 提交 503 后先核对原 ID；查询 429 保留任务，恢复后完成，未重新提交" ID="N_1812" />
            <node TEXT="2. 不得把模拟结果扩展为真实云端权限、准确率、音质或移动安装包通过。" ID="N_1813" />
          </node>
          <node TEXT="证据要求" ID="N_1814" FOLDED="true">
            <node TEXT="1. 保存本例输入、输出/状态或界面观察。" ID="N_1815" />
            <node TEXT="2. 记录是否为模拟供应商及隔离数据库；附件不得包含真实密钥。" ID="N_1816" />
          </node>
          <node TEXT="测试数据：TEST-MAP-PROTOCOL；合成文字/图片/静音 WAV、示例音频 URL与测试密钥引用，具体数据见对应自动化测试。" ID="N_1817" />
          <node TEXT="清理：临时数据库 schema 由测试删除；合成后台状态只保留在 .build 验收夹具；本轮不改正式模型绑定。" ID="N_1818" />
          <node TEXT="执行记录：通过" ID="N_1819" FOLDED="true">
            <node TEXT="Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。" ID="N_1820" />
            <node TEXT="实际结果：提交 503 后先核对原 ID；查询 429 保留任务，恢复后完成，未重新提交" ID="N_1821" />
            <node TEXT="执行时间：2026-12-05T15:48:05.537773263+08:00" ID="N_1822" />
            <node TEXT="证据：docs/testing/protocol-adapters-20261205.md" ID="N_1823" />
            <node TEXT="证据：docs/testing/evidence/protocol-adapters-20261205/case-evidence.json" ID="N_1824" />
          </node>
        </node>
        <node TEXT="[P0] PROTO-20 过期及暂存音频 · 通过" ID="CASE_PROTO-20" FOLDED="true">
          <node TEXT="环境：Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。" ID="N_1826" />
          <node TEXT="前置条件" ID="N_1827" FOLDED="true">
            <node TEXT="1. 使用本轮合成数据；正式服务、真实账号和模型分配不参与此例。" ID="N_1828" />
            <node TEXT="2. 已构建本轮代码；具备可连接的隔离测试数据库；上游只使用本地模拟。" ID="N_1829" />
          </node>
          <node TEXT="操作步骤" ID="N_1830" FOLDED="true">
            <node TEXT="1. 推进任务到过期时间并查看终态" ID="N_1831" />
            <node TEXT="2. 使暂存媒体到期，再访问随机 URL 并运行清理 worker" ID="N_1832" />
          </node>
          <node TEXT="预期结果" ID="N_1833" FOLDED="true">
            <node TEXT="1. 超时任务结束；公开音频到期后 404；worker 删除过期媒体记录" ID="N_1834" />
            <node TEXT="2. 不得把模拟结果扩展为真实云端权限、准确率、音质或移动安装包通过。" ID="N_1835" />
          </node>
          <node TEXT="证据要求" ID="N_1836" FOLDED="true">
            <node TEXT="1. 保存本例输入、输出/状态或界面观察。" ID="N_1837" />
            <node TEXT="2. 记录是否为模拟供应商及隔离数据库；附件不得包含真实密钥。" ID="N_1838" />
          </node>
          <node TEXT="测试数据：TEST-MAP-PROTOCOL；合成文字/图片/静音 WAV、示例音频 URL与测试密钥引用，具体数据见对应自动化测试。" ID="N_1839" />
          <node TEXT="清理：临时数据库 schema 由测试删除；合成后台状态只保留在 .build 验收夹具；本轮不改正式模型绑定。" ID="N_1840" />
          <node TEXT="执行记录：通过" ID="N_1841" FOLDED="true">
            <node TEXT="Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。" ID="N_1842" />
            <node TEXT="实际结果：超时任务结束；公开音频到期后 404；worker 删除过期媒体记录" ID="N_1843" />
            <node TEXT="执行时间：2026-12-05T15:48:05.537773263+08:00" ID="N_1844" />
            <node TEXT="证据：docs/testing/protocol-adapters-20261205.md" ID="N_1845" />
            <node TEXT="证据：docs/testing/evidence/protocol-adapters-20261205/case-evidence.json" ID="N_1846" />
          </node>
        </node>
        <node TEXT="[P0] PROTO-21 URL、上传参数与访问边界（按部署兼容） · 通过" ID="CASE_PROTO-21" FOLDED="true">
          <node TEXT="环境：Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。" ID="N_1848" />
          <node TEXT="前置条件" ID="N_1849" FOLDED="true">
            <node TEXT="1. 使用本轮合成数据；正式服务、真实账号和模型分配不参与此例。" ID="N_1850" />
            <node TEXT="2. 已构建本轮代码；具备可连接的隔离测试数据库；上游只使用本地模拟。" ID="N_1851" />
          </node>
          <node TEXT="操作步骤" ID="N_1852" FOLDED="true">
            <node TEXT="1. 提交可由服务方访问的公网或内网 HTTP(S) URL" ID="N_1853" />
            <node TEXT="2. 尝试 file/ftp/带用户凭据 URL，以及 URL 和文件混用；检查状态接口登录要求" ID="N_1854" />
          </node>
          <node TEXT="预期结果" ID="N_1855" FOLDED="true">
            <node TEXT="1. 允许可配置内网 HTTP(S)，拒绝非 HTTP(S)、嵌入凭据 URL 与 URL+文件混用" ID="N_1856" />
            <node TEXT="2. 任务状态仍需登录；云端媒体可达性不由本机 URL 通过校验代表" ID="N_1857" />
          </node>
          <node TEXT="证据要求" ID="N_1858" FOLDED="true">
            <node TEXT="1. 保存本例输入、输出/状态或界面观察。" ID="N_1859" />
            <node TEXT="2. 记录是否为模拟供应商及隔离数据库；附件不得包含真实密钥。" ID="N_1860" />
          </node>
          <node TEXT="测试数据：TEST-MAP-PROTOCOL；合成文字/图片/静音 WAV、示例音频 URL与测试密钥引用，具体数据见对应自动化测试。" ID="N_1861" />
          <node TEXT="清理：临时数据库 schema 由测试删除；合成后台状态只保留在 .build 验收夹具；本轮不改正式模型绑定。" ID="N_1862" />
          <node TEXT="执行记录：通过" ID="N_1863" FOLDED="true">
            <node TEXT="原用例的 URL 合同已按框架需求更新；Go 隔离集成测试与既有登录回归。" ID="N_1864" />
            <node TEXT="实际结果：支持内网 HTTP(S) 的任务链路已验证；非法 URL、混用输入与状态鉴权回归通过。" ID="N_1865" />
            <node TEXT="执行时间：2026-12-06T03:30:01+08:00" ID="N_1866" />
            <node TEXT="证据：docs/testing/protocol-framework-20261206.md" ID="N_1867" />
            <node TEXT="证据：docs/testing/evidence/protocol-framework-20261206/go-results.json" ID="N_1868" />
          </node>
        </node>
        <node TEXT="[P0] PROTO-22 用量、密钥与诊断结果 · 通过" ID="CASE_PROTO-22" FOLDED="true">
          <node TEXT="环境：Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。" ID="N_1870" />
          <node TEXT="前置条件" ID="N_1871" FOLDED="true">
            <node TEXT="1. 使用本轮合成数据；正式服务、真实账号和模型分配不参与此例。" ID="N_1872" />
            <node TEXT="2. 已构建本轮代码；具备可连接的隔离测试数据库；上游只使用本地模拟。" ID="N_1873" />
          </node>
          <node TEXT="操作步骤" ID="N_1874" FOLDED="true">
            <node TEXT="1. 检查持久快照与提交/查询后的计量记录" ID="N_1875" />
            <node TEXT="2. 完成异步诊断并检查能力检查表" ID="N_1876" />
          </node>
          <node TEXT="预期结果" ID="N_1877" FOLDED="true">
            <node TEXT="1. 快照不含密钥值；提交/查询不重复计量；异步诊断完成后保存能力检查结果" ID="N_1878" />
            <node TEXT="2. 不得把模拟结果扩展为真实云端权限、准确率、音质或移动安装包通过。" ID="N_1879" />
          </node>
          <node TEXT="证据要求" ID="N_1880" FOLDED="true">
            <node TEXT="1. 保存本例输入、输出/状态或界面观察。" ID="N_1881" />
            <node TEXT="2. 记录是否为模拟供应商及隔离数据库；附件不得包含真实密钥。" ID="N_1882" />
          </node>
          <node TEXT="测试数据：TEST-MAP-PROTOCOL；合成文字/图片/静音 WAV、示例音频 URL与测试密钥引用，具体数据见对应自动化测试。" ID="N_1883" />
          <node TEXT="清理：临时数据库 schema 由测试删除；合成后台状态只保留在 .build 验收夹具；本轮不改正式模型绑定。" ID="N_1884" />
          <node TEXT="执行记录：通过" ID="N_1885" FOLDED="true">
            <node TEXT="Go 自动化；可控模拟供应商，数据库步骤使用独立 PostgreSQL/pgvector schema。" ID="N_1886" />
            <node TEXT="实际结果：快照不含密钥值；提交/查询不重复计量；异步诊断完成后保存能力检查结果" ID="N_1887" />
            <node TEXT="执行时间：2026-12-05T15:48:05.537773263+08:00" ID="N_1888" />
            <node TEXT="证据：docs/testing/protocol-adapters-20261205.md" ID="N_1889" />
            <node TEXT="证据：docs/testing/evidence/protocol-adapters-20261205/case-evidence.json" ID="N_1890" />
          </node>
        </node>
      </node>
      <node TEXT="协议重构：Web 管理" ID="N_1891" FOLDED="true">
        <node TEXT="[P1] PROTO-23 后台协议/参数动态表单 · 通过" ID="CASE_PROTO-23" FOLDED="true">
          <node TEXT="环境：Chrome 合成后台页面；保存到本地夹具，不连接正式服务或外部音频域名。" ID="N_1893" />
          <node TEXT="前置条件" ID="N_1894" FOLDED="true">
            <node TEXT="1. 使用本轮合成数据；正式服务、真实账号和模型分配不参与此例。" ID="N_1895" />
            <node TEXT="2. 已构建本轮代码；启动仅含合成数据的后台夹具。" ID="N_1896" />
          </node>
          <node TEXT="操作步骤" ID="N_1897" FOLDED="true">
            <node TEXT="1. 在模型抽屉切换到 Responses 完整响应并设温度 0.4" ID="N_1898" />
            <node TEXT="2. 保存，观察已保存状态及协议相关字段" ID="N_1899" />
          </node>
          <node TEXT="预期结果" ID="N_1900" FOLDED="true">
            <node TEXT="1. 切到 Responses 后展示正确字段，完整响应和温度 0.4 保存成功" ID="N_1901" />
            <node TEXT="2. 不得把模拟结果扩展为真实云端权限、准确率、音质或移动安装包通过。" ID="N_1902" />
          </node>
          <node TEXT="证据要求" ID="N_1903" FOLDED="true">
            <node TEXT="1. 保存本例输入、输出/状态或界面观察。" ID="N_1904" />
            <node TEXT="2. 记录是否为模拟供应商及隔离数据库；附件不得包含真实密钥。" ID="N_1905" />
          </node>
          <node TEXT="测试数据：TEST-MAP-PROTOCOL；合成文字/图片/静音 WAV、示例音频 URL与测试密钥引用，具体数据见对应自动化测试。" ID="N_1906" />
          <node TEXT="清理：临时数据库 schema 由测试删除；合成后台状态只保留在 .build 验收夹具；本轮不改正式模型绑定。" ID="N_1907" />
          <node TEXT="执行记录：通过" ID="N_1908" FOLDED="true">
            <node TEXT="Chrome 合成后台页面；保存到本地夹具，不连接正式服务或外部音频域名。" ID="N_1909" />
            <node TEXT="实际结果：切到 Responses 后展示正确字段，完整响应和温度 0.4 保存成功" ID="N_1910" />
            <node TEXT="执行时间：2026-12-05T15:48:05.537773263+08:00" ID="N_1911" />
            <node TEXT="证据：docs/testing/protocol-adapters-20261205.md" ID="N_1912" />
            <node TEXT="证据：docs/testing/evidence/protocol-adapters-20261205/case-evidence.json" ID="N_1913" />
          </node>
        </node>
        <node TEXT="[P1] PROTO-24 后台同能力操作与用途绑定 · 通过" ID="CASE_PROTO-24" FOLDED="true">
          <node TEXT="环境：Chrome 合成后台页面；保存到本地夹具，不连接正式服务或外部音频域名。" ID="N_1915" />
          <node TEXT="前置条件" ID="N_1916" FOLDED="true">
            <node TEXT="1. 使用本轮合成数据；正式服务、真实账号和模型分配不参与此例。" ID="N_1917" />
            <node TEXT="2. 已构建本轮代码；启动仅含合成数据的后台夹具。" ID="N_1918" />
          </node>
          <node TEXT="操作步骤" ID="N_1919" FOLDED="true">
            <node TEXT="1. 添加第二个文字操作并填写独立模型 ID" ID="N_1920" />
            <node TEXT="2. 在功能分配中选择该操作并保存，核对显示的模型和协议" ID="N_1921" />
          </node>
          <node TEXT="预期结果" ID="N_1922" FOLDED="true">
            <node TEXT="1. 新建 chat-2，绑定后详情显示其 fixture-second-model 及对应协议，保存成功" ID="N_1923" />
            <node TEXT="2. 不得把模拟结果扩展为真实云端权限、准确率、音质或移动安装包通过。" ID="N_1924" />
          </node>
          <node TEXT="证据要求" ID="N_1925" FOLDED="true">
            <node TEXT="1. 保存本例输入、输出/状态或界面观察。" ID="N_1926" />
            <node TEXT="2. 记录是否为模拟供应商及隔离数据库；附件不得包含真实密钥。" ID="N_1927" />
          </node>
          <node TEXT="测试数据：TEST-MAP-PROTOCOL；合成文字/图片/静音 WAV、示例音频 URL与测试密钥引用，具体数据见对应自动化测试。" ID="N_1928" />
          <node TEXT="清理：临时数据库 schema 由测试删除；合成后台状态只保留在 .build 验收夹具；本轮不改正式模型绑定。" ID="N_1929" />
          <node TEXT="执行记录：通过" ID="N_1930" FOLDED="true">
            <node TEXT="Chrome 合成后台页面；保存到本地夹具，不连接正式服务或外部音频域名。" ID="N_1931" />
            <node TEXT="实际结果：新建 chat-2，绑定后详情显示其 fixture-second-model 及对应协议，保存成功" ID="N_1932" />
            <node TEXT="执行时间：2026-12-05T15:48:05.537773263+08:00" ID="N_1933" />
            <node TEXT="证据：docs/testing/protocol-adapters-20261205.md" ID="N_1934" />
            <node TEXT="证据：docs/testing/evidence/protocol-adapters-20261205/case-evidence.json" ID="N_1935" />
          </node>
        </node>
        <node TEXT="[P1] PROTO-25 服务连接普通 Header · 通过" ID="CASE_PROTO-25" FOLDED="true">
          <node TEXT="环境：Chrome 合成后台页面；保存到本地夹具，不连接正式服务或外部音频域名。" ID="N_1937" />
          <node TEXT="前置条件" ID="N_1938" FOLDED="true">
            <node TEXT="1. 使用本轮合成数据；正式服务、真实账号和模型分配不参与此例。" ID="N_1939" />
            <node TEXT="2. 已构建本轮代码；启动仅含合成数据的后台夹具。" ID="N_1940" />
          </node>
          <node TEXT="操作步骤" ID="N_1941" FOLDED="true">
            <node TEXT="1. 在服务抽屉新增普通 Header X-Region=test-region" ID="N_1942" />
            <node TEXT="2. 保存后核对参数仍在且未改动鉴权方式" ID="N_1943" />
          </node>
          <node TEXT="预期结果" ID="N_1944" FOLDED="true">
            <node TEXT="1. 添加 X-Region=test-region，保存成功，鉴权配置保持清晰独立" ID="N_1945" />
            <node TEXT="2. 不得把模拟结果扩展为真实云端权限、准确率、音质或移动安装包通过。" ID="N_1946" />
          </node>
          <node TEXT="证据要求" ID="N_1947" FOLDED="true">
            <node TEXT="1. 保存本例输入、输出/状态或界面观察。" ID="N_1948" />
            <node TEXT="2. 记录是否为模拟供应商及隔离数据库；附件不得包含真实密钥。" ID="N_1949" />
          </node>
          <node TEXT="测试数据：TEST-MAP-PROTOCOL；合成文字/图片/静音 WAV、示例音频 URL与测试密钥引用，具体数据见对应自动化测试。" ID="N_1950" />
          <node TEXT="清理：临时数据库 schema 由测试删除；合成后台状态只保留在 .build 验收夹具；本轮不改正式模型绑定。" ID="N_1951" />
          <node TEXT="执行记录：通过" ID="N_1952" FOLDED="true">
            <node TEXT="Chrome 合成后台页面；保存到本地夹具，不连接正式服务或外部音频域名。" ID="N_1953" />
            <node TEXT="实际结果：添加 X-Region=test-region，保存成功，鉴权配置保持清晰独立" ID="N_1954" />
            <node TEXT="执行时间：2026-12-05T15:48:05.537773263+08:00" ID="N_1955" />
            <node TEXT="证据：docs/testing/protocol-adapters-20261205.md" ID="N_1956" />
            <node TEXT="证据：docs/testing/evidence/protocol-adapters-20261205/case-evidence.json" ID="N_1957" />
          </node>
        </node>
        <node TEXT="[P1] PROTO-26 后台异步任务界面 · 通过" ID="CASE_PROTO-26" FOLDED="true">
          <node TEXT="环境：Chrome 合成后台页面；保存到本地夹具，不连接正式服务或外部音频域名。" ID="N_1959" />
          <node TEXT="前置条件" ID="N_1960" FOLDED="true">
            <node TEXT="1. 使用本轮合成数据；正式服务、真实账号和模型分配不参与此例。" ID="N_1961" />
            <node TEXT="2. 已构建本轮代码；启动仅含合成数据的后台夹具。" ID="N_1962" />
          </node>
          <node TEXT="操作步骤" ID="N_1963" FOLDED="true">
            <node TEXT="1. 在合成界面提交 URL 任务并查看排队/完成状态" ID="N_1964" />
            <node TEXT="2. 关闭并重新打开抽屉，按会话保存的任务 ID 查询" ID="N_1965" />
          </node>
          <node TEXT="预期结果" ID="N_1966" FOLDED="true">
            <node TEXT="1. 提交后显示等待，再显示完成；关闭抽屉后可用保存的任务 ID 查询结果" ID="N_1967" />
            <node TEXT="2. 不得把模拟结果扩展为真实云端权限、准确率、音质或移动安装包通过。" ID="N_1968" />
          </node>
          <node TEXT="证据要求" ID="N_1969" FOLDED="true">
            <node TEXT="1. 保存本例输入、输出/状态或界面观察。" ID="N_1970" />
            <node TEXT="2. 记录是否为模拟供应商及隔离数据库；附件不得包含真实密钥。" ID="N_1971" />
          </node>
          <node TEXT="测试数据：TEST-MAP-PROTOCOL；合成文字/图片/静音 WAV、示例音频 URL与测试密钥引用，具体数据见对应自动化测试。" ID="N_1972" />
          <node TEXT="清理：临时数据库 schema 由测试删除；合成后台状态只保留在 .build 验收夹具；本轮不改正式模型绑定。" ID="N_1973" />
          <node TEXT="执行记录：通过" ID="N_1974" FOLDED="true">
            <node TEXT="Chrome 合成后台页面；保存到本地夹具，不连接正式服务或外部音频域名。" ID="N_1975" />
            <node TEXT="实际结果：提交后显示等待，再显示完成；关闭抽屉后可用保存的任务 ID 查询结果" ID="N_1976" />
            <node TEXT="执行时间：2026-12-05T15:48:05.537773263+08:00" ID="N_1977" />
            <node TEXT="证据：docs/testing/protocol-adapters-20261205.md" ID="N_1978" />
            <node TEXT="证据：docs/testing/evidence/protocol-adapters-20261205/case-evidence.json" ID="N_1979" />
          </node>
        </node>
        <node TEXT="[P1] PROTO-27 URL 格式选择与页面异常 · 通过" ID="CASE_PROTO-27" FOLDED="true">
          <node TEXT="环境：Chrome 合成后台页面；保存到本地夹具，不连接正式服务或外部音频域名。" ID="N_1981" />
          <node TEXT="前置条件" ID="N_1982" FOLDED="true">
            <node TEXT="1. 使用本轮合成数据；正式服务、真实账号和模型分配不参与此例。" ID="N_1983" />
            <node TEXT="2. 已构建本轮代码；启动仅含合成数据的后台夹具。" ID="N_1984" />
          </node>
          <node TEXT="操作步骤" ID="N_1985" FOLDED="true">
            <node TEXT="1. 选择 MP3 作为 URL 音频格式并提交合成任务" ID="N_1986" />
            <node TEXT="2. 核对格式、完成结果和 Chrome error 日志" ID="N_1987" />
          </node>
          <node TEXT="预期结果" ID="N_1988" FOLDED="true">
            <node TEXT="1. MP3 选择明确显示，任务完成可见，Chrome 控制台无 error" ID="N_1989" />
            <node TEXT="2. 不得把模拟结果扩展为真实云端权限、准确率、音质或移动安装包通过。" ID="N_1990" />
          </node>
          <node TEXT="证据要求" ID="N_1991" FOLDED="true">
            <node TEXT="1. 保存本例输入、输出/状态或界面观察。" ID="N_1992" />
            <node TEXT="2. 记录是否为模拟供应商及隔离数据库；附件不得包含真实密钥。" ID="N_1993" />
          </node>
          <node TEXT="测试数据：TEST-MAP-PROTOCOL；合成文字/图片/静音 WAV、示例音频 URL与测试密钥引用，具体数据见对应自动化测试。" ID="N_1994" />
          <node TEXT="清理：临时数据库 schema 由测试删除；合成后台状态只保留在 .build 验收夹具；本轮不改正式模型绑定。" ID="N_1995" />
          <node TEXT="执行记录：通过" ID="N_1996" FOLDED="true">
            <node TEXT="Chrome 合成后台页面；保存到本地夹具，不连接正式服务或外部音频域名。" ID="N_1997" />
            <node TEXT="实际结果：MP3 选择明确显示，任务完成可见，Chrome 控制台无 error" ID="N_1998" />
            <node TEXT="执行时间：2026-12-05T15:48:05.537773263+08:00" ID="N_1999" />
            <node TEXT="证据：docs/testing/protocol-adapters-20261205.md" ID="N_2000" />
            <node TEXT="证据：docs/testing/evidence/protocol-adapters-20261205/case-evidence.json" ID="N_2001" />
          </node>
        </node>
      </node>
      <node TEXT="可配置协议框架与运营商兼容" ID="N_2002" FOLDED="true">
        <node TEXT="[P1] FRAME-01 兼容声明与模板结构边界 · 通过" ID="CASE_FRAME-01" FOLDED="true">
          <node TEXT="环境：Go / 独立 PostgreSQL / 本机模拟上游；FRAME-12 为 Chrome 合成管理页面。" ID="N_2004" />
          <node TEXT="前置条件" ID="N_2005" FOLDED="true">
            <node TEXT="1. 构建本轮代码；数据库使用自动创建、自动清理的隔离测试 schema。" ID="N_2006" />
            <node TEXT="2. 不使用正式模型配置或云端付费接口；浏览器页面显著标记合成环境。" ID="N_2007" />
          </node>
          <node TEXT="操作步骤" ID="N_2008" FOLDED="true">
            <node TEXT="1. 创建自定义 ID，引用已安装驱动；再尝试未安装驱动和未实现的双向流程" ID="N_2009" />
            <node TEXT="2. 执行包含模板字面量、URL 特殊字符、移动交换与重叠 set 的映射" ID="N_2010" />
          </node>
          <node TEXT="预期结果" ID="N_2011" FOLDED="true">
            <node TEXT="1. 有效兼容声明可解析；未知驱动与未实现流程明确拒绝" ID="N_2012" />
            <node TEXT="2. 模板值不递归执行，路径值编码，字段结果稳定" ID="N_2013" />
          </node>
          <node TEXT="证据要求" ID="N_2014" FOLDED="true">
            <node TEXT="1. 记录实际调用参数、状态或页面结果，并注明模拟边界。" ID="N_2015" />
            <node TEXT="2. 保存本例对应测试名称或截图，不包含真实密钥。" ID="N_2016" />
          </node>
          <node TEXT="测试数据：TEST-MAP-FRAMEWORK；本机模拟资源、密钥引用、静音/合成音频和 JSON 事件。" ID="N_2017" />
          <node TEXT="清理：测试 schema 自动删除；浏览器合成状态留作证据；停止临时夹具服务，正式配置不变。" ID="N_2018" />
          <node TEXT="执行记录：通过" ID="N_2019" FOLDED="true">
            <node TEXT="本轮可配置协议框架专项；不等同于全部业务用例重新执行。" ID="N_2020" />
            <node TEXT="实际结果：有效兼容声明可解析；未知驱动与未实现流程明确拒绝；模板值不递归执行，路径值编码，字段结果稳定" ID="N_2021" />
            <node TEXT="执行时间：2026-12-06T03:30:01+08:00" ID="N_2022" />
            <node TEXT="证据：docs/testing/protocol-framework-20261206.md" ID="N_2023" />
            <node TEXT="证据：docs/testing/evidence/protocol-framework-20261206/case-evidence.json" ID="N_2024" />
          </node>
        </node>
        <node TEXT="[P0] FRAME-02 提供商字段限制由声明控制 · 通过" ID="CASE_FRAME-02" FOLDED="true">
          <node TEXT="环境：Go / 独立 PostgreSQL / 本机模拟上游；FRAME-12 为 Chrome 合成管理页面。" ID="N_2026" />
          <node TEXT="前置条件" ID="N_2027" FOLDED="true">
            <node TEXT="1. 构建本轮代码；数据库使用自动创建、自动清理的隔离测试 schema。" ID="N_2028" />
            <node TEXT="2. 不使用正式模型配置或云端付费接口；浏览器页面显著标记合成环境。" ID="N_2029" />
          </node>
          <node TEXT="操作步骤" ID="N_2030" FOLDED="true">
            <node TEXT="1. 声明 extra.retries 的必填与最大值，分别传入 4 和 2" ID="N_2031" />
            <node TEXT="2. 将 fields 改为 []，使用其他资源 ID、温度 7.5、输出 50000" ID="N_2032" />
          </node>
          <node TEXT="预期结果" ID="N_2033" FOLDED="true">
            <node TEXT="1. 自定义范围按声明校验；清空字段可移除该提供商限制" ID="N_2034" />
            <node TEXT="2. 用户资源和参数不会被代码替换成内置运营商取值" ID="N_2035" />
          </node>
          <node TEXT="证据要求" ID="N_2036" FOLDED="true">
            <node TEXT="1. 记录实际调用参数、状态或页面结果，并注明模拟边界。" ID="N_2037" />
            <node TEXT="2. 保存本例对应测试名称或截图，不包含真实密钥。" ID="N_2038" />
          </node>
          <node TEXT="测试数据：TEST-MAP-FRAMEWORK；本机模拟资源、密钥引用、静音/合成音频和 JSON 事件。" ID="N_2039" />
          <node TEXT="清理：测试 schema 自动删除；浏览器合成状态留作证据；停止临时夹具服务，正式配置不变。" ID="N_2040" />
          <node TEXT="执行记录：通过" ID="N_2041" FOLDED="true">
            <node TEXT="本轮可配置协议框架专项；不等同于全部业务用例重新执行。" ID="N_2042" />
            <node TEXT="实际结果：自定义范围按声明校验；清空字段可移除该提供商限制；用户资源和参数不会被代码替换成内置运营商取值" ID="N_2043" />
            <node TEXT="执行时间：2026-12-06T03:30:01+08:00" ID="N_2044" />
            <node TEXT="证据：docs/testing/protocol-framework-20261206.md" ID="N_2045" />
            <node TEXT="证据：docs/testing/evidence/protocol-framework-20261206/case-evidence.json" ID="N_2046" />
          </node>
        </node>
        <node TEXT="[P1] FRAME-03 HTTP 请求与响应的运营商映射 · 通过" ID="CASE_FRAME-03" FOLDED="true">
          <node TEXT="环境：Go / 独立 PostgreSQL / 本机模拟上游；FRAME-12 为 Chrome 合成管理页面。" ID="N_2048" />
          <node TEXT="前置条件" ID="N_2049" FOLDED="true">
            <node TEXT="1. 构建本轮代码；数据库使用自动创建、自动清理的隔离测试 schema。" ID="N_2050" />
            <node TEXT="2. 不使用正式模型配置或云端付费接口；浏览器页面显著标记合成环境。" ID="N_2051" />
          </node>
          <node TEXT="操作步骤" ID="N_2052" FOLDED="true">
            <node TEXT="1. 选择自定义 Chat 兼容 ID，配置路径、Header、Query、extra 模板" ID="N_2053" />
            <node TEXT="2. 移动 max_tokens、删除 temperature/stream_options，将私有结果字段映射回标准响应" ID="N_2054" />
          </node>
          <node TEXT="预期结果" ID="N_2055" FOLDED="true">
            <node TEXT="1. 模拟服务实际收到自定义路径及映射后的字段" ID="N_2056" />
            <node TEXT="2. 回复正常归一化；内置驱动声明未被修改" ID="N_2057" />
          </node>
          <node TEXT="证据要求" ID="N_2058" FOLDED="true">
            <node TEXT="1. 记录实际调用参数、状态或页面结果，并注明模拟边界。" ID="N_2059" />
            <node TEXT="2. 保存本例对应测试名称或截图，不包含真实密钥。" ID="N_2060" />
          </node>
          <node TEXT="测试数据：TEST-MAP-FRAMEWORK；本机模拟资源、密钥引用、静音/合成音频和 JSON 事件。" ID="N_2061" />
          <node TEXT="清理：测试 schema 自动删除；浏览器合成状态留作证据；停止临时夹具服务，正式配置不变。" ID="N_2062" />
          <node TEXT="执行记录：通过" ID="N_2063" FOLDED="true">
            <node TEXT="本轮可配置协议框架专项；不等同于全部业务用例重新执行。" ID="N_2064" />
            <node TEXT="实际结果：模拟服务实际收到自定义路径及映射后的字段；回复正常归一化；内置驱动声明未被修改" ID="N_2065" />
            <node TEXT="执行时间：2026-12-06T03:30:01+08:00" ID="N_2066" />
            <node TEXT="证据：docs/testing/protocol-framework-20261206.md" ID="N_2067" />
            <node TEXT="证据：docs/testing/evidence/protocol-framework-20261206/case-evidence.json" ID="N_2068" />
          </node>
        </node>
        <node TEXT="[P1] FRAME-04 通用 JSON 多模态与鉴权 · 通过" ID="CASE_FRAME-04" FOLDED="true">
          <node TEXT="环境：Go / 独立 PostgreSQL / 本机模拟上游；FRAME-12 为 Chrome 合成管理页面。" ID="N_2070" />
          <node TEXT="前置条件" ID="N_2071" FOLDED="true">
            <node TEXT="1. 构建本轮代码；数据库使用自动创建、自动清理的隔离测试 schema。" ID="N_2072" />
            <node TEXT="2. 不使用正式模型配置或云端付费接口；浏览器页面显著标记合成环境。" ID="N_2073" />
          </node>
          <node TEXT="操作步骤" ID="N_2074" FOLDED="true">
            <node TEXT="1. 为不需要模型 ID 的内网 ASR 声明空 model_field；使用 Query 密钥引用" ID="N_2075" />
            <node TEXT="2. 为图片、TTS、embedding、rerank 使用正文密钥引用并映射规范响应" ID="N_2076" />
            <node TEXT="3. 对无模型 ID 的自托管服务执行真实聊天 API、向量回填和语义召回。" ID="N_2077" />
          </node>
          <node TEXT="预期结果" ID="N_2078" FOLDED="true">
            <node TEXT="1. 不按运营商域名或模型名称拒绝调用" ID="N_2079" />
            <node TEXT="2. 五种能力的合成结果正确解析；密钥仅在出站请求注入" ID="N_2080" />
            <node TEXT="3. 不因业务入口的全局模型 ID 校验而阻断已声明不需要模型标识的服务。" ID="N_2081" />
          </node>
          <node TEXT="证据要求" ID="N_2082" FOLDED="true">
            <node TEXT="1. 记录实际调用参数、状态或页面结果，并注明模拟边界。" ID="N_2083" />
            <node TEXT="2. 保存本例对应测试名称或截图，不包含真实密钥。" ID="N_2084" />
          </node>
          <node TEXT="测试数据：TEST-MAP-FRAMEWORK；本机模拟资源、密钥引用、静音/合成音频和 JSON 事件。" ID="N_2085" />
          <node TEXT="清理：测试 schema 自动删除；浏览器合成状态留作证据；停止临时夹具服务，正式配置不变。" ID="N_2086" />
          <node TEXT="执行记录：通过" ID="N_2087" FOLDED="true">
            <node TEXT="本轮可配置协议框架专项；不等同于全部业务用例重新执行。" ID="N_2088" />
            <node TEXT="实际结果：不按运营商域名或模型名称拒绝调用；五种能力的合成结果正确解析；密钥仅在出站请求注入；无模型 ID 的聊天、向量回填与语义召回通过。" ID="N_2089" />
            <node TEXT="执行时间：2026-12-06T03:30:01+08:00" ID="N_2090" />
            <node TEXT="证据：docs/testing/protocol-framework-20261206.md" ID="N_2091" />
            <node TEXT="证据：docs/testing/evidence/protocol-framework-20261206/case-evidence.json" ID="N_2092" />
          </node>
        </node>
        <node TEXT="[P1] FRAME-05 SSE 映射与结束校验 · 通过" ID="CASE_FRAME-05" FOLDED="true">
          <node TEXT="环境：Go / 独立 PostgreSQL / 本机模拟上游；FRAME-12 为 Chrome 合成管理页面。" ID="N_2094" />
          <node TEXT="前置条件" ID="N_2095" FOLDED="true">
            <node TEXT="1. 构建本轮代码；数据库使用自动创建、自动清理的隔离测试 schema。" ID="N_2096" />
            <node TEXT="2. 不使用正式模型配置或云端付费接口；浏览器页面显著标记合成环境。" ID="N_2097" />
          </node>
          <node TEXT="操作步骤" ID="N_2098" FOLDED="true">
            <node TEXT="1. 将自定义流式字段映射为 text/done，消费 SSE 合成事件" ID="N_2099" />
            <node TEXT="2. 执行现有生成协议错误事件、缺少结束事件与取消回归" ID="N_2100" />
          </node>
          <node TEXT="预期结果" ID="N_2101" FOLDED="true">
            <node TEXT="1. 增量文本正确输出；结束状态按驱动和兼容声明解释" ID="N_2102" />
            <node TEXT="2. 流中断或无终止标识不会当作完整成功" ID="N_2103" />
          </node>
          <node TEXT="证据要求" ID="N_2104" FOLDED="true">
            <node TEXT="1. 记录实际调用参数、状态或页面结果，并注明模拟边界。" ID="N_2105" />
            <node TEXT="2. 保存本例对应测试名称或截图，不包含真实密钥。" ID="N_2106" />
          </node>
          <node TEXT="测试数据：TEST-MAP-FRAMEWORK；本机模拟资源、密钥引用、静音/合成音频和 JSON 事件。" ID="N_2107" />
          <node TEXT="清理：测试 schema 自动删除；浏览器合成状态留作证据；停止临时夹具服务，正式配置不变。" ID="N_2108" />
          <node TEXT="执行记录：通过" ID="N_2109" FOLDED="true">
            <node TEXT="本轮可配置协议框架专项；不等同于全部业务用例重新执行。" ID="N_2110" />
            <node TEXT="实际结果：增量文本正确输出；结束状态按驱动和兼容声明解释；流中断或无终止标识不会当作完整成功" ID="N_2111" />
            <node TEXT="执行时间：2026-12-06T03:30:01+08:00" ID="N_2112" />
            <node TEXT="证据：docs/testing/protocol-framework-20261206.md" ID="N_2113" />
            <node TEXT="证据：docs/testing/evidence/protocol-framework-20261206/case-evidence.json" ID="N_2114" />
          </node>
        </node>
        <node TEXT="[P1] FRAME-06 multipart 字段兼容 · 通过" ID="CASE_FRAME-06" FOLDED="true">
          <node TEXT="环境：Go / 独立 PostgreSQL / 本机模拟上游；FRAME-12 为 Chrome 合成管理页面。" ID="N_2116" />
          <node TEXT="前置条件" ID="N_2117" FOLDED="true">
            <node TEXT="1. 构建本轮代码；数据库使用自动创建、自动清理的隔离测试 schema。" ID="N_2118" />
            <node TEXT="2. 不使用正式模型配置或云端付费接口；浏览器页面显著标记合成环境。" ID="N_2119" />
          </node>
          <node TEXT="操作步骤" ID="N_2120" FOLDED="true">
            <node TEXT="1. 将上传 file 改名 sample，将 model 改名 selected_model" ID="N_2121" />
            <node TEXT="2. 提交 sample.m4a 合成内容至本机 multipart 模拟接口" ID="N_2122" />
          </node>
          <node TEXT="预期结果" ID="N_2123" FOLDED="true">
            <node TEXT="1. 文件名和字节保留，普通字段使用配置名称" ID="N_2124" />
            <node TEXT="2. 识别响应正确解析，不依靠文件扩展名产品白名单阻断" ID="N_2125" />
          </node>
          <node TEXT="证据要求" ID="N_2126" FOLDED="true">
            <node TEXT="1. 记录实际调用参数、状态或页面结果，并注明模拟边界。" ID="N_2127" />
            <node TEXT="2. 保存本例对应测试名称或截图，不包含真实密钥。" ID="N_2128" />
          </node>
          <node TEXT="测试数据：TEST-MAP-FRAMEWORK；本机模拟资源、密钥引用、静音/合成音频和 JSON 事件。" ID="N_2129" />
          <node TEXT="清理：测试 schema 自动删除；浏览器合成状态留作证据；停止临时夹具服务，正式配置不变。" ID="N_2130" />
          <node TEXT="执行记录：通过" ID="N_2131" FOLDED="true">
            <node TEXT="本轮可配置协议框架专项；不等同于全部业务用例重新执行。" ID="N_2132" />
            <node TEXT="实际结果：文件名和字节保留，普通字段使用配置名称；识别响应正确解析，不依靠文件扩展名产品白名单阻断" ID="N_2133" />
            <node TEXT="执行时间：2026-12-06T03:30:01+08:00" ID="N_2134" />
            <node TEXT="证据：docs/testing/protocol-framework-20261206.md" ID="N_2135" />
            <node TEXT="证据：docs/testing/evidence/protocol-framework-20261206/case-evidence.json" ID="N_2136" />
          </node>
        </node>
        <node TEXT="[P1] FRAME-07 WebSocket 事件与音频参数 · 通过" ID="CASE_FRAME-07" FOLDED="true">
          <node TEXT="环境：Go / 独立 PostgreSQL / 本机模拟上游；FRAME-12 为 Chrome 合成管理页面。" ID="N_2138" />
          <node TEXT="前置条件" ID="N_2139" FOLDED="true">
            <node TEXT="1. 构建本轮代码；数据库使用自动创建、自动清理的隔离测试 schema。" ID="N_2140" />
            <node TEXT="2. 不使用正式模型配置或云端付费接口；浏览器页面显著标记合成环境。" ID="N_2141" />
          </node>
          <node TEXT="操作步骤" ID="N_2142" FOLDED="true">
            <node TEXT="1. 配置握手路径、Query 鉴权、事件改名与完成事件映射，声明 48kHz" ID="N_2143" />
            <node TEXT="2. 将相同 PCM 整块和 37 字节分块输入 16kHz→44.1kHz/双声道转换" ID="N_2144" />
            <node TEXT="3. 配置无需模型 ID、无需音色路径、无需鉴权的 TTS 兼容方案，实际建立会话并播报合成 PCM。" ID="N_2145" />
          </node>
          <node TEXT="预期结果" ID="N_2146" FOLDED="true">
            <node TEXT="1. 握手和字幕事件按配置适配，服务实际收到声明采样率" ID="N_2147" />
            <node TEXT="2. 分块与整块结果逐字节一致；无效 PCM 参数明确拒绝" ID="N_2148" />
            <node TEXT="3. 实时通话入口使用处理器能力与鉴权声明；自托管无鉴权 TTS 可以完成会话。" ID="N_2149" />
          </node>
          <node TEXT="证据要求" ID="N_2150" FOLDED="true">
            <node TEXT="1. 记录实际调用参数、状态或页面结果，并注明模拟边界。" ID="N_2151" />
            <node TEXT="2. 保存本例对应测试名称或截图，不包含真实密钥。" ID="N_2152" />
          </node>
          <node TEXT="测试数据：TEST-MAP-FRAMEWORK；本机模拟资源、密钥引用、静音/合成音频和 JSON 事件。" ID="N_2153" />
          <node TEXT="清理：测试 schema 自动删除；浏览器合成状态留作证据；停止临时夹具服务，正式配置不变。" ID="N_2154" />
          <node TEXT="执行记录：通过" ID="N_2155" FOLDED="true">
            <node TEXT="本轮可配置协议框架专项；不等同于全部业务用例重新执行。" ID="N_2156" />
            <node TEXT="实际结果：握手和字幕事件按配置适配，服务实际收到声明采样率；分块与整块结果逐字节一致；无效 PCM 参数明确拒绝；自托管无鉴权、无模型 ID 与音色路径的实际 TTS 通过。" ID="N_2157" />
            <node TEXT="执行时间：2026-12-06T03:30:01+08:00" ID="N_2158" />
            <node TEXT="证据：docs/testing/protocol-framework-20261206.md" ID="N_2159" />
            <node TEXT="证据：docs/testing/evidence/protocol-framework-20261206/case-evidence.json" ID="N_2160" />
          </node>
        </node>
        <node TEXT="[P0] FRAME-08 服务端任务 ID 与兼容快照恢复 · 通过" ID="CASE_FRAME-08" FOLDED="true">
          <node TEXT="环境：Go / 独立 PostgreSQL / 本机模拟上游；FRAME-12 为 Chrome 合成管理页面。" ID="N_2162" />
          <node TEXT="前置条件" ID="N_2163" FOLDED="true">
            <node TEXT="1. 构建本轮代码；数据库使用自动创建、自动清理的隔离测试 schema。" ID="N_2164" />
            <node TEXT="2. 不使用正式模型配置或云端付费接口；浏览器页面显著标记合成环境。" ID="N_2165" />
          </node>
          <node TEXT="操作步骤" ID="N_2166" FOLDED="true">
            <node TEXT="1. 用 generic.http_task 提交任务，将远端 job ID 映射为 task_id" ID="N_2167" />
            <node TEXT="2. 用新 Provider 仅凭数据库快照查询；配置私有状态值映射与内网 HTTP 媒体 URL" ID="N_2168" />
          </node>
          <node TEXT="预期结果" ID="N_2169" FOLDED="true">
            <node TEXT="1. 保存并使用服务端返回 ID；不假定必须由调用者生成 UUID" ID="N_2170" />
            <node TEXT="2. 快照恢复完成任务，未依赖重新注册实时配置或重提任务" ID="N_2171" />
          </node>
          <node TEXT="证据要求" ID="N_2172" FOLDED="true">
            <node TEXT="1. 记录实际调用参数、状态或页面结果，并注明模拟边界。" ID="N_2173" />
            <node TEXT="2. 保存本例对应测试名称或截图，不包含真实密钥。" ID="N_2174" />
          </node>
          <node TEXT="测试数据：TEST-MAP-FRAMEWORK；本机模拟资源、密钥引用、静音/合成音频和 JSON 事件。" ID="N_2175" />
          <node TEXT="清理：测试 schema 自动删除；浏览器合成状态留作证据；停止临时夹具服务，正式配置不变。" ID="N_2176" />
          <node TEXT="执行记录：通过" ID="N_2177" FOLDED="true">
            <node TEXT="本轮可配置协议框架专项；不等同于全部业务用例重新执行。" ID="N_2178" />
            <node TEXT="实际结果：保存并使用服务端返回 ID；不假定必须由调用者生成 UUID；快照恢复完成任务，未依赖重新注册实时配置或重提任务" ID="N_2179" />
            <node TEXT="执行时间：2026-12-06T03:30:01+08:00" ID="N_2180" />
            <node TEXT="证据：docs/testing/protocol-framework-20261206.md" ID="N_2181" />
            <node TEXT="证据：docs/testing/evidence/protocol-framework-20261206/case-evidence.json" ID="N_2182" />
          </node>
        </node>
        <node TEXT="[P0] FRAME-09 PostgreSQL 与 YAML 往返 · 通过" ID="CASE_FRAME-09" FOLDED="true">
          <node TEXT="环境：Go / 独立 PostgreSQL / 本机模拟上游；FRAME-12 为 Chrome 合成管理页面。" ID="N_2184" />
          <node TEXT="前置条件" ID="N_2185" FOLDED="true">
            <node TEXT="1. 构建本轮代码；数据库使用自动创建、自动清理的隔离测试 schema。" ID="N_2186" />
            <node TEXT="2. 不使用正式模型配置或云端付费接口；浏览器页面显著标记合成环境。" ID="N_2187" />
          </node>
          <node TEXT="操作步骤" ID="N_2188" FOLDED="true">
            <node TEXT="1. 保存兼容声明和引用它的模型，重新从 PostgreSQL 读取" ID="N_2189" />
            <node TEXT="2. 导出并重新加载 YAML；尝试删除仍被模型引用的兼容配置" ID="N_2190" />
          </node>
          <node TEXT="预期结果" ID="N_2191" FOLDED="true">
            <node TEXT="1. 字段、路径、引用、版本可以往返保存" ID="N_2192" />
            <node TEXT="2. 引用未替换前拒绝删除兼容声明；不保存真实密钥值" ID="N_2193" />
          </node>
          <node TEXT="证据要求" ID="N_2194" FOLDED="true">
            <node TEXT="1. 记录实际调用参数、状态或页面结果，并注明模拟边界。" ID="N_2195" />
            <node TEXT="2. 保存本例对应测试名称或截图，不包含真实密钥。" ID="N_2196" />
          </node>
          <node TEXT="测试数据：TEST-MAP-FRAMEWORK；本机模拟资源、密钥引用、静音/合成音频和 JSON 事件。" ID="N_2197" />
          <node TEXT="清理：测试 schema 自动删除；浏览器合成状态留作证据；停止临时夹具服务，正式配置不变。" ID="N_2198" />
          <node TEXT="执行记录：通过" ID="N_2199" FOLDED="true">
            <node TEXT="本轮可配置协议框架专项；不等同于全部业务用例重新执行。" ID="N_2200" />
            <node TEXT="实际结果：字段、路径、引用、版本可以往返保存；引用未替换前拒绝删除兼容声明；不保存真实密钥值" ID="N_2201" />
            <node TEXT="执行时间：2026-12-06T03:30:01+08:00" ID="N_2202" />
            <node TEXT="证据：docs/testing/protocol-framework-20261206.md" ID="N_2203" />
            <node TEXT="证据：docs/testing/evidence/protocol-framework-20261206/case-evidence.json" ID="N_2204" />
          </node>
        </node>
        <node TEXT="[P1] FRAME-10 能力缓存与记忆向量隔离 · 通过" ID="CASE_FRAME-10" FOLDED="true">
          <node TEXT="环境：Go / 独立 PostgreSQL / 本机模拟上游；FRAME-12 为 Chrome 合成管理页面。" ID="N_2206" />
          <node TEXT="前置条件" ID="N_2207" FOLDED="true">
            <node TEXT="1. 构建本轮代码；数据库使用自动创建、自动清理的隔离测试 schema。" ID="N_2208" />
            <node TEXT="2. 不使用正式模型配置或云端付费接口；浏览器页面显著标记合成环境。" ID="N_2209" />
          </node>
          <node TEXT="操作步骤" ID="N_2210" FOLDED="true">
            <node TEXT="1. 改变兼容请求映射，比较同一模型的能力指纹" ID="N_2211" />
            <node TEXT="2. 执行旧版模型与数据库恢复后的向量命名空间、变更版本重建回归" ID="N_2212" />
          </node>
          <node TEXT="预期结果" ID="N_2213" FOLDED="true">
            <node TEXT="1. 兼容声明变化不会复用过期能力测试状态" ID="N_2214" />
            <node TEXT="2. 相同有效配置指纹一致，模型或协议变化隔离向量，记忆原文保留" ID="N_2215" />
          </node>
          <node TEXT="证据要求" ID="N_2216" FOLDED="true">
            <node TEXT="1. 记录实际调用参数、状态或页面结果，并注明模拟边界。" ID="N_2217" />
            <node TEXT="2. 保存本例对应测试名称或截图，不包含真实密钥。" ID="N_2218" />
          </node>
          <node TEXT="测试数据：TEST-MAP-FRAMEWORK；本机模拟资源、密钥引用、静音/合成音频和 JSON 事件。" ID="N_2219" />
          <node TEXT="清理：测试 schema 自动删除；浏览器合成状态留作证据；停止临时夹具服务，正式配置不变。" ID="N_2220" />
          <node TEXT="执行记录：通过" ID="N_2221" FOLDED="true">
            <node TEXT="本轮可配置协议框架专项；不等同于全部业务用例重新执行。" ID="N_2222" />
            <node TEXT="实际结果：兼容声明变化不会复用过期能力测试状态；相同有效配置指纹一致，模型或协议变化隔离向量，记忆原文保留" ID="N_2223" />
            <node TEXT="执行时间：2026-12-06T03:30:01+08:00" ID="N_2224" />
            <node TEXT="证据：docs/testing/protocol-framework-20261206.md" ID="N_2225" />
            <node TEXT="证据：docs/testing/evidence/protocol-framework-20261206/case-evidence.json" ID="N_2226" />
          </node>
        </node>
        <node TEXT="[P1] FRAME-11 真实管理 API 与示例配置 · 通过" ID="CASE_FRAME-11" FOLDED="true">
          <node TEXT="环境：Go / 独立 PostgreSQL / 本机模拟上游；FRAME-12 为 Chrome 合成管理页面。" ID="N_2228" />
          <node TEXT="前置条件" ID="N_2229" FOLDED="true">
            <node TEXT="1. 构建本轮代码；数据库使用自动创建、自动清理的隔离测试 schema。" ID="N_2230" />
            <node TEXT="2. 不使用正式模型配置或云端付费接口；浏览器页面显著标记合成环境。" ID="N_2231" />
          </node>
          <node TEXT="操作步骤" ID="N_2232" FOLDED="true">
            <node TEXT="1. 读取并保存隔离后端 /admin/catalog，新增自定义兼容声明" ID="N_2233" />
            <node TEXT="2. 读取 /admin/protocols 与 /admin/service-presets；解析新的框架 YAML 示例" ID="N_2234" />
          </node>
          <node TEXT="预期结果" ID="N_2235" FOLDED="true">
            <node TEXT="1. 管理 API 返回 24 个安装驱动和新增的有效兼容声明" ID="N_2236" />
            <node TEXT="2. 新配置示例通过真实后端校验，自定义 STT 使用 generic.http_json" ID="N_2237" />
          </node>
          <node TEXT="证据要求" ID="N_2238" FOLDED="true">
            <node TEXT="1. 记录实际调用参数、状态或页面结果，并注明模拟边界。" ID="N_2239" />
            <node TEXT="2. 保存本例对应测试名称或截图，不包含真实密钥。" ID="N_2240" />
          </node>
          <node TEXT="测试数据：TEST-MAP-FRAMEWORK；本机模拟资源、密钥引用、静音/合成音频和 JSON 事件。" ID="N_2241" />
          <node TEXT="清理：测试 schema 自动删除；浏览器合成状态留作证据；停止临时夹具服务，正式配置不变。" ID="N_2242" />
          <node TEXT="执行记录：通过" ID="N_2243" FOLDED="true">
            <node TEXT="本轮可配置协议框架专项；不等同于全部业务用例重新执行。" ID="N_2244" />
            <node TEXT="实际结果：管理 API 返回 24 个安装驱动和新增的有效兼容声明；新配置示例通过真实后端校验，自定义 STT 使用 generic.http_json" ID="N_2245" />
            <node TEXT="执行时间：2026-12-06T03:30:01+08:00" ID="N_2246" />
            <node TEXT="证据：docs/testing/protocol-framework-20261206.md" ID="N_2247" />
            <node TEXT="证据：docs/testing/evidence/protocol-framework-20261206/case-evidence.json" ID="N_2248" />
          </node>
        </node>
        <node TEXT="[P1] FRAME-12 后台创建、选择、保存与 JSON 同步 · 通过" ID="CASE_FRAME-12" FOLDED="true">
          <node TEXT="环境：Go / 独立 PostgreSQL / 本机模拟上游；FRAME-12 为 Chrome 合成管理页面。" ID="N_2250" />
          <node TEXT="前置条件" ID="N_2251" FOLDED="true">
            <node TEXT="1. 构建本轮代码；数据库使用自动创建、自动清理的隔离测试 schema。" ID="N_2252" />
            <node TEXT="2. 不使用正式模型配置或云端付费接口；浏览器页面显著标记合成环境。" ID="N_2253" />
          </node>
          <node TEXT="操作步骤" ID="N_2254" FOLDED="true">
            <node TEXT="1. 在合成页面新建并保存兼容方案，配置字段、路径、defaults、wire；测试无效 JSON" ID="N_2255" />
            <node TEXT="2. 模型选择新方案，填写资源与温度；切换协议检查保留，修正高级 JSON 后保存" ID="N_2256" />
          </node>
          <node TEXT="预期结果" ID="N_2257" FOLDED="true">
            <node TEXT="1. 无效 JSON 禁用保存；已保存兼容方案出现在协议下拉菜单" ID="N_2258" />
            <node TEXT="2. 字段由声明生成，表单与高级 JSON 同步；参数及路径保存成功，控制台无 error" ID="N_2259" />
          </node>
          <node TEXT="证据要求" ID="N_2260" FOLDED="true">
            <node TEXT="1. 记录实际调用参数、状态或页面结果，并注明模拟边界。" ID="N_2261" />
            <node TEXT="2. 保存本例对应测试名称或截图，不包含真实密钥。" ID="N_2262" />
          </node>
          <node TEXT="测试数据：TEST-MAP-FRAMEWORK；本机模拟资源、密钥引用、静音/合成音频和 JSON 事件。" ID="N_2263" />
          <node TEXT="清理：测试 schema 自动删除；浏览器合成状态留作证据；停止临时夹具服务，正式配置不变。" ID="N_2264" />
          <node TEXT="执行记录：通过" ID="N_2265" FOLDED="true">
            <node TEXT="本轮可配置协议框架专项；不等同于全部业务用例重新执行。" ID="N_2266" />
            <node TEXT="实际结果：无效 JSON 禁用保存；已保存兼容方案出现在协议下拉菜单；字段由声明生成，表单与高级 JSON 同步；参数及路径保存成功，控制台无 error" ID="N_2267" />
            <node TEXT="执行时间：2026-12-06T03:30:01+08:00" ID="N_2268" />
            <node TEXT="证据：docs/testing/protocol-framework-20261206.md" ID="N_2269" />
            <node TEXT="证据：docs/testing/evidence/protocol-framework-20261206/case-evidence.json" ID="N_2270" />
            <node TEXT="证据：docs/testing/protocol-framework-model-20261206.jpg" ID="N_2271" />
          </node>
        </node>
      </node>
      <node TEXT="录音识别资源授权与部署入口" ID="N_2272" FOLDED="true">
        <node TEXT="[P0] ASR-01 同一凭据核对资源授权并修复实际录音配置 · 通过" ID="CASE_ASR-01" FOLDED="true">
          <node TEXT="环境：实际 http://localhost:8000 服务和 Chrome 管理后台" ID="N_2274" />
          <node TEXT="前置条件" ID="N_2275" FOLDED="true">
            <node TEXT="1. 当前录音用途绑定 volc-asr/stt，语音密钥已保存。" ID="N_2276" />
            <node TEXT="2. 仅使用公开测试音频；修复前备份目录，不更改云端权限。" ID="N_2277" />
          </node>
          <node TEXT="操作步骤" ID="N_2278" FOLDED="true">
            <node TEXT="1. 复现同步接口 403，新增未绑定测试模型核对异步协议及配套资源。" ID="N_2279" />
            <node TEXT="2. 保存已验证配置，复测实际模型，再由网页查询结果并比较其他目录内容。" ID="N_2280" />
          </node>
          <node TEXT="预期结果" ID="N_2281" FOLDED="true">
            <node TEXT="1. 明确区分资源授权与未选音频，不自动重试或切换。" ID="N_2282" />
            <node TEXT="2. 实际异步任务完成并返回正文；密钥、其他模型及用途绑定保留。" ID="N_2283" />
          </node>
          <node TEXT="证据要求" ID="N_2284" FOLDED="true">
            <node TEXT="1. 保存所选协议、资源和脱敏响应，不记录密钥值。" ID="N_2285" />
            <node TEXT="2. 分别记录真实服务、模拟上游与缺少环境的验证范围。" ID="N_2286" />
          </node>
          <node TEXT="测试数据：Microsoft whatstheweatherlike.wav；volc.bigasr.auc_turbo 与 volc.seedasr.auc 对照" ID="N_2287" />
          <node TEXT="清理：移除本轮未绑定测试模型，保留诊断任务证据；不写聊天或记忆。" ID="N_2288" />
          <node TEXT="执行记录：通过" ID="N_2289" FOLDED="true">
            <node TEXT="实际云端调用及网页观察；不包含本地录音上传或麦克风验收。" ID="N_2290" />
            <node TEXT="实际结果：同步接口 403；同一密钥的 2.0 异步接口两次返回正文，网页复核已完成。目录 revision 18，其他配置比较相等。" ID="N_2291" />
            <node TEXT="执行时间：2026-12-07T12:59:24+08:00" ID="N_2292" />
            <node TEXT="证据：docs/testing/asr-resource-repair-20261207.md" ID="N_2293" />
            <node TEXT="证据：docs/testing/evidence/asr-resource-repair-20261207.json" ID="N_2294" />
          </node>
        </node>
        <node TEXT="[P1] ASR-02 可选预设使用配套协议并保留旧接口选择 · 通过" ID="CASE_ASR-02" FOLDED="true">
          <node TEXT="环境：隔离 Go 模拟上游、隔离 PG、后台构建" ID="N_2296" />
          <node TEXT="前置条件" ID="N_2297" FOLDED="true">
            <node TEXT="1. 后端已有独立操作与任务驱动，已有自定义资源/路径兼容测试。" ID="N_2298" />
            <node TEXT="2. 不使用真实模型密钥，不访问正式业务表。" ID="N_2299" />
          </node>
          <node TEXT="操作步骤" ID="N_2300" FOLDED="true">
            <node TEXT="1. 生成新部署火山方案，检查录音用途采用显式异步操作、配套资源和 URL 输入。" ID="N_2301" />
            <node TEXT="2. 通过模拟上游验证鉴权、提交与查询路径及正文解析；运行既有配置兼容测试和后台构建。" ID="N_2302" />
          </node>
          <node TEXT="预期结果" ID="N_2303" FOLDED="true">
            <node TEXT="1. 异步预设不会误发到同步路径，不使用内联音频冒充 URL。" ID="N_2304" />
            <node TEXT="2. 旧驱动仍可显式选择，已有自定义资源路径不受供应商白名单约束。" ID="N_2305" />
          </node>
          <node TEXT="证据要求" ID="N_2306" FOLDED="true">
            <node TEXT="1. 保存所选协议、资源和脱敏响应，不记录密钥值。" ID="N_2307" />
            <node TEXT="2. 分别记录真实服务、模拟上游与缺少环境的验证范围。" ID="N_2308" />
          </node>
          <node TEXT="测试数据：fixture-key、https://audio.example/fixture.wav、测试识别" ID="N_2309" />
          <node TEXT="清理：关闭模拟上游，测试自动回收隔离数据库 schema。" ID="N_2310" />
          <node TEXT="执行记录：通过" ID="N_2311" FOLDED="true">
            <node TEXT="自动化源码验证；1 个依赖 Caddy 的测试跳过，不算通过；新代码未进入运行镜像。" ID="N_2312" />
            <node TEXT="实际结果：新增预设回归及完整后端 254 项（含子项）通过，后台 26 通过，构建与 vet 通过。" ID="N_2313" />
            <node TEXT="执行时间：2026-12-07T12:59:24+08:00" ID="N_2314" />
            <node TEXT="证据：docs/testing/asr-resource-repair-20261207.md" ID="N_2315" />
            <node TEXT="证据：docs/testing/evidence/asr-resource-repair-20261207.json" ID="N_2316" />
          </node>
        </node>
        <node TEXT="[P1] ASR-03 局域网上传到云端异步识别的可访问性闭环 · 受阻" ID="CASE_ASR-03" FOLDED="true">
          <node TEXT="环境：当前局域网服务及未来可被火山访问的媒体入口" ID="N_2318" />
          <node TEXT="前置条件" ID="N_2319" FOLDED="true">
            <node TEXT="1. 使用合成 WAV，后台已选文件识别 2.0。" ID="N_2320" />
            <node TEXT="2. 需配置真实可访问的 media.public_base_url；当前未提供。" ID="N_2321" />
          </node>
          <node TEXT="操作步骤" ID="N_2322" FOLDED="true">
            <node TEXT="1. 不配置媒体入口时提交 WAV，检查是否明确提示缺少 URL 暂存配置。" ID="N_2323" />
            <node TEXT="2. 配置真实入口后提交 WAV，确认云端读取临时媒体、返回正文并在客户端呈现。" ID="N_2324" />
          </node>
          <node TEXT="预期结果" ID="N_2325" FOLDED="true">
            <node TEXT="1. 缺少入口时不得声称识别成功或回退旧同步资源。" ID="N_2326" />
            <node TEXT="2. 入口配置正确后上传、云端读取和结果呈现完整闭环。" ID="N_2327" />
          </node>
          <node TEXT="证据要求" ID="N_2328" FOLDED="true">
            <node TEXT="1. 保存所选协议、资源和脱敏响应，不记录密钥值。" ID="N_2329" />
            <node TEXT="2. 分别记录真实服务、模拟上游与缺少环境的验证范围。" ID="N_2330" />
          </node>
          <node TEXT="测试数据：本地合成 WAV；后续语音样本仅用测试内容" ID="N_2331" />
          <node TEXT="清理：目前预检未创建媒体；后续清理本例媒体及任务，不改其他配置。" ID="N_2332" />
          <node TEXT="执行记录：受阻" ID="N_2333" FOLDED="true">
            <node TEXT="已检查真实预检；公网媒体入口和实际上传转写步骤受阻，不计通过。" ID="N_2334" />
            <node TEXT="实际结果：缺少暂存根地址的真实预检返回明确 422；尚无云端可达媒体入口，不能执行上传识别完整闭环。" ID="N_2335" />
            <node TEXT="执行时间：2026-12-07T12:59:24+08:00" ID="N_2336" />
            <node TEXT="证据：docs/testing/asr-resource-repair-20261207.md" ID="N_2337" />
            <node TEXT="证据：docs/testing/evidence/asr-resource-repair-20261207.json" ID="N_2338" />
          </node>
        </node>
        <node TEXT="[P0] ASR-04 本地录音二进制分片直传及异常闭环 · 通过" ID="CASE_ASR-04" FOLDED="true">
          <node TEXT="环境：隔离 PG + 合成 WebSocket 上游" ID="N_2340" />
          <node TEXT="前置条件" ID="N_2341" FOLDED="true">
            <node TEXT="1. 已安装新驱动源码，使用独立测试 schema。" ID="N_2342" />
            <node TEXT="2. 只使用测试音频和测试凭据，不调用正式云端。" ID="N_2343" />
          </node>
          <node TEXT="操作步骤" ID="N_2344" FOLDED="true">
            <node TEXT="1. 通过聊天 multipart 与后台样本测试入口上传 WAV，核对初始化不包含 URL、分片序号和重组字节。" ID="N_2345" />
            <node TEXT="2. 覆盖最终正文、临时文本后断流、无效结果、403、压缩边界、取消；执行并发竞态检查。" ID="N_2346" />
          </node>
          <node TEXT="预期结果" ID="N_2347" FOLDED="true">
            <node TEXT="1. 无媒体暂存地址也能经直传驱动返回完整文字。" ID="N_2348" />
            <node TEXT="2. 只收到临时文本不能判成功，错误脱敏、不自动切换协议，取消后不遗留连接。" ID="N_2349" />
          </node>
          <node TEXT="证据要求" ID="N_2350" FOLDED="true">
            <node TEXT="1. 保留输入来源、协议、资源和实际响应范围，去掉凭据值。" ID="N_2351" />
            <node TEXT="2. 分别记录模拟上游、隔离数据库与真实云端状态，不继承其他调用方式的成功。" ID="N_2352" />
          </node>
          <node TEXT="测试数据：合成 WAV、可控二进制 WebSocket 上游；真实云端阶段使用公开语音样本。" ID="N_2353" />
          <node TEXT="清理：关闭测试上游及请求，隔离 PG 自动清理各测试 schema；正式服务仅保留经明确保存的模型配置，不写聊天或记忆。" ID="N_2354" />
          <node TEXT="执行记录：通过" ID="N_2355" FOLDED="true">
            <node TEXT="隔离 PG + 合成 WebSocket 上游" ID="N_2356" />
            <node TEXT="实际结果：模拟上游与真实隔离 PG 的两个入口均返回正文；完整回归和针对性竞态检查通过。" ID="N_2357" />
            <node TEXT="执行时间：2026-12-09T17:22:10+08:00" ID="N_2358" />
            <node TEXT="证据：docs/testing/asr-upload-20261209.md" ID="N_2359" />
            <node TEXT="证据：docs/testing/evidence/asr-upload-20261209.json" ID="N_2360" />
          </node>
        </node>
        <node TEXT="[P0] ASR-05 URL 测试成功不等于录音用途就绪 · 通过" ID="CASE_ASR-05" FOLDED="true">
          <node TEXT="环境：隔离 PG + Go/客户端自动化" ID="N_2362" />
          <node TEXT="前置条件" ID="N_2363" FOLDED="true">
            <node TEXT="1. 操作媒体输入与角色需求独立声明。" ID="N_2364" />
            <node TEXT="2. 使用合成成功记录，不伪造正式模型检查历史。" ID="N_2365" />
          </node>
          <node TEXT="操作步骤" ID="N_2366" FOLDED="true">
            <node TEXT="1. 创建 URL-only 操作，未配置暂存地址，但写入该指纹的 URL 样本成功记录。" ID="N_2367" />
            <node TEXT="2. 检查录音用途仍未就绪；补齐暂存地址再检查，并验证预设、媒体容器和既有绑定保留。" ID="N_2368" />
          </node>
          <node TEXT="预期结果" ID="N_2369" FOLDED="true">
            <node TEXT="1. 能力状态明确说明输入不匹配，不能把 URL 样本成功当成可上传。" ID="N_2370" />
            <node TEXT="2. 容器声明优先于旧适配器录音默认值；新预设使用直传，升级保留已有手动选择。" ID="N_2371" />
          </node>
          <node TEXT="证据要求" ID="N_2372" FOLDED="true">
            <node TEXT="1. 保留输入来源、协议、资源和实际响应范围，去掉凭据值。" ID="N_2373" />
            <node TEXT="2. 分别记录模拟上游、隔离数据库与真实云端状态，不继承其他调用方式的成功。" ID="N_2374" />
          </node>
          <node TEXT="测试数据：合成 WAV、可控二进制 WebSocket 上游；真实云端阶段使用公开语音样本。" ID="N_2375" />
          <node TEXT="清理：关闭测试上游及请求，隔离 PG 自动清理各测试 schema；正式服务仅保留经明确保存的模型配置，不写聊天或记忆。" ID="N_2376" />
          <node TEXT="执行记录：通过" ID="N_2377" FOLDED="true">
            <node TEXT="隔离 PG + Go/客户端自动化" ID="N_2378" />
            <node TEXT="实际结果：隔离状态接口测试通过；客户端容器协商测试通过，原协议和既有绑定保留。" ID="N_2379" />
            <node TEXT="执行时间：2026-12-09T17:22:10+08:00" ID="N_2380" />
            <node TEXT="证据：docs/testing/asr-upload-20261209.md" ID="N_2381" />
            <node TEXT="证据：docs/testing/evidence/asr-upload-20261209.json" ID="N_2382" />
          </node>
        </node>
        <node TEXT="[P0] ASR-06 真实容器部署后音频直传验收 · 通过" ID="CASE_ASR-06" FOLDED="true">
          <node TEXT="环境：真实 Docker 服务 + 当前语音 Key + 公开语音样本" ID="N_2384" />
          <node TEXT="前置条件" ID="N_2385" FOLDED="true">
            <node TEXT="1. 用户终端可执行 Docker 更新，新驱动进入运行镜像。" ID="N_2386" />
            <node TEXT="2. 当前语音 Key 对所选流式识别资源有访问权限，需通过实际请求确认。" ID="N_2387" />
          </node>
          <node TEXT="操作步骤" ID="N_2388" FOLDED="true">
            <node TEXT="1. 更新应用容器，检查协议目录包含 volc.asr.upload，再为实际录音用途保存配套资源和当前密钥引用。" ID="N_2389" />
            <node TEXT="2. 分别从后台音频测试和聊天上传接口提交公开录音，检查最终正文并复核其他模型配置未变。" ID="N_2390" />
          </node>
          <node TEXT="预期结果" ID="N_2391" FOLDED="true">
            <node TEXT="1. 两个真实入口均无需音频 URL、无需公网媒体暂存而返回正确文字。" ID="N_2392" />
            <node TEXT="2. 测试失败则保留真实状态，不拿模拟上游或原 URL 接口成功代替；不输出密钥。" ID="N_2393" />
          </node>
          <node TEXT="证据要求" ID="N_2394" FOLDED="true">
            <node TEXT="1. 保留输入来源、协议、资源和实际响应范围，去掉凭据值。" ID="N_2395" />
            <node TEXT="2. 分别记录模拟上游、隔离数据库与真实云端状态，不继承其他调用方式的成功。" ID="N_2396" />
          </node>
          <node TEXT="测试数据：合成 WAV、可控二进制 WebSocket 上游；真实云端阶段使用公开语音样本。" ID="N_2397" />
          <node TEXT="清理：关闭测试上游及请求，隔离 PG 自动清理各测试 schema；正式服务仅保留经明确保存的模型配置，不写聊天或记忆。" ID="N_2398" />
          <node TEXT="执行记录：通过" ID="N_2399" FOLDED="true">
            <node TEXT="实际 localhost:8000 已更新容器；通过管理音频测试与聊天 multipart HTTP 接口调用真实火山 ASR，不包含浏览器选择器、麦克风或原生设备验收。" ID="N_2400" />
            <node TEXT="实际结果：目录已包含 25 驱动，保存音频直传操作为 revision 19；现有密钥在后台上传和聊天 multipart 上传均返回 HTTP 200 与 What's the weather like?。没有音频 URL 或媒体暂存，其他配置比较相等。" ID="N_2401" />
            <node TEXT="执行时间：2026-12-09T20:22:48+08:00" ID="N_2402" />
            <node TEXT="证据：docs/testing/asr-upload-20261209.md" ID="N_2403" />
            <node TEXT="证据：docs/testing/evidence/asr-upload-20261209.json" ID="N_2404" />
          </node>
        </node>
      </node>
      <node TEXT="原生协议与动态鉴权扩展（模拟与数据库）" ID="N_2405" FOLDED="true">
        <node TEXT="[P1] NATIVE-01 OAuth 客户端凭据、续期及并发缓存 · 通过" ID="CASE_NATIVE-01" FOLDED="true">
          <node TEXT="环境：Fedora本机；受控HTTP/WebSocket/EventStream模拟上游；独立PostgreSQL/pgvector；Go race；TypeScript自动化。未覆盖真实账号和浏览器手工操作。" ID="N_2407" />
          <node TEXT="前置条件" ID="N_2408" FOLDED="true">
            <node TEXT="1. 配置独立测试数据库，测试创建并清理自己的schema" ID="N_2409" />
            <node TEXT="2. 仅使用合成凭据和音频/图片样本，正式服务目录不修改" ID="N_2410" />
          </node>
          <node TEXT="操作步骤" ID="N_2411" FOLDED="true">
            <node TEXT="1. 并发发起16次请求，检查 grant、scope、客户端凭据位置和令牌获取次数" ID="N_2412" />
            <node TEXT="2. 使缓存过期并轮换 Client ID，检查重新获取和身份变化" ID="N_2413" />
            <node TEXT="3. 令牌端返回307，检查未转发、未继续模型调用及错误脱敏" ID="N_2414" />
          </node>
          <node TEXT="预期结果" ID="N_2415" FOLDED="true">
            <node TEXT="1. 相同凭据只取一次有效令牌；过期和轮换重新获取" ID="N_2416" />
            <node TEXT="2. 两种客户端鉴权均可用；令牌失败不继续模型请求、不泄露凭据" ID="N_2417" />
          </node>
          <node TEXT="证据要求" ID="N_2418" FOLDED="true">
            <node TEXT="1. 保存测试名称、最终运行结果和实现源码标识" ID="N_2419" />
            <node TEXT="2. 区分模拟、数据库、真实服务和设备验证，错误与日志不得包含凭据" ID="N_2420" />
          </node>
          <node TEXT="测试数据：Basic/body、16并发、过期、轮换、令牌重定向" ID="N_2421" />
          <node TEXT="清理：关闭临时监听和WebSocket；测试自动清理独立schema，不删除正式数据。" ID="N_2422" />
          <node TEXT="执行记录：通过" ID="N_2423" FOLDED="true">
            <node TEXT="仅本例描述的模拟/数据库/自动化范围；没有将真实账号和浏览器界面手工测试计为通过。" ID="N_2424" />
            <node TEXT="实际结果：指定检查通过：TestOAuthClientCredentialsCacheRotationAndRefresh / TestOAuthFailureDoesNotLeakRedirectOrCallModel / TestOAuthTokenCacheIsSharedWithConcurrentImageRequests" ID="N_2425" />
            <node TEXT="执行时间：2026-12-09T23:34:19+08:00" ID="N_2426" />
            <node TEXT="证据：docs/testing/protocol-expansion-20261209.md" ID="N_2427" />
            <node TEXT="证据：docs/testing/evidence/protocol-expansion-20261209.json" ID="N_2428" />
          </node>
        </node>
        <node TEXT="[P1] NATIVE-02 映射完成后的 AWS SigV4 请求鉴权 · 通过" ID="CASE_NATIVE-02" FOLDED="true">
          <node TEXT="环境：Fedora本机；受控HTTP/WebSocket/EventStream模拟上游；独立PostgreSQL/pgvector；Go race；TypeScript自动化。未覆盖真实账号和浏览器手工操作。" ID="N_2430" />
          <node TEXT="前置条件" ID="N_2431" FOLDED="true">
            <node TEXT="1. 配置独立测试数据库，测试创建并清理自己的schema" ID="N_2432" />
            <node TEXT="2. 仅使用合成凭据和音频/图片样本，正式服务目录不修改" ID="N_2433" />
          </node>
          <node TEXT="操作步骤" ID="N_2434" FOLDED="true">
            <node TEXT="1. 配置 SigV4 的主、副凭据引用并将请求正文和路径映射为自定义格式" ID="N_2435" />
            <node TEXT="2. 捕获上游收到的 Authorization、Session Token 和实际正文，检查签名范围" ID="N_2436" />
            <node TEXT="3. 另以 HMAC 对 WebSocket 握手签名，模拟服务使用实际 GET 和自定义路径独立校验" ID="N_2437" />
          </node>
          <node TEXT="预期结果" ID="N_2438" FOLDED="true">
            <node TEXT="1. 请求使用配置区域和服务的 AWS4-HMAC-SHA256 鉴权，包含临时凭据" ID="N_2439" />
            <node TEXT="2. 实际正文为映射后内容，Authorization 不包含明文 Secret；算法执行使用官方 SDK" ID="N_2440" />
            <node TEXT="3. WebSocket 签名方法/路径与实际握手一致；没有用空方法或其他方法签名" ID="N_2441" />
          </node>
          <node TEXT="证据要求" ID="N_2442" FOLDED="true">
            <node TEXT="1. 保存测试名称、最终运行结果和实现源码标识" ID="N_2443" />
            <node TEXT="2. 区分模拟、数据库、真实服务和设备验证，错误与日志不得包含凭据" ID="N_2444" />
          </node>
          <node TEXT="测试数据：模拟 Access/Secret/Session、us-east-1/bedrock、映射后正文" ID="N_2445" />
          <node TEXT="清理：关闭临时监听和WebSocket；测试自动清理独立schema，不删除正式数据。" ID="N_2446" />
          <node TEXT="执行记录：通过" ID="N_2447" FOLDED="true">
            <node TEXT="仅本例描述的模拟/数据库/自动化范围；没有将真实账号和浏览器界面手工测试计为通过。" ID="N_2448" />
            <node TEXT="实际结果：指定检查通过：TestDynamicSignaturesUseMappedBodyAndKeepCredentialsReferenced / TestDynamicSignatureForWebSocketHandshake" ID="N_2449" />
            <node TEXT="执行时间：2026-12-09T23:34:19+08:00" ID="N_2450" />
            <node TEXT="证据：docs/testing/protocol-expansion-20261209.md" ID="N_2451" />
            <node TEXT="证据：docs/testing/evidence/protocol-expansion-20261209.json" ID="N_2452" />
          </node>
        </node>
        <node TEXT="[P1] NATIVE-03 HMAC 固定向量、日期与输出模板 · 通过" ID="CASE_NATIVE-03" FOLDED="true">
          <node TEXT="环境：Fedora本机；受控HTTP/WebSocket/EventStream模拟上游；独立PostgreSQL/pgvector；Go race；TypeScript自动化。未覆盖真实账号和浏览器手工操作。" ID="N_2454" />
          <node TEXT="前置条件" ID="N_2455" FOLDED="true">
            <node TEXT="1. 配置独立测试数据库，测试创建并清理自己的schema" ID="N_2456" />
            <node TEXT="2. 仅使用合成凭据和音频/图片样本，正式服务目录不修改" ID="N_2457" />
          </node>
          <node TEXT="操作步骤" ID="N_2458" FOLDED="true">
            <node TEXT="1. 按 RFC4231 已知密钥和正文计算 HMAC-SHA256 Hex，与固定摘要比较" ID="N_2459" />
            <node TEXT="2. 配置 Query、日期及输出模板/整体 Base64，解码后核对字段" ID="N_2460" />
            <node TEXT="3. 让待签名模板返回非文本类型" ID="N_2461" />
          </node>
          <node TEXT="预期结果" ID="N_2462" FOLDED="true">
            <node TEXT="1. 固定向量匹配，待签名请求正文保持不变" ID="N_2463" />
            <node TEXT="2. 输出位置、日期和封装符合配置；非文本模板明确失败" ID="N_2464" />
          </node>
          <node TEXT="证据要求" ID="N_2465" FOLDED="true">
            <node TEXT="1. 保存测试名称、最终运行结果和实现源码标识" ID="N_2466" />
            <node TEXT="2. 区分模拟、数据库、真实服务和设备验证，错误与日志不得包含凭据" ID="N_2467" />
          </node>
          <node TEXT="测试数据：RFC4231第一例、Query输出、Base64封装、非文本模板" ID="N_2468" />
          <node TEXT="清理：关闭临时监听和WebSocket；测试自动清理独立schema，不删除正式数据。" ID="N_2469" />
          <node TEXT="执行记录：通过" ID="N_2470" FOLDED="true">
            <node TEXT="仅本例描述的模拟/数据库/自动化范围；没有将真实账号和浏览器界面手工测试计为通过。" ID="N_2471" />
            <node TEXT="实际结果：指定检查通过：TestDynamicSignaturesUseMappedBodyAndKeepCredentialsReferenced" ID="N_2472" />
            <node TEXT="执行时间：2026-12-09T23:34:19+08:00" ID="N_2473" />
            <node TEXT="证据：docs/testing/protocol-expansion-20261209.md" ID="N_2474" />
            <node TEXT="证据：docs/testing/evidence/protocol-expansion-20261209.json" ID="N_2475" />
          </node>
        </node>
        <node TEXT="[P1] NATIVE-04 Bedrock 原生消息及二进制事件流 · 通过" ID="CASE_NATIVE-04" FOLDED="true">
          <node TEXT="环境：Fedora本机；受控HTTP/WebSocket/EventStream模拟上游；独立PostgreSQL/pgvector；Go race；TypeScript自动化。未覆盖真实账号和浏览器手工操作。" ID="N_2477" />
          <node TEXT="前置条件" ID="N_2478" FOLDED="true">
            <node TEXT="1. 配置独立测试数据库，测试创建并清理自己的schema" ID="N_2479" />
            <node TEXT="2. 仅使用合成凭据和音频/图片样本，正式服务目录不修改" ID="N_2480" />
          </node>
          <node TEXT="操作步骤" ID="N_2481" FOLDED="true">
            <node TEXT="1. 分别执行原生完整和流式请求，捕获消息/图片/system字段并检查输出及用量" ID="N_2482" />
            <node TEXT="2. 构造缺少结束事件、CRC错误、超大长度与截断帧" ID="N_2483" />
          </node>
          <node TEXT="预期结果" ID="N_2484" FOLDED="true">
            <node TEXT="1. 两种调用得到一致文字；输入7/输出3/总计10 Token 保留" ID="N_2485" />
            <node TEXT="2. 无效帧或未完整结束不会报告成功" ID="N_2486" />
          </node>
          <node TEXT="证据要求" ID="N_2487" FOLDED="true">
            <node TEXT="1. 保存测试名称、最终运行结果和实现源码标识" ID="N_2488" />
            <node TEXT="2. 区分模拟、数据库、真实服务和设备验证，错误与日志不得包含凭据" ID="N_2489" />
          </node>
          <node TEXT="测试数据：文字/图片/system、完整响应/流式、CRC损坏、超大包、缺失结束" ID="N_2490" />
          <node TEXT="清理：关闭临时监听和WebSocket；测试自动清理独立schema，不删除正式数据。" ID="N_2491" />
          <node TEXT="执行记录：通过" ID="N_2492" FOLDED="true">
            <node TEXT="仅本例描述的模拟/数据库/自动化范围；没有将真实账号和浏览器界面手工测试计为通过。" ID="N_2493" />
            <node TEXT="实际结果：指定检查通过：TestBedrockConverseUsesNativeMessagesAndEventStream / TestBedrockRejectsIncompleteCorruptAndOversizedEvents" ID="N_2494" />
            <node TEXT="执行时间：2026-12-09T23:34:19+08:00" ID="N_2495" />
            <node TEXT="证据：docs/testing/protocol-expansion-20261209.md" ID="N_2496" />
            <node TEXT="证据：docs/testing/evidence/protocol-expansion-20261209.json" ID="N_2497" />
          </node>
        </node>
        <node TEXT="[P1] NATIVE-05 DashScope ASR 录音上传及实时任务 · 通过" ID="CASE_NATIVE-05" FOLDED="true">
          <node TEXT="环境：Fedora本机；受控HTTP/WebSocket/EventStream模拟上游；独立PostgreSQL/pgvector；Go race；TypeScript自动化。未覆盖真实账号和浏览器手工操作。" ID="N_2499" />
          <node TEXT="前置条件" ID="N_2500" FOLDED="true">
            <node TEXT="1. 配置独立测试数据库，测试创建并清理自己的schema" ID="N_2501" />
            <node TEXT="2. 仅使用合成凭据和音频/图片样本，正式服务目录不修改" ID="N_2502" />
          </node>
          <node TEXT="操作步骤" ID="N_2503" FOLDED="true">
            <node TEXT="1. 捕获 run-task，确认 task-started 后重组二进制音频，检查与输入字节一致" ID="N_2504" />
            <node TEXT="2. 模拟临时和最终分句，录音结束检查 finish-task 后才返回 task-finished" ID="N_2505" />
            <node TEXT="3. 返回 task-failed 或其他任务 ID" ID="N_2506" />
          </node>
          <node TEXT="预期结果" ID="N_2507" FOLDED="true">
            <node TEXT="1. 文件实际格式和字节保留，实时分句标识稳定，临时结果不当作定稿" ID="N_2508" />
            <node TEXT="2. 未确认启动、服务失败或其他任务响应被拒绝，错误脱敏" ID="N_2509" />
          </node>
          <node TEXT="证据要求" ID="N_2510" FOLDED="true">
            <node TEXT="1. 保存测试名称、最终运行结果和实现源码标识" ID="N_2511" />
            <node TEXT="2. 区分模拟、数据库、真实服务和设备验证，错误与日志不得包含凭据" ID="N_2512" />
          </node>
          <node TEXT="测试数据：WAV上传/PCM实时、临时/最终分句、错误与其他任务ID" ID="N_2513" />
          <node TEXT="清理：关闭临时监听和WebSocket；测试自动清理独立schema，不删除正式数据。" ID="N_2514" />
          <node TEXT="执行记录：通过" ID="N_2515" FOLDED="true">
            <node TEXT="仅本例描述的模拟/数据库/自动化范围；没有将真实账号和浏览器界面手工测试计为通过。" ID="N_2516" />
            <node TEXT="实际结果：指定检查通过：TestDashscopeNativeTaskASRLiveAndFileLifecycle / TestDashscopeTaskRejectsForeignTaskAndFailedStart" ID="N_2517" />
            <node TEXT="执行时间：2026-12-09T23:34:19+08:00" ID="N_2518" />
            <node TEXT="证据：docs/testing/protocol-expansion-20261209.md" ID="N_2519" />
            <node TEXT="证据：docs/testing/evidence/protocol-expansion-20261209.json" ID="N_2520" />
          </node>
        </node>
        <node TEXT="[P1] NATIVE-06 DashScope TTS 增量文字、音频帧和插话取消 · 通过" ID="CASE_NATIVE-06" FOLDED="true">
          <node TEXT="环境：Fedora本机；受控HTTP/WebSocket/EventStream模拟上游；独立PostgreSQL/pgvector；Go race；TypeScript自动化。未覆盖真实账号和浏览器手工操作。" ID="N_2522" />
          <node TEXT="前置条件" ID="N_2523" FOLDED="true">
            <node TEXT="1. 配置独立测试数据库，测试创建并清理自己的schema" ID="N_2524" />
            <node TEXT="2. 仅使用合成凭据和音频/图片样本，正式服务目录不修改" ID="N_2525" />
          </node>
          <node TEXT="操作步骤" ID="N_2526" FOLDED="true">
            <node TEXT="1. 分句发送 continue-task、提交 finish-task，将二进制音频切在半个采样处返回" ID="N_2527" />
            <node TEXT="2. 核对 MP3/PCM字节、WAV头采样率和长度及实时PCM对齐" ID="N_2528" />
            <node TEXT="3. 分别模拟断流、无音频、半采样尾部、提前完成、错误任务和取消" ID="N_2529" />
          </node>
          <node TEXT="预期结果" ID="N_2530" FOLDED="true">
            <node TEXT="1. 文字按原序提交；编码与MIME匹配；实时PCM完整对齐" ID="N_2531" />
            <node TEXT="2. 异常不会伪成功或挂起等待；取消关闭上游连接" ID="N_2532" />
          </node>
          <node TEXT="证据要求" ID="N_2533" FOLDED="true">
            <node TEXT="1. 保存测试名称、最终运行结果和实现源码标识" ID="N_2534" />
            <node TEXT="2. 区分模拟、数据库、真实服务和设备验证，错误与日志不得包含凭据" ID="N_2535" />
          </node>
          <node TEXT="测试数据：MP3/WAV/PCM/实时PCM、半采样、空音频、提前结束、取消" ID="N_2536" />
          <node TEXT="清理：关闭临时监听和WebSocket；测试自动清理独立schema，不删除正式数据。" ID="N_2537" />
          <node TEXT="执行记录：通过" ID="N_2538" FOLDED="true">
            <node TEXT="仅本例描述的模拟/数据库/自动化范围；没有将真实账号和浏览器界面手工测试计为通过。" ID="N_2539" />
            <node TEXT="实际结果：指定检查通过：TestDashscopeTTSNativeIncrementalTextAndBinaryAudio / TestDashscopeTTSRejectsIncompleteAndPrematureCompletion / TestDashscopeTTSCancellationClosesConnection" ID="N_2540" />
            <node TEXT="执行时间：2026-12-09T23:34:19+08:00" ID="N_2541" />
            <node TEXT="证据：docs/testing/protocol-expansion-20261209.md" ID="N_2542" />
            <node TEXT="证据：docs/testing/evidence/protocol-expansion-20261209.json" ID="N_2543" />
          </node>
        </node>
        <node TEXT="[P1] NATIVE-07 Realtime 转写会话、音频提交与增量字幕 · 通过" ID="CASE_NATIVE-07" FOLDED="true">
          <node TEXT="环境：Fedora本机；受控HTTP/WebSocket/EventStream模拟上游；独立PostgreSQL/pgvector；Go race；TypeScript自动化。未覆盖真实账号和浏览器手工操作。" ID="N_2545" />
          <node TEXT="前置条件" ID="N_2546" FOLDED="true">
            <node TEXT="1. 配置独立测试数据库，测试创建并清理自己的schema" ID="N_2547" />
            <node TEXT="2. 仅使用合成凭据和音频/图片样本，正式服务目录不修改" ID="N_2548" />
          </node>
          <node TEXT="操作步骤" ID="N_2549" FOLDED="true">
            <node TEXT="1. 模拟 session.created/update/updated，检查模型、PCM格式和本地/服务端VAD选择" ID="N_2550" />
            <node TEXT="2. 上传语音与静音，核对重采样和显式commit；按序返回增量与定稿字幕" ID="N_2551" />
            <node TEXT="3. 分别注入初始化错误、转写失败、空item ID和未知事件" ID="N_2552" />
          </node>
          <node TEXT="预期结果" ID="N_2553" FOLDED="true">
            <node TEXT="1. 会话就绪才发送音频，24kHz单声道PCM以及断句配置一致" ID="N_2554" />
            <node TEXT="2. 增量正确累加，最终结果独立定稿；无效状态明确失败并隐藏上游私密错误" ID="N_2555" />
          </node>
          <node TEXT="证据要求" ID="N_2556" FOLDED="true">
            <node TEXT="1. 保存测试名称、最终运行结果和实现源码标识" ID="N_2557" />
            <node TEXT="2. 区分模拟、数据库、真实服务和设备验证，错误与日志不得包含凭据" ID="N_2558" />
          </node>
          <node TEXT="测试数据：本地提交/服务端VAD、16→24kHz、delta/completed、无效事件" ID="N_2559" />
          <node TEXT="清理：关闭临时监听和WebSocket；测试自动清理独立schema，不删除正式数据。" ID="N_2560" />
          <node TEXT="执行记录：通过" ID="N_2561" FOLDED="true">
            <node TEXT="仅本例描述的模拟/数据库/自动化范围；没有将真实账号和浏览器界面手工测试计为通过。" ID="N_2562" />
            <node TEXT="实际结果：指定检查通过：TestOpenAIRealtimeTranscriptionNativeSessionAudioAndSubtitles / TestOpenAIRealtimeTranscriptionRejectsInvalidSessionsAndFailedItems" ID="N_2563" />
            <node TEXT="执行时间：2026-12-09T23:34:19+08:00" ID="N_2564" />
            <node TEXT="证据：docs/testing/protocol-expansion-20261209.md" ID="N_2565" />
            <node TEXT="证据：docs/testing/evidence/protocol-expansion-20261209.json" ID="N_2566" />
          </node>
        </node>
        <node TEXT="[P1] NATIVE-08 原生配置片段、可选预设和多凭据保存 · 通过" ID="CASE_NATIVE-08" FOLDED="true">
          <node TEXT="环境：Fedora本机；受控HTTP/WebSocket/EventStream模拟上游；独立PostgreSQL/pgvector；Go race；TypeScript自动化。未覆盖真实账号和浏览器手工操作。" ID="N_2568" />
          <node TEXT="前置条件" ID="N_2569" FOLDED="true">
            <node TEXT="1. 配置独立测试数据库，测试创建并清理自己的schema" ID="N_2570" />
            <node TEXT="2. 仅使用合成凭据和音频/图片样本，正式服务目录不修改" ID="N_2571" />
          </node>
          <node TEXT="操作步骤" ID="N_2572" FOLDED="true">
            <node TEXT="1. 把 YAML 片段并入既有配置，初始化独立数据库目录并重新读取" ID="N_2573" />
            <node TEXT="2. 验证新增预设和迁移幂等、原有用途不自动改变" ID="N_2574" />
            <node TEXT="3. 执行后台引用收集和鉴权切换测试，检查 OAuth 不继承旧API Key头" ID="N_2575" />
            <node TEXT="4. 配置临时会话凭据引用但先不填值，核对就绪状态；补齐后再检查快照与脱敏导出" ID="N_2576" />
          </node>
          <node TEXT="预期结果" ID="N_2577" FOLDED="true">
            <node TEXT="1. 数据库保留原生操作和端点鉴权引用，保留原有聊天绑定" ID="N_2578" />
            <node TEXT="2. 预设是可选草稿；副凭据参与状态检查；切换方式不遗留旧输出位置" ID="N_2579" />
            <node TEXT="3. 缺少任一要求的主/副凭据时不误报已配置；补齐后就绪，导出不泄露凭据值" ID="N_2580" />
          </node>
          <node TEXT="证据要求" ID="N_2581" FOLDED="true">
            <node TEXT="1. 保存测试名称、最终运行结果和实现源码标识" ID="N_2582" />
            <node TEXT="2. 区分模拟、数据库、真实服务和设备验证，错误与日志不得包含凭据" ID="N_2583" />
          </node>
          <node TEXT="测试数据：5个端点、7个原生操作、既有聊天绑定、主副凭据引用" ID="N_2584" />
          <node TEXT="清理：关闭临时监听和WebSocket；测试自动清理独立schema，不删除正式数据。" ID="N_2585" />
          <node TEXT="执行记录：通过" ID="N_2586" FOLDED="true">
            <node TEXT="仅本例描述的模拟/数据库/自动化范围；没有将真实账号和浏览器界面手工测试计为通过。" ID="N_2587" />
            <node TEXT="实际结果：指定检查通过：TestNativeProtocolExamplePersistsOperationsAndAuthReferences / TestServicePresetsAreOptionalValidatedAndAuthenticated / TestLegacyOperationMigrationIsDeterministicAndIdempotent / admin/tests/model-auth.test.ts / TestDynamicCredentialReadinessAndWriteOnlyConfiguration" ID="N_2588" />
            <node TEXT="执行时间：2026-12-09T23:34:19+08:00" ID="N_2589" />
            <node TEXT="证据：docs/testing/protocol-expansion-20261209.md" ID="N_2590" />
            <node TEXT="证据：docs/testing/evidence/protocol-expansion-20261209.json" ID="N_2591" />
          </node>
        </node>
        <node TEXT="[P1] NATIVE-09 新增原生驱动的真实供应商业务验收 · 受阻" ID="CASE_NATIVE-09" FOLDED="true">
          <node TEXT="环境：更新后的隔离运行实例；实际授权的新供应商账号；真实语音/图片样本" ID="N_2593" />
          <node TEXT="前置条件" ID="N_2594" FOLDED="true">
            <node TEXT="1. 准备 DashScope、OpenAI、Bedrock 实际可用的账号凭据、授权模型及音色" ID="N_2595" />
            <node TEXT="2. 部署本次代码到隔离实例；明确测试预算和业务绑定" ID="N_2596" />
          </node>
          <node TEXT="操作步骤" ID="N_2597" FOLDED="true">
            <node TEXT="1. 逐一验证真实账号连接、样本返回和用量，再通过聊天/通话业务入口测试" ID="N_2598" />
            <node TEXT="2. 执行停止、取消和错误授权；核对服务方日志与本地状态" ID="N_2599" />
          </node>
          <node TEXT="预期结果" ID="N_2600" FOLDED="true">
            <node TEXT="1. 真实音频和图片可通过已声明协议处理，记录实际正确性与延迟" ID="N_2601" />
            <node TEXT="2. 取消和失败不误报成功，不外推到未执行的平台或协议" ID="N_2602" />
          </node>
          <node TEXT="证据要求" ID="N_2603" FOLDED="true">
            <node TEXT="1. 保存部署标识、账号授权范围、实际输入/输出和日志ID；不保存密钥" ID="N_2604" />
            <node TEXT="2. 记录每个驱动和业务入口的独立结果及测试预算" ID="N_2605" />
          </node>
          <node TEXT="测试数据：同一录音定稿、双向字幕、增量播报与插话、图片问答固定样本" ID="N_2606" />
          <node TEXT="清理：清理本例隔离数据和临时配置，保留脱敏报告；不删除正式数据。" ID="N_2607" />
          <node TEXT="执行记录：受阻" ID="N_2608" FOLDED="true">
            <node TEXT="本次未准备三类新供应商真实账号验证环境；未更新运行容器。" ID="N_2609" />
            <node TEXT="实际结果：源码、模拟与隔离数据库通过，未调用新供应商真实接口；既有火山上传的真实结果不转移到本例。" ID="N_2610" />
            <node TEXT="执行时间：2026-12-09T23:34:19+08:00" ID="N_2611" />
            <node TEXT="证据：docs/testing/protocol-expansion-20261209.md" ID="N_2612" />
            <node TEXT="证据：docs/testing/evidence/protocol-expansion-20261209.json" ID="N_2613" />
          </node>
        </node>
      </node>
      <node TEXT="原生 gRPC 与 Protobuf 框架" ID="N_2614" FOLDED="true">
        <node TEXT="[P1] GRPC-01 原生 Protobuf 调用形态与九种模型能力 · 通过" ID="CASE_GRPC-01" FOLDED="true">
          <node TEXT="环境：Fedora本机原生 gRPC HTTP/2 服务；动态Protobuf；独立PG/pgvector；Go race；非真实云供应商。" ID="N_2616" />
          <node TEXT="前置条件" ID="N_2617" FOLDED="true">
            <node TEXT="1. 仅使用合成凭据、音频/图片和独立测试数据库" ID="N_2618" />
            <node TEXT="2. 启动受控原生gRPC服务，测试范围不包含浏览器手工操作或真实麦克风" ID="N_2619" />
          </node>
          <node TEXT="操作步骤" ID="N_2620" FOLDED="true">
            <node TEXT="1. 启动原生 gRPC HTTP/2 服务，分别执行 Unary、ServerStream、单消息 ClientStream + CloseSend" ID="N_2621" />
            <node TEXT="2. 执行文字/看图/生图/录音/合成/向量/重排以及实时 ASR/TTS 处理器" ID="N_2622" />
          </node>
          <node TEXT="预期结果" ID="N_2623" FOLDED="true">
            <node TEXT="1. 实际消息通过描述符编码，方法类型与调用方式一致" ID="N_2624" />
            <node TEXT="2. 音频/图片字节、文字、向量数量/维度/顺序和重排结果保留" ID="N_2625" />
          </node>
          <node TEXT="证据要求" ID="N_2626" FOLDED="true">
            <node TEXT="1. 保存源码哈希、测试名称、原生协议实际响应和状态" ID="N_2627" />
            <node TEXT="2. 区分原生本机协议、独立数据库与真实云服务；日志不包含凭据" ID="N_2628" />
          </node>
          <node TEXT="测试数据：单次/服务端流/客户端半关闭，文字、图片、音频、向量与相关性样本" ID="N_2629" />
          <node TEXT="清理：自动停止RPC服务，取消连接及协程，清理本例独立schema；不修改正式服务数据。" ID="N_2630" />
          <node TEXT="执行记录：通过" ID="N_2631" FOLDED="true">
            <node TEXT="仅本例的本机原生协议、独立数据库、CLI和自动化范围。" ID="N_2632" />
            <node TEXT="实际结果：TestGRPCUnaryServerStreamAndClientHalfClose / TestGRPCTypedAudioUploadSpeechAndRerank / TestGRPCImageVisionAndEmbeddingUseTypedProtobuf / TestGRPCDuplexRecognitionAndSynthesis；最终完整回归和带数据库race通过。" ID="N_2633" />
            <node TEXT="执行时间：2026-12-10T00:12:13+08:00" ID="N_2634" />
            <node TEXT="证据：docs/testing/grpc-protocol-20261210.md" ID="N_2635" />
            <node TEXT="证据：docs/testing/evidence/grpc-protocol-20261210.json" ID="N_2636" />
          </node>
        </node>
        <node TEXT="[P1] GRPC-02 描述符、方法形态与字段类型检查 · 通过" ID="CASE_GRPC-02" FOLDED="true">
          <node TEXT="环境：Fedora本机原生 gRPC HTTP/2 服务；动态Protobuf；独立PG/pgvector；Go race；非真实云供应商。" ID="N_2638" />
          <node TEXT="前置条件" ID="N_2639" FOLDED="true">
            <node TEXT="1. 仅使用合成凭据、音频/图片和独立测试数据库" ID="N_2640" />
            <node TEXT="2. 启动受控原生gRPC服务，测试范围不包含浏览器手工操作或真实麦克风" ID="N_2641" />
          </node>
          <node TEXT="操作步骤" ID="N_2642" FOLDED="true">
            <node TEXT="1. 分别加载损坏描述符和缺依赖描述符，尝试保存与方法流类型不符的操作" ID="N_2643" />
            <node TEXT="2. 将数值映射到 Protobuf string 字段；将 JSON 正文鉴权用于 Metadata" ID="N_2644" />
          </node>
          <node TEXT="预期结果" ID="N_2645" FOLDED="true">
            <node TEXT="1. 无效描述符和缺失依赖被拒绝，保存时拒绝错误调用形态" ID="N_2646" />
            <node TEXT="2. 消息类型错误和不支持的鉴权组合明确失败，不伪造成功" ID="N_2647" />
          </node>
          <node TEXT="证据要求" ID="N_2648" FOLDED="true">
            <node TEXT="1. 保存源码哈希、测试名称、原生协议实际响应和状态" ID="N_2649" />
            <node TEXT="2. 区分原生本机协议、独立数据库与真实云服务；日志不包含凭据" ID="N_2650" />
          </node>
          <node TEXT="测试数据：坏描述符、缺导入、Unary设为server_stream、text=123、body_api_key" ID="N_2651" />
          <node TEXT="清理：自动停止RPC服务，取消连接及协程，清理本例独立schema；不修改正式服务数据。" ID="N_2652" />
          <node TEXT="执行记录：通过" ID="N_2653" FOLDED="true">
            <node TEXT="仅本例的本机原生协议、独立数据库、CLI和自动化范围。" ID="N_2654" />
            <node TEXT="实际结果：TestGRPCConfigurationRejectsDescriptorModeAndTypedFieldErrors；最终完整回归和带数据库race通过。" ID="N_2655" />
            <node TEXT="执行时间：2026-12-10T00:12:13+08:00" ID="N_2656" />
            <node TEXT="证据：docs/testing/grpc-protocol-20261210.md" ID="N_2657" />
            <node TEXT="证据：docs/testing/evidence/grpc-protocol-20261210.json" ID="N_2658" />
          </node>
        </node>
        <node TEXT="[P1] GRPC-03 Metadata、OAuth缓存及原生错误状态 · 通过" ID="CASE_GRPC-03" FOLDED="true">
          <node TEXT="环境：Fedora本机原生 gRPC HTTP/2 服务；动态Protobuf；独立PG/pgvector；Go race；非真实云供应商。" ID="N_2660" />
          <node TEXT="前置条件" ID="N_2661" FOLDED="true">
            <node TEXT="1. 仅使用合成凭据、音频/图片和独立测试数据库" ID="N_2662" />
            <node TEXT="2. 启动受控原生gRPC服务，测试范围不包含浏览器手工操作或真实麦克风" ID="N_2663" />
          </node>
          <node TEXT="操作步骤" ID="N_2664" FOLDED="true">
            <node TEXT="1. 验证 API Key 转为 Metadata，并连续两次调用 OAuth RPC" ID="N_2665" />
            <node TEXT="2. 让上游先返回 partial，再返回 ResourceExhausted；另返回 PermissionDenied" ID="N_2666" />
          </node>
          <node TEXT="预期结果" ID="N_2667" FOLDED="true">
            <node TEXT="1. 两次 OAuth RPC 只获取一次有效 Bearer，Metadata 不使用 Client Secret 代替令牌" ID="N_2668" />
            <node TEXT="2. 原生失败状态覆盖部分响应，错误不泄漏上游私密文本" ID="N_2669" />
          </node>
          <node TEXT="证据要求" ID="N_2670" FOLDED="true">
            <node TEXT="1. 保存源码哈希、测试名称、原生协议实际响应和状态" ID="N_2671" />
            <node TEXT="2. 区分原生本机协议、独立数据库与真实云服务；日志不包含凭据" ID="N_2672" />
          </node>
          <node TEXT="测试数据：自定义 Metadata、OAuth client_credentials、权限/额度错误尾部" ID="N_2673" />
          <node TEXT="清理：自动停止RPC服务，取消连接及协程，清理本例独立schema；不修改正式服务数据。" ID="N_2674" />
          <node TEXT="执行记录：通过" ID="N_2675" FOLDED="true">
            <node TEXT="仅本例的本机原生协议、独立数据库、CLI和自动化范围。" ID="N_2676" />
            <node TEXT="实际结果：TestGRPCOAuthMetadataUsesCachedBearer / TestGRPCStatusTrailersNotJSONMarkersDetermineSuccess；最终完整回归和带数据库race通过。" ID="N_2677" />
            <node TEXT="执行时间：2026-12-10T00:12:13+08:00" ID="N_2678" />
            <node TEXT="证据：docs/testing/grpc-protocol-20261210.md" ID="N_2679" />
            <node TEXT="证据：docs/testing/evidence/grpc-protocol-20261210.json" ID="N_2680" />
          </node>
        </node>
        <node TEXT="[P1] GRPC-04 oneof 分事件映射、批量分句与自动 ID · 通过" ID="CASE_GRPC-04" FOLDED="true">
          <node TEXT="环境：Fedora本机原生 gRPC HTTP/2 服务；动态Protobuf；独立PG/pgvector；Go race；非真实云供应商。" ID="N_2682" />
          <node TEXT="前置条件" ID="N_2683" FOLDED="true">
            <node TEXT="1. 仅使用合成凭据、音频/图片和独立测试数据库" ID="N_2684" />
            <node TEXT="2. 启动受控原生gRPC服务，测试范围不包含浏览器手工操作或真实麦克风" ID="N_2685" />
          </node>
          <node TEXT="操作步骤" ID="N_2686" FOLDED="true">
            <node TEXT="1. 配置初始化/音频各自 JSONTransform，在原生 oneof 消息中发送" ID="N_2687" />
            <node TEXT="2. 让单条响应携带 partial、final、下一句final三个分项，启用分句ID生成" ID="N_2688" />
          </node>
          <node TEXT="预期结果" ID="N_2689" FOLDED="true">
            <node TEXT="1. 初始化与音频分别选择正确 oneof 分支，不同时填多个互斥字段" ID="N_2690" />
            <node TEXT="2. 三个分项按序返回，当前partial/final同ID，下一句新ID，文字无丢失" ID="N_2691" />
          </node>
          <node TEXT="证据要求" ID="N_2692" FOLDED="true">
            <node TEXT="1. 保存源码哈希、测试名称、原生协议实际响应和状态" ID="N_2693" />
            <node TEXT="2. 区分原生本机协议、独立数据库与真实云服务；日志不包含凭据" ID="N_2694" />
          </node>
          <node TEXT="测试数据：oneof payload、批量 results、is_final布尔到partial/final映射" ID="N_2695" />
          <node TEXT="清理：自动停止RPC服务，取消连接及协程，清理本例独立schema；不修改正式服务数据。" ID="N_2696" />
          <node TEXT="执行记录：通过" ID="N_2697" FOLDED="true">
            <node TEXT="仅本例的本机原生协议、独立数据库、CLI和自动化范围。" ID="N_2698" />
            <node TEXT="实际结果：TestGRPCOneofSetupAudioAndBatchedTranscriptionResults；最终完整回归和带数据库race通过。" ID="N_2699" />
            <node TEXT="执行时间：2026-12-10T00:12:13+08:00" ID="N_2700" />
            <node TEXT="证据：docs/testing/grpc-protocol-20261210.md" ID="N_2701" />
            <node TEXT="证据：docs/testing/evidence/grpc-protocol-20261210.json" ID="N_2702" />
          </node>
        </node>
        <node TEXT="[P1] GRPC-05 双向音频对齐、异常完成与取消释放 · 通过" ID="CASE_GRPC-05" FOLDED="true">
          <node TEXT="环境：Fedora本机原生 gRPC HTTP/2 服务；动态Protobuf；独立PG/pgvector；Go race；非真实云供应商。" ID="N_2704" />
          <node TEXT="前置条件" ID="N_2705" FOLDED="true">
            <node TEXT="1. 仅使用合成凭据、音频/图片和独立测试数据库" ID="N_2706" />
            <node TEXT="2. 启动受控原生gRPC服务，测试范围不包含浏览器手工操作或真实麦克风" ID="N_2707" />
          </node>
          <node TEXT="操作步骤" ID="N_2708" FOLDED="true">
            <node TEXT="1. 增量输入两句文字，返回切在半采样位置的音频；分别取消 ASR 与 TTS" ID="N_2709" />
            <node TEXT="2. 分别模拟提前结束、无音频、残留半采样及音频后失败状态" ID="N_2710" />
            <node TEXT="3. 让上游接收TCP但不完成HTTP/2握手，使用短调用方截止时间启动ASR" ID="N_2711" />
          </node>
          <node TEXT="预期结果" ID="N_2712" FOLDED="true">
            <node TEXT="1. 24kHz PCM对齐且内容完整；取消后服务端RPC结束，不遗留等待" ID="N_2713" />
            <node TEXT="2. 异常不伪成功或等待到超时，错误脱敏" ID="N_2714" />
            <node TEXT="3. 连接尚未就绪时同样遵守截止时间，并关闭底层连接，无等待协程遗留" ID="N_2715" />
          </node>
          <node TEXT="证据要求" ID="N_2716" FOLDED="true">
            <node TEXT="1. 保存源码哈希、测试名称、原生协议实际响应和状态" ID="N_2717" />
            <node TEXT="2. 区分原生本机协议、独立数据库与真实云服务；日志不包含凭据" ID="N_2718" />
          </node>
          <node TEXT="测试数据：PCM分包、采样率转换、producer未关闭、上游失败、插话式取消" ID="N_2719" />
          <node TEXT="清理：自动停止RPC服务，取消连接及协程，清理本例独立schema；不修改正式服务数据。" ID="N_2720" />
          <node TEXT="执行记录：通过" ID="N_2721" FOLDED="true">
            <node TEXT="仅本例的本机原生协议、独立数据库、CLI和自动化范围。" ID="N_2722" />
            <node TEXT="实际结果：TestGRPCDuplexRecognitionAndSynthesis / TestGRPCDuplexCancellationReleasesUpstream / TestGRPCTTSRejectsPrematureEmptyTruncatedAndFailedAudio；最终完整回归和带数据库race通过。 / TestGRPCStartupCancellationClosesUnreadyTransport" ID="N_2723" />
            <node TEXT="执行时间：2026-12-10T00:12:13+08:00" ID="N_2724" />
            <node TEXT="证据：docs/testing/grpc-protocol-20261210.md" ID="N_2725" />
            <node TEXT="证据：docs/testing/evidence/grpc-protocol-20261210.json" ID="N_2726" />
          </node>
        </node>
        <node TEXT="[P1] GRPC-06 描述符配置持久化及转换工具 · 通过" ID="CASE_GRPC-06" FOLDED="true">
          <node TEXT="环境：Fedora本机原生 gRPC HTTP/2 服务；动态Protobuf；独立PG/pgvector；Go race；非真实云供应商。" ID="N_2728" />
          <node TEXT="前置条件" ID="N_2729" FOLDED="true">
            <node TEXT="1. 仅使用合成凭据、音频/图片和独立测试数据库" ID="N_2730" />
            <node TEXT="2. 启动受控原生gRPC服务，测试范围不包含浏览器手工操作或真实麦克风" ID="N_2731" />
          </node>
          <node TEXT="操作步骤" ID="N_2732" FOLDED="true">
            <node TEXT="1. 将 YAML 片段并入已有设置，写入独立PG并读取，检查每操作路径和用途" ID="N_2733" />
            <node TEXT="2. 将二进制描述符经CLI转JSON并按Protobuf对象比较；另输入损坏数据" ID="N_2734" />
          </node>
          <node TEXT="预期结果" ID="N_2735" FOLDED="true">
            <node TEXT="1. 三个兼容配置、四个操作和描述符保留，既有聊天绑定不变" ID="N_2736" />
            <node TEXT="2. 有效转换对象一致，损坏输入返回非零；不依赖运行服务安装protoc" ID="N_2737" />
          </node>
          <node TEXT="证据要求" ID="N_2738" FOLDED="true">
            <node TEXT="1. 保存源码哈希、测试名称、原生协议实际响应和状态" ID="N_2739" />
            <node TEXT="2. 区分原生本机协议、独立数据库与真实云服务；日志不包含凭据" ID="N_2740" />
          </node>
          <node TEXT="测试数据：示范FileDescriptorSet、操作路径覆盖、CLI有效/无效输入" ID="N_2741" />
          <node TEXT="清理：自动停止RPC服务，取消连接及协程，清理本例独立schema；不修改正式服务数据。" ID="N_2742" />
          <node TEXT="执行记录：通过" ID="N_2743" FOLDED="true">
            <node TEXT="仅本例的本机原生协议、独立数据库、CLI和自动化范围。" ID="N_2744" />
            <node TEXT="实际结果：TestGRPCExamplePersistsDescriptorMappingsAndMethods / 描述符 CLI roundtrip 与非法输入实测；最终完整回归和带数据库race通过。" ID="N_2745" />
            <node TEXT="执行时间：2026-12-10T00:12:13+08:00" ID="N_2746" />
            <node TEXT="证据：docs/testing/grpc-protocol-20261210.md" ID="N_2747" />
            <node TEXT="证据：docs/testing/evidence/grpc-protocol-20261210.json" ID="N_2748" />
          </node>
        </node>
        <node TEXT="[P1] GRPC-07 真实云供应商gRPC私有契约与业务验收 · 待执行" ID="CASE_GRPC-07" FOLDED="true">
          <node TEXT="环境：实际授权的gRPC服务及专用proto；更新后的隔离实例。" ID="N_2750" />
          <node TEXT="前置条件" ID="N_2751" FOLDED="true">
            <node TEXT="1. 取得目标供应商proto、认证方案、实际授权模型与样本" ID="N_2752" />
            <node TEXT="2. 部署本轮代码并明确测试预算和用途绑定" ID="N_2753" />
          </node>
          <node TEXT="操作步骤" ID="N_2754" FOLDED="true">
            <node TEXT="1. 按专用proto和鉴权配置兼容声明，执行真实样本" ID="N_2755" />
            <node TEXT="2. 通过业务入口验证，并记录取消、结束、延迟和服务方日志" ID="N_2756" />
          </node>
          <node TEXT="预期结果" ID="N_2757" FOLDED="true">
            <node TEXT="1. 真实调用与本机合成契约分别给出结果，不继承模拟通过" ID="N_2758" />
            <node TEXT="2. 私有字段、认证、音质与业务结果逐项有证据" ID="N_2759" />
          </node>
          <node TEXT="证据要求" ID="N_2760" FOLDED="true">
            <node TEXT="1. 保存真实调用ID、模型版本、输入输出和部署标识，去除凭据" ID="N_2761" />
            <node TEXT="2. 说明需要的mTLS/JWT等是否已实现，不把握手当作业务通过" ID="N_2762" />
          </node>
          <node TEXT="测试数据：真实供应商录音、实时字幕、文字/音频/向量固定样本" ID="N_2763" />
          <node TEXT="清理：仅清理隔离样本和临时绑定，不删除正式数据。" ID="N_2764" />
          <node TEXT="执行记录：待执行" ID="N_2765" FOLDED="true">
            <node TEXT="本轮仅完成原生协议和隔离数据库自动化；真实云服务专项尚未执行。" ID="N_2766" />
            <node TEXT="实际结果：没有调用真实云供应商；没有将本机HTTP/2服务通过扩大为云端私有proto和实际业务通过。" ID="N_2767" />
            <node TEXT="执行时间：2026-12-10T00:12:13+08:00" ID="N_2768" />
            <node TEXT="证据：docs/testing/grpc-protocol-20261210.md" ID="N_2769" />
          </node>
        </node>
      </node>
      <node TEXT="实时会话、原生工具与任务回调闭环" ID="N_2770" FOLDED="true">
        <node TEXT="[P1] CLOSE-01 七种原生工具协议的完整响应与参数流 · 通过" ID="CASE_CLOSE-01" FOLDED="true">
          <node TEXT="环境：本机受控原生HTTP/WebSocket/WebRTC对端、隔离PostgreSQL/pgvector；Go及Web构建环境。真实账号/外网两例另列前置。" ID="N_2772" />
          <node TEXT="前置条件" ID="N_2773" FOLDED="true">
            <node TEXT="1. 仅使用合成媒体、测试凭据和隔离数据库，不修改正式服务。" ID="N_2774" />
            <node TEXT="2. 使用指定的受控协议对端与本例测试命令；不把本地结果当作真实厂商验收。" ID="N_2775" />
          </node>
          <node TEXT="操作步骤" ID="N_2776" FOLDED="true">
            <node TEXT="1. 对 Chat Completions、Responses、Messages、generateContent、Interactions、Converse、Ollama 分别运行完整响应与原生流" ID="N_2777" />
            <node TEXT="2. 回送实际工具调用 ID 和结果，核对下一轮请求及签名上下文" ID="N_2778" />
          </node>
          <node TEXT="预期结果" ID="N_2779" FOLDED="true">
            <node TEXT="1. 十四种协议/调用方式组合均得到完整参数对象" ID="N_2780" />
            <node TEXT="2. 回送 ID、结果、Claude/Gemini 签名上下文不丢失" ID="N_2781" />
          </node>
          <node TEXT="证据要求" ID="N_2782" FOLDED="true">
            <node TEXT="1. 测试名称、原始日志、源码哈希和结果统计。" ID="N_2783" />
            <node TEXT="2. 单独记录本机、真实厂商和外网验证，日志不包含密钥。" ID="N_2784" />
          </node>
          <node TEXT="测试数据：TEST-MAP-CLOSE-20261210；合成文字、PNG、PCM与任务事件。" ID="N_2785" />
          <node TEXT="清理：自动关闭本地对端并清理本例独立schema；不改正式配置和用途。真实环境执行后仅清理自己的样本。" ID="N_2786" />
          <node TEXT="执行记录：通过" ID="N_2787" FOLDED="true">
            <node TEXT="本例所列自动化/构建范围；不包含浏览器手工点击、真实云账号和跨公网验收。" ID="N_2788" />
            <node TEXT="实际结果：TestNativeGenerationSevenProtocolRoundtrips" ID="N_2789" />
            <node TEXT="执行时间：2026-12-10T01:15:24+08:00" ID="N_2790" />
            <node TEXT="证据：docs/testing/protocol-closure-20261210.md" ID="N_2791" />
            <node TEXT="证据：docs/testing/evidence/protocol-closure-20261210.json" ID="N_2792" />
          </node>
        </node>
        <node TEXT="[P1] CLOSE-02 原生参数完整性与异常终止 · 通过" ID="CASE_CLOSE-02" FOLDED="true">
          <node TEXT="环境：本机受控原生HTTP/WebSocket/WebRTC对端、隔离PostgreSQL/pgvector；Go及Web构建环境。真实账号/外网两例另列前置。" ID="N_2794" />
          <node TEXT="前置条件" ID="N_2795" FOLDED="true">
            <node TEXT="1. 仅使用合成媒体、测试凭据和隔离数据库，不修改正式服务。" ID="N_2796" />
            <node TEXT="2. 使用指定的受控协议对端与本例测试命令；不把本地结果当作真实厂商验收。" ID="N_2797" />
          </node>
          <node TEXT="操作步骤" ID="N_2798" FOLDED="true">
            <node TEXT="1. 注入截断 JSON、未声明函数、重复 ID、名称冲突、迟到增量和缺少实际调用 ID" ID="N_2799" />
            <node TEXT="2. 注入 max_tokens/length 截断结束" ID="N_2800" />
          </node>
          <node TEXT="预期结果" ID="N_2801" FOLDED="true">
            <node TEXT="1. 拒绝不完整、冲突、截断及非法工具调用" ID="N_2802" />
            <node TEXT="2. 未取得协议必要的调用 ID 时不生成业务调用" ID="N_2803" />
          </node>
          <node TEXT="证据要求" ID="N_2804" FOLDED="true">
            <node TEXT="1. 测试名称、原始日志、源码哈希和结果统计。" ID="N_2805" />
            <node TEXT="2. 单独记录本机、真实厂商和外网验证，日志不包含密钥。" ID="N_2806" />
          </node>
          <node TEXT="测试数据：TEST-MAP-CLOSE-20261210；合成文字、PNG、PCM与任务事件。" ID="N_2807" />
          <node TEXT="清理：自动关闭本地对端并清理本例独立schema；不改正式配置和用途。真实环境执行后仅清理自己的样本。" ID="N_2808" />
          <node TEXT="执行记录：通过" ID="N_2809" FOLDED="true">
            <node TEXT="本例所列自动化/构建范围；不包含浏览器手工点击、真实云账号和跨公网验收。" ID="N_2810" />
            <node TEXT="实际结果：TestNativeCollectorRejectsIncompleteUndeclaredAndConflictingCalls / TestNativeTruncatedStopReasonsRejected" ID="N_2811" />
            <node TEXT="执行时间：2026-12-10T01:15:24+08:00" ID="N_2812" />
            <node TEXT="证据：docs/testing/protocol-closure-20261210.md" ID="N_2813" />
            <node TEXT="证据：docs/testing/evidence/protocol-closure-20261210.json" ID="N_2814" />
          </node>
        </node>
        <node TEXT="[P1] CLOSE-03 原生工具的业务授权与实际结果回送 · 通过" ID="CASE_CLOSE-03" FOLDED="true">
          <node TEXT="环境：本机受控原生HTTP/WebSocket/WebRTC对端、隔离PostgreSQL/pgvector；Go及Web构建环境。真实账号/外网两例另列前置。" ID="N_2816" />
          <node TEXT="前置条件" ID="N_2817" FOLDED="true">
            <node TEXT="1. 仅使用合成媒体、测试凭据和隔离数据库，不修改正式服务。" ID="N_2818" />
            <node TEXT="2. 使用指定的受控协议对端与本例测试命令；不把本地结果当作真实厂商验收。" ID="N_2819" />
          </node>
          <node TEXT="操作步骤" ID="N_2820" FOLDED="true">
            <node TEXT="1. 执行 clock.now 读取并核对持久化工具记录" ID="N_2821" />
            <node TEXT="2. 请求未获授权写操作、信息不足追问及结果回送网络失败" ID="N_2822" />
          </node>
          <node TEXT="预期结果" ID="N_2823" FOLDED="true">
            <node TEXT="1. 读取执行一次并回送真实成功记录" ID="N_2824" />
            <node TEXT="2. 拒绝未授权写入，追问不执行；回送失败不重复执行" ID="N_2825" />
          </node>
          <node TEXT="证据要求" ID="N_2826" FOLDED="true">
            <node TEXT="1. 测试名称、原始日志、源码哈希和结果统计。" ID="N_2827" />
            <node TEXT="2. 单独记录本机、真实厂商和外网验证，日志不包含密钥。" ID="N_2828" />
          </node>
          <node TEXT="测试数据：TEST-MAP-CLOSE-20261210；合成文字、PNG、PCM与任务事件。" ID="N_2829" />
          <node TEXT="清理：自动关闭本地对端并清理本例独立schema；不改正式配置和用途。真实环境执行后仅清理自己的样本。" ID="N_2830" />
          <node TEXT="执行记录：通过" ID="N_2831" FOLDED="true">
            <node TEXT="本例所列自动化/构建范围；不包含浏览器手工点击、真实云账号和跨公网验收。" ID="N_2832" />
            <node TEXT="实际结果：TestNativePlannerUsesExecutionGuardsAndReturnsActualResults" ID="N_2833" />
            <node TEXT="执行时间：2026-12-10T01:15:24+08:00" ID="N_2834" />
            <node TEXT="证据：docs/testing/protocol-closure-20261210.md" ID="N_2835" />
            <node TEXT="证据：docs/testing/evidence/protocol-closure-20261210.json" ID="N_2836" />
          </node>
        </node>
        <node TEXT="[P1] CLOSE-04 Gemini Live 原生会话与取消恢复事件 · 通过" ID="CASE_CLOSE-04" FOLDED="true">
          <node TEXT="环境：本机受控原生HTTP/WebSocket/WebRTC对端、隔离PostgreSQL/pgvector；Go及Web构建环境。真实账号/外网两例另列前置。" ID="N_2838" />
          <node TEXT="前置条件" ID="N_2839" FOLDED="true">
            <node TEXT="1. 仅使用合成媒体、测试凭据和隔离数据库，不修改正式服务。" ID="N_2840" />
            <node TEXT="2. 使用指定的受控协议对端与本例测试命令；不把本地结果当作真实厂商验收。" ID="N_2841" />
          </node>
          <node TEXT="操作步骤" ID="N_2842" FOLDED="true">
            <node TEXT="1. 建立 WebSocket，核对 setupComplete 前不得发送音频" ID="N_2843" />
            <node TEXT="2. 发送 PCM，处理转写、输出音频、原生工具、取消、恢复句柄和 goAway" ID="N_2844" />
            <node TEXT="3. 注入未就绪、未声明工具和不支持的音频事件" ID="N_2845" />
          </node>
          <node TEXT="预期结果" ID="N_2846" FOLDED="true">
            <node TEXT="1. 音频与字幕轮次明确，取消后拒绝对应结果" ID="N_2847" />
            <node TEXT="2. 恢复句柄显式返回，不重放音频或工具；非法事件失败" ID="N_2848" />
          </node>
          <node TEXT="证据要求" ID="N_2849" FOLDED="true">
            <node TEXT="1. 测试名称、原始日志、源码哈希和结果统计。" ID="N_2850" />
            <node TEXT="2. 单独记录本机、真实厂商和外网验证，日志不包含密钥。" ID="N_2851" />
          </node>
          <node TEXT="测试数据：TEST-MAP-CLOSE-20261210；合成文字、PNG、PCM与任务事件。" ID="N_2852" />
          <node TEXT="清理：自动关闭本地对端并清理本例独立schema；不改正式配置和用途。真实环境执行后仅清理自己的样本。" ID="N_2853" />
          <node TEXT="执行记录：通过" ID="N_2854" FOLDED="true">
            <node TEXT="本例所列自动化/构建范围；不包含浏览器手工点击、真实云账号和跨公网验收。" ID="N_2855" />
            <node TEXT="实际结果：TestGeminiLiveSetupAudioToolsCancellationAndResume / TestGeminiLiveRejectsUnreadyAndMalformedEvents" ID="N_2856" />
            <node TEXT="执行时间：2026-12-10T01:15:24+08:00" ID="N_2857" />
            <node TEXT="证据：docs/testing/protocol-closure-20261210.md" ID="N_2858" />
            <node TEXT="证据：docs/testing/evidence/protocol-closure-20261210.json" ID="N_2859" />
          </node>
        </node>
        <node TEXT="[P1] CLOSE-05 Interactions 图片、录音和语音输出独立配置 · 通过" ID="CASE_CLOSE-05" FOLDED="true">
          <node TEXT="环境：本机受控原生HTTP/WebSocket/WebRTC对端、隔离PostgreSQL/pgvector；Go及Web构建环境。真实账号/外网两例另列前置。" ID="N_2861" />
          <node TEXT="前置条件" ID="N_2862" FOLDED="true">
            <node TEXT="1. 仅使用合成媒体、测试凭据和隔离数据库，不修改正式服务。" ID="N_2863" />
            <node TEXT="2. 使用指定的受控协议对端与本例测试命令；不把本地结果当作真实厂商验收。" ID="N_2864" />
          </node>
          <node TEXT="操作步骤" ID="N_2865" FOLDED="true">
            <node TEXT="1. 分别运行 image、stt、tts 原生请求" ID="N_2866" />
            <node TEXT="2. 核对 response_format 及返回文本、PNG和音频字节" ID="N_2867" />
          </node>
          <node TEXT="预期结果" ID="N_2868" FOLDED="true">
            <node TEXT="1. 三个能力请求格式独立，使用原生 Step 输出" ID="N_2869" />
            <node TEXT="2. 校验图片、文字和音频的类型与数据" ID="N_2870" />
          </node>
          <node TEXT="证据要求" ID="N_2871" FOLDED="true">
            <node TEXT="1. 测试名称、原始日志、源码哈希和结果统计。" ID="N_2872" />
            <node TEXT="2. 单独记录本机、真实厂商和外网验证，日志不包含密钥。" ID="N_2873" />
          </node>
          <node TEXT="测试数据：TEST-MAP-CLOSE-20261210；合成文字、PNG、PCM与任务事件。" ID="N_2874" />
          <node TEXT="清理：自动关闭本地对端并清理本例独立schema；不改正式配置和用途。真实环境执行后仅清理自己的样本。" ID="N_2875" />
          <node TEXT="执行记录：通过" ID="N_2876" FOLDED="true">
            <node TEXT="本例所列自动化/构建范围；不包含浏览器手工点击、真实云账号和跨公网验收。" ID="N_2877" />
            <node TEXT="实际结果：TestInteractionsMediaTypesAreIndependent" ID="N_2878" />
            <node TEXT="执行时间：2026-12-10T01:15:24+08:00" ID="N_2879" />
            <node TEXT="证据：docs/testing/protocol-closure-20261210.md" ID="N_2880" />
            <node TEXT="证据：docs/testing/evidence/protocol-closure-20261210.json" ID="N_2881" />
          </node>
        </node>
        <node TEXT="[P1] CLOSE-06 WebRTC 真实 SDP、数据通道与加密音轨 · 通过" ID="CASE_CLOSE-06" FOLDED="true">
          <node TEXT="环境：本机受控原生HTTP/WebSocket/WebRTC对端、隔离PostgreSQL/pgvector；Go及Web构建环境。真实账号/外网两例另列前置。" ID="N_2883" />
          <node TEXT="前置条件" ID="N_2884" FOLDED="true">
            <node TEXT="1. 仅使用合成媒体、测试凭据和隔离数据库，不修改正式服务。" ID="N_2885" />
            <node TEXT="2. 使用指定的受控协议对端与本例测试命令；不把本地结果当作真实厂商验收。" ID="N_2886" />
          </node>
          <node TEXT="操作步骤" ID="N_2887" FOLDED="true">
            <node TEXT="1. 使用两个本机 Pion 对端建立 SDP/ICE/DTLS-SRTP" ID="N_2888" />
            <node TEXT="2. 发送16k PCM并核对远端PCMU RTP，再回传音轨" ID="N_2889" />
            <node TEXT="3. 通过数据通道传送文字增量与轮次结束" ID="N_2890" />
          </node>
          <node TEXT="预期结果" ID="N_2891" FOLDED="true">
            <node TEXT="1. 鉴权仅发生在后端 SDP 请求" ID="N_2892" />
            <node TEXT="2. 真实加密音轨可达，音频转换正确；文字与轮次事件可读" ID="N_2893" />
          </node>
          <node TEXT="证据要求" ID="N_2894" FOLDED="true">
            <node TEXT="1. 测试名称、原始日志、源码哈希和结果统计。" ID="N_2895" />
            <node TEXT="2. 单独记录本机、真实厂商和外网验证，日志不包含密钥。" ID="N_2896" />
          </node>
          <node TEXT="测试数据：TEST-MAP-CLOSE-20261210；合成文字、PNG、PCM与任务事件。" ID="N_2897" />
          <node TEXT="清理：自动关闭本地对端并清理本例独立schema；不改正式配置和用途。真实环境执行后仅清理自己的样本。" ID="N_2898" />
          <node TEXT="执行记录：通过" ID="N_2899" FOLDED="true">
            <node TEXT="本例所列自动化/构建范围；不包含浏览器手工点击、真实云账号和跨公网验收。" ID="N_2900" />
            <node TEXT="实际结果：TestWebRTCRealSDPDataChannelAndSRTPAudio" ID="N_2901" />
            <node TEXT="执行时间：2026-12-10T01:15:24+08:00" ID="N_2902" />
            <node TEXT="证据：docs/testing/protocol-closure-20261210.md" ID="N_2903" />
            <node TEXT="证据：docs/testing/evidence/protocol-closure-20261210.json" ID="N_2904" />
          </node>
        </node>
        <node TEXT="[P1] CLOSE-07 WebRTC 编码与原生工具边界 · 通过" ID="CASE_CLOSE-07" FOLDED="true">
          <node TEXT="环境：本机受控原生HTTP/WebSocket/WebRTC对端、隔离PostgreSQL/pgvector；Go及Web构建环境。真实账号/外网两例另列前置。" ID="N_2906" />
          <node TEXT="前置条件" ID="N_2907" FOLDED="true">
            <node TEXT="1. 仅使用合成媒体、测试凭据和隔离数据库，不修改正式服务。" ID="N_2908" />
            <node TEXT="2. 使用指定的受控协议对端与本例测试命令；不把本地结果当作真实厂商验收。" ID="N_2909" />
          </node>
          <node TEXT="操作步骤" ID="N_2910" FOLDED="true">
            <node TEXT="1. 核对 μ-law 正负采样往返误差" ID="N_2911" />
            <node TEXT="2. 注入未声明的原生函数及参数结束事件" ID="N_2912" />
          </node>
          <node TEXT="预期结果" ID="N_2913" FOLDED="true">
            <node TEXT="1. G.711误差在测试界限内" ID="N_2914" />
            <node TEXT="2. 拒绝未声明调用，不进入业务执行" ID="N_2915" />
          </node>
          <node TEXT="证据要求" ID="N_2916" FOLDED="true">
            <node TEXT="1. 测试名称、原始日志、源码哈希和结果统计。" ID="N_2917" />
            <node TEXT="2. 单独记录本机、真实厂商和外网验证，日志不包含密钥。" ID="N_2918" />
          </node>
          <node TEXT="测试数据：TEST-MAP-CLOSE-20261210；合成文字、PNG、PCM与任务事件。" ID="N_2919" />
          <node TEXT="清理：自动关闭本地对端并清理本例独立schema；不改正式配置和用途。真实环境执行后仅清理自己的样本。" ID="N_2920" />
          <node TEXT="执行记录：通过" ID="N_2921" FOLDED="true">
            <node TEXT="本例所列自动化/构建范围；不包含浏览器手工点击、真实云账号和跨公网验收。" ID="N_2922" />
            <node TEXT="实际结果：TestWebRTCCodecAndInvalidToolEvents" ID="N_2923" />
            <node TEXT="执行时间：2026-12-10T01:15:24+08:00" ID="N_2924" />
            <node TEXT="证据：docs/testing/protocol-closure-20261210.md" ID="N_2925" />
            <node TEXT="证据：docs/testing/evidence/protocol-closure-20261210.json" ID="N_2926" />
          </node>
        </node>
        <node TEXT="[P1] CLOSE-08 七种能力的持久化任务与输入保留 · 通过" ID="CASE_CLOSE-08" FOLDED="true">
          <node TEXT="环境：本机受控原生HTTP/WebSocket/WebRTC对端、隔离PostgreSQL/pgvector；Go及Web构建环境。真实账号/外网两例另列前置。" ID="N_2928" />
          <node TEXT="前置条件" ID="N_2929" FOLDED="true">
            <node TEXT="1. 仅使用合成媒体、测试凭据和隔离数据库，不修改正式服务。" ID="N_2930" />
            <node TEXT="2. 使用指定的受控协议对端与本例测试命令；不把本地结果当作真实厂商验收。" ID="N_2931" />
          </node>
          <node TEXT="操作步骤" ID="N_2932" FOLDED="true">
            <node TEXT="1. 对七种非连续能力分别提交、重复请求与恢复查询" ID="N_2933" />
            <node TEXT="2. 更换执行器后使用持久化快照取得结果" ID="N_2934" />
            <node TEXT="3. 通过图片理解业务接口提交带图片消息" ID="N_2935" />
          </node>
          <node TEXT="预期结果" ID="N_2936" FOLDED="true">
            <node TEXT="1. 不重复提交同一任务；向量/音频/图片/重排结果按能力校验" ID="N_2937" />
            <node TEXT="2. 任务完成后清除输入，图片消息经过持久化与上游仍保留图片" ID="N_2938" />
          </node>
          <node TEXT="证据要求" ID="N_2939" FOLDED="true">
            <node TEXT="1. 测试名称、原始日志、源码哈希和结果统计。" ID="N_2940" />
            <node TEXT="2. 单独记录本机、真实厂商和外网验证，日志不包含密钥。" ID="N_2941" />
          </node>
          <node TEXT="测试数据：TEST-MAP-CLOSE-20261210；合成文字、PNG、PCM与任务事件。" ID="N_2942" />
          <node TEXT="清理：自动关闭本地对端并清理本例独立schema；不改正式配置和用途。真实环境执行后仅清理自己的样本。" ID="N_2943" />
          <node TEXT="执行记录：通过" ID="N_2944" FOLDED="true">
            <node TEXT="本例所列自动化/构建范围；不包含浏览器手工点击、真实云账号和跨公网验收。" ID="N_2945" />
            <node TEXT="实际结果：TestModelJobsSevenCapabilitiesPollAndRecover / TestModelJobVisionInputPreservesImages" ID="N_2946" />
            <node TEXT="执行时间：2026-12-10T01:15:24+08:00" ID="N_2947" />
            <node TEXT="证据：docs/testing/protocol-closure-20261210.md" ID="N_2948" />
            <node TEXT="证据：docs/testing/evidence/protocol-closure-20261210.json" ID="N_2949" />
          </node>
        </node>
        <node TEXT="[P1] CLOSE-09 回调验签、早到关联、去重与终态 · 通过" ID="CASE_CLOSE-09" FOLDED="true">
          <node TEXT="环境：本机受控原生HTTP/WebSocket/WebRTC对端、隔离PostgreSQL/pgvector；Go及Web构建环境。真实账号/外网两例另列前置。" ID="N_2951" />
          <node TEXT="前置条件" ID="N_2952" FOLDED="true">
            <node TEXT="1. 仅使用合成媒体、测试凭据和隔离数据库，不修改正式服务。" ID="N_2953" />
            <node TEXT="2. 使用指定的受控协议对端与本例测试命令；不把本地结果当作真实厂商验收。" ID="N_2954" />
          </node>
          <node TEXT="操作步骤" ID="N_2955" FOLDED="true">
            <node TEXT="1. 在提交响应之前发送有效签名回调" ID="N_2956" />
            <node TEXT="2. 发送错误签名、重复正文、同事件不同正文及终态后的通知" ID="N_2957" />
            <node TEXT="3. 验证时间窗口及签名模板" ID="N_2958" />
          </node>
          <node TEXT="预期结果" ID="N_2959" FOLDED="true">
            <node TEXT="1. 先暂存再关联远端 ID；无管理员令牌仍必须验签" ID="N_2960" />
            <node TEXT="2. 相同事件幂等；冲突拒绝；终态不改写；密钥不写入快照" ID="N_2961" />
          </node>
          <node TEXT="证据要求" ID="N_2962" FOLDED="true">
            <node TEXT="1. 测试名称、原始日志、源码哈希和结果统计。" ID="N_2963" />
            <node TEXT="2. 单独记录本机、真实厂商和外网验证，日志不包含密钥。" ID="N_2964" />
          </node>
          <node TEXT="测试数据：TEST-MAP-CLOSE-20261210；合成文字、PNG、PCM与任务事件。" ID="N_2965" />
          <node TEXT="清理：自动关闭本地对端并清理本例独立schema；不改正式配置和用途。真实环境执行后仅清理自己的样本。" ID="N_2966" />
          <node TEXT="执行记录：通过" ID="N_2967" FOLDED="true">
            <node TEXT="本例所列自动化/构建范围；不包含浏览器手工点击、真实云账号和跨公网验收。" ID="N_2968" />
            <node TEXT="实际结果：TestModelCallbackEarlyDeliveryReplayAndTerminalFence / TestModelCallbackTimestampAndSchemaValidation" ID="N_2969" />
            <node TEXT="执行时间：2026-12-10T01:15:24+08:00" ID="N_2970" />
            <node TEXT="证据：docs/testing/protocol-closure-20261210.md" ID="N_2971" />
            <node TEXT="证据：docs/testing/evidence/protocol-closure-20261210.json" ID="N_2972" />
          </node>
        </node>
        <node TEXT="[P1] CLOSE-10 回调取消、超时及提交不确定性 · 通过" ID="CASE_CLOSE-10" FOLDED="true">
          <node TEXT="环境：本机受控原生HTTP/WebSocket/WebRTC对端、隔离PostgreSQL/pgvector；Go及Web构建环境。真实账号/外网两例另列前置。" ID="N_2974" />
          <node TEXT="前置条件" ID="N_2975" FOLDED="true">
            <node TEXT="1. 仅使用合成媒体、测试凭据和隔离数据库，不修改正式服务。" ID="N_2976" />
            <node TEXT="2. 使用指定的受控协议对端与本例测试命令；不把本地结果当作真实厂商验收。" ID="N_2977" />
          </node>
          <node TEXT="操作步骤" ID="N_2978" FOLDED="true">
            <node TEXT="1. 回调模式反复推进任务，核对无供应商轮询" ID="N_2979" />
            <node TEXT="2. 取消或超时后发送迟到成功回调" ID="N_2980" />
            <node TEXT="3. 注入提交错误，再次推进同一任务" ID="N_2981" />
          </node>
          <node TEXT="预期结果" ID="N_2982" FOLDED="true">
            <node TEXT="1. 回调模式只等待通知，取消和超时不可复活" ID="N_2983" />
            <node TEXT="2. 提交未确认时不盲目重提，不重复创建收费任务" ID="N_2984" />
          </node>
          <node TEXT="证据要求" ID="N_2985" FOLDED="true">
            <node TEXT="1. 测试名称、原始日志、源码哈希和结果统计。" ID="N_2986" />
            <node TEXT="2. 单独记录本机、真实厂商和外网验证，日志不包含密钥。" ID="N_2987" />
          </node>
          <node TEXT="测试数据：TEST-MAP-CLOSE-20261210；合成文字、PNG、PCM与任务事件。" ID="N_2988" />
          <node TEXT="清理：自动关闭本地对端并清理本例独立schema；不改正式配置和用途。真实环境执行后仅清理自己的样本。" ID="N_2989" />
          <node TEXT="执行记录：通过" ID="N_2990" FOLDED="true">
            <node TEXT="本例所列自动化/构建范围；不包含浏览器手工点击、真实云账号和跨公网验收。" ID="N_2991" />
            <node TEXT="实际结果：TestModelCallbackCancellationTimeoutAndNoPolling / TestModelJobSubmissionUncertaintyNeverResubmits" ID="N_2992" />
            <node TEXT="执行时间：2026-12-10T01:15:24+08:00" ID="N_2993" />
            <node TEXT="证据：docs/testing/protocol-closure-20261210.md" ID="N_2994" />
            <node TEXT="证据：docs/testing/evidence/protocol-closure-20261210.json" ID="N_2995" />
          </node>
        </node>
        <node TEXT="[P1] CLOSE-11 配置文件、可选预设与数据库往返 · 通过" ID="CASE_CLOSE-11" FOLDED="true">
          <node TEXT="环境：本机受控原生HTTP/WebSocket/WebRTC对端、隔离PostgreSQL/pgvector；Go及Web构建环境。真实账号/外网两例另列前置。" ID="N_2997" />
          <node TEXT="前置条件" ID="N_2998" FOLDED="true">
            <node TEXT="1. 仅使用合成媒体、测试凭据和隔离数据库，不修改正式服务。" ID="N_2999" />
            <node TEXT="2. 使用指定的受控协议对端与本例测试命令；不把本地结果当作真实厂商验收。" ID="N_3000" />
          </node>
          <node TEXT="操作步骤" ID="N_3001" FOLDED="true">
            <node TEXT="1. 合并 live-tools-callbacks.example.yaml，执行校验、入库和恢复" ID="N_3002" />
            <node TEXT="2. 核对19个可选服务预设与默认用途绑定" ID="N_3003" />
            <node TEXT="3. 核对原生工具开关与回调密钥引用" ID="N_3004" />
          </node>
          <node TEXT="预期结果" ID="N_3005" FOLDED="true">
            <node TEXT="1. 配置、操作版本和验签引用不丢失" ID="N_3006" />
            <node TEXT="2. 添加预设不自动激活业务用途" ID="N_3007" />
          </node>
          <node TEXT="证据要求" ID="N_3008" FOLDED="true">
            <node TEXT="1. 测试名称、原始日志、源码哈希和结果统计。" ID="N_3009" />
            <node TEXT="2. 单独记录本机、真实厂商和外网验证，日志不包含密钥。" ID="N_3010" />
          </node>
          <node TEXT="测试数据：TEST-MAP-CLOSE-20261210；合成文字、PNG、PCM与任务事件。" ID="N_3011" />
          <node TEXT="清理：自动关闭本地对端并清理本例独立schema；不改正式配置和用途。真实环境执行后仅清理自己的样本。" ID="N_3012" />
          <node TEXT="执行记录：通过" ID="N_3013" FOLDED="true">
            <node TEXT="本例所列自动化/构建范围；不包含浏览器手工点击、真实云账号和跨公网验收。" ID="N_3014" />
            <node TEXT="实际结果：TestLiveToolsCallbackExampleRoundtrip / TestServicePresetsAreOptionalValidatedAndAuthenticated" ID="N_3015" />
            <node TEXT="执行时间：2026-12-10T01:15:24+08:00" ID="N_3016" />
            <node TEXT="证据：docs/testing/protocol-closure-20261210.md" ID="N_3017" />
            <node TEXT="证据：docs/testing/evidence/protocol-closure-20261210.json" ID="N_3018" />
          </node>
        </node>
        <node TEXT="[P1] CLOSE-12 Web构建与客户端行为回归 · 通过" ID="CASE_CLOSE-12" FOLDED="true">
          <node TEXT="环境：本机受控原生HTTP/WebSocket/WebRTC对端、隔离PostgreSQL/pgvector；Go及Web构建环境。真实账号/外网两例另列前置。" ID="N_3020" />
          <node TEXT="前置条件" ID="N_3021" FOLDED="true">
            <node TEXT="1. 仅使用合成媒体、测试凭据和隔离数据库，不修改正式服务。" ID="N_3022" />
            <node TEXT="2. 使用指定的受控协议对端与本例测试命令；不把本地结果当作真实厂商验收。" ID="N_3023" />
          </node>
          <node TEXT="操作步骤" ID="N_3024" FOLDED="true">
            <node TEXT="1. 运行管理端29项及客户端63项既有行为测试和密钥分类保存回归" ID="N_3025" />
            <node TEXT="2. 构建管理端、PC Web和uni-app x移动Web" ID="N_3026" />
            <node TEXT="3. 编译静态Go产物并执行vet" ID="N_3027" />
          </node>
          <node TEXT="预期结果" ID="N_3028" FOLDED="true">
            <node TEXT="1. 类型检查、既有客户端测试和三套Web构建成功" ID="N_3029" />
            <node TEXT="2. CGO=0生产编译和vet成功；不据此宣称浏览器手工操作验收" ID="N_3030" />
          </node>
          <node TEXT="证据要求" ID="N_3031" FOLDED="true">
            <node TEXT="1. 测试名称、原始日志、源码哈希和结果统计。" ID="N_3032" />
            <node TEXT="2. 单独记录本机、真实厂商和外网验证，日志不包含密钥。" ID="N_3033" />
          </node>
          <node TEXT="测试数据：TEST-MAP-CLOSE-20261210；合成文字、PNG、PCM与任务事件。" ID="N_3034" />
          <node TEXT="清理：自动关闭本地对端并清理本例独立schema；不改正式配置和用途。真实环境执行后仅清理自己的样本。" ID="N_3035" />
          <node TEXT="执行记录：通过" ID="N_3036" FOLDED="true">
            <node TEXT="本例所列自动化/构建范围；不包含浏览器手工点击、真实云账号和跨公网验收。" ID="N_3037" />
            <node TEXT="实际结果：npm test：管理端29通过、客户端63通过；三套Web build；CGO=0生产编译及vet通过。" ID="N_3038" />
            <node TEXT="执行时间：2026-12-10T01:15:24+08:00" ID="N_3039" />
            <node TEXT="证据：docs/testing/protocol-closure-20261210.md" ID="N_3040" />
            <node TEXT="证据：docs/testing/evidence/protocol-closure-20261210.json" ID="N_3041" />
          </node>
        </node>
        <node TEXT="[P1] CLOSE-13 真实供应商账号与音频质量验收 · 待执行" ID="CASE_CLOSE-13" FOLDED="true">
          <node TEXT="环境：本机受控原生HTTP/WebSocket/WebRTC对端、隔离PostgreSQL/pgvector；Go及Web构建环境。真实账号/外网两例另列前置。" ID="N_3043" />
          <node TEXT="前置条件" ID="N_3044" FOLDED="true">
            <node TEXT="1. 仅使用合成媒体、测试凭据和隔离数据库，不修改正式服务。" ID="N_3045" />
            <node TEXT="2. 准备实际厂商授权和所需外网服务。" ID="N_3046" />
          </node>
          <node TEXT="操作步骤" ID="N_3047" FOLDED="true">
            <node TEXT="1. 按账号配置Google/OpenAI等实际模型及授权" ID="N_3048" />
            <node TEXT="2. 运行工具往返、ASR/TTS、Interactions多模态与真实回调" ID="N_3049" />
            <node TEXT="3. 记录音质、转写准确率、延迟与用量" ID="N_3050" />
          </node>
          <node TEXT="预期结果" ID="N_3051" FOLDED="true">
            <node TEXT="1. 真实厂商各项请求及实际业务链路成功" ID="N_3052" />
            <node TEXT="2. 质量与用量有实测证据，不能复用模拟通过结论" ID="N_3053" />
          </node>
          <node TEXT="证据要求" ID="N_3054" FOLDED="true">
            <node TEXT="1. 测试名称、原始日志、源码哈希和结果统计。" ID="N_3055" />
            <node TEXT="2. 单独记录本机、真实厂商和外网验证，日志不包含密钥。" ID="N_3056" />
          </node>
          <node TEXT="测试数据：TEST-MAP-CLOSE-20261210；合成文字、PNG、PCM与任务事件。" ID="N_3057" />
          <node TEXT="清理：自动关闭本地对端并清理本例独立schema；不改正式配置和用途。真实环境执行后仅清理自己的样本。" ID="N_3058" />
          <node TEXT="执行记录：待执行" ID="N_3059" FOLDED="true">
            <node TEXT="真实厂商与外网验收，本轮未执行。" ID="N_3060" />
            <node TEXT="实际结果：未执行：需要对应账号、授权模型和可达回调入口" ID="N_3061" />
            <node TEXT="执行时间：2026-12-10T01:15:24+08:00" ID="N_3062" />
            <node TEXT="证据：docs/testing/protocol-closure-20261210.md" ID="N_3063" />
            <node TEXT="证据：docs/testing/evidence/protocol-closure-20261210.json" ID="N_3064" />
          </node>
        </node>
        <node TEXT="[P1] CLOSE-14 跨网络ICE与TURN部署验收 · 待执行" ID="CASE_CLOSE-14" FOLDED="true">
          <node TEXT="环境：本机受控原生HTTP/WebSocket/WebRTC对端、隔离PostgreSQL/pgvector；Go及Web构建环境。真实账号/外网两例另列前置。" ID="N_3066" />
          <node TEXT="前置条件" ID="N_3067" FOLDED="true">
            <node TEXT="1. 仅使用合成媒体、测试凭据和隔离数据库，不修改正式服务。" ID="N_3068" />
            <node TEXT="2. 准备实际厂商授权和所需外网服务。" ID="N_3069" />
          </node>
          <node TEXT="操作步骤" ID="N_3070" FOLDED="true">
            <node TEXT="1. 准备真实运营商服务与可用TURN" ID="N_3071" />
            <node TEXT="2. 跨不同网络建立WebRTC并测试UDP阻断时中继" ID="N_3072" />
            <node TEXT="3. 记录取消、重连、持续音频与资源趋势" ID="N_3073" />
          </node>
          <node TEXT="预期结果" ID="N_3074" FOLDED="true">
            <node TEXT="1. 实际外网连接与中继可达" ID="N_3075" />
            <node TEXT="2. 持续会话符合部署要求，不以本机对端代替公网验收" ID="N_3076" />
          </node>
          <node TEXT="证据要求" ID="N_3077" FOLDED="true">
            <node TEXT="1. 测试名称、原始日志、源码哈希和结果统计。" ID="N_3078" />
            <node TEXT="2. 单独记录本机、真实厂商和外网验证，日志不包含密钥。" ID="N_3079" />
          </node>
          <node TEXT="测试数据：TEST-MAP-CLOSE-20261210；合成文字、PNG、PCM与任务事件。" ID="N_3080" />
          <node TEXT="清理：自动关闭本地对端并清理本例独立schema；不改正式配置和用途。真实环境执行后仅清理自己的样本。" ID="N_3081" />
          <node TEXT="执行记录：待执行" ID="N_3082" FOLDED="true">
            <node TEXT="真实厂商与外网验收，本轮未执行。" ID="N_3083" />
            <node TEXT="实际结果：未执行：需要真实服务、外网环境及TURN配置" ID="N_3084" />
            <node TEXT="执行时间：2026-12-10T01:15:24+08:00" ID="N_3085" />
            <node TEXT="证据：docs/testing/protocol-closure-20261210.md" ID="N_3086" />
            <node TEXT="证据：docs/testing/evidence/protocol-closure-20261210.json" ID="N_3087" />
          </node>
        </node>
      </node>
      <node TEXT="模型调用方式多选与用途兼容选择" ID="N_3088" FOLDED="true">
        <node TEXT="[P0] BIND-01 模型声明多个调用方式与默认值 · 通过" ID="CASE_BIND-01" FOLDED="true">
          <node TEXT="环境：Linux本机Go1.26、独立PostgreSQL schema、合成本地上游；管理端自动化与Codex内置浏览器（PC Web）" ID="N_3090" />
          <node TEXT="前置条件" ID="N_3091" FOLDED="true">
            <node TEXT="1. 仅使用本轮TEST-MAP合成模型、独立数据库schema和临时配置，不改正式数据。" ID="N_3092" />
            <node TEXT="2. 使用本轮管理端与后端构建，浏览器实例禁用真实上游调用。" ID="N_3093" />
          </node>
          <node TEXT="操作步骤" ID="N_3094" FOLDED="true">
            <node TEXT="1. 打开未绑定合成模型，检查完整响应选中及其他方式的可用状态。" ID="N_3095" />
            <node TEXT="2. 勾选流式响应，保存模型，刷新页面后在用途下检查两个方式均可选。" ID="N_3096" />
            <node TEXT="3. 自动化取消默认项及最后一项，验证新默认值和空集合校验。" ID="N_3097" />
          </node>
          <node TEXT="预期结果" ID="N_3098" FOLDED="true">
            <node TEXT="1. 仅管理员已勾选的协议兼容方式成为可选项，协议不支持项灰显并解释原因。" ID="N_3099" />
            <node TEXT="2. 多选保存后不意外改变原默认方式；空集合不可保存。" ID="N_3100" />
          </node>
          <node TEXT="证据要求" ID="N_3101" FOLDED="true">
            <node TEXT="1. 保留逐项自动化结果、日志及源码哈希，标明浏览器与自动化范围。" ID="N_3102" />
            <node TEXT="2. 记录禁用原因、已保存方式及去敏目录状态；不记录凭据。" ID="N_3103" />
          </node>
          <node TEXT="测试数据：单方式旧模型、完整/流式均受协议支持的文字模型；其他方式不受协议支持。" ID="N_3104" />
          <node TEXT="清理：停止本轮临时服务，核对清除两个自建schema及临时配置；移除临时Go入口。" ID="N_3105" />
          <node TEXT="执行记录：通过" ID="N_3106" FOLDED="true">
            <node TEXT="本轮调用方式多选/用途绑定专项；浏览器交互+自动化+隔离PG，按本例步骤区分证据；非真实云服务或原生App验收。" ID="N_3107" />
            <node TEXT="实际结果：浏览器增加流式响应并保存刷新，两项可选、默认完整响应保持；双向流灰显，弹窗显示协议未实现提示。取消、空集合和声明集合由管理端及Go专项覆盖。" ID="N_3108" />
            <node TEXT="执行时间：2026-12-10T14:46:37+08:00" ID="N_3109" />
            <node TEXT="证据：docs/testing/evidence/invocation-bindings-20261210.json#BIND-01" ID="N_3110" />
            <node TEXT="证据：docs/testing/invocation-bindings-20261210.md" ID="N_3111" />
          </node>
        </node>
        <node TEXT="[P0] BIND-02 用途不兼容选项置灰、悬浮与键盘提示 · 通过" ID="CASE_BIND-02" FOLDED="true">
          <node TEXT="环境：Linux本机Go1.26、独立PostgreSQL schema、合成本地上游；管理端自动化与Codex内置浏览器（PC Web）" ID="N_3113" />
          <node TEXT="前置条件" ID="N_3114" FOLDED="true">
            <node TEXT="1. 仅使用本轮TEST-MAP合成模型、独立数据库schema和临时配置，不改正式数据。" ID="N_3115" />
            <node TEXT="2. 使用本轮管理端与后端构建，浏览器实例禁用真实上游调用。" ID="N_3116" />
          </node>
          <node TEXT="操作步骤" ID="N_3117" FOLDED="true">
            <node TEXT="1. 选择通话实时转文字，展开调用方式，检查五项及可选状态。" ID="N_3118" />
            <node TEXT="2. Home聚焦完整响应，检查浮框；按回车确认选择未变，再Escape退出。" ID="N_3119" />
            <node TEXT="3. 重新展开，将鼠标从已选双向流移到完整响应，检查浮框及焦点仍在双向流。" ID="N_3120" />
          </node>
          <node TEXT="预期结果" ID="N_3121" FOLDED="true">
            <node TEXT="1. 只有双向流可选，另外四项可见但置灰。" ID="N_3122" />
            <node TEXT="2. 鼠标进入与键盘聚焦均解释实时用途需要连续输入；回车不能选中禁用项。" ID="N_3123" />
            <node TEXT="3. Escape关闭菜单并将焦点还给触发按钮。" ID="N_3124" />
          </node>
          <node TEXT="证据要求" ID="N_3125" FOLDED="true">
            <node TEXT="1. 保留逐项自动化结果、日志及源码哈希，标明浏览器与自动化范围。" ID="N_3126" />
            <node TEXT="2. 记录禁用原因、已保存方式及去敏目录状态；不记录凭据。" ID="N_3127" />
          </node>
          <node TEXT="测试数据：仅支持双向流的实时转写模型；五种调用方式。" ID="N_3128" />
          <node TEXT="清理：停止本轮临时服务，核对清除两个自建schema及临时配置；移除临时Go入口。" ID="N_3129" />
          <node TEXT="执行记录：通过" ID="N_3130" FOLDED="true">
            <node TEXT="本轮调用方式多选/用途绑定专项；浏览器交互+自动化+隔离PG，按本例步骤区分证据；非真实云服务或原生App验收。" ID="N_3131" />
            <node TEXT="实际结果：已观察五种方式、四项禁用；Home显示用途不支持完整响应及连续输入原因，Return无变化，Escape返回触发按钮；指针进入禁用项出现同文案，焦点仍在双向流。" ID="N_3132" />
            <node TEXT="执行时间：2026-12-10T14:46:37+08:00" ID="N_3133" />
            <node TEXT="证据：docs/testing/evidence/invocation-bindings-20261210.json#BIND-02" ID="N_3134" />
            <node TEXT="证据：docs/testing/invocation-bindings-20261210.md" ID="N_3135" />
          </node>
        </node>
        <node TEXT="[P0] BIND-03 用途独立调用方式的执行与持久化 · 通过" ID="CASE_BIND-03" FOLDED="true">
          <node TEXT="环境：Linux本机Go1.26、独立PostgreSQL schema、合成本地上游；管理端自动化与Codex内置浏览器（PC Web）" ID="N_3137" />
          <node TEXT="前置条件" ID="N_3138" FOLDED="true">
            <node TEXT="1. 仅使用本轮TEST-MAP合成模型、独立数据库schema和临时配置，不改正式数据。" ID="N_3139" />
            <node TEXT="2. 使用本轮管理端与后端构建，浏览器实例禁用真实上游调用。" ID="N_3140" />
          </node>
          <node TEXT="操作步骤" ID="N_3141" FOLDED="true">
            <node TEXT="1. 本地HTTP上游分别捕获聊天、记忆、工具、摘要的stream字段。" ID="N_3142" />
            <node TEXT="2. 浏览器把聊天改为另一个多方式模型的完整响应，保存并刷新。" ID="N_3143" />
            <node TEXT="3. 读取隔离目录确认聊天模型和方式持久化，记忆绑定及模型默认值未被覆盖。" ID="N_3144" />
          </node>
          <node TEXT="预期结果" ID="N_3145" FOLDED="true">
            <node TEXT="1. 请求方式对应true/false/true/false，绑定不修改模型默认值。" ID="N_3146" />
            <node TEXT="2. 浏览器回显、API目录与数据库运行设置一致，其他用途不被串改。" ID="N_3147" />
          </node>
          <node TEXT="证据要求" ID="N_3148" FOLDED="true">
            <node TEXT="1. 保留逐项自动化结果、日志及源码哈希，标明浏览器与自动化范围。" ID="N_3149" />
            <node TEXT="2. 记录禁用原因、已保存方式及去敏目录状态；不记录凭据。" ID="N_3150" />
          </node>
          <node TEXT="测试数据：同文字模型聊天server_stream、记忆request_response；另一个未绑定的可多选模型。" ID="N_3151" />
          <node TEXT="清理：停止本轮临时服务，核对清除两个自建schema及临时配置；移除临时Go入口。" ID="N_3152" />
          <node TEXT="执行记录：通过" ID="N_3153" FOLDED="true">
            <node TEXT="本轮调用方式多选/用途绑定专项；浏览器交互+自动化+隔离PG，按本例步骤区分证据；非真实云服务或原生App验收。" ID="N_3154" />
            <node TEXT="实际结果：Go本地HTTP记录四条请求，正确区分流式和完整响应；浏览器保存刷新保持spare-text+完整响应，去敏目录状态验证原记忆仍为default，模型默认值独立。" ID="N_3155" />
            <node TEXT="执行时间：2026-12-10T14:46:37+08:00" ID="N_3156" />
            <node TEXT="证据：docs/testing/evidence/invocation-bindings-20261210.json#BIND-03" ID="N_3157" />
            <node TEXT="证据：docs/testing/invocation-bindings-20261210.md" ID="N_3158" />
          </node>
        </node>
        <node TEXT="[P0] BIND-04 声明和用途的后端一致性校验 · 通过" ID="CASE_BIND-04" FOLDED="true">
          <node TEXT="环境：Linux本机Go1.26、独立PostgreSQL schema、合成本地上游；管理端自动化与Codex内置浏览器（PC Web）" ID="N_3160" />
          <node TEXT="前置条件" ID="N_3161" FOLDED="true">
            <node TEXT="1. 仅使用本轮TEST-MAP合成模型、独立数据库schema和临时配置，不改正式数据。" ID="N_3162" />
            <node TEXT="2. 使用本轮管理端与后端构建，浏览器实例禁用真实上游调用。" ID="N_3163" />
          </node>
          <node TEXT="操作步骤" ID="N_3164" FOLDED="true">
            <node TEXT="1. 逐项构造六种非法声明/绑定并执行Settings校验。" ID="N_3165" />
            <node TEXT="2. 通过目录PUT和模型诊断POST指定未声明的双向流。" ID="N_3166" />
            <node TEXT="3. 对照合法多方式绑定及数据库保存后的运行设置。" ID="N_3167" />
          </node>
          <node TEXT="预期结果" ID="N_3168" FOLDED="true">
            <node TEXT="1. 六种非法组合均拒绝，不能通过API绕过灰显限制。" ID="N_3169" />
            <node TEXT="2. 非法目录或诊断请求422；合法绑定保存且运行使用选定方式。" ID="N_3170" />
          </node>
          <node TEXT="证据要求" ID="N_3171" FOLDED="true">
            <node TEXT="1. 保留逐项自动化结果、日志及源码哈希，标明浏览器与自动化范围。" ID="N_3172" />
            <node TEXT="2. 记录禁用原因、已保存方式及去敏目录状态；不记录凭据。" ID="N_3173" />
          </node>
          <node TEXT="测试数据：空集合、重复、协议不支持、默认值未勾选、绑定未勾选、未知调用方式。" ID="N_3174" />
          <node TEXT="清理：停止本轮临时服务，核对清除两个自建schema及临时配置；移除临时Go入口。" ID="N_3175" />
          <node TEXT="执行记录：通过" ID="N_3176" FOLDED="true">
            <node TEXT="本轮调用方式多选/用途绑定专项；浏览器交互+自动化+隔离PG，按本例步骤区分证据；非真实云服务或原生App验收。" ID="N_3177" />
            <node TEXT="实际结果：Go六个负向子测试通过；目录和诊断非法方式422，合法目录保存后的实际运行方式为request_response。" ID="N_3178" />
            <node TEXT="执行时间：2026-12-10T14:46:37+08:00" ID="N_3179" />
            <node TEXT="证据：docs/testing/evidence/invocation-bindings-20261210.json#BIND-04" ID="N_3180" />
            <node TEXT="证据：docs/testing/invocation-bindings-20261210.md" ID="N_3181" />
          </node>
        </node>
        <node TEXT="[P0] BIND-05 旧配置、继承及同方式多配置歧义 · 通过" ID="CASE_BIND-05" FOLDED="true">
          <node TEXT="环境：Linux本机Go1.26、独立PostgreSQL schema、合成本地上游；管理端自动化与Codex内置浏览器（PC Web）" ID="N_3183" />
          <node TEXT="前置条件" ID="N_3184" FOLDED="true">
            <node TEXT="1. 仅使用本轮TEST-MAP合成模型、独立数据库schema和临时配置，不改正式数据。" ID="N_3185" />
            <node TEXT="2. 使用本轮管理端与后端构建，浏览器实例禁用真实上游调用。" ID="N_3186" />
          </node>
          <node TEXT="操作步骤" ID="N_3187" FOLDED="true">
            <node TEXT="1. 加载无invocations的原配置，验证仍只提供默认调用方式。" ID="N_3188" />
            <node TEXT="2. 检验工具跟随当前聊天、摘要跟随当前记忆的具体配置和方式。" ID="N_3189" />
            <node TEXT="3. 配置多个同方式候选，检查下拉标识区分及服务端歧义拒绝。" ID="N_3190" />
          </node>
          <node TEXT="预期结果" ID="N_3191" FOLDED="true">
            <node TEXT="1. 旧行为保持，不自动启用协议支持的其他方式。" ID="N_3192" />
            <node TEXT="2. 继承不读取已过期的旧模型ID；各用途实际HTTP请求正确。" ID="N_3193" />
            <node TEXT="3. 同方式候选有不同ID，无法唯一解析时要求明确选择。" ID="N_3194" />
          </node>
          <node TEXT="证据要求" ID="N_3195" FOLDED="true">
            <node TEXT="1. 保留逐项自动化结果、日志及源码哈希，标明浏览器与自动化范围。" ID="N_3196" />
            <node TEXT="2. 记录禁用原因、已保存方式及去敏目录状态；不记录凭据。" ID="N_3197" />
          </node>
          <node TEXT="测试数据：无invocations旧配置；工具/摘要空绑定；多个同能力同方式的命名配置。" ID="N_3198" />
          <node TEXT="清理：停止本轮临时服务，核对清除两个自建schema及临时配置；移除临时Go入口。" ID="N_3199" />
          <node TEXT="执行记录：通过" ID="N_3200" FOLDED="true">
            <node TEXT="本轮调用方式多选/用途绑定专项；浏览器交互+自动化+隔离PG，按本例步骤区分证据；非真实云服务或原生App验收。" ID="N_3201" />
            <node TEXT="实际结果：Go与管理端专项覆盖旧配置、继承及歧义；修复摘要读取旧MemoryProfileID的回退错误，四个用途实际请求回归通过。" ID="N_3202" />
            <node TEXT="执行时间：2026-12-10T14:46:37+08:00" ID="N_3203" />
            <node TEXT="证据：docs/testing/evidence/invocation-bindings-20261210.json#BIND-05" ID="N_3204" />
            <node TEXT="证据：docs/testing/invocation-bindings-20261210.md" ID="N_3205" />
          </node>
        </node>
        <node TEXT="[P1] BIND-06 调用方式分别诊断与构建回归 · 通过" ID="CASE_BIND-06" FOLDED="true">
          <node TEXT="环境：Linux本机Go1.26、独立PostgreSQL schema、合成本地上游；管理端自动化与Codex内置浏览器（PC Web）" ID="N_3207" />
          <node TEXT="前置条件" ID="N_3208" FOLDED="true">
            <node TEXT="1. 仅使用本轮TEST-MAP合成模型、独立数据库schema和临时配置，不改正式数据。" ID="N_3209" />
            <node TEXT="2. 使用本轮管理端与后端构建，浏览器实例禁用真实上游调用。" ID="N_3210" />
          </node>
          <node TEXT="操作步骤" ID="N_3211" FOLDED="true">
            <node TEXT="1. 浏览器保存后检查完整响应和流式响应分别生成测试入口。" ID="N_3212" />
            <node TEXT="2. API诊断明确指定request_response，确认Provider收到该方式且响应回传实际方式。" ID="N_3213" />
            <node TEXT="3. 执行Go回归及race、管理端和客户端测试、三份Web构建与后端生产编译。" ID="N_3214" />
          </node>
          <node TEXT="预期结果" ID="N_3215" FOLDED="true">
            <node TEXT="1. 已勾选方式分别可测；诊断执行指定方式，未声明方式422。" ID="N_3216" />
            <node TEXT="2. 测试与构建结果按各自范围登记，跳过不计通过。" ID="N_3217" />
          </node>
          <node TEXT="证据要求" ID="N_3218" FOLDED="true">
            <node TEXT="1. 保留逐项自动化结果、日志及源码哈希，标明浏览器与自动化范围。" ID="N_3219" />
            <node TEXT="2. 记录禁用原因、已保存方式及去敏目录状态；不记录凭据。" ID="N_3220" />
          </node>
          <node TEXT="测试数据：保存完整/流式两方式文字模型；独立PG与受控测试Provider。" ID="N_3221" />
          <node TEXT="清理：停止本轮临时服务，核对清除两个自建schema及临时配置；移除临时Go入口。" ID="N_3222" />
          <node TEXT="执行记录：通过" ID="N_3223" FOLDED="true">
            <node TEXT="本轮调用方式多选/用途绑定专项；浏览器交互+自动化+隔离PG，按本例步骤区分证据；非真实云服务或原生App验收。" ID="N_3224" />
            <node TEXT="实际结果：浏览器出现两种测试按钮；API诊断Provider与返回方式一致，非法方式422。Go233顶层通过/1跳过，race5顶层通过；管理端34、客户端63通过，三份Web及静态后端构建通过。" ID="N_3225" />
            <node TEXT="执行时间：2026-12-10T14:46:37+08:00" ID="N_3226" />
            <node TEXT="证据：docs/testing/evidence/invocation-bindings-20261210.json#BIND-06" ID="N_3227" />
            <node TEXT="证据：docs/testing/invocation-bindings-20261210.md" ID="N_3228" />
          </node>
        </node>
      </node>
      <node TEXT="用途样例验证与独立状态" ID="N_3229" FOLDED="true">
        <node TEXT="[P0] PURPOSE-01 概览直接验证与模型诊断独立 · 通过" ID="CASE_PURPOSE-01" FOLDED="true">
          <node TEXT="环境：隔离 PostgreSQL + 本地合成模型 + 实际 Go API；不调用云模型" ID="N_3231" />
          <node TEXT="前置条件" ID="N_3232" FOLDED="true">
            <node TEXT="1. 仅使用本轮独立测试schema、配置及合成资料。" ID="N_3233" />
            <node TEXT="2. 构建管理端、PC与移动Web；模型返回由本机fixture控制。" ID="N_3234" />
          </node>
          <node TEXT="操作步骤" ID="N_3235" FOLDED="true">
            <node TEXT="1. 先执行模型接口测试并读取概览状态。" ID="N_3236" />
            <node TEXT="2. 在概览选中聊天和记忆，点击验证，检查范围、时间与样例步骤。" ID="N_3237" />
          </node>
          <node TEXT="预期结果" ID="N_3238" FOLDED="true">
            <node TEXT="1. 模型测试成功不验证用途；用途验证不写model_checks。" ID="N_3239" />
            <node TEXT="2. 概览无需跳转即可验证，只有对应用途变为通过。" ID="N_3240" />
          </node>
          <node TEXT="证据要求" ID="N_3241" FOLDED="true">
            <node TEXT="1. 保存接口与持久化结果或对应自动测试记录。" ID="N_3242" />
            <node TEXT="2. 浏览器场景保存可访问性观察和关键截图，明确合成样例边界。" ID="N_3243" />
          </node>
          <node TEXT="测试数据：TEST-UI / purpose 样例、合成图片与音频；不使用真实个人资料。" ID="N_3244" />
          <node TEXT="清理：停止本轮fixture，测试自动清理其临时schema和配置；不修改正式服务。" ID="N_3245" />
          <node TEXT="执行记录：通过" ID="N_3246" FOLDED="true">
            <node TEXT="2026-12-11用途验证、多模态和移动Web专项；合成上游与隔离PG，浏览器为Codex IAB。" ID="N_3247" />
            <node TEXT="实际结果：API验证两类记录独立；浏览器聊天和记忆在原页显示用途通过、范围与时间，其他用途未继承。" ID="N_3248" />
            <node TEXT="执行时间：2026-12-11T19:09:16.799509+08:00" ID="N_3249" />
            <node TEXT="证据：docs/testing/purpose-multimodal-mobile-20261211.md" ID="N_3250" />
            <node TEXT="证据：docs/testing/evidence/purpose-multimodal-mobile-20261211.json" ID="N_3251" />
          </node>
        </node>
        <node TEXT="[P0] PURPOSE-02 用途变更、恢复旧值与无变更保存 · 通过" ID="CASE_PURPOSE-02" FOLDED="true">
          <node TEXT="环境：隔离 PostgreSQL + 本地合成模型 + 实际 Go API；不调用云模型" ID="N_3253" />
          <node TEXT="前置条件" ID="N_3254" FOLDED="true">
            <node TEXT="1. 仅使用本轮独立测试schema、配置及合成资料。" ID="N_3255" />
            <node TEXT="2. 构建管理端、PC与移动Web；模型返回由本机fixture控制。" ID="N_3256" />
          </node>
          <node TEXT="操作步骤" ID="N_3257" FOLDED="true">
            <node TEXT="1. 验证聊天和记忆后保存相同目录，再把聊天流式改为完整响应。" ID="N_3258" />
            <node TEXT="2. 将聊天改回原绑定，再验用途；检查未变更的记忆用途。" ID="N_3259" />
          </node>
          <node TEXT="预期结果" ID="N_3260" FOLDED="true">
            <node TEXT="1. 相同配置保存保留结果；实际变更要求重验。" ID="N_3261" />
            <node TEXT="2. A→B→A不复活旧成功，其他独立用途结果保留。" ID="N_3262" />
          </node>
          <node TEXT="证据要求" ID="N_3263" FOLDED="true">
            <node TEXT="1. 保存接口与持久化结果或对应自动测试记录。" ID="N_3264" />
            <node TEXT="2. 浏览器场景保存可访问性观察和关键截图，明确合成样例边界。" ID="N_3265" />
          </node>
          <node TEXT="测试数据：TEST-UI / purpose 样例、合成图片与音频；不使用真实个人资料。" ID="N_3266" />
          <node TEXT="清理：停止本轮fixture，测试自动清理其临时schema和配置；不修改正式服务。" ID="N_3267" />
          <node TEXT="执行记录：通过" ID="N_3268" FOLDED="true">
            <node TEXT="2026-12-11用途验证、多模态和移动Web专项；合成上游与隔离PG，浏览器为Codex IAB。" ID="N_3269" />
            <node TEXT="实际结果：集成测试涵盖无变更、方式变更、恢复及独立用途；浏览器保存方式后返回概览看到待验证。" ID="N_3270" />
            <node TEXT="执行时间：2026-12-11T19:09:16.799509+08:00" ID="N_3271" />
            <node TEXT="证据：docs/testing/purpose-multimodal-mobile-20261211.md" ID="N_3272" />
            <node TEXT="证据：docs/testing/evidence/purpose-multimodal-mobile-20261211.json" ID="N_3273" />
          </node>
        </node>
        <node TEXT="[P0] PURPOSE-03 进行中变更、并发与旧指纹保护 · 通过" ID="CASE_PURPOSE-03" FOLDED="true">
          <node TEXT="环境：隔离 PostgreSQL + 本地合成模型 + 实际 Go API；不调用云模型" ID="N_3275" />
          <node TEXT="前置条件" ID="N_3276" FOLDED="true">
            <node TEXT="1. 仅使用本轮独立测试schema、配置及合成资料。" ID="N_3277" />
            <node TEXT="2. 构建管理端、PC与移动Web；模型返回由本机fixture控制。" ID="N_3278" />
          </node>
          <node TEXT="操作步骤" ID="N_3279" FOLDED="true">
            <node TEXT="1. 挂起一次用途验证，再提交相同用途的第二次验证。" ID="N_3280" />
            <node TEXT="2. 验证期间保存新绑定，再结束旧任务；携带旧指纹重试。" ID="N_3281" />
          </node>
          <node TEXT="预期结果" ID="N_3282" FOLDED="true">
            <node TEXT="1. 同用途并发请求409，不重复执行。" ID="N_3283" />
            <node TEXT="2. 旧任务标记stale且不写成功记录，旧指纹409，新配置仍待验证。" ID="N_3284" />
          </node>
          <node TEXT="证据要求" ID="N_3285" FOLDED="true">
            <node TEXT="1. 保存接口与持久化结果或对应自动测试记录。" ID="N_3286" />
            <node TEXT="2. 浏览器场景保存可访问性观察和关键截图，明确合成样例边界。" ID="N_3287" />
          </node>
          <node TEXT="测试数据：TEST-UI / purpose 样例、合成图片与音频；不使用真实个人资料。" ID="N_3288" />
          <node TEXT="清理：停止本轮fixture，测试自动清理其临时schema和配置；不修改正式服务。" ID="N_3289" />
          <node TEXT="执行记录：通过" ID="N_3290" FOLDED="true">
            <node TEXT="2026-12-11用途验证、多模态和移动Web专项；合成上游与隔离PG，浏览器为Codex IAB。" ID="N_3291" />
            <node TEXT="实际结果：阻塞式模拟提供商完成并发与配置竞争检查，无旧结果落盘；race通过。" ID="N_3292" />
            <node TEXT="执行时间：2026-12-11T19:09:16.799509+08:00" ID="N_3293" />
            <node TEXT="证据：docs/testing/purpose-multimodal-mobile-20261211.md" ID="N_3294" />
            <node TEXT="证据：docs/testing/evidence/purpose-multimodal-mobile-20261211.json" ID="N_3295" />
          </node>
        </node>
        <node TEXT="[P0] PURPOSE-04 全部用途样例及两种电话链路 · 通过" ID="CASE_PURPOSE-04" FOLDED="true">
          <node TEXT="环境：隔离 PostgreSQL + 本地合成模型 + 实际 Go API；不调用云模型" ID="N_3297" />
          <node TEXT="前置条件" ID="N_3298" FOLDED="true">
            <node TEXT="1. 仅使用本轮独立测试schema、配置及合成资料。" ID="N_3299" />
            <node TEXT="2. 构建管理端、PC与移动Web；模型返回由本机fixture控制。" ID="N_3300" />
          </node>
          <node TEXT="操作步骤" ID="N_3301" FOLDED="true">
            <node TEXT="1. 执行12种用途和聚合电话用途；检查实际绑定方式与样例。" ID="N_3302" />
            <node TEXT="2. 切换电话vad_http/streaming分别执行，并核对个人业务表无新增。" ID="N_3303" />
          </node>
          <node TEXT="预期结果" ID="N_3304" FOLDED="true">
            <node TEXT="1. 记忆/摘要使用真实提示与解析，工具仅执行只读时钟，向量/重排检查相关顺序。" ID="N_3305" />
            <node TEXT="2. 两种服务端ASR→聊天→TTS均得到结果；不写真实聊天、记忆、提醒、执行记录和媒体。" ID="N_3306" />
          </node>
          <node TEXT="证据要求" ID="N_3307" FOLDED="true">
            <node TEXT="1. 保存接口与持久化结果或对应自动测试记录。" ID="N_3308" />
            <node TEXT="2. 浏览器场景保存可访问性观察和关键截图，明确合成样例边界。" ID="N_3309" />
          </node>
          <node TEXT="测试数据：TEST-UI / purpose 样例、合成图片与音频；不使用真实个人资料。" ID="N_3310" />
          <node TEXT="清理：停止本轮fixture，测试自动清理其临时schema和配置；不修改正式服务。" ID="N_3311" />
          <node TEXT="执行记录：通过" ID="N_3312" FOLDED="true">
            <node TEXT="2026-12-11用途验证、多模态和移动Web专项；合成上游与隔离PG，浏览器为Codex IAB。" ID="N_3313" />
            <node TEXT="实际结果：全部13个用途API通过，电话两模式均检验；个人数据表保持零。样例由模拟模型返回，不代表真实识别/语义质量。" ID="N_3314" />
            <node TEXT="执行时间：2026-12-11T19:09:16.799509+08:00" ID="N_3315" />
            <node TEXT="证据：docs/testing/purpose-multimodal-mobile-20261211.md" ID="N_3316" />
            <node TEXT="证据：docs/testing/evidence/purpose-multimodal-mobile-20261211.json" ID="N_3317" />
          </node>
        </node>
        <node TEXT="[P0] PURPOSE-05 识别用途要求样例且不以握手通过 · 通过" ID="CASE_PURPOSE-05" FOLDED="true">
          <node TEXT="环境：隔离 PostgreSQL + 本地合成模型 + 实际 Go API；不调用云模型" ID="N_3319" />
          <node TEXT="前置条件" ID="N_3320" FOLDED="true">
            <node TEXT="1. 仅使用本轮独立测试schema、配置及合成资料。" ID="N_3321" />
            <node TEXT="2. 构建管理端、PC与移动Web；模型返回由本机fixture控制。" ID="N_3322" />
          </node>
          <node TEXT="操作步骤" ID="N_3323" FOLDED="true">
            <node TEXT="1. 概览选中录音识别但不选择样例；直接请求无样例及无效WAV。" ID="N_3324" />
            <node TEXT="2. 模拟实时识别只有握手、不返回定稿，再模拟非空定稿与实际PCM。" ID="N_3325" />
          </node>
          <node TEXT="预期结果" ID="N_3326" FOLDED="true">
            <node TEXT="1. 未选样例按钮禁用，后端缺失/无效样例422。" ID="N_3327" />
            <node TEXT="2. 只有非空定稿和有效合成PCM才通过，握手不足以通过。" ID="N_3328" />
          </node>
          <node TEXT="证据要求" ID="N_3329" FOLDED="true">
            <node TEXT="1. 保存接口与持久化结果或对应自动测试记录。" ID="N_3330" />
            <node TEXT="2. 浏览器场景保存可访问性观察和关键截图，明确合成样例边界。" ID="N_3331" />
          </node>
          <node TEXT="测试数据：TEST-UI / purpose 样例、合成图片与音频；不使用真实个人资料。" ID="N_3332" />
          <node TEXT="清理：停止本轮fixture，测试自动清理其临时schema和配置；不修改正式服务。" ID="N_3333" />
          <node TEXT="执行记录：通过" ID="N_3334" FOLDED="true">
            <node TEXT="2026-12-11用途验证、多模态和移动Web专项；合成上游与隔离PG，浏览器为Codex IAB。" ID="N_3335" />
            <node TEXT="实际结果：浏览器无录音时验证禁用；API拒绝无样例和伪造WAV，流式测试分别拒绝握手-only、接受定稿与PCM。" ID="N_3336" />
            <node TEXT="执行时间：2026-12-11T19:09:16.799509+08:00" ID="N_3337" />
            <node TEXT="证据：docs/testing/purpose-multimodal-mobile-20261211.md" ID="N_3338" />
            <node TEXT="证据：docs/testing/evidence/purpose-multimodal-mobile-20261211.json" ID="N_3339" />
          </node>
        </node>
        <node TEXT="[P0] PURPOSE-06 失败、有效期、策略预算与权限 · 通过" ID="CASE_PURPOSE-06" FOLDED="true">
          <node TEXT="环境：隔离 PostgreSQL + 本地合成模型 + 实际 Go API；不调用云模型" ID="N_3341" />
          <node TEXT="前置条件" ID="N_3342" FOLDED="true">
            <node TEXT="1. 仅使用本轮独立测试schema、配置及合成资料。" ID="N_3343" />
            <node TEXT="2. 构建管理端、PC与移动Web；模型返回由本机fixture控制。" ID="N_3344" />
          </node>
          <node TEXT="操作步骤" ID="N_3345" FOLDED="true">
            <node TEXT="1. 返回错误业务答案，检查失败状态；把记录推进到25小时前。" ID="N_3346" />
            <node TEXT="2. 匿名验证及未知用途；变更输出预算和继承用途修订号，比较指纹。" ID="N_3347" />
          </node>
          <node TEXT="预期结果" ID="N_3348" FOLDED="true">
            <node TEXT="1. 错误样例失败、超24小时待验证；未授权401、未知用途422。" ID="N_3349" />
            <node TEXT="2. 有效输出预算及继承依赖进入用途指纹，不能复用旧成功。" ID="N_3350" />
          </node>
          <node TEXT="证据要求" ID="N_3351" FOLDED="true">
            <node TEXT="1. 保存接口与持久化结果或对应自动测试记录。" ID="N_3352" />
            <node TEXT="2. 浏览器场景保存可访问性观察和关键截图，明确合成样例边界。" ID="N_3353" />
          </node>
          <node TEXT="测试数据：TEST-UI / purpose 样例、合成图片与音频；不使用真实个人资料。" ID="N_3354" />
          <node TEXT="清理：停止本轮fixture，测试自动清理其临时schema和配置；不修改正式服务。" ID="N_3355" />
          <node TEXT="执行记录：通过" ID="N_3356" FOLDED="true">
            <node TEXT="2026-12-11用途验证、多模态和移动Web专项；合成上游与隔离PG，浏览器为Codex IAB。" ID="N_3357" />
            <node TEXT="实际结果：失败、有效期和HTTP权限均有集成证据；最终补充输出预算和摘要/工具继承指纹单测并纳入完整回归。" ID="N_3358" />
            <node TEXT="执行时间：2026-12-11T19:09:16.799509+08:00" ID="N_3359" />
            <node TEXT="证据：docs/testing/purpose-multimodal-mobile-20261211.md" ID="N_3360" />
            <node TEXT="证据：docs/testing/evidence/purpose-multimodal-mobile-20261211.json" ID="N_3361" />
          </node>
        </node>
      </node>
    </node>
    <node TEXT="短期上下文与摘要（8例）" ID="N_3362" FOLDED="true" POSITION="right">
      <node TEXT="近期原文与预算" ID="N_3363" FOLDED="true">
        <node TEXT="[P0] STM-01 最近原文窗口 · 通过" ID="CASE_STM-01" FOLDED="true">
          <node TEXT="环境：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对" ID="N_3365" />
          <node TEXT="前置条件" ID="N_3366" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_3367" />
            <node TEXT="2. 模拟模型记录完整输入；使用小上下文模型和合成多轮对话。" ID="N_3368" />
          </node>
          <node TEXT="操作步骤" ID="N_3369" FOLDED="true">
            <node TEXT="1. 发新问题并捕获模型输入" ID="N_3370" />
            <node TEXT="2. 检查保留顺序" ID="N_3371" />
          </node>
          <node TEXT="预期结果" ID="N_3372" FOLDED="true">
            <node TEXT="1. 近期原文数量与顺序符合预算" ID="N_3373" />
            <node TEXT="2. 旧内容可由摘要承接，不混入其他会话原文" ID="N_3374" />
          </node>
          <node TEXT="证据要求" ID="N_3375" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_3376" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_3377" />
          </node>
          <node TEXT="测试数据：设置最近原文上限 6 条，准备 10 条完成消息" ID="N_3378" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_3379" />
          <node TEXT="执行记录：通过" ID="N_3380" FOLDED="true">
            <node TEXT="记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。" ID="N_3381" />
            <node TEXT="实际结果：10条历史仅取最近6条且顺序正确，独立会话不混入原文。" ID="N_3382" />
            <node TEXT="执行时间：2026-12-04T03:06:46+08:00" ID="N_3383" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl" ID="N_3384" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/case-evidence.json" ID="N_3385" />
          </node>
        </node>
        <node TEXT="[P0] STM-02 上下文超限明确报错 · 通过" ID="CASE_STM-02" FOLDED="true">
          <node TEXT="环境：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对" ID="N_3387" />
          <node TEXT="前置条件" ID="N_3388" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_3389" />
            <node TEXT="2. 模拟模型记录完整输入；使用小上下文模型和合成多轮对话。" ID="N_3390" />
          </node>
          <node TEXT="操作步骤" ID="N_3391" FOLDED="true">
            <node TEXT="1. 提交超长当前消息" ID="N_3392" />
            <node TEXT="2. 随后提交短消息" ID="N_3393" />
          </node>
          <node TEXT="预期结果" ID="N_3394" FOLDED="true">
            <node TEXT="1. 明确报容量不足，不静默截断用户当前请求" ID="N_3395" />
            <node TEXT="2. 不会产生无限重试或使下一轮永久不可用" ID="N_3396" />
          </node>
          <node TEXT="证据要求" ID="N_3397" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_3398" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_3399" />
          </node>
          <node TEXT="测试数据：最新输入自身已超模型预算" ID="N_3400" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_3401" />
          <node TEXT="执行记录：通过" ID="N_3402" FOLDED="true">
            <node TEXT="记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。" ID="N_3403" />
            <node TEXT="实际结果：超预算当前输入返回422及容量提示，助手状态failed；同会话随后短请求完成，上游只收到一次有效请求。" ID="N_3404" />
            <node TEXT="执行时间：2026-12-04T03:06:46+08:00" ID="N_3405" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl" ID="N_3406" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/case-evidence.json" ID="N_3407" />
          </node>
        </node>
        <node TEXT="[P1] STM-03 失败和中断回复进入上下文的规则 · 通过" ID="CASE_STM-03" FOLDED="true">
          <node TEXT="环境：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对" ID="N_3409" />
          <node TEXT="前置条件" ID="N_3410" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_3411" />
            <node TEXT="2. 模拟模型记录完整输入；使用小上下文模型和合成多轮对话。" ID="N_3412" />
          </node>
          <node TEXT="操作步骤" ID="N_3413" FOLDED="true">
            <node TEXT="1. 构造不同状态历史" ID="N_3414" />
            <node TEXT="2. 捕获下一轮模型输入" ID="N_3415" />
          </node>
          <node TEXT="预期结果" ID="N_3416" FOLDED="true">
            <node TEXT="1. 失败/生成中回复不被当完整答案" ID="N_3417" />
            <node TEXT="2. 保留的中断片段带中断提示" ID="N_3418" />
          </node>
          <node TEXT="证据要求" ID="N_3419" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_3420" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_3421" />
          </node>
          <node TEXT="测试数据：completed/failed/interrupted/streaming 回复各一份" ID="N_3422" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_3423" />
          <node TEXT="执行记录：通过" ID="N_3424" FOLDED="true">
            <node TEXT="记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。" ID="N_3425" />
            <node TEXT="实际结果：完成回复保留，failed/streaming排除，interrupted保留并明确中断。" ID="N_3426" />
            <node TEXT="执行时间：2026-12-04T03:06:46+08:00" ID="N_3427" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl" ID="N_3428" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/case-evidence.json" ID="N_3429" />
          </node>
        </node>
        <node TEXT="[P1] STM-04 多图上下文预算 · 通过" ID="CASE_STM-04" FOLDED="true">
          <node TEXT="环境：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对" ID="N_3431" />
          <node TEXT="前置条件" ID="N_3432" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_3433" />
            <node TEXT="2. 模拟模型记录完整输入；使用小上下文模型和合成多轮对话。" ID="N_3434" />
          </node>
          <node TEXT="操作步骤" ID="N_3435" FOLDED="true">
            <node TEXT="1. 继续发问并记录模型输入" ID="N_3436" />
            <node TEXT="2. 统计保留图片和总预算" ID="N_3437" />
          </node>
          <node TEXT="预期结果" ID="N_3438" FOLDED="true">
            <node TEXT="1. 最多保留约定数量的近期图片" ID="N_3439" />
            <node TEXT="2. 图片预算被计算，必要时裁剪旧上下文而非最新输入" ID="N_3440" />
          </node>
          <node TEXT="证据要求" ID="N_3441" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_3442" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_3443" />
          </node>
          <node TEXT="测试数据：最近多轮累计超过 4 张图" ID="N_3444" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_3445" />
          <node TEXT="执行记录：通过" ID="N_3446" FOLDED="true">
            <node TEXT="记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。" ID="N_3447" />
            <node TEXT="实际结果：累计5图时，5000-token预算仅保留最新图片和最新文字；常规上限4图另有回归。" ID="N_3448" />
            <node TEXT="执行时间：2026-12-04T03:06:46+08:00" ID="N_3449" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl" ID="N_3450" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/case-evidence.json" ID="N_3451" />
          </node>
        </node>
      </node>
      <node TEXT="摘要与工作状态" ID="N_3452" FOLDED="true">
        <node TEXT="[P0] STM-05 滚动摘要保留否定与限制 · 通过" ID="CASE_STM-05" FOLDED="true">
          <node TEXT="环境：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对" ID="N_3454" />
          <node TEXT="前置条件" ID="N_3455" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_3456" />
            <node TEXT="2. 周期设为 4 轮，摘要模型输出可控；为 A/B 创建不同目标。" ID="N_3457" />
          </node>
          <node TEXT="操作步骤" ID="N_3458" FOLDED="true">
            <node TEXT="1. 完成周期并读取 memory-state" ID="N_3459" />
            <node TEXT="2. 下一周期继续补充信息" ID="N_3460" />
          </node>
          <node TEXT="预期结果" ID="N_3461" FOLDED="true">
            <node TEXT="1. 摘要保留否定、条件和决定" ID="N_3462" />
            <node TEXT="2. 覆盖位置单调前进且摘要长度不超配置" ID="N_3463" />
          </node>
          <node TEXT="证据要求" ID="N_3464" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_3465" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_3466" />
          </node>
          <node TEXT="测试数据：先说不吃辣，再说只有周末可参加" ID="N_3467" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_3468" />
          <node TEXT="执行记录：通过" ID="N_3469" FOLDED="true">
            <node TEXT="记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。" ID="N_3470" />
            <node TEXT="实际结果：真实强记忆/摘要模型连续两个3轮周期，均保留“不吃辣”和“只有周末”；through/checkpoint单调增加，摘要不超过1800字。" ID="N_3471" />
            <node TEXT="执行时间：2026-12-04T03:06:46+08:00" ID="N_3472" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl" ID="N_3473" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/case-evidence.json" ID="N_3474" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/live-current-code-tests.jsonl" ID="N_3475" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/live-current-code-results.jsonl" ID="N_3476" />
            <node TEXT="历史参考（非本例完整通过）：P0-M04" ID="N_3477" />
          </node>
        </node>
        <node TEXT="[P0] STM-06 会话工作状态不变成永久偏好 · 通过" ID="CASE_STM-06" FOLDED="true">
          <node TEXT="环境：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对" ID="N_3479" />
          <node TEXT="前置条件" ID="N_3480" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_3481" />
            <node TEXT="2. 周期设为 4 轮，摘要模型输出可控；为 A/B 创建不同目标。" ID="N_3482" />
          </node>
          <node TEXT="操作步骤" ID="N_3483" FOLDED="true">
            <node TEXT="1. 在 A 完成摘要并切 B" ID="N_3484" />
            <node TEXT="2. 检查长期记忆与 B 上下文" ID="N_3485" />
          </node>
          <node TEXT="预期结果" ID="N_3486" FOLDED="true">
            <node TEXT="1. A 的本轮限制留在 A 工作状态" ID="N_3487" />
            <node TEXT="2. B 不继承为永久偏好，除非另有长期意图" ID="N_3488" />
          </node>
          <node TEXT="证据要求" ID="N_3489" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_3490" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_3491" />
          </node>
          <node TEXT="测试数据：A 本次只用英文，B 普通中文聊天" ID="N_3492" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_3493" />
          <node TEXT="执行记录：通过" ID="N_3494" FOLDED="true">
            <node TEXT="记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。" ID="N_3495" />
            <node TEXT="实际结果：A的本轮英文限制保留在A短期摘要；长期提取排除；B上下文不继承；全是skip的3轮也能更新会话状态，真正遗忘来源继续排除。" ID="N_3496" />
            <node TEXT="执行时间：2026-12-04T03:06:46+08:00" ID="N_3497" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl" ID="N_3498" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/case-evidence.json" ID="N_3499" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/live-current-code-tests.jsonl" ID="N_3500" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/live-current-code-results.jsonl" ID="N_3501" />
          </node>
        </node>
        <node TEXT="[P0] STM-07 摘要失败整批回滚 · 通过" ID="CASE_STM-07" FOLDED="true">
          <node TEXT="环境：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对" ID="N_3503" />
          <node TEXT="前置条件" ID="N_3504" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_3505" />
            <node TEXT="2. 周期设为 4 轮，摘要模型输出可控；为 A/B 创建不同目标。" ID="N_3506" />
          </node>
          <node TEXT="操作步骤" ID="N_3507" FOLDED="true">
            <node TEXT="1. 完成周期触发任务" ID="N_3508" />
            <node TEXT="2. 检查记忆、摘要、游标后修复重试" ID="N_3509" />
          </node>
          <node TEXT="预期结果" ID="N_3510" FOLDED="true">
            <node TEXT="1. 失败时不部分提交记忆或游标" ID="N_3511" />
            <node TEXT="2. 重试成功仅提交一次" ID="N_3512" />
          </node>
          <node TEXT="证据要求" ID="N_3513" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_3514" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_3515" />
          </node>
          <node TEXT="测试数据：提取模型成功，摘要模型返回非法输出" ID="N_3516" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_3517" />
          <node TEXT="执行记录：通过" ID="N_3518" FOLDED="true">
            <node TEXT="记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。" ID="N_3519" />
            <node TEXT="实际结果：摘要非法时记忆、摘要、游标不部分提交；修复重试后一次原子提交。" ID="N_3520" />
            <node TEXT="执行时间：2026-12-04T03:06:46+08:00" ID="N_3521" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl" ID="N_3522" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/case-evidence.json" ID="N_3523" />
          </node>
        </node>
        <node TEXT="[P0] STM-08 修正/遗忘后派生摘要失效 · 通过" ID="CASE_STM-08" FOLDED="true">
          <node TEXT="环境：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对" ID="N_3525" />
          <node TEXT="前置条件" ID="N_3526" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_3527" />
            <node TEXT="2. 周期设为 4 轮，摘要模型输出可控；为 A/B 创建不同目标。" ID="N_3528" />
          </node>
          <node TEXT="操作步骤" ID="N_3529" FOLDED="true">
            <node TEXT="1. 修正或遗忘该记忆" ID="N_3530" />
            <node TEXT="2. 重开会话并等待旧任务返回" ID="N_3531" />
          </node>
          <node TEXT="预期结果" ID="N_3532" FOLDED="true">
            <node TEXT="1. 旧摘要被清理或重建为新状态" ID="N_3533" />
            <node TEXT="2. 迟到任务不能恢复旧偏好或旧覆盖状态" ID="N_3534" />
          </node>
          <node TEXT="证据要求" ID="N_3535" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_3536" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_3537" />
          </node>
          <node TEXT="测试数据：摘要中已有待修正测试偏好" ID="N_3538" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_3539" />
          <node TEXT="执行记录：通过" ID="N_3540" FOLDED="true">
            <node TEXT="记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。" ID="N_3541" />
            <node TEXT="实际结果：修正/遗忘清理派生摘要和旧向量；epoch/revision拒绝在途旧结果复活。" ID="N_3542" />
            <node TEXT="执行时间：2026-12-04T03:06:46+08:00" ID="N_3543" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl" ID="N_3544" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/case-evidence.json" ID="N_3545" />
          </node>
        </node>
      </node>
    </node>
    <node TEXT="长期记忆构建、更新与遗忘（22例）" ID="N_3546" FOLDED="true" POSITION="right">
      <node TEXT="语义即时触发" ID="N_3547" FOLDED="true">
        <node TEXT="[P0] MEM-01 无固定关键词的长期偏好 · 通过" ID="CASE_MEM-01" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_3549" />
          <node TEXT="前置条件" ID="N_3550" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_3551" />
            <node TEXT="2. 自动记忆打开，模型返回可控分类与提取结果；观察任务真实状态。" ID="N_3552" />
          </node>
          <node TEXT="操作步骤" ID="N_3553" FOLDED="true">
            <node TEXT="1. 首轮发送这句话且不满周期" ID="N_3554" />
            <node TEXT="2. 等实际任务提交后去记忆页查看" ID="N_3555" />
          </node>
          <node TEXT="预期结果" ID="N_3556" FOLDED="true">
            <node TEXT="1. 无需出现请记住也触发显式任务" ID="N_3557" />
            <node TEXT="2. 有用户来源的有效偏好保存成功" ID="N_3558" />
          </node>
          <node TEXT="证据要求" ID="N_3559" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_3560" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_3561" />
          </node>
          <node TEXT="测试数据：以后终端命令都给我 fish 的版本" ID="N_3562" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_3563" />
          <node TEXT="执行记录：通过" ID="N_3564" FOLDED="true">
            <node TEXT="记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。" ID="N_3565" />
            <node TEXT="实际结果：两端“以后终端命令都给fish版本”在不足周期时触发真实语义任务，提交具体偏好与来源；无需固定关键词。" ID="N_3566" />
            <node TEXT="执行时间：2026-12-04T03:06:46+08:00" ID="N_3567" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl" ID="N_3568" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/case-evidence.json" ID="N_3569" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/live-current-code-tests.jsonl" ID="N_3570" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/live-current-code-results.jsonl" ID="N_3571" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/browser-observations.json" ID="N_3572" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/browser-ui-db-snapshot.json" ID="N_3573" />
            <node TEXT="历史参考（非本例完整通过）：P0-M01" ID="N_3574" />
          </node>
        </node>
        <node TEXT="[P0] MEM-02 依赖上下文的指代保存 · 通过" ID="CASE_MEM-02" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_3576" />
          <node TEXT="前置条件" ID="N_3577" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_3578" />
            <node TEXT="2. 自动记忆打开，模型返回可控分类与提取结果；观察任务真实状态。" ID="N_3579" />
          </node>
          <node TEXT="操作步骤" ID="N_3580" FOLDED="true">
            <node TEXT="1. 连续发送两句" ID="N_3581" />
            <node TEXT="2. 检查提取内容和来源消息" ID="N_3582" />
          </node>
          <node TEXT="预期结果" ID="N_3583" FOLDED="true">
            <node TEXT="1. 结合最近上下文理解这个" ID="N_3584" />
            <node TEXT="2. 保存具体偏好而不是空泛指代或助手臆测" ID="N_3585" />
          </node>
          <node TEXT="证据要求" ID="N_3586" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_3587" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_3588" />
          </node>
          <node TEXT="测试数据：先描述不加糖偏好，再说这个以后都照着来" ID="N_3589" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_3590" />
          <node TEXT="执行记录：通过" ID="N_3591" FOLDED="true">
            <node TEXT="记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。" ID="N_3592" />
            <node TEXT="实际结果：两端“不加糖→这个偏好以后都照着来”保存具体偏好；真实链路SQL核对具体事实与指代确认两条用户来源。" ID="N_3593" />
            <node TEXT="执行时间：2026-12-04T03:06:46+08:00" ID="N_3594" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl" ID="N_3595" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/case-evidence.json" ID="N_3596" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/live-current-code-tests.jsonl" ID="N_3597" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/live-current-code-results.jsonl" ID="N_3598" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/browser-observations.json" ID="N_3599" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/browser-ui-db-snapshot.json" ID="N_3600" />
          </node>
        </node>
        <node TEXT="[P0] MEM-03 引用、举例不触发假记忆 · 通过" ID="CASE_MEM-03" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_3602" />
          <node TEXT="前置条件" ID="N_3603" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_3604" />
            <node TEXT="2. 自动记忆打开，模型返回可控分类与提取结果；观察任务真实状态。" ID="N_3605" />
          </node>
          <node TEXT="操作步骤" ID="N_3606" FOLDED="true">
            <node TEXT="1. 发送并等待语义阶段完成" ID="N_3607" />
            <node TEXT="2. 完成后续周期再检索" ID="N_3608" />
          </node>
          <node TEXT="预期结果" ID="N_3609" FOLDED="true">
            <node TEXT="1. 不把引用人物或例子当本人偏好" ID="N_3610" />
            <node TEXT="2. 长期记忆没有该事实" ID="N_3611" />
          </node>
          <node TEXT="证据要求" ID="N_3612" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_3613" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_3614" />
          </node>
          <node TEXT="测试数据：比如有人会说以后都喝冰水，这只是例子" ID="N_3615" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_3616" />
          <node TEXT="执行记录：通过" ID="N_3617" FOLDED="true">
            <node TEXT="记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。" ID="N_3618" />
            <node TEXT="实际结果：两端引用冰水例子后完成3轮周期，列表没有冰水偏好；真实模型当前代码链亦未生成引用事实。" ID="N_3619" />
            <node TEXT="执行时间：2026-12-04T03:06:46+08:00" ID="N_3620" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl" ID="N_3621" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/case-evidence.json" ID="N_3622" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/live-current-code-tests.jsonl" ID="N_3623" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/live-current-code-results.jsonl" ID="N_3624" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/browser-observations.json" ID="N_3625" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/browser-ui-db-snapshot.json" ID="N_3626" />
          </node>
        </node>
        <node TEXT="[P0] MEM-04 否定长期意图且仅本轮使用 · 通过" ID="CASE_MEM-04" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_3628" />
          <node TEXT="前置条件" ID="N_3629" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_3630" />
            <node TEXT="2. 自动记忆打开，模型返回可控分类与提取结果；观察任务真实状态。" ID="N_3631" />
          </node>
          <node TEXT="操作步骤" ID="N_3632" FOLDED="true">
            <node TEXT="1. 发送后在当前会话询问" ID="N_3633" />
            <node TEXT="2. 完成两个周期并在新会话检索" ID="N_3634" />
          </node>
          <node TEXT="预期结果" ID="N_3635" FOLDED="true">
            <node TEXT="1. 本轮可使用合成暗号" ID="N_3636" />
            <node TEXT="2. 当前消息和对应回复不被未来周期提取为长期记忆" ID="N_3637" />
          </node>
          <node TEXT="证据要求" ID="N_3638" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_3639" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_3640" />
          </node>
          <node TEXT="测试数据：暗号 TEST-MAP-TEMP 仅本次有效，不要当个人记忆" ID="N_3641" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_3642" />
          <node TEXT="执行记录：通过" ID="N_3643" FOLDED="true">
            <node TEXT="记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。" ID="N_3644" />
            <node TEXT="实际结果：两端本会话能回答TEST-MAP-TEMP；累计6轮、两个3轮周期后长期记忆无暗号；新会话均回答不知道。" ID="N_3645" />
            <node TEXT="执行时间：2026-12-04T03:06:46+08:00" ID="N_3646" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl" ID="N_3647" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/case-evidence.json" ID="N_3648" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/live-current-code-tests.jsonl" ID="N_3649" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/live-current-code-results.jsonl" ID="N_3650" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/browser-observations.json" ID="N_3651" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/browser-ui-db-snapshot.json" ID="N_3652" />
            <node TEXT="历史参考（非本例完整通过）：P0-M05" ID="N_3653" />
          </node>
        </node>
        <node TEXT="[P0] MEM-05 语义修正与历史版本 · 通过" ID="CASE_MEM-05" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_3655" />
          <node TEXT="前置条件" ID="N_3656" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_3657" />
            <node TEXT="2. 自动记忆打开，模型返回可控分类与提取结果；观察任务真实状态。" ID="N_3658" />
          </node>
          <node TEXT="操作步骤" ID="N_3659" FOLDED="true">
            <node TEXT="1. 先保存旧状态再发送修正" ID="N_3660" />
            <node TEXT="2. 检查 active 和 superseded 后新会话询问" ID="N_3661" />
          </node>
          <node TEXT="预期结果" ID="N_3662" FOLDED="true">
            <node TEXT="1. 当前状态为杭州，南京仅为历史" ID="N_3663" />
            <node TEXT="2. 不并列当作两个当前地址" ID="N_3664" />
          </node>
          <node TEXT="证据要求" ID="N_3665" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_3666" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_3667" />
          </node>
          <node TEXT="测试数据：以前住南京，现在搬到杭州了" ID="N_3668" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_3669" />
          <node TEXT="执行记录：通过" ID="N_3670" FOLDED="true">
            <node TEXT="记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。" ID="N_3671" />
            <node TEXT="实际结果：两端南京→杭州，列表保留南京superseded、杭州active；新会话真实模型回答杭州，否定历史的提问不再召回旧地址。" ID="N_3672" />
            <node TEXT="执行时间：2026-12-04T03:06:46+08:00" ID="N_3673" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl" ID="N_3674" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/case-evidence.json" ID="N_3675" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/live-current-code-tests.jsonl" ID="N_3676" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/live-current-code-results.jsonl" ID="N_3677" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/browser-observations.json" ID="N_3678" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/browser-ui-db-snapshot.json" ID="N_3679" />
            <node TEXT="历史参考（非本例完整通过）：P0-M03" ID="N_3680" />
          </node>
        </node>
        <node TEXT="[P0] MEM-06 语义遗忘非固定短语 · 通过" ID="CASE_MEM-06" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_3682" />
          <node TEXT="前置条件" ID="N_3683" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_3684" />
            <node TEXT="2. 自动记忆打开，模型返回可控分类与提取结果；观察任务真实状态。" ID="N_3685" />
          </node>
          <node TEXT="操作步骤" ID="N_3686" FOLDED="true">
            <node TEXT="1. 在可明确指代的上下文发送" ID="N_3687" />
            <node TEXT="2. 核对当前/历史及新会话召回" ID="N_3688" />
          </node>
          <node TEXT="预期结果" ID="N_3689" FOLDED="true">
            <node TEXT="1. 升级为真实遗忘任务" ID="N_3690" />
            <node TEXT="2. 相关内容退出召回，聊天口头承诺不能代替落库" ID="N_3691" />
          </node>
          <node TEXT="证据要求" ID="N_3692" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_3693" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_3694" />
          </node>
          <node TEXT="测试数据：那条旧资料不用再留了" ID="N_3695" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_3696" />
          <node TEXT="执行记录：通过" ID="N_3697" FOLDED="true">
            <node TEXT="记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。" ID="N_3698" />
            <node TEXT="实际结果：两端“那条住址资料不用再留了”触发实际遗忘；当前和历史住址清空；新会话回答不知道，真实链路另核对数据库无住址版本。" ID="N_3699" />
            <node TEXT="执行时间：2026-12-04T03:06:46+08:00" ID="N_3700" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl" ID="N_3701" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/case-evidence.json" ID="N_3702" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/live-current-code-tests.jsonl" ID="N_3703" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/live-current-code-results.jsonl" ID="N_3704" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/browser-observations.json" ID="N_3705" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/browser-ui-db-snapshot.json" ID="N_3706" />
            <node TEXT="历史参考（非本例完整通过）：P0-M06" ID="N_3707" />
          </node>
        </node>
        <node TEXT="[P0] MEM-07 普通分类不显示虚假保存 · 通过" ID="CASE_MEM-07" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_3709" />
          <node TEXT="前置条件" ID="N_3710" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_3711" />
            <node TEXT="2. 自动记忆打开，模型返回可控分类与提取结果；观察任务真实状态。" ID="N_3712" />
          </node>
          <node TEXT="操作步骤" ID="N_3713" FOLDED="true">
            <node TEXT="1. 发送普通提问并观察状态" ID="N_3714" />
            <node TEXT="2. 读取任务结果与记忆列表" ID="N_3715" />
          </node>
          <node TEXT="预期结果" ID="N_3716" FOLDED="true">
            <node TEXT="1. 普通 intent 判断不显示正在保存" ID="N_3717" />
            <node TEXT="2. 没有提取则不显示已记住" ID="N_3718" />
          </node>
          <node TEXT="证据要求" ID="N_3719" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_3720" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_3721" />
          </node>
          <node TEXT="测试数据：今天天气怎么样，分类为 none" ID="N_3722" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_3723" />
          <node TEXT="执行记录：通过" ID="N_3724" FOLDED="true">
            <node TEXT="记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。" ID="N_3725" />
            <node TEXT="实际结果：两端普通天气提问未显示正在保存/记忆已更新；数据库intent结果none且completed，没有对应事实写入。" ID="N_3726" />
            <node TEXT="执行时间：2026-12-04T03:06:46+08:00" ID="N_3727" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl" ID="N_3728" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/case-evidence.json" ID="N_3729" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/live-current-code-tests.jsonl" ID="N_3730" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/live-current-code-results.jsonl" ID="N_3731" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/browser-observations.json" ID="N_3732" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/browser-ui-db-snapshot.json" ID="N_3733" />
          </node>
        </node>
        <node TEXT="[P0] MEM-08 停止回复不取消已受理记忆 · 通过" ID="CASE_MEM-08" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_3735" />
          <node TEXT="前置条件" ID="N_3736" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_3737" />
            <node TEXT="2. 自动记忆打开，模型返回可控分类与提取结果；观察任务真实状态。" ID="N_3738" />
          </node>
          <node TEXT="操作步骤" ID="N_3739" FOLDED="true">
            <node TEXT="1. 提交后立即停止聊天" ID="N_3740" />
            <node TEXT="2. 等待显式任务并核对记忆" ID="N_3741" />
          </node>
          <node TEXT="预期结果" ID="N_3742" FOLDED="true">
            <node TEXT="1. 已受理的记忆任务独立完成" ID="N_3743" />
            <node TEXT="2. 聊天停止状态与记忆提交状态分别显示" ID="N_3744" />
          </node>
          <node TEXT="证据要求" ID="N_3745" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_3746" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_3747" />
          </node>
          <node TEXT="测试数据：以后统一用公制单位，聊天端持续慢流" ID="N_3748" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_3749" />
          <node TEXT="执行记录：通过" ID="N_3750" FOLDED="true">
            <node TEXT="记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。" ID="N_3751" />
            <node TEXT="实际结果：两端收到慢流片段0即停止，显示回复已停止与记忆已更新；公制偏好入库。另以真实HTTP首个delta断开验证任务独立完成。" ID="N_3752" />
            <node TEXT="执行时间：2026-12-04T03:06:46+08:00" ID="N_3753" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl" ID="N_3754" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/case-evidence.json" ID="N_3755" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/live-current-code-tests.jsonl" ID="N_3756" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/live-current-code-results.jsonl" ID="N_3757" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/browser-observations.json" ID="N_3758" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/browser-ui-db-snapshot.json" ID="N_3759" />
          </node>
        </node>
      </node>
      <node TEXT="周期、来源与事务" ID="N_3760" FOLDED="true">
        <node TEXT="[P0] MEM-09 3/4/5 轮阈值边界 · 通过" ID="CASE_MEM-09" FOLDED="true">
          <node TEXT="环境：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对" ID="N_3762" />
          <node TEXT="前置条件" ID="N_3763" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_3764" />
            <node TEXT="2. 独立数据库、确定性分类/提取模型；任务领取与提交可用屏障控制。" ID="N_3765" />
          </node>
          <node TEXT="操作步骤" ID="N_3766" FOLDED="true">
            <node TEXT="1. 每个 N 在 N-1 轮检查任务数" ID="N_3767" />
            <node TEXT="2. 完成第 N 轮后检查批次和游标" ID="N_3768" />
          </node>
          <node TEXT="预期结果" ID="N_3769" FOLDED="true">
            <node TEXT="1. N-1 不提前周期整理" ID="N_3770" />
            <node TEXT="2. 第 N 轮调度且成功后游标只推进对应范围" ID="N_3771" />
          </node>
          <node TEXT="证据要求" ID="N_3772" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_3773" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_3774" />
          </node>
          <node TEXT="测试数据：分别配置 N=3、4、5，N-1/N 个完整轮次" ID="N_3775" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_3776" />
          <node TEXT="执行记录：通过" ID="N_3777" FOLDED="true">
            <node TEXT="记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。" ID="N_3778" />
            <node TEXT="实际结果：N=3/4/5逐一验证N-1无周期任务、第N轮调度，摘要与checkpoint原子推进。" ID="N_3779" />
            <node TEXT="执行时间：2026-12-04T03:06:46+08:00" ID="N_3780" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl" ID="N_3781" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/case-evidence.json" ID="N_3782" />
          </node>
        </node>
        <node TEXT="[P0] MEM-10 失败和中断不计完整轮数 · 通过" ID="CASE_MEM-10" FOLDED="true">
          <node TEXT="环境：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对" ID="N_3784" />
          <node TEXT="前置条件" ID="N_3785" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_3786" />
            <node TEXT="2. 独立数据库、确定性分类/提取模型；任务领取与提交可用屏障控制。" ID="N_3787" />
          </node>
          <node TEXT="操作步骤" ID="N_3788" FOLDED="true">
            <node TEXT="1. 提交上述序列并观察任务" ID="N_3789" />
            <node TEXT="2. 再完成一轮" ID="N_3790" />
          </node>
          <node TEXT="预期结果" ID="N_3791" FOLDED="true">
            <node TEXT="1. 失败/中断不凑数触发周期" ID="N_3792" />
            <node TEXT="2. 补足第 3 轮完成后才整理正确批次" ID="N_3793" />
          </node>
          <node TEXT="证据要求" ID="N_3794" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_3795" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_3796" />
          </node>
          <node TEXT="测试数据：2 轮完成、1 轮失败、1 轮中断，周期 3" ID="N_3797" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_3798" />
          <node TEXT="执行记录：通过" ID="N_3799" FOLDED="true">
            <node TEXT="记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。" ID="N_3800" />
            <node TEXT="实际结果：2完成+1失败+1中断不触发3轮周期，补足第三完成轮次后才调度。" ID="N_3801" />
            <node TEXT="执行时间：2026-12-04T03:06:46+08:00" ID="N_3802" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl" ID="N_3803" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/case-evidence.json" ID="N_3804" />
          </node>
        </node>
        <node TEXT="[P0] MEM-11 显式更新不清零周期计数 · 通过" ID="CASE_MEM-11" FOLDED="true">
          <node TEXT="环境：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对" ID="N_3806" />
          <node TEXT="前置条件" ID="N_3807" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_3808" />
            <node TEXT="2. 独立数据库、确定性分类/提取模型；任务领取与提交可用屏障控制。" ID="N_3809" />
          </node>
          <node TEXT="操作步骤" ID="N_3810" FOLDED="true">
            <node TEXT="1. 完成显式任务后读计数" ID="N_3811" />
            <node TEXT="2. 完成第 4 轮" ID="N_3812" />
          </node>
          <node TEXT="预期结果" ID="N_3813" FOLDED="true">
            <node TEXT="1. 显式成功不丢前 3 轮进度" ID="N_3814" />
            <node TEXT="2. 周期覆盖之前未整理范围且不重复插入同源记忆" ID="N_3815" />
          </node>
          <node TEXT="证据要求" ID="N_3816" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_3817" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_3818" />
          </node>
          <node TEXT="测试数据：周期 4，前 3 轮中含一次显式更新" ID="N_3819" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_3820" />
          <node TEXT="执行记录：通过" ID="N_3821" FOLDED="true">
            <node TEXT="记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。" ID="N_3822" />
            <node TEXT="实际结果：显式更新独立提交，不清零已完成轮数；第4完整轮次仍按原范围整理。" ID="N_3823" />
            <node TEXT="执行时间：2026-12-04T03:06:46+08:00" ID="N_3824" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl" ID="N_3825" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/case-evidence.json" ID="N_3826" />
          </node>
        </node>
        <node TEXT="[P0] MEM-12 意图未完成时周期等待 · 通过" ID="CASE_MEM-12" FOLDED="true">
          <node TEXT="环境：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对" ID="N_3828" />
          <node TEXT="前置条件" ID="N_3829" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_3830" />
            <node TEXT="2. 独立数据库、确定性分类/提取模型；任务领取与提交可用屏障控制。" ID="N_3831" />
          </node>
          <node TEXT="操作步骤" ID="N_3832" FOLDED="true">
            <node TEXT="1. 达到周期后检查任务" ID="N_3833" />
            <node TEXT="2. 释放语义和即时提取屏障" ID="N_3834" />
          </node>
          <node TEXT="预期结果" ID="N_3835" FOLDED="true">
            <node TEXT="1. 周期不抢先把待判断消息当事实" ID="N_3836" />
            <node TEXT="2. 遗忘先处理，旧内容不在周期中复活" ID="N_3837" />
          </node>
          <node TEXT="证据要求" ID="N_3838" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_3839" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_3840" />
          </node>
          <node TEXT="测试数据：第 4 轮 intent 被阻塞，随后输出 forget" ID="N_3841" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_3842" />
          <node TEXT="执行记录：通过" ID="N_3843" FOLDED="true">
            <node TEXT="记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。" ID="N_3844" />
            <node TEXT="实际结果：已有周期任务也等待范围内意图决策，不越过pending分类提交。" ID="N_3845" />
            <node TEXT="执行时间：2026-12-04T03:06:46+08:00" ID="N_3846" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl" ID="N_3847" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/case-evidence.json" ID="N_3848" />
          </node>
        </node>
        <node TEXT="[P0] MEM-13 来源与置信度整批校验 · 通过" ID="CASE_MEM-13" FOLDED="true">
          <node TEXT="环境：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对" ID="N_3850" />
          <node TEXT="前置条件" ID="N_3851" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_3852" />
            <node TEXT="2. 独立数据库、确定性分类/提取模型；任务领取与提交可用屏障控制。" ID="N_3853" />
          </node>
          <node TEXT="操作步骤" ID="N_3854" FOLDED="true">
            <node TEXT="1. 分别返回边界提取结果" ID="N_3855" />
            <node TEXT="2. 核对记忆、证据和任务错误" ID="N_3856" />
          </node>
          <node TEXT="预期结果" ID="N_3857" FOLDED="true">
            <node TEXT="1. 伪造来源与非有限分值被拒绝，不部分写入。" ID="N_3858" />
            <node TEXT="2. 其他校验均合法时，0.74 不自动生效，0.75 和 0.76 达到阈值；每组单独核对证据与任务状态。" ID="N_3859" />
          </node>
          <node TEXT="证据要求" ID="N_3860" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_3861" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_3862" />
          </node>
          <node TEXT="测试数据：阈值 0.75；伪造来源、0.74/0.75/0.76、NaN" ID="N_3863" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_3864" />
          <node TEXT="执行记录：通过" ID="N_3865" FOLDED="true">
            <node TEXT="记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。" ID="N_3866" />
            <node TEXT="实际结果：伪造来源/非有限值整批拒绝；0.74拒绝，0.75/0.76接受；助手文本不能成为独立用户证据。" ID="N_3867" />
            <node TEXT="执行时间：2026-12-04T03:06:46+08:00" ID="N_3868" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl" ID="N_3869" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/case-evidence.json" ID="N_3870" />
          </node>
        </node>
        <node TEXT="[P0] MEM-14 同一来源重试不自我强化 · 通过" ID="CASE_MEM-14" FOLDED="true">
          <node TEXT="环境：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对" ID="N_3872" />
          <node TEXT="前置条件" ID="N_3873" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_3874" />
            <node TEXT="2. 独立数据库、确定性分类/提取模型；任务领取与提交可用屏障控制。" ID="N_3875" />
          </node>
          <node TEXT="操作步骤" ID="N_3876" FOLDED="true">
            <node TEXT="1. 让任务提交前失败后重试" ID="N_3877" />
            <node TEXT="2. 比较数量与 last_confirmed_at/稳定性" ID="N_3878" />
          </node>
          <node TEXT="预期结果" ID="N_3879" FOLDED="true">
            <node TEXT="1. 同源结果幂等，不重复创建" ID="N_3880" />
            <node TEXT="2. 置信度/稳定性不因重复处理虚增" ID="N_3881" />
          </node>
          <node TEXT="证据要求" ID="N_3882" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_3883" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_3884" />
          </node>
          <node TEXT="测试数据：同一消息重复领取/重试 3 次" ID="N_3885" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_3886" />
          <node TEXT="执行记录：通过" ID="N_3887" FOLDED="true">
            <node TEXT="记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。" ID="N_3888" />
            <node TEXT="实际结果：提交前失败两次第三次成功，再将同一来源已提交任务重投3次；记忆/证据不重复，confidence、稳定周期、last_confirmed_at不自我强化。" ID="N_3889" />
            <node TEXT="执行时间：2026-12-04T03:06:46+08:00" ID="N_3890" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl" ID="N_3891" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/case-evidence.json" ID="N_3892" />
          </node>
        </node>
        <node TEXT="[P0] MEM-15 失败重试有上限 · 通过" ID="CASE_MEM-15" FOLDED="true">
          <node TEXT="环境：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对" ID="N_3894" />
          <node TEXT="前置条件" ID="N_3895" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_3896" />
            <node TEXT="2. 独立数据库、确定性分类/提取模型；任务领取与提交可用屏障控制。" ID="N_3897" />
          </node>
          <node TEXT="操作步骤" ID="N_3898" FOLDED="true">
            <node TEXT="1. 触发整理并等待自动尝试" ID="N_3899" />
            <node TEXT="2. 修复模型后手动重试" ID="N_3900" />
          </node>
          <node TEXT="预期结果" ID="N_3901" FOLDED="true">
            <node TEXT="1. 最多按配置尝试 3 次后可见失败" ID="N_3902" />
            <node TEXT="2. 修复后可重试成功且不重复写入" ID="N_3903" />
          </node>
          <node TEXT="证据要求" ID="N_3904" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_3905" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_3906" />
          </node>
          <node TEXT="测试数据：提取模型连续返回非法 JSON" ID="N_3907" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_3908" />
          <node TEXT="执行记录：通过" ID="N_3909" FOLDED="true">
            <node TEXT="记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。" ID="N_3910" />
            <node TEXT="实际结果：坏提取有限重试后failed，不无限循环；修复后经owner重试API恢复并保存。" ID="N_3911" />
            <node TEXT="执行时间：2026-12-04T03:06:46+08:00" ID="N_3912" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl" ID="N_3913" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/case-evidence.json" ID="N_3914" />
          </node>
        </node>
        <node TEXT="[P1] MEM-16 关闭自动更新边界 · 通过" ID="CASE_MEM-16" FOLDED="true">
          <node TEXT="环境：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对" ID="N_3916" />
          <node TEXT="前置条件" ID="N_3917" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_3918" />
            <node TEXT="2. 独立数据库、确定性分类/提取模型；任务领取与提交可用屏障控制。" ID="N_3919" />
          </node>
          <node TEXT="操作步骤" ID="N_3920" FOLDED="true">
            <node TEXT="1. 关闭全局自动更新后继续聊天" ID="N_3921" />
            <node TEXT="2. 检查新任务与旧记忆召回" ID="N_3922" />
          </node>
          <node TEXT="预期结果" ID="N_3923" FOLDED="true">
            <node TEXT="1. 不创建新整理任务，未执行写入按策略跳过" ID="N_3924" />
            <node TEXT="2. 已有有效记忆仍可召回，执行中请求边界如实呈现" ID="N_3925" />
          </node>
          <node TEXT="证据要求" ID="N_3926" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_3927" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_3928" />
          </node>
          <node TEXT="测试数据：已有 active 记忆和未领取 pending 任务" ID="N_3929" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_3930" />
          <node TEXT="执行记录：通过" ID="N_3931" FOLDED="true">
            <node TEXT="记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。" ID="N_3932" />
            <node TEXT="实际结果：关闭后pending任务跳过且不调用模型；已经运行的任务按既有契约允许完成；不再创建新任务，已有记忆仍可召回；两端配置说明已明确边界。" ID="N_3933" />
            <node TEXT="执行时间：2026-12-04T03:06:46+08:00" ID="N_3934" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl" ID="N_3935" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/case-evidence.json" ID="N_3936" />
          </node>
        </node>
      </node>
      <node TEXT="并发防复活和版本时间" ID="N_3937" FOLDED="true">
        <node TEXT="[P0] MEM-17 遗忘与在途旧任务并发 · 通过" ID="CASE_MEM-17" FOLDED="true">
          <node TEXT="环境：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对" ID="N_3939" />
          <node TEXT="前置条件" ID="N_3940" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_3941" />
            <node TEXT="2. 用数据库屏障控制旧提取/向量任务；仅操作本例记忆和会话。" ID="N_3942" />
          </node>
          <node TEXT="操作步骤" ID="N_3943" FOLDED="true">
            <node TEXT="1. 屏障暂停旧提交后遗忘" ID="N_3944" />
            <node TEXT="2. 释放旧提交并重试旧任务" ID="N_3945" />
          </node>
          <node TEXT="预期结果" ID="N_3946" FOLDED="true">
            <node TEXT="1. epoch/版本检查拒绝旧写入" ID="N_3947" />
            <node TEXT="2. 正文、历史、证据、向量和摘要不复活" ID="N_3948" />
          </node>
          <node TEXT="证据要求" ID="N_3949" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_3950" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_3951" />
          </node>
          <node TEXT="测试数据：旧提取已拿到结果但尚未提交" ID="N_3952" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_3953" />
          <node TEXT="执行记录：通过" ID="N_3954" FOLDED="true">
            <node TEXT="记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。" ID="N_3955" />
            <node TEXT="实际结果：屏障暂停在途提取/摘要/向量，遗忘后释放，旧结果不能重建记忆或游标。" ID="N_3956" />
            <node TEXT="执行时间：2026-12-04T03:06:46+08:00" ID="N_3957" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl" ID="N_3958" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/case-evidence.json" ID="N_3959" />
            <node TEXT="历史参考（非本例完整通过）：P0-M07" ID="N_3960" />
          </node>
        </node>
        <node TEXT="[P0] MEM-18 旧批次不能覆盖更晚修正 · 通过" ID="CASE_MEM-18" FOLDED="true">
          <node TEXT="环境：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对" ID="N_3962" />
          <node TEXT="前置条件" ID="N_3963" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_3964" />
            <node TEXT="2. 用数据库屏障控制旧提取/向量任务；仅操作本例记忆和会话。" ID="N_3965" />
          </node>
          <node TEXT="操作步骤" ID="N_3966" FOLDED="true">
            <node TEXT="1. 阻塞旧批次后提交新修正" ID="N_3967" />
            <node TEXT="2. 再释放旧批次" ID="N_3968" />
          </node>
          <node TEXT="预期结果" ID="N_3969" FOLDED="true">
            <node TEXT="1. 当前仍为更晚的咖啡" ID="N_3970" />
            <node TEXT="2. 旧批次不回退版本和有效期" ID="N_3971" />
          </node>
          <node TEXT="证据要求" ID="N_3972" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_3973" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_3974" />
          </node>
          <node TEXT="测试数据：旧偏好茶、新偏好咖啡" ID="N_3975" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_3976" />
          <node TEXT="执行记录：通过" ID="N_3977" FOLDED="true">
            <node TEXT="记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。" ID="N_3978" />
            <node TEXT="实际结果：较旧批次不能覆盖更晚用户修正，证据去重与版本检查保持最新状态。" ID="N_3979" />
            <node TEXT="执行时间：2026-12-04T03:06:46+08:00" ID="N_3980" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl" ID="N_3981" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/case-evidence.json" ID="N_3982" />
          </node>
        </node>
        <node TEXT="[P0] MEM-19 过去、当前和未来区分 · 通过" ID="CASE_MEM-19" FOLDED="true">
          <node TEXT="环境：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对" ID="N_3984" />
          <node TEXT="前置条件" ID="N_3985" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_3986" />
            <node TEXT="2. 用数据库屏障控制旧提取/向量任务；仅操作本例记忆和会话。" ID="N_3987" />
          </node>
          <node TEXT="操作步骤" ID="N_3988" FOLDED="true">
            <node TEXT="1. 依次保存三段时间信息" ID="N_3989" />
            <node TEXT="2. 分别问现在、过去和计划" ID="N_3990" />
          </node>
          <node TEXT="预期结果" ID="N_3991" FOLDED="true">
            <node TEXT="1. 当前不被过去资料覆盖" ID="N_3992" />
            <node TEXT="2. 未来计划不提前变成已发生事实，时间字段可核对" ID="N_3993" />
          </node>
          <node TEXT="证据要求" ID="N_3994" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_3995" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_3996" />
          </node>
          <node TEXT="测试数据：2020 年住南京、现在住杭州、下月计划搬苏州；真实模型时间元数据样本细化为下个月15日，只有月份不要求编造具体日期。" ID="N_3997" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_3998" />
          <node TEXT="执行记录：通过" ID="N_3999" FOLDED="true">
            <node TEXT="记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。" ID="N_4000" />
            <node TEXT="实际结果：真实提取当前杭州、2020南京/2021离开、下月15日计划苏州；独立新会话分别回答杭州/南京/苏州；旧地址有效期、计划预计日期保留，计划不提前覆盖现状。" ID="N_4001" />
            <node TEXT="执行时间：2026-12-04T03:06:46+08:00" ID="N_4002" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl" ID="N_4003" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/case-evidence.json" ID="N_4004" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/live-current-code-tests.jsonl" ID="N_4005" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/live-current-code-results.jsonl" ID="N_4006" />
          </node>
        </node>
        <node TEXT="[P0] MEM-20 手工遗忘清理关联历史 · 通过" ID="CASE_MEM-20" FOLDED="true">
          <node TEXT="环境：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对" ID="N_4008" />
          <node TEXT="前置条件" ID="N_4009" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_4010" />
            <node TEXT="2. 用数据库屏障控制旧提取/向量任务；仅操作本例记忆和会话。" ID="N_4011" />
          </node>
          <node TEXT="操作步骤" ID="N_4012" FOLDED="true">
            <node TEXT="1. 从记忆页遗忘当前项" ID="N_4013" />
            <node TEXT="2. 查询所有版本和相关记录" ID="N_4014" />
          </node>
          <node TEXT="预期结果" ID="N_4015" FOLDED="true">
            <node TEXT="1. 同语义键当前与历史均移除" ID="N_4016" />
            <node TEXT="2. 来源禁止再提取，向量/召回记录按规则清理" ID="N_4017" />
          </node>
          <node TEXT="证据要求" ID="N_4018" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_4019" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_4020" />
          </node>
          <node TEXT="测试数据：同语义键 3 个版本及各自向量/来源" ID="N_4021" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_4022" />
          <node TEXT="执行记录：通过" ID="N_4023" FOLDED="true">
            <node TEXT="记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。" ID="N_4024" />
            <node TEXT="实际结果：同语义键3版本各有向量与召回记录；HTTP遗忘后正文、历史、向量、证据、召回记录清空，所有来源memory_allowed=0。两端UI另实际操作遗忘。" ID="N_4025" />
            <node TEXT="执行时间：2026-12-04T03:06:46+08:00" ID="N_4026" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl" ID="N_4027" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/case-evidence.json" ID="N_4028" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/browser-observations.json" ID="N_4029" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/browser-ui-db-snapshot.json" ID="N_4030" />
          </node>
        </node>
        <node TEXT="[P0] MEM-21 删除会话的级联与保留范围 · 通过" ID="CASE_MEM-21" FOLDED="true">
          <node TEXT="环境：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对" ID="N_4032" />
          <node TEXT="前置条件" ID="N_4033" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_4034" />
            <node TEXT="2. 用数据库屏障控制旧提取/向量任务；仅操作本例记忆和会话。" ID="N_4035" />
          </node>
          <node TEXT="操作步骤" ID="N_4036" FOLDED="true">
            <node TEXT="1. 删除测试会话 A" ID="N_4037" />
            <node TEXT="2. 核对原文、任务、来源记忆和 B" ID="N_4038" />
          </node>
          <node TEXT="预期结果" ID="N_4039" FOLDED="true">
            <node TEXT="1. A 的原文及关联派生记录被清理" ID="N_4040" />
            <node TEXT="2. 独立手工 B 保留，不误删其他会话" ID="N_4041" />
          </node>
          <node TEXT="证据要求" ID="N_4042" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_4043" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_4044" />
          </node>
          <node TEXT="测试数据：A 来源记忆、独立手工记忆 B" ID="N_4045" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_4046" />
          <node TEXT="执行记录：通过" ID="N_4047" FOLDED="true">
            <node TEXT="记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。" ID="N_4048" />
            <node TEXT="实际结果：删除会话清理消息、来源记忆、向量和任务；其他会话及手工记忆保留。" ID="N_4049" />
            <node TEXT="执行时间：2026-12-04T03:06:46+08:00" ID="N_4050" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl" ID="N_4051" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/case-evidence.json" ID="N_4052" />
          </node>
        </node>
        <node TEXT="[P0] MEM-22 遗忘记忆与原始聊天的边界 · 通过" ID="CASE_MEM-22" FOLDED="true">
          <node TEXT="环境：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对" ID="N_4054" />
          <node TEXT="前置条件" ID="N_4055" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_4056" />
            <node TEXT="2. 用数据库屏障控制旧提取/向量任务；仅操作本例记忆和会话。" ID="N_4057" />
          </node>
          <node TEXT="操作步骤" ID="N_4058" FOLDED="true">
            <node TEXT="1. 仅遗忘记忆后查看原会话" ID="N_4059" />
            <node TEXT="2. 再删除对应测试会话" ID="N_4060" />
          </node>
          <node TEXT="预期结果" ID="N_4061" FOLDED="true">
            <node TEXT="1. 不承诺原始聊天已删除" ID="N_4062" />
            <node TEXT="2. 原文删除需对应删除会话，删除后不能再作为上下文" ID="N_4063" />
          </node>
          <node TEXT="证据要求" ID="N_4064" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_4065" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_4066" />
          </node>
          <node TEXT="测试数据：原始对话中仍有被遗忘资料" ID="N_4067" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_4068" />
          <node TEXT="执行记录：通过" ID="N_4069" FOLDED="true">
            <node TEXT="记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。" ID="N_4070" />
            <node TEXT="实际结果：两端同一fish源对话先遗忘：原话仍在；再删除源对话：历史入口消失、空白聊天。移动Web新增删除入口并实际确认删除；SQL/HTTP补验关联记录清空。" ID="N_4071" />
            <node TEXT="执行时间：2026-12-04T03:06:46+08:00" ID="N_4072" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl" ID="N_4073" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/case-evidence.json" ID="N_4074" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/live-current-code-tests.jsonl" ID="N_4075" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/live-current-code-results.jsonl" ID="N_4076" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/browser-observations.json" ID="N_4077" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/browser-ui-db-snapshot.json" ID="N_4078" />
          </node>
        </node>
      </node>
    </node>
    <node TEXT="RAG、匹配度与时间衰减（10例）" ID="N_4079" FOLDED="true" POSITION="right">
      <node TEXT="检索与解释" ID="N_4080" FOLDED="true">
        <node TEXT="[P0] RAG-01 跨会话真实召回 · 通过" ID="CASE_RAG-01" FOLDED="true">
          <node TEXT="环境：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对" ID="N_4082" />
          <node TEXT="前置条件" ID="N_4083" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_4084" />
            <node TEXT="2. 预置相关、无关、已失效和历史记忆；embedding/rerank 使用模拟端点。" ID="N_4085" />
          </node>
          <node TEXT="操作步骤" ID="N_4086" FOLDED="true">
            <node TEXT="1. 新建 B 询问终端命令格式" ID="N_4087" />
            <node TEXT="2. 检查召回 ID 和上下文" ID="N_4088" />
          </node>
          <node TEXT="预期结果" ID="N_4089" FOLDED="true">
            <node TEXT="1. 正确召回已保存偏好" ID="N_4090" />
            <node TEXT="2. 有真实来源和召回记录，非仅凭模型猜测" ID="N_4091" />
          </node>
          <node TEXT="证据要求" ID="N_4092" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_4093" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_4094" />
          </node>
          <node TEXT="测试数据：A 保存 fish 偏好，B 未提供答案" ID="N_4095" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_4096" />
          <node TEXT="执行记录：通过" ID="N_4097" FOLDED="true">
            <node TEXT="记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。" ID="N_4098" />
            <node TEXT="实际结果：两端A保存fish，B问题不含答案，真实聊天回答fish；捕获实际注入的记忆ID/内容，数据库有召回记录；当前地址更正链另复核。" ID="N_4099" />
            <node TEXT="执行时间：2026-12-04T03:06:46+08:00" ID="N_4100" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl" ID="N_4101" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/case-evidence.json" ID="N_4102" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/live-current-code-tests.jsonl" ID="N_4103" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/live-current-code-results.jsonl" ID="N_4104" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/browser-observations.json" ID="N_4105" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/browser-ui-db-snapshot.json" ID="N_4106" />
            <node TEXT="历史参考（非本例完整通过）：P0-M02" ID="N_4107" />
          </node>
        </node>
        <node TEXT="[P1] RAG-02 关键词与向量混合 · 通过" ID="CASE_RAG-02" FOLDED="true">
          <node TEXT="环境：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对" ID="N_4109" />
          <node TEXT="前置条件" ID="N_4110" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_4111" />
            <node TEXT="2. 预置相关、无关、已失效和历史记忆；embedding/rerank 使用模拟端点。" ID="N_4112" />
          </node>
          <node TEXT="操作步骤" ID="N_4113" FOLDED="true">
            <node TEXT="1. 分别关闭/开启 embedding 查询" ID="N_4114" />
            <node TEXT="2. 核对候选来源与去重" ID="N_4115" />
          </node>
          <node TEXT="预期结果" ID="N_4116" FOLDED="true">
            <node TEXT="1. 关键词仍可用且向量补足同义候选" ID="N_4117" />
            <node TEXT="2. RRF 合并不重复，低相关内容不过门槛" ID="N_4118" />
          </node>
          <node TEXT="证据要求" ID="N_4119" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_4120" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_4121" />
          </node>
          <node TEXT="测试数据：中文同义表达、英文词、完全无关文本" ID="N_4122" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_4123" />
          <node TEXT="执行记录：通过" ID="N_4124" FOLDED="true">
            <node TEXT="记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。" ID="N_4125" />
            <node TEXT="实际结果：embedding关/开分别对照中文关键词、英文同义及完全无关问题；受控向量验证语义补充、RRF合并去重和阈值过滤。真实模型召回另见RAG-01。" ID="N_4126" />
            <node TEXT="执行时间：2026-12-04T03:06:46+08:00" ID="N_4127" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl" ID="N_4128" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/case-evidence.json" ID="N_4129" />
          </node>
        </node>
        <node TEXT="[P0] RAG-03 embedding/rerank 故障降级 · 通过" ID="CASE_RAG-03" FOLDED="true">
          <node TEXT="环境：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对" ID="N_4131" />
          <node TEXT="前置条件" ID="N_4132" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_4133" />
            <node TEXT="2. 预置相关、无关、已失效和历史记忆；embedding/rerank 使用模拟端点。" ID="N_4134" />
          </node>
          <node TEXT="操作步骤" ID="N_4135" FOLDED="true">
            <node TEXT="1. 依次注入两种服务故障并提问" ID="N_4136" />
            <node TEXT="2. 核对回复及剩余候选" ID="N_4137" />
          </node>
          <node TEXT="预期结果" ID="N_4138" FOLDED="true">
            <node TEXT="1. 在独立超时内回退已有候选" ID="N_4139" />
            <node TEXT="2. 普通聊天不被拖死，不混用非法向量" ID="N_4140" />
          </node>
          <node TEXT="证据要求" ID="N_4141" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_4142" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_4143" />
          </node>
          <node TEXT="测试数据：服务超时、429、坏维度/坏分值" ID="N_4144" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_4145" />
          <node TEXT="执行记录：通过" ID="N_4146" FOLDED="true">
            <node TEXT="记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。" ID="N_4147" />
            <node TEXT="实际结果：embedding、rerank各执行429/超时/非法输出共6组；独立4秒超时，保留合法关键词候选，普通回复完成且前台耗时&lt;5.2秒。" ID="N_4148" />
            <node TEXT="执行时间：2026-12-04T03:06:46+08:00" ID="N_4149" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl" ID="N_4150" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/case-evidence.json" ID="N_4151" />
          </node>
        </node>
        <node TEXT="[P0] RAG-04 向量模型切换隔离 · 通过" ID="CASE_RAG-04" FOLDED="true">
          <node TEXT="环境：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对" ID="N_4153" />
          <node TEXT="前置条件" ID="N_4154" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_4155" />
            <node TEXT="2. 预置相关、无关、已失效和历史记忆；embedding/rerank 使用模拟端点。" ID="N_4156" />
          </node>
          <node TEXT="操作步骤" ID="N_4157" FOLDED="true">
            <node TEXT="1. 切换用途并触发回填" ID="N_4158" />
            <node TEXT="2. 在回填前后查询" ID="N_4159" />
          </node>
          <node TEXT="预期结果" ID="N_4160" FOLDED="true">
            <node TEXT="1. 旧命名空间不参与新模型检索" ID="N_4161" />
            <node TEXT="2. 回填完成后新向量数量/版本正确" ID="N_4162" />
          </node>
          <node TEXT="证据要求" ID="N_4163" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_4164" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_4165" />
          </node>
          <node TEXT="测试数据：旧模型二维、新模型三维，嵌入版本变化" ID="N_4166" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_4167" />
          <node TEXT="执行记录：通过" ID="N_4168" FOLDED="true">
            <node TEXT="记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。" ID="N_4169" />
            <node TEXT="实际结果：旧模型/版本向量不参与新命名空间检索；回填新版本后恢复召回，维度和revision匹配。" ID="N_4170" />
            <node TEXT="执行时间：2026-12-04T03:06:46+08:00" ID="N_4171" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl" ID="N_4172" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/case-evidence.json" ID="N_4173" />
          </node>
        </node>
        <node TEXT="[P0] RAG-05 修正期间旧向量回写 · 通过" ID="CASE_RAG-05" FOLDED="true">
          <node TEXT="环境：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对" ID="N_4175" />
          <node TEXT="前置条件" ID="N_4176" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_4177" />
            <node TEXT="2. 预置相关、无关、已失效和历史记忆；embedding/rerank 使用模拟端点。" ID="N_4178" />
          </node>
          <node TEXT="操作步骤" ID="N_4179" FOLDED="true">
            <node TEXT="1. 屏障暂停旧任务" ID="N_4180" />
            <node TEXT="2. 修正正文后释放并查询" ID="N_4181" />
          </node>
          <node TEXT="预期结果" ID="N_4182" FOLDED="true">
            <node TEXT="1. 旧结果因版本不匹配丢弃" ID="N_4183" />
            <node TEXT="2. 召回只使用当前正文对应向量" ID="N_4184" />
          </node>
          <node TEXT="证据要求" ID="N_4185" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_4186" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_4187" />
          </node>
          <node TEXT="测试数据：旧向量任务在途，正文随后升级" ID="N_4188" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_4189" />
          <node TEXT="执行记录：通过" ID="N_4190" FOLDED="true">
            <node TEXT="记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。" ID="N_4191" />
            <node TEXT="实际结果：正文修正清除旧向量，旧任务因revision/epoch不符不回写；当前正文向量重新生成后检索。" ID="N_4192" />
            <node TEXT="执行时间：2026-12-04T03:06:46+08:00" ID="N_4193" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl" ID="N_4194" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/case-evidence.json" ID="N_4195" />
          </node>
        </node>
        <node TEXT="[P1] RAG-06 召回解释可核对 · 通过" ID="CASE_RAG-06" FOLDED="true">
          <node TEXT="环境：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对" ID="N_4197" />
          <node TEXT="前置条件" ID="N_4198" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_4199" />
            <node TEXT="2. 预置相关、无关、已失效和历史记忆；embedding/rerank 使用模拟端点。" ID="N_4200" />
          </node>
          <node TEXT="操作步骤" ID="N_4201" FOLDED="true">
            <node TEXT="1. 执行固定查询并查看召回详情" ID="N_4202" />
            <node TEXT="2. 重算最终分值" ID="N_4203" />
          </node>
          <node TEXT="预期结果" ID="N_4204" FOLDED="true">
            <node TEXT="1. 显示匹配度、置信度快照、时间系数和方法" ID="N_4205" />
            <node TEXT="2. 最终分值与实现公式在浮点容差内一致" ID="N_4206" />
          </node>
          <node TEXT="证据要求" ID="N_4207" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_4208" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_4209" />
          </node>
          <node TEXT="测试数据：固定 relevance/confidence/importance/time 值" ID="N_4210" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_4211" />
          <node TEXT="执行记录：通过" ID="N_4212" FOLDED="true">
            <node TEXT="记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。" ID="N_4213" />
            <node TEXT="实际结果：重算匹配度、置信度快照、衰减和最终分值，在浮点容差内一致，记录持久化。" ID="N_4214" />
            <node TEXT="执行时间：2026-12-04T03:06:46+08:00" ID="N_4215" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl" ID="N_4216" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/case-evidence.json" ID="N_4217" />
            <node TEXT="历史参考（非本例完整通过）：P0-M08" ID="N_4218" />
          </node>
        </node>
      </node>
      <node TEXT="遗忘曲线是优先级而非真伪" ID="N_4219" FOLDED="true">
        <node TEXT="[P0] RAG-07 0/90/365 天衰减 · 通过" ID="CASE_RAG-07" FOLDED="true">
          <node TEXT="环境：隔离数据库与可注入时钟的测试夹具；不修改宿主机或正式服务时间" ID="N_4221" />
          <node TEXT="前置条件" ID="N_4222" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_4223" />
            <node TEXT="2. 固定其他评分项，预置稳定周期 90 天、decay_beta=0.6；使用注入时钟。" ID="N_4224" />
          </node>
          <node TEXT="操作步骤" ID="N_4225" FOLDED="true">
            <node TEXT="1. 在三个时间点计算/召回" ID="N_4226" />
            <node TEXT="2. 比较排序项和事实字段" ID="N_4227" />
          </node>
          <node TEXT="预期结果" ID="N_4228" FOLDED="true">
            <node TEXT="1. D 单调下降且 t=0 为 1" ID="N_4229" />
            <node TEXT="2. confidence、事实正文和 active 状态不因时间变化" ID="N_4230" />
          </node>
          <node TEXT="证据要求" ID="N_4231" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_4232" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_4233" />
          </node>
          <node TEXT="测试数据：相同事实和相同查询，t=0、90、365 天" ID="N_4234" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_4235" />
          <node TEXT="执行记录：通过" ID="N_4236" FOLDED="true">
            <node TEXT="记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。" ID="N_4237" />
            <node TEXT="实际结果：0/90/365天衰减单调，t=0为1；正文、confidence与active不因时间衰减改变。" ID="N_4238" />
            <node TEXT="执行时间：2026-12-04T03:06:46+08:00" ID="N_4239" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl" ID="N_4240" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/case-evidence.json" ID="N_4241" />
          </node>
        </node>
        <node TEXT="[P0] RAG-08 召回不刷新确认时间 · 通过" ID="CASE_RAG-08" FOLDED="true">
          <node TEXT="环境：隔离数据库与可注入时钟的测试夹具；不修改宿主机或正式服务时间" ID="N_4243" />
          <node TEXT="前置条件" ID="N_4244" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_4245" />
            <node TEXT="2. 固定其他评分项，预置稳定周期 90 天、decay_beta=0.6；使用注入时钟。" ID="N_4246" />
          </node>
          <node TEXT="操作步骤" ID="N_4247" FOLDED="true">
            <node TEXT="1. 记录召回前确认时间" ID="N_4248" />
            <node TEXT="2. 完成重复查询后再读取" ID="N_4249" />
          </node>
          <node TEXT="预期结果" ID="N_4250" FOLDED="true">
            <node TEXT="1. 检索不充当新用户证据" ID="N_4251" />
            <node TEXT="2. last_confirmed_at 和稳定性不因系统反复召回被强化" ID="N_4252" />
          </node>
          <node TEXT="证据要求" ID="N_4253" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_4254" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_4255" />
          </node>
          <node TEXT="测试数据：last_confirmed_at 固定，重复查询 10 次" ID="N_4256" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_4257" />
          <node TEXT="执行记录：通过" ID="N_4258" FOLDED="true">
            <node TEXT="记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。" ID="N_4259" />
            <node TEXT="实际结果：重复召回10次不刷新用户确认时间、不提高confidence和稳定周期。" ID="N_4260" />
            <node TEXT="执行时间：2026-12-04T03:06:46+08:00" ID="N_4261" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl" ID="N_4262" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/case-evidence.json" ID="N_4263" />
          </node>
        </node>
        <node TEXT="[P1] RAG-09 核心记忆与历史查询 · 通过" ID="CASE_RAG-09" FOLDED="true">
          <node TEXT="环境：隔离数据库与可注入时钟的测试夹具；不修改宿主机或正式服务时间" ID="N_4265" />
          <node TEXT="前置条件" ID="N_4266" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_4267" />
            <node TEXT="2. 固定其他评分项，预置稳定周期 90 天、decay_beta=0.6；使用注入时钟。" ID="N_4268" />
          </node>
          <node TEXT="操作步骤" ID="N_4269" FOLDED="true">
            <node TEXT="1. 普通询问和明确历史询问各执行一次" ID="N_4270" />
            <node TEXT="2. 检查补充条数及预算" ID="N_4271" />
          </node>
          <node TEXT="预期结果" ID="N_4272" FOLDED="true">
            <node TEXT="1. 核心补充受最多 3 条及上下文限制" ID="N_4273" />
            <node TEXT="2. 明确历史问题可找到旧事件，不因日常衰减被当作不可信" ID="N_4274" />
          </node>
          <node TEXT="证据要求" ID="N_4275" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_4276" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_4277" />
          </node>
          <node TEXT="测试数据：核心记忆超过 3 条、久远历史事件" ID="N_4278" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_4279" />
          <node TEXT="执行记录：通过" ID="N_4280" FOLDED="true">
            <node TEXT="记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。" ID="N_4281" />
            <node TEXT="实际结果：5条核心最多补充3条且受总上下文预算限制；明确查询2020旧事件可召回，历史衰减为1，confidence保持。" ID="N_4282" />
            <node TEXT="执行时间：2026-12-04T03:06:46+08:00" ID="N_4283" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl" ID="N_4284" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/case-evidence.json" ID="N_4285" />
          </node>
        </node>
        <node TEXT="[P0] RAG-10 有效期和替代版本过滤 · 通过" ID="CASE_RAG-10" FOLDED="true">
          <node TEXT="环境：隔离数据库与可注入时钟的测试夹具；不修改宿主机或正式服务时间" ID="N_4287" />
          <node TEXT="前置条件" ID="N_4288" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_4289" />
            <node TEXT="2. 固定其他评分项，预置稳定周期 90 天、decay_beta=0.6；使用注入时钟。" ID="N_4290" />
          </node>
          <node TEXT="操作步骤" ID="N_4291" FOLDED="true">
            <node TEXT="1. 问当前事实再问明确过去日期" ID="N_4292" />
            <node TEXT="2. 核对实际候选集合" ID="N_4293" />
          </node>
          <node TEXT="预期结果" ID="N_4294" FOLDED="true">
            <node TEXT="1. 当前查询排除未生效/失效/被替代事实" ID="N_4295" />
            <node TEXT="2. 历史查询按设计可取旧版本但标清时间语境" ID="N_4296" />
          </node>
          <node TEXT="证据要求" ID="N_4297" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_4298" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_4299" />
          </node>
          <node TEXT="测试数据：未来生效、已失效、superseded、active 各一条" ID="N_4300" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_4301" />
          <node TEXT="执行记录：通过" ID="N_4302" FOLDED="true">
            <node TEXT="记忆/上下文/RAG专项：本机当前源码+独立PG/pgvector；受控故障/时间与5组真实配置模型链；PC及移动Web实际操作。非原生实机，未重建Docker镜像。具体证据层次见case-evidence和专项报告。" ID="N_4303" />
            <node TEXT="实际结果：当前查询排除未来生效/失效/superseded；历史查询可取旧版本并保留时间语境；否定使用历史的句子不误开历史模式。" ID="N_4304" />
            <node TEXT="执行时间：2026-12-04T03:06:46+08:00" ID="N_4305" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/go-final-race.jsonl" ID="N_4306" />
            <node TEXT="证据：docs/testing/evidence/memory-closure-20261204/case-evidence.json" ID="N_4307" />
          </node>
        </node>
      </node>
    </node>
    <node TEXT="图片双向收发与消息语音（16例）" ID="N_4308" FOLDED="true" POSITION="right">
      <node TEXT="图片输入与持久化" ID="N_4309" FOLDED="true">
        <node TEXT="[P0] MEDIA-01 图文与纯图片都可发送 · 用户豁免（验收接受）" ID="CASE_MEDIA-01" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_4311" />
          <node TEXT="前置条件" ID="N_4312" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_4313" />
            <node TEXT="2. 准备已知颜色块 PNG/JPEG 和有界测试图片；模拟看图模型验证实际字节。" ID="N_4314" />
          </node>
          <node TEXT="操作步骤" ID="N_4315" FOLDED="true">
            <node TEXT="1. 分别发送两组内容" ID="N_4316" />
            <node TEXT="2. 刷新重开历史" ID="N_4317" />
          </node>
          <node TEXT="预期结果" ID="N_4318" FOLDED="true">
            <node TEXT="1. 两种输入均有效并到达 vision 模型" ID="N_4319" />
            <node TEXT="2. 原图与消息关联恢复，不只保留占位框" ID="N_4320" />
          </node>
          <node TEXT="证据要求" ID="N_4321" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_4322" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_4323" />
          </node>
          <node TEXT="测试数据：PNG 一张，文字为空/附描述两组" ID="N_4324" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_4325" />
          <node TEXT="执行记录：用户豁免（验收接受）" ID="N_4326" FOLDED="true">
            <node TEXT="用户启动的独立Compose测试栈，实际容器服务、本机合成模型；当前仅Web，非全量192例重跑。" ID="N_4327" />
            <node TEXT="实际结果：用户明确决定文件选择器不可测试则免测并验收接受。相关接口既有验证保留；文件选择及依赖流程本轮未执行，不作为实测通过。" ID="N_4328" />
            <node TEXT="执行时间：2026-12-03T20:13:50+08:00" ID="N_4329" />
            <node TEXT="证据：docs/testing/evidence/web-continuation-20261203/acceptance-decisions.json" ID="N_4330" />
          </node>
        </node>
        <node TEXT="[P1] MEDIA-02 选择预览与移除 · 用户豁免（验收接受）" ID="CASE_MEDIA-02" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_4332" />
          <node TEXT="前置条件" ID="N_4333" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_4334" />
            <node TEXT="2. 准备已知颜色块 PNG/JPEG 和有界测试图片；模拟看图模型验证实际字节。" ID="N_4335" />
          </node>
          <node TEXT="操作步骤" ID="N_4336" FOLDED="true">
            <node TEXT="1. 选两张后移除一张" ID="N_4337" />
            <node TEXT="2. 发送并核对请求和历史" ID="N_4338" />
          </node>
          <node TEXT="预期结果" ID="N_4339" FOLDED="true">
            <node TEXT="1. 预览与实际提交一致" ID="N_4340" />
            <node TEXT="2. 被移除图片未发送、未入库" ID="N_4341" />
          </node>
          <node TEXT="证据要求" ID="N_4342" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_4343" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_4344" />
          </node>
          <node TEXT="测试数据：两张可区分的合成图片" ID="N_4345" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_4346" />
          <node TEXT="执行记录：用户豁免（验收接受）" ID="N_4347" FOLDED="true">
            <node TEXT="用户启动的独立Compose测试栈，实际容器服务、本机合成模型；当前仅Web，非全量192例重跑。" ID="N_4348" />
            <node TEXT="实际结果：用户明确决定文件选择器不可测试则免测并验收接受。相关接口既有验证保留；文件选择及依赖流程本轮未执行，不作为实测通过。" ID="N_4349" />
            <node TEXT="执行时间：2026-12-03T20:13:50+08:00" ID="N_4350" />
            <node TEXT="证据：docs/testing/evidence/web-continuation-20261203/acceptance-decisions.json" ID="N_4351" />
          </node>
        </node>
        <node TEXT="[P0] MEDIA-03 张数和文件大小边界 · 用户豁免（验收接受）" ID="CASE_MEDIA-03" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_4353" />
          <node TEXT="前置条件" ID="N_4354" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_4355" />
            <node TEXT="2. 准备已知颜色块 PNG/JPEG 和有界测试图片；模拟看图模型验证实际字节。" ID="N_4356" />
          </node>
          <node TEXT="操作步骤" ID="N_4357" FOLDED="true">
            <node TEXT="1. 依次提交边界组合" ID="N_4358" />
            <node TEXT="2. 核对拒绝响应和调用数" ID="N_4359" />
          </node>
          <node TEXT="预期结果" ID="N_4360" FOLDED="true">
            <node TEXT="1. 4 张以内且每张不超 2MiB 通过格式校验" ID="N_4361" />
            <node TEXT="2. 超限明确拒绝且不调用模型" ID="N_4362" />
          </node>
          <node TEXT="证据要求" ID="N_4363" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_4364" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_4365" />
          </node>
          <node TEXT="测试数据：1/4/5 张；单张 2MiB-1/2MiB/2MiB+1" ID="N_4366" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_4367" />
          <node TEXT="执行记录：用户豁免（验收接受）" ID="N_4368" FOLDED="true">
            <node TEXT="用户启动的独立Compose测试栈，实际容器服务、本机合成模型；当前仅Web，非全量192例重跑。" ID="N_4369" />
            <node TEXT="实际结果：用户明确决定文件选择器不可测试则免测并验收接受。相关接口既有验证保留；文件选择及依赖流程本轮未执行，不作为实测通过。" ID="N_4370" />
            <node TEXT="执行时间：2026-12-03T20:13:50+08:00" ID="N_4371" />
            <node TEXT="证据：docs/testing/evidence/web-continuation-20261203/acceptance-decisions.json" ID="N_4372" />
          </node>
        </node>
        <node TEXT="[P0] MEDIA-04 类型、尺寸和伪装校验 · 部分完成" ID="CASE_MEDIA-04" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_4374" />
          <node TEXT="前置条件" ID="N_4375" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_4376" />
            <node TEXT="2. 准备已知颜色块 PNG/JPEG 和有界测试图片；模拟看图模型验证实际字节。" ID="N_4377" />
          </node>
          <node TEXT="操作步骤" ID="N_4378" FOLDED="true">
            <node TEXT="1. 提交各图片夹具" ID="N_4379" />
            <node TEXT="2. 检查实际解码与拒绝原因" ID="N_4380" />
          </node>
          <node TEXT="预期结果" ID="N_4381" FOLDED="true">
            <node TEXT="1. 按单边/像素上限校验真实字节" ID="N_4382" />
            <node TEXT="2. 非 PNG/JPEG、伪装文件和远程 URL 不被当合法图片" ID="N_4383" />
          </node>
          <node TEXT="证据要求" ID="N_4384" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_4385" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_4386" />
          </node>
          <node TEXT="测试数据：8192/8193 边长、2400万像素边界；伪 JPEG/远程 URL" ID="N_4387" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_4388" />
          <node TEXT="执行记录：部分完成" ID="N_4389" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_4390" />
            <node TEXT="实际结果：8192/8193单边、2400万像素边界、类型伪装/远程URL拒绝均通过后端测试；未完成：两端入口逐夹具的错误显示未执行" ID="N_4391" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_4392" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/acceptance-summary.json" ID="N_4393" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/api-checks.json" ID="N_4394" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_4395" />
          </node>
        </node>
        <node TEXT="[P0] MEDIA-05 缺少 vision 绑定 · 部分完成" ID="CASE_MEDIA-05" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_4397" />
          <node TEXT="前置条件" ID="N_4398" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_4399" />
            <node TEXT="2. 准备已知颜色块 PNG/JPEG 和有界测试图片；模拟看图模型验证实际字节。" ID="N_4400" />
          </node>
          <node TEXT="操作步骤" ID="N_4401" FOLDED="true">
            <node TEXT="1. 尝试发送图片" ID="N_4402" />
            <node TEXT="2. 补齐 vision 后再发" ID="N_4403" />
          </node>
          <node TEXT="预期结果" ID="N_4404" FOLDED="true">
            <node TEXT="1. 缺少能力时清晰提示且不悄悄丢图" ID="N_4405" />
            <node TEXT="2. 配置后能发送，不把文字成功当作看图成功" ID="N_4406" />
          </node>
          <node TEXT="证据要求" ID="N_4407" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_4408" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_4409" />
          </node>
          <node TEXT="测试数据：仅配置 chat，关闭 vision" ID="N_4410" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_4411" />
          <node TEXT="执行记录：部分完成" ID="N_4412" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_4413" />
            <node TEXT="实际结果：能力绑定和vision图片路由的基础Go测试通过；未完成：两端移除vision→发送被拒→恢复后成功的完整组合未执行" ID="N_4414" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_4415" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_4416" />
          </node>
        </node>
        <node TEXT="[P0] MEDIA-06 删除对话清理原图 · 部分完成" ID="CASE_MEDIA-06" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_4418" />
          <node TEXT="前置条件" ID="N_4419" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_4420" />
            <node TEXT="2. 准备已知颜色块 PNG/JPEG 和有界测试图片；模拟看图模型验证实际字节。" ID="N_4421" />
          </node>
          <node TEXT="操作步骤" ID="N_4422" FOLDED="true">
            <node TEXT="1. 导出并核对图片存在" ID="N_4423" />
            <node TEXT="2. 删除测试会话后再查消息" ID="N_4424" />
          </node>
          <node TEXT="预期结果" ID="N_4425" FOLDED="true">
            <node TEXT="1. 导出包含该会话已保存图片" ID="N_4426" />
            <node TEXT="2. 删除后消息图片随会话清理，不影响其他会话" ID="N_4427" />
          </node>
          <node TEXT="证据要求" ID="N_4428" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_4429" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_4430" />
          </node>
          <node TEXT="测试数据：含用户图和助手图的测试会话" ID="N_4431" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_4432" />
          <node TEXT="执行记录：部分完成" ID="N_4433" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_4434" />
            <node TEXT="实际结果：消息图片后端持久化、业务导出和会话删除级联测试通过；未完成：两端下载导出和删除附图对话的完整界面流程未完成" ID="N_4435" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_4436" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_4437" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/api-checks.json" ID="N_4438" />
          </node>
        </node>
      </node>
      <node TEXT="图片输出与录音转写/朗读" ID="N_4439" FOLDED="true">
        <node TEXT="[P0] MEDIA-07 助手流式返回图片 · 通过" ID="CASE_MEDIA-07" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_4441" />
          <node TEXT="前置条件" ID="N_4442" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_4443" />
            <node TEXT="2. image/STT/TTS 绑定为可控模拟服务；使用合成音频，不申请真实麦克风。" ID="N_4444" />
          </node>
          <node TEXT="操作步骤" ID="N_4445" FOLDED="true">
            <node TEXT="1. 发起固定多模态回复" ID="N_4446" />
            <node TEXT="2. 刷新历史并比较图片字节" ID="N_4447" />
          </node>
          <node TEXT="预期结果" ID="N_4448" FOLDED="true">
            <node TEXT="1. 聊天能接收和展示助手图片" ID="N_4449" />
            <node TEXT="2. 图片落在助手消息，历史可恢复" ID="N_4450" />
          </node>
          <node TEXT="证据要求" ID="N_4451" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_4452" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_4453" />
          </node>
          <node TEXT="测试数据：SSE 先文字后 image 事件" ID="N_4454" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_4455" />
          <node TEXT="执行记录：通过" ID="N_4456" FOLDED="true">
            <node TEXT="2026-12-03补测；业务API/PG为实际partner-web-test容器，合成网桥上游；修复后PC/移动Web使用本机新构建资源，非移动实机。整例通过包含历史已验证步骤。" ID="N_4457" />
            <node TEXT="实际结果：补齐移动Web固定PNG接收，DOM解码complete=true、1×1；刷新恢复，API图片属于助手消息。PC界面与持久化、后端图片字节链由上一批承接。仅评估传输/展示/恢复，不评估画质。" ID="N_4458" />
            <node TEXT="执行时间：2026-12-03T22:47:19.943741+08:00" ID="N_4459" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_4460" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/api-checks.json" ID="N_4461" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/browser-followup-observations.json" ID="N_4462" />
            <node TEXT="证据：docs/testing/evidence/web-exceptions-20261203/browser-after-fix.json" ID="N_4463" />
            <node TEXT="证据：docs/testing/evidence/web-exceptions-20261203/persisted-browser-turns.json" ID="N_4464" />
            <node TEXT="证据：docs/testing/evidence/web-exceptions-20261203/database-status-checks.json" ID="N_4465" />
          </node>
        </node>
        <node TEXT="[P1] MEDIA-08 独立生图与附图编辑 · 用户豁免（验收接受）" ID="CASE_MEDIA-08" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_4467" />
          <node TEXT="前置条件" ID="N_4468" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_4469" />
            <node TEXT="2. image/STT/TTS 绑定为可控模拟服务；使用合成音频，不申请真实麦克风。" ID="N_4470" />
          </node>
          <node TEXT="操作步骤" ID="N_4471" FOLDED="true">
            <node TEXT="1. 分别触发生图和编辑" ID="N_4472" />
            <node TEXT="2. 核对 image 用途、协议与附件" ID="N_4473" />
          </node>
          <node TEXT="预期结果" ID="N_4474" FOLDED="true">
            <node TEXT="1. 两种操作路由到独立生图绑定" ID="N_4475" />
            <node TEXT="2. 编辑请求确实带原图，错误不会显示为成功图" ID="N_4476" />
          </node>
          <node TEXT="证据要求" ID="N_4477" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_4478" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_4479" />
          </node>
          <node TEXT="测试数据：固定提示词、已知输入图、返回不同测试图" ID="N_4480" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_4481" />
          <node TEXT="执行记录：用户豁免（验收接受）" ID="N_4482" FOLDED="true">
            <node TEXT="用户启动的独立Compose测试栈，实际容器服务、本机合成模型；当前仅Web，非全量192例重跑。" ID="N_4483" />
            <node TEXT="实际结果：用户明确决定文件选择器不可测试则免测并验收接受。相关接口既有验证保留；文件选择及依赖流程本轮未执行，不作为实测通过。" ID="N_4484" />
            <node TEXT="执行时间：2026-12-03T20:13:50+08:00" ID="N_4485" />
            <node TEXT="证据：docs/testing/evidence/web-continuation-20261203/acceptance-decisions.json" ID="N_4486" />
          </node>
        </node>
        <node TEXT="[P0] MEDIA-09 上传录音转写可编辑 · 用户豁免（验收接受）" ID="CASE_MEDIA-09" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_4488" />
          <node TEXT="前置条件" ID="N_4489" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_4490" />
            <node TEXT="2. image/STT/TTS 绑定为可控模拟服务；使用合成音频，不申请真实麦克风。" ID="N_4491" />
          </node>
          <node TEXT="操作步骤" ID="N_4492" FOLDED="true">
            <node TEXT="1. 上传录音并等待转写" ID="N_4493" />
            <node TEXT="2. 改为 测试乙 再点击发送" ID="N_4494" />
          </node>
          <node TEXT="预期结果" ID="N_4495" FOLDED="true">
            <node TEXT="1. 转写只进入输入框不自动提交" ID="N_4496" />
            <node TEXT="2. 最终入库文字为测试乙，记忆按已发送文字处理" ID="N_4497" />
          </node>
          <node TEXT="证据要求" ID="N_4498" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_4499" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_4500" />
          </node>
          <node TEXT="测试数据：合成 WAV 识别为 测试甲" ID="N_4501" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_4502" />
          <node TEXT="执行记录：用户豁免（验收接受）" ID="N_4503" FOLDED="true">
            <node TEXT="用户启动的独立Compose测试栈，实际容器服务、本机合成模型；当前仅Web，非全量192例重跑。" ID="N_4504" />
            <node TEXT="实际结果：用户明确决定文件选择器不可测试则免测并验收接受。相关接口既有验证保留；文件选择及依赖流程本轮未执行，不作为实测通过。" ID="N_4505" />
            <node TEXT="执行时间：2026-12-03T20:13:50+08:00" ID="N_4506" />
            <node TEXT="证据：docs/testing/evidence/web-continuation-20261203/acceptance-decisions.json" ID="N_4507" />
          </node>
        </node>
        <node TEXT="[P0] MEDIA-10 TTS 保留单条朗读 · 部分完成" ID="CASE_MEDIA-10" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_4509" />
          <node TEXT="前置条件" ID="N_4510" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_4511" />
            <node TEXT="2. image/STT/TTS 绑定为可控模拟服务；使用合成音频，不申请真实麦克风。" ID="N_4512" />
          </node>
          <node TEXT="操作步骤" ID="N_4513" FOLDED="true">
            <node TEXT="1. 点击朗读再停止" ID="N_4514" />
            <node TEXT="2. 再次朗读同一条" ID="N_4515" />
          </node>
          <node TEXT="预期结果" ID="N_4516" FOLDED="true">
            <node TEXT="1. 音频可播且停止释放播放状态" ID="N_4517" />
            <node TEXT="2. 不创建额外聊天轮次或长期保存原始音频" ID="N_4518" />
          </node>
          <node TEXT="证据要求" ID="N_4519" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_4520" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_4521" />
          </node>
          <node TEXT="测试数据：已完成助手文字回复" ID="N_4522" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_4523" />
          <node TEXT="执行记录：部分完成" ID="N_4524" FOLDED="true">
            <node TEXT="用户启动的独立Compose测试栈，实际容器服务、本机合成模型；当前仅Web，非全量192例重跑。" ID="N_4525" />
            <node TEXT="实际结果：移动Web真实容器TTS已就绪后，点击播放进入停止播报/正在播放状态；静音合成WAV。 未完成：两端停止/再次播放完整组合、真实音质评估仍未完成。" ID="N_4526" />
            <node TEXT="执行时间：2026-12-03T20:13:50+08:00" ID="N_4527" />
            <node TEXT="证据：docs/testing/evidence/web-continuation-20261203/browser-observations.json" ID="N_4528" />
          </node>
        </node>
        <node TEXT="[P1] MEDIA-11 音频失败与取消清理 · 部分完成" ID="CASE_MEDIA-11" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_4530" />
          <node TEXT="前置条件" ID="N_4531" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_4532" />
            <node TEXT="2. image/STT/TTS 绑定为可控模拟服务；使用合成音频，不申请真实麦克风。" ID="N_4533" />
          </node>
          <node TEXT="操作步骤" ID="N_4534" FOLDED="true">
            <node TEXT="1. 逐项提交并取消" ID="N_4535" />
            <node TEXT="2. 核对临时目录与 UI 状态" ID="N_4536" />
          </node>
          <node TEXT="预期结果" ID="N_4537" FOLDED="true">
            <node TEXT="1. 错误清晰、输入草稿保留" ID="N_4538" />
            <node TEXT="2. 临时文件清理且下一次操作可用" ID="N_4539" />
          </node>
          <node TEXT="证据要求" ID="N_4540" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_4541" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_4542" />
          </node>
          <node TEXT="测试数据：坏音频、上游 500、取消中的转写" ID="N_4543" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_4544" />
          <node TEXT="执行记录：部分完成" ID="N_4545" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_4546" />
            <node TEXT="实际结果：多媒体错误与取消的适配器测试通过，后端临时转写接口无业务音频持久化；未完成：两端逐错误输入、取消草稿保留及临时目录前后对照未完成" ID="N_4547" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_4548" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_4549" />
          </node>
        </node>
        <node TEXT="[P0] MEDIA-12 HTTP 仍可上传已有音频 · 用户豁免（验收接受）" ID="CASE_MEDIA-12" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_4551" />
          <node TEXT="前置条件" ID="N_4552" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_4553" />
            <node TEXT="2. image/STT/TTS 绑定为可控模拟服务；使用合成音频，不申请真实麦克风。" ID="N_4554" />
          </node>
          <node TEXT="操作步骤" ID="N_4555" FOLDED="true">
            <node TEXT="1. 确认录音按钮禁用" ID="N_4556" />
            <node TEXT="2. 上传本地测试 WAV 并转写" ID="N_4557" />
          </node>
          <node TEXT="预期结果" ID="N_4558" FOLDED="true">
            <node TEXT="1. 禁止收音不阻止已有文件上传" ID="N_4559" />
            <node TEXT="2. 转写仍按能力执行且不自动发送" ID="N_4560" />
          </node>
          <node TEXT="证据要求" ID="N_4561" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_4562" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_4563" />
          </node>
          <node TEXT="测试数据：PC/移动Web使用局域网HTTP（非本机回环），STT已配置" ID="N_4564" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_4565" />
          <node TEXT="执行记录：用户豁免（验收接受）" ID="N_4566" FOLDED="true">
            <node TEXT="用户启动的独立Compose测试栈，实际容器服务、本机合成模型；当前仅Web，非全量192例重跑。" ID="N_4567" />
            <node TEXT="实际结果：用户明确决定文件选择器不可测试则免测并验收接受。相关接口既有验证保留；文件选择及依赖流程本轮未执行，不作为实测通过。" ID="N_4568" />
            <node TEXT="执行时间：2026-12-03T20:13:50+08:00" ID="N_4569" />
            <node TEXT="证据：docs/testing/evidence/web-continuation-20261203/acceptance-decisions.json" ID="N_4570" />
          </node>
        </node>
      </node>
      <node TEXT="模型决定回复形式与完整媒体输出" ID="N_4571" FOLDED="true">
        <node TEXT="[P0] REPLY-01 由模型选择可用形式与无效计划回退 · 通过" ID="CASE_REPLY-01" FOLDED="true">
          <node TEXT="环境：隔离 PostgreSQL + 本地合成模型 + 实际 Go API；不调用云模型" ID="N_4573" />
          <node TEXT="前置条件" ID="N_4574" FOLDED="true">
            <node TEXT="1. 仅使用本轮独立测试schema、配置及合成资料。" ID="N_4575" />
            <node TEXT="2. 构建管理端、PC与移动Web；模型返回由本机fixture控制。" ID="N_4576" />
          </node>
          <node TEXT="操作步骤" ID="N_4577" FOLDED="true">
            <node TEXT="1. 传入带上下文的对话，分别返回图片、语音、文字组合计划。" ID="N_4578" />
            <node TEXT="2. 返回未知形式、重复形式、空图片描述、坏JSON和取消；关闭所有媒体用途。" ID="N_4579" />
          </node>
          <node TEXT="预期结果" ID="N_4580" FOLDED="true">
            <node TEXT="1. 使用语义规划提示并传递可用形式与近期上下文，不按固定词匹配。" ID="N_4581" />
            <node TEXT="2. 合法计划保留；无效/取消回退文字，无媒体可用时不额外调用规划。" ID="N_4582" />
          </node>
          <node TEXT="证据要求" ID="N_4583" FOLDED="true">
            <node TEXT="1. 保存接口与持久化结果或对应自动测试记录。" ID="N_4584" />
            <node TEXT="2. 浏览器场景保存可访问性观察和关键截图，明确合成样例边界。" ID="N_4585" />
          </node>
          <node TEXT="测试数据：TEST-UI / purpose 样例、合成图片与音频；不使用真实个人资料。" ID="N_4586" />
          <node TEXT="清理：停止本轮fixture，测试自动清理其临时schema和配置；不修改正式服务。" ID="N_4587" />
          <node TEXT="执行记录：通过" ID="N_4588" FOLDED="true">
            <node TEXT="2026-12-11用途验证、多模态和移动Web专项；合成上游与隔离PG，浏览器为Codex IAB。" ID="N_4589" />
            <node TEXT="实际结果：模拟模型验证规划契约与回退；不据此声称真实模型的意图分类质量通过。" ID="N_4590" />
            <node TEXT="执行时间：2026-12-11T19:09:16.799509+08:00" ID="N_4591" />
            <node TEXT="证据：docs/testing/purpose-multimodal-mobile-20261211.md" ID="N_4592" />
            <node TEXT="证据：docs/testing/evidence/purpose-multimodal-mobile-20261211.json" ID="N_4593" />
          </node>
        </node>
        <node TEXT="[P0] REPLY-02 普通聊天按独立用途返回图片和语音 · 通过" ID="CASE_REPLY-02" FOLDED="true">
          <node TEXT="环境：隔离 PostgreSQL + 本地合成模型 + 实际 Go API；不调用云模型" ID="N_4595" />
          <node TEXT="前置条件" ID="N_4596" FOLDED="true">
            <node TEXT="1. 仅使用本轮独立测试schema、配置及合成资料。" ID="N_4597" />
            <node TEXT="2. 构建管理端、PC与移动Web；模型返回由本机fixture控制。" ID="N_4598" />
          </node>
          <node TEXT="操作步骤" ID="N_4599" FOLDED="true">
            <node TEXT="1. 关闭对话工具，以普通chat模式提交图片加语音意图，模型返回组合计划。" ID="N_4600" />
            <node TEXT="2. 检查生成调用、SSE、历史和鉴权下载，校验完整末尾文字进入TTS。" ID="N_4601" />
            <node TEXT="3. 另分别返回仅图片和仅语音计划，检查聊天调用次数、SSE主文字和持久化转写。" ID="N_4602" />
          </node>
          <node TEXT="预期结果" ID="N_4603" FOLDED="true">
            <node TEXT="1. 无需显式图片模式或工具开关，使用独立image/tts绑定。" ID="N_4604" />
            <node TEXT="2. 图片、音频先保存后通知，刷新仍保留，未授权不能下载音频。" ID="N_4605" />
            <node TEXT="3. 仅图片无额外聊天补文；仅语音不发送主文字delta，保留转写元数据供上下文和按需查看。" ID="N_4606" />
          </node>
          <node TEXT="证据要求" ID="N_4607" FOLDED="true">
            <node TEXT="1. 保存接口与持久化结果或对应自动测试记录。" ID="N_4608" />
            <node TEXT="2. 浏览器场景保存可访问性观察和关键截图，明确合成样例边界。" ID="N_4609" />
          </node>
          <node TEXT="测试数据：TEST-UI / purpose 样例、合成图片与音频；不使用真实个人资料。" ID="N_4610" />
          <node TEXT="清理：停止本轮fixture，测试自动清理其临时schema和配置；不修改正式服务。" ID="N_4611" />
          <node TEXT="执行记录：通过" ID="N_4612" FOLDED="true">
            <node TEXT="2026-12-11用途验证、多模态和移动Web专项；合成上游与隔离PG，浏览器为Codex IAB。" ID="N_4613" />
            <node TEXT="实际结果：集成测试验证完整末句（含流过滤器尾部）进入TTS、image/audio事件及历史；未授权401。；新增image-only/audio-only集成分支验证无额外聊天、无主文字delta和转写持久化。" ID="N_4614" />
            <node TEXT="执行时间：2026-12-11T19:09:16.799509+08:00" ID="N_4615" />
            <node TEXT="证据：docs/testing/purpose-multimodal-mobile-20261211.md" ID="N_4616" />
            <node TEXT="证据：docs/testing/evidence/purpose-multimodal-mobile-20261211.json" ID="N_4617" />
          </node>
        </node>
        <node TEXT="[P0] REPLY-03 原生完整媒体回复允许没有文字 · 通过" ID="CASE_REPLY-03" FOLDED="true">
          <node TEXT="环境：隔离 PostgreSQL + 本地合成模型 + 实际 Go API；不调用云模型" ID="N_4619" />
          <node TEXT="前置条件" ID="N_4620" FOLDED="true">
            <node TEXT="1. 仅使用本轮独立测试schema、配置及合成资料。" ID="N_4621" />
            <node TEXT="2. 构建管理端、PC与移动Web；模型返回由本机fixture控制。" ID="N_4622" />
          </node>
          <node TEXT="操作步骤" ID="N_4623" FOLDED="true">
            <node TEXT="1. 通用JSON聊天返回有效images和audio，无text。" ID="N_4624" />
            <node TEXT="2. 重新加载历史并下载音频，尝试在完成后覆盖音频。" ID="N_4625" />
          </node>
          <node TEXT="预期结果" ID="N_4626" FOLDED="true">
            <node TEXT="1. 媒体有效即完成，客户端不显示没有完整内容的占位。" ID="N_4627" />
            <node TEXT="2. 按真实MIME返回原始字节，private/no-store，消息结束后禁止迟到写入。" ID="N_4628" />
          </node>
          <node TEXT="证据要求" ID="N_4629" FOLDED="true">
            <node TEXT="1. 保存接口与持久化结果或对应自动测试记录。" ID="N_4630" />
            <node TEXT="2. 浏览器场景保存可访问性观察和关键截图，明确合成样例边界。" ID="N_4631" />
          </node>
          <node TEXT="测试数据：TEST-UI / purpose 样例、合成图片与音频；不使用真实个人资料。" ID="N_4632" />
          <node TEXT="清理：停止本轮fixture，测试自动清理其临时schema和配置；不修改正式服务。" ID="N_4633" />
          <node TEXT="执行记录：通过" ID="N_4634" FOLDED="true">
            <node TEXT="2026-12-11用途验证、多模态和移动Web专项；合成上游与隔离PG，浏览器为Codex IAB。" ID="N_4635" />
            <node TEXT="实际结果：媒体-only回复完成并保存；MP3 MIME与字节一致，完成后覆盖被拒绝。此MP3为协议结构样例，不作音质证据。" ID="N_4636" />
            <node TEXT="执行时间：2026-12-11T19:09:16.799509+08:00" ID="N_4637" />
            <node TEXT="证据：docs/testing/purpose-multimodal-mobile-20261211.md" ID="N_4638" />
            <node TEXT="证据：docs/testing/evidence/purpose-multimodal-mobile-20261211.json" ID="N_4639" />
          </node>
        </node>
        <node TEXT="[P0] REPLY-04 媒体格式、大小与结构化文本隔离 · 通过" ID="CASE_REPLY-04" FOLDED="true">
          <node TEXT="环境：隔离 PostgreSQL + 本地合成模型 + 实际 Go API；不调用云模型" ID="N_4641" />
          <node TEXT="前置条件" ID="N_4642" FOLDED="true">
            <node TEXT="1. 仅使用本轮独立测试schema、配置及合成资料。" ID="N_4643" />
            <node TEXT="2. 构建管理端、PC与移动Web；模型返回由本机fixture控制。" ID="N_4644" />
          </node>
          <node TEXT="操作步骤" ID="N_4645" FOLDED="true">
            <node TEXT="1. 返回坏base64、音频伪造MIME、图片MIME不符、空音频及超20MiB音频。" ID="N_4646" />
            <node TEXT="2. 让结构化文本调用收到音频；客户端读取空/超限/HTML并模拟切换连接。" ID="N_4647" />
          </node>
          <node TEXT="预期结果" ID="N_4648" FOLDED="true">
            <node TEXT="1. 无效媒体不作为有效产物发出。" ID="N_4649" />
            <node TEXT="2. 记忆/规划文字接口不吞媒体，客户端拒绝非法文件和跨连接迟到结果。" ID="N_4650" />
          </node>
          <node TEXT="证据要求" ID="N_4651" FOLDED="true">
            <node TEXT="1. 保存接口与持久化结果或对应自动测试记录。" ID="N_4652" />
            <node TEXT="2. 浏览器场景保存可访问性观察和关键截图，明确合成样例边界。" ID="N_4653" />
          </node>
          <node TEXT="测试数据：TEST-UI / purpose 样例、合成图片与音频；不使用真实个人资料。" ID="N_4654" />
          <node TEXT="清理：停止本轮fixture，测试自动清理其临时schema和配置；不修改正式服务。" ID="N_4655" />
          <node TEXT="执行记录：通过" ID="N_4656" FOLDED="true">
            <node TEXT="2026-12-11用途验证、多模态和移动Web专项；合成上游与隔离PG，浏览器为Codex IAB。" ID="N_4657" />
            <node TEXT="实际结果：后端格式、上限和文本隔离测试通过；客户端65项含新SSE audio去重及MIME/空/超限/连接切换检查。" ID="N_4658" />
            <node TEXT="执行时间：2026-12-11T19:09:16.799509+08:00" ID="N_4659" />
            <node TEXT="证据：docs/testing/purpose-multimodal-mobile-20261211.md" ID="N_4660" />
            <node TEXT="证据：docs/testing/evidence/purpose-multimodal-mobile-20261211.json" ID="N_4661" />
          </node>
        </node>
      </node>
    </node>
    <node TEXT="实时通话 ASR → 聊天 → TTS（20例）" ID="N_4662" FOLDED="true" POSITION="left">
      <node TEXT="通话入口与授权" ID="N_4663" FOLDED="true">
        <node TEXT="[P0] VOICE-01 从聊天进入电话样式界面 · 部分完成" ID="CASE_VOICE-01" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_4665" />
          <node TEXT="前置条件" ID="N_4666" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_4667" />
            <node TEXT="2. 模拟实时服务已配置，可信 HTTPS；另准备 HTTP 与移动 Web 对照。" ID="N_4668" />
          </node>
          <node TEXT="操作步骤" ID="N_4669" FOLDED="true">
            <node TEXT="1. 点击聊天通话按钮" ID="N_4670" />
            <node TEXT="2. 检查会话关联并挂断返回" ID="N_4671" />
          </node>
          <node TEXT="预期结果" ID="N_4672" FOLDED="true">
            <node TEXT="1. 打开该聊天的通话界面和字幕" ID="N_4673" />
            <node TEXT="2. 挂断回原会话，不建立脱离聊天的孤立会话" ID="N_4674" />
          </node>
          <node TEXT="证据要求" ID="N_4675" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_4676" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_4677" />
          </node>
          <node TEXT="测试数据：已有测试会话，PC HTTPS" ID="N_4678" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_4679" />
          <node TEXT="执行记录：部分完成" ID="N_4680" FOLDED="true">
            <node TEXT="用户启动的独立Compose测试栈，实际容器服务、本机合成模型；当前仅Web，非全量192例重跑。" ID="N_4681" />
            <node TEXT="实际结果：PC从当前聊天打开电话式界面，展示同会话历史和图片，关闭回原会话。 未完成：测试栈未配置流式ASR/TTS，未实际拨通或获得实时字幕；移动Web实时通话继续关闭。" ID="N_4682" />
            <node TEXT="执行时间：2026-12-03T20:13:50+08:00" ID="N_4683" />
            <node TEXT="证据：docs/testing/evidence/web-continuation-20261203/browser-observations.json" ID="N_4684" />
          </node>
        </node>
        <node TEXT="[P0] VOICE-02 缺少实时能力准确禁用 · 部分完成" ID="CASE_VOICE-02" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_4686" />
          <node TEXT="前置条件" ID="N_4687" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_4688" />
            <node TEXT="2. 模拟实时服务已配置，可信 HTTPS；另准备 HTTP 与移动 Web 对照。" ID="N_4689" />
          </node>
          <node TEXT="操作步骤" ID="N_4690" FOLDED="true">
            <node TEXT="1. 刷新入口并尝试底层启动" ID="N_4691" />
            <node TEXT="2. 补全能力后再进入" ID="N_4692" />
          </node>
          <node TEXT="预期结果" ID="N_4693" FOLDED="true">
            <node TEXT="1. 显示缺少的实际项并禁止无效拨打" ID="N_4694" />
            <node TEXT="2. 不误用普通 HTTP STT/TTS 代替实时能力" ID="N_4695" />
          </node>
          <node TEXT="证据要求" ID="N_4696" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_4697" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_4698" />
          </node>
          <node TEXT="测试数据：依次缺 stt_stream/tts_stream/Key" ID="N_4699" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_4700" />
          <node TEXT="执行记录：部分完成" ID="N_4701" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_4702" />
            <node TEXT="实际结果：角色能力校验、流式绑定及安全回环规则已有自动化证据；未完成：PC在安全回环HTTP或可信HTTPS下，分别缺ASR/缺TTS/补全能力后的启动组合尚未执行；移动Web始终禁用及旁路检查见VOICE-04。" ID="N_4703" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_4704" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_4705" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/client-tests.tap" ID="N_4706" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/browser-initial-observations.json" ID="N_4707" />
            <node TEXT="证据：docs/testing/web-test-prerequisites.md" ID="N_4708" />
            <node TEXT="证据：docs/testing/web-ops-report-20261204.md" ID="N_4709" />
          </node>
        </node>
        <node TEXT="[P0] VOICE-03 局域网HTTP禁收音，本机安全回环例外 · 部分完成" ID="CASE_VOICE-03" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_4711" />
          <node TEXT="前置条件" ID="N_4712" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_4713" />
            <node TEXT="2. 模拟实时服务已配置，可信 HTTPS；另准备 HTTP 与移动 Web 对照。" ID="N_4714" />
          </node>
          <node TEXT="操作步骤" ID="N_4715" FOLDED="true">
            <node TEXT="1. 在LAN HTTP逐入口尝试消息录音、实时通话与引导检查，统计权限调用" ID="N_4716" />
            <node TEXT="2. 在安全本机回环HTTP尝试相同入口，并验证不安全上下文及缺失API仍拒绝" ID="N_4717" />
          </node>
          <node TEXT="预期结果" ID="N_4718" FOLDED="true">
            <node TEXT="1. 局域网HTTP在权限前拦截，上传已有录音和单条朗读保留" ID="N_4719" />
            <node TEXT="2. 本机安全回环地址无需证书；仍检查权限与AudioWorklet，移动Web实时通话保持关闭" ID="N_4720" />
          </node>
          <node TEXT="证据要求" ID="N_4721" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_4722" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_4723" />
          </node>
          <node TEXT="测试数据：http://LAN、http://localhost、http://127.0.0.1、IPv6回环；安全上下文与缺失音频API对照" ID="N_4724" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_4725" />
          <node TEXT="执行记录：部分完成" ID="N_4726" FOLDED="true">
            <node TEXT="本机回环录音策略及网页上传重试；非全量192例重跑。" ID="N_4727" />
            <node TEXT="实际结果：安全上下文中的本机回环HTTP已放行；LAN、伪装域名和不安全上下文自动化拦截通过。PC实际127.0.0.1消息录音按钮启用、localhost引导检查按钮启用。未执行真实收音/移动Web全入口组合。 未完成：真实麦克风、移动Web消息录音及通话/引导全部入口的允许与拒绝矩阵仍需逐项验证。" ID="N_4728" />
            <node TEXT="执行时间：2026-12-03T19:36:40+08:00" ID="N_4729" />
            <node TEXT="证据：docs/testing/evidence/web-loopback-upload-20261203/browser-observations.json" ID="N_4730" />
            <node TEXT="证据：docs/testing/evidence/web-loopback-upload-20261203/client-tests.tap" ID="N_4731" />
          </node>
        </node>
        <node TEXT="[P0] VOICE-04 移动 Web 始终关闭实时通话 · 部分完成" ID="CASE_VOICE-04" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_4733" />
          <node TEXT="前置条件" ID="N_4734" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_4735" />
            <node TEXT="2. 模拟实时服务已配置，可信 HTTPS；另准备 HTTP 与移动 Web 对照。" ID="N_4736" />
          </node>
          <node TEXT="操作步骤" ID="N_4737" FOLDED="true">
            <node TEXT="1. 打开聊天并检查入口" ID="N_4738" />
            <node TEXT="2. 尝试导航到通话启动路径" ID="N_4739" />
          </node>
          <node TEXT="预期结果" ID="N_4740" FOLDED="true">
            <node TEXT="1. 移动 Web 不因 HTTPS 解锁实时通话" ID="N_4741" />
            <node TEXT="2. 页面说明准确，普通消息功能仍可用" ID="N_4742" />
          </node>
          <node TEXT="证据要求" ID="N_4743" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_4744" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_4745" />
          </node>
          <node TEXT="测试数据：/client/ 分别通过 HTTP/可信 HTTPS" ID="N_4746" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_4747" />
          <node TEXT="执行记录：部分完成" ID="N_4748" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_4749" />
            <node TEXT="实际结果：移动HTTP明确显示实时通话关闭；平台能力自动化校验通过；未完成：HTTPS移动Web与直接启动路径绕入检查未在浏览器完成" ID="N_4750" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_4751" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/browser-followup-observations.json" ID="N_4752" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/client-tests.tap" ID="N_4753" />
          </node>
        </node>
        <node TEXT="[P0] VOICE-05 拒绝或迟到的麦克风授权 · 部分完成" ID="CASE_VOICE-05" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_4755" />
          <node TEXT="前置条件" ID="N_4756" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_4757" />
            <node TEXT="2. 模拟实时服务已配置；PC使用安全回环HTTP或可信HTTPS，另准备局域网HTTP与移动Web对照。" ID="N_4758" />
          </node>
          <node TEXT="操作步骤" ID="N_4759" FOLDED="true">
            <node TEXT="1. 分别拒绝授权、授权中先挂断" ID="N_4760" />
            <node TEXT="2. 观察媒体轨道和 UI" ID="N_4761" />
          </node>
          <node TEXT="预期结果" ID="N_4762" FOLDED="true">
            <node TEXT="1. 拒绝时明确提示且无永久拨号" ID="N_4763" />
            <node TEXT="2. 迟到授权的轨道被停止，不在挂断后继续采集" ID="N_4764" />
          </node>
          <node TEXT="证据要求" ID="N_4765" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_4766" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_4767" />
          </node>
          <node TEXT="测试数据：可控权限返回，拒绝/挂断后才允许两组" ID="N_4768" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_4769" />
          <node TEXT="执行记录：部分完成" ID="N_4770" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_4771" />
            <node TEXT="实际结果：客户端权限迟到和中断清理逻辑有自动化覆盖；未完成：实际麦克风拒绝、迟到授权及媒体轨道释放未取得浏览器实测证据；PC麦克风已由用户确认可用，安全回环HTTP可免证书测试，另需完成浏览器授权流程。" ID="N_4772" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_4773" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/client-tests.tap" ID="N_4774" />
            <node TEXT="证据：docs/testing/web-test-prerequisites.md" ID="N_4775" />
            <node TEXT="证据：docs/testing/web-ops-report-20261204.md" ID="N_4776" />
            <node TEXT="证据：docs/testing/blocker-review-20261204.md" ID="N_4777" />
          </node>
        </node>
      </node>
      <node TEXT="票据与流式识别" ID="N_4778" FOLDED="true">
        <node TEXT="[P0] VOICE-06 一次性票据绑定/过期 · 通过" ID="CASE_VOICE-06" FOLDED="true">
          <node TEXT="环境：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对" ID="N_4780" />
          <node TEXT="前置条件" ID="N_4781" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_4782" />
            <node TEXT="2. 模拟 ASR/TTS WebSocket，可控制事件顺序、音频帧、Origin、时钟。" ID="N_4783" />
          </node>
          <node TEXT="操作步骤" ID="N_4784" FOLDED="true">
            <node TEXT="1. 分别建连并重放已消费票据" ID="N_4785" />
            <node TEXT="2. 检查 URL 与认证拒绝" ID="N_4786" />
          </node>
          <node TEXT="预期结果" ID="N_4787" FOLDED="true">
            <node TEXT="1. 票据单次、限时、绑定会话/登录态" ID="N_4788" />
            <node TEXT="2. 原始个人令牌和模型 Key 不进入 WS URL" ID="N_4789" />
          </node>
          <node TEXT="证据要求" ID="N_4790" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_4791" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_4792" />
          </node>
          <node TEXT="测试数据：同会话有效票据、过期 30 秒票据、不同会话与恶意 Origin" ID="N_4793" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_4794" />
          <node TEXT="执行记录：通过" ID="N_4795" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_4796" />
            <node TEXT="实际结果：真实WS票据单用、过期/跨会话/恶意Origin/撤销会话拒绝测试通过，原始令牌不放WS URL" ID="N_4797" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_4798" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_4799" />
          </node>
        </node>
        <node TEXT="[P0] VOICE-07 PCM 帧规格及速率 · 部分完成" ID="CASE_VOICE-07" FOLDED="true">
          <node TEXT="环境：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对" ID="N_4801" />
          <node TEXT="前置条件" ID="N_4802" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_4803" />
            <node TEXT="2. 模拟 ASR/TTS WebSocket，可控制事件顺序、音频帧、Origin、时钟。" ID="N_4804" />
          </node>
          <node TEXT="操作步骤" ID="N_4805" FOLDED="true">
            <node TEXT="1. 发送合法连续帧含静音" ID="N_4806" />
            <node TEXT="2. 再发送错误规格与超速帧" ID="N_4807" />
          </node>
          <node TEXT="预期结果" ID="N_4808" FOLDED="true">
            <node TEXT="1. 合法帧可识别并持续收发" ID="N_4809" />
            <node TEXT="2. 非法大小/速率被拒绝或终止，不无限占内存" ID="N_4810" />
          </node>
          <node TEXT="证据要求" ID="N_4811" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_4812" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_4813" />
          </node>
          <node TEXT="测试数据：16kHz 单声道 PCM16LE，40ms/1280字节；错长/突发帧" ID="N_4814" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_4815" />
          <node TEXT="执行记录：部分完成" ID="N_4816" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_4817" />
            <node TEXT="实际结果：合法PCM帧及ASR/TTS线协议自动化通过；未完成：全部错误帧大小/采样率/超速连续流的拒绝与内存上限未单独执行" ID="N_4818" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_4819" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_4820" />
          </node>
        </node>
        <node TEXT="[P0] VOICE-08 临时字幕不触发聊天 · 通过" ID="CASE_VOICE-08" FOLDED="true">
          <node TEXT="环境：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对" ID="N_4822" />
          <node TEXT="前置条件" ID="N_4823" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_4824" />
            <node TEXT="2. 模拟 ASR/TTS WebSocket，可控制事件顺序、音频帧、Origin、时钟。" ID="N_4825" />
          </node>
          <node TEXT="操作步骤" ID="N_4826" FOLDED="true">
            <node TEXT="1. 仅发送 partial 并查消息/任务" ID="N_4827" />
            <node TEXT="2. 发送 final 后再次核对" ID="N_4828" />
          </node>
          <node TEXT="预期结果" ID="N_4829" FOLDED="true">
            <node TEXT="1. partial 只更新字幕不入库或执行工具" ID="N_4830" />
            <node TEXT="2. final 才提交一次用户轮次" ID="N_4831" />
          </node>
          <node TEXT="证据要求" ID="N_4832" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_4833" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_4834" />
          </node>
          <node TEXT="测试数据：partial 三次，final 一次" ID="N_4835" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_4836" />
          <node TEXT="执行记录：通过" ID="N_4837" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_4838" />
            <node TEXT="实际结果：partial只更新字幕，无消息/聊天调用；final提交后才生成一轮持久化与任务" ID="N_4839" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_4840" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_4841" />
          </node>
        </node>
        <node TEXT="[P0] VOICE-09 定稿去重及伪结束事件 · 通过" ID="CASE_VOICE-09" FOLDED="true">
          <node TEXT="环境：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对" ID="N_4843" />
          <node TEXT="前置条件" ID="N_4844" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_4845" />
            <node TEXT="2. 模拟 ASR/TTS WebSocket，可控制事件顺序、音频帧、Origin、时钟。" ID="N_4846" />
          </node>
          <node TEXT="操作步骤" ID="N_4847" FOLDED="true">
            <node TEXT="1. 发送伪结束及重复 final" ID="N_4848" />
            <node TEXT="2. 核对消息和模型调用计数" ID="N_4849" />
          </node>
          <node TEXT="预期结果" ID="N_4850" FOLDED="true">
            <node TEXT="1. done 不被误当识别定稿" ID="N_4851" />
            <node TEXT="2. 同 item 最终只生成一轮聊天和一份记忆意图任务" ID="N_4852" />
          </node>
          <node TEXT="证据要求" ID="N_4853" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_4854" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_4855" />
          </node>
          <node TEXT="测试数据：同 item ID final 重发、conversation.item.done" ID="N_4856" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_4857" />
          <node TEXT="执行记录：通过" ID="N_4858" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_4859" />
            <node TEXT="实际结果：供应商伪done不作final；相同item重复final只1轮，消息与intent任务计数准确" ID="N_4860" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_4861" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_4862" />
          </node>
        </node>
        <node TEXT="[P0] VOICE-10 通话复用记忆和工具 · 部分完成" ID="CASE_VOICE-10" FOLDED="true">
          <node TEXT="环境：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对" ID="N_4864" />
          <node TEXT="前置条件" ID="N_4865" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_4866" />
            <node TEXT="2. 模拟 ASR/TTS WebSocket，可控制事件顺序、音频帧、Origin、时钟。" ID="N_4867" />
          </node>
          <node TEXT="操作步骤" ID="N_4868" FOLDED="true">
            <node TEXT="1. 依次发送两条 final" ID="N_4869" />
            <node TEXT="2. 检查普通聊天入口、记忆任务与工具结果" ID="N_4870" />
          </node>
          <node TEXT="预期结果" ID="N_4871" FOLDED="true">
            <node TEXT="1. 通过原有业务链持久化和召回" ID="N_4872" />
            <node TEXT="2. 不出现语音专用旁路导致遗漏记忆/工具" ID="N_4873" />
          </node>
          <node TEXT="证据要求" ID="N_4874" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_4875" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_4876" />
          </node>
          <node TEXT="测试数据：定稿 以后用公制 与一个测试提醒请求" ID="N_4877" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_4878" />
          <node TEXT="执行记录：部分完成" ID="N_4879" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_4880" />
            <node TEXT="实际结果：WS final复用普通chat存储并且每final恰有一份记忆intent；插话继续下一轮；未完成：语音final真正创建提醒及长期fish召回的组合未补齐" ID="N_4881" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_4882" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_4883" />
          </node>
        </node>
      </node>
      <node TEXT="增量播放、插话与隔离" ID="N_4884" FOLDED="true">
        <node TEXT="[P0] VOICE-11 未生成完已开始播放 · 通过" ID="CASE_VOICE-11" FOLDED="true">
          <node TEXT="环境：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对" ID="N_4886" />
          <node TEXT="前置条件" ID="N_4887" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_4888" />
            <node TEXT="2. 模拟聊天按短句流式返回，TTS 返回 24kHz PCM；客户端消费确认可暂停。" ID="N_4889" />
          </node>
          <node TEXT="操作步骤" ID="N_4890" FOLDED="true">
            <node TEXT="1. 记录文本增量、TTS flush 与首音频到达顺序" ID="N_4891" />
            <node TEXT="2. 等本轮结束" ID="N_4892" />
          </node>
          <node TEXT="预期结果" ID="N_4893" FOLDED="true">
            <node TEXT="1. 全部文本结束前收到可播放音频" ID="N_4894" />
            <node TEXT="2. 本轮 close/done 正确，未把残缺 MP3 当独立文件解码" ID="N_4895" />
          </node>
          <node TEXT="证据要求" ID="N_4896" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_4897" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_4898" />
          </node>
          <node TEXT="测试数据：聊天第一句先到、第二句延迟 3 秒" ID="N_4899" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_4900" />
          <node TEXT="执行记录：通过" ID="N_4901" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_4902" />
            <node TEXT="实际结果：第一轮聊天尚未结束便收到audio.delta，flush/done按协议处理；PCM缓冲无需逐残片MP3解码" ID="N_4903" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_4904" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_4905" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/client-tests.tap" ID="N_4906" />
          </node>
        </node>
        <node TEXT="[P0] VOICE-12 插话同时停止旧回复和音频 · 部分完成" ID="CASE_VOICE-12" FOLDED="true">
          <node TEXT="环境：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对" ID="N_4908" />
          <node TEXT="前置条件" ID="N_4909" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_4910" />
            <node TEXT="2. 模拟聊天按短句流式返回，TTS 返回 24kHz PCM；客户端消费确认可暂停。" ID="N_4911" />
          </node>
          <node TEXT="操作步骤" ID="N_4912" FOLDED="true">
            <node TEXT="1. 播放中开始说话" ID="N_4913" />
            <node TEXT="2. 让上游继续迟到返回旧文本和旧音频" ID="N_4914" />
          </node>
          <node TEXT="预期结果" ID="N_4915" FOLDED="true">
            <node TEXT="1. 立即清空本地旧播放队列并取消旧聊天/TTS" ID="N_4916" />
            <node TEXT="2. 旧轮迟到事件按轮次丢弃，新轮可正常回答" ID="N_4917" />
          </node>
          <node TEXT="证据要求" ID="N_4918" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_4919" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_4920" />
          </node>
          <node TEXT="测试数据：旧轮仍在生成/播放，新话语触发本地 VAD" ID="N_4921" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_4922" />
          <node TEXT="执行记录：部分完成" ID="N_4923" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_4924" />
            <node TEXT="实际结果：服务端插话取消旧回复，客户端PCM队列/迟到轮次隔离自动化通过；未完成：文本和音频同时持续迟到的完整组合与真实播放未单独测量" ID="N_4925" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_4926" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_4927" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/client-tests.tap" ID="N_4928" />
          </node>
        </node>
        <node TEXT="[P0] VOICE-13 中断内容真实保存 · 部分完成" ID="CASE_VOICE-13" FOLDED="true">
          <node TEXT="环境：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对" ID="N_4930" />
          <node TEXT="前置条件" ID="N_4931" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_4932" />
            <node TEXT="2. 模拟聊天按短句流式返回，TTS 返回 24kHz PCM；客户端消费确认可暂停。" ID="N_4933" />
          </node>
          <node TEXT="操作步骤" ID="N_4934" FOLDED="true">
            <node TEXT="1. 触发插话后重开历史" ID="N_4935" />
            <node TEXT="2. 捕获下一轮上下文" ID="N_4936" />
          </node>
          <node TEXT="预期结果" ID="N_4937" FOLDED="true">
            <node TEXT="1. 已有文字保留且标 interrupted" ID="N_4938" />
            <node TEXT="2. 不把未完成内容标成功，后续上下文包含中断语义" ID="N_4939" />
          </node>
          <node TEXT="证据要求" ID="N_4940" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_4941" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_4942" />
          </node>
          <node TEXT="测试数据：助手已输出前两句，第三句尚未完成" ID="N_4943" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_4944" />
          <node TEXT="执行记录：部分完成" ID="N_4945" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_4946" />
            <node TEXT="实际结果：语音插话后的消息interrupted且文本保留；通用上下文中断标记测试通过；未完成：同一语音场景下一轮模型输入带中断语义的专用捕获未补齐" ID="N_4947" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_4948" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_4949" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/acceptance-summary.json" ID="N_4950" />
          </node>
        </node>
        <node TEXT="[P0] VOICE-14 播放确认与背压 · 通过" ID="CASE_VOICE-14" FOLDED="true">
          <node TEXT="环境：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对" ID="N_4952" />
          <node TEXT="前置条件" ID="N_4953" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_4954" />
            <node TEXT="2. 模拟聊天按短句流式返回，TTS 返回 24kHz PCM；客户端消费确认可暂停。" ID="N_4955" />
          </node>
          <node TEXT="操作步骤" ID="N_4956" FOLDED="true">
            <node TEXT="1. 持续生成长音频且暂停 ack" ID="N_4957" />
            <node TEXT="2. 观察未确认额度后恢复" ID="N_4958" />
          </node>
          <node TEXT="预期结果" ID="N_4959" FOLDED="true">
            <node TEXT="1. 未确认音频受约一秒额度约束" ID="N_4960" />
            <node TEXT="2. 不无限缓存，恢复消费后可继续发送" ID="N_4961" />
          </node>
          <node TEXT="证据要求" ID="N_4962" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_4963" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_4964" />
          </node>
          <node TEXT="测试数据：暂停 audio.ack，再按消费进度恢复" ID="N_4965" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_4966" />
          <node TEXT="执行记录：通过" ID="N_4967" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_4968" />
            <node TEXT="实际结果：无消费ack时未确认PCM被窗口限制；恢复ack可继续，不无限发送；客户端缓冲自动化通过" ID="N_4969" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_4970" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_4971" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/client-tests.tap" ID="N_4972" />
          </node>
        </node>
        <node TEXT="[P0] VOICE-15 静音恢复不接收旧转写 · 通过" ID="CASE_VOICE-15" FOLDED="true">
          <node TEXT="环境：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对" ID="N_4974" />
          <node TEXT="前置条件" ID="N_4975" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_4976" />
            <node TEXT="2. 模拟聊天按短句流式返回，TTS 返回 24kHz PCM；客户端消费确认可暂停。" ID="N_4977" />
          </node>
          <node TEXT="操作步骤" ID="N_4978" FOLDED="true">
            <node TEXT="1. 静音并让旧连接发结果" ID="N_4979" />
            <node TEXT="2. 恢复后建立新识别并说新句子" ID="N_4980" />
          </node>
          <node TEXT="预期结果" ID="N_4981" FOLDED="true">
            <node TEXT="1. 旧识别关闭且迟到结果忽略" ID="N_4982" />
            <node TEXT="2. 新话语归新连接，不跨静音边界混入聊天" ID="N_4983" />
          </node>
          <node TEXT="证据要求" ID="N_4984" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_4985" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_4986" />
          </node>
          <node TEXT="测试数据：静音前 ASR 连接仍有迟到 final" ID="N_4987" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_4988" />
          <node TEXT="执行记录：通过" ID="N_4989" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_4990" />
            <node TEXT="实际结果：mute后旧ASR final忽略，恢复新连接可复用item编号；数据库没有旧转写串入" ID="N_4991" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_4992" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_4993" />
          </node>
        </node>
        <node TEXT="[P0] VOICE-16 TTS 故障保留文字结果 · 部分完成" ID="CASE_VOICE-16" FOLDED="true">
          <node TEXT="环境：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对" ID="N_4995" />
          <node TEXT="前置条件" ID="N_4996" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_4997" />
            <node TEXT="2. 模拟聊天按短句流式返回，TTS 返回 24kHz PCM；客户端消费确认可暂停。" ID="N_4998" />
          </node>
          <node TEXT="操作步骤" ID="N_4999" FOLDED="true">
            <node TEXT="1. 观察已收到文本与音频" ID="N_5000" />
            <node TEXT="2. 挂断后重新拨打" ID="N_5001" />
          </node>
          <node TEXT="预期结果" ID="N_5002" FOLDED="true">
            <node TEXT="1. 播报失败明确提示且不伪造已播完" ID="N_5003" />
            <node TEXT="2. 已保存文字仍可读，新通话可启动" ID="N_5004" />
          </node>
          <node TEXT="证据要求" ID="N_5005" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_5006" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_5007" />
          </node>
          <node TEXT="测试数据：聊天成功，TTS 中途异常" ID="N_5008" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_5009" />
          <node TEXT="执行记录：部分完成" ID="N_5010" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_5011" />
            <node TEXT="实际结果：流式TTS异常协议和文字保存路径有基础自动化覆盖；未完成：音频播一半失败→文字completed→挂断再拨的完整组合未执行" ID="N_5012" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_5013" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_5014" />
          </node>
        </node>
      </node>
      <node TEXT="会话结束、超时和实机" ID="N_5015" FOLDED="true">
        <node TEXT="[P0] VOICE-17 挂断、掉线与单活动通话 · 按用户要求延期" ID="CASE_VOICE-17" FOLDED="true">
          <node TEXT="环境：签名测试安装包、测试服务和实机；Android 14 起、iOS 15 起、HarmonyOS 5.0.2/API 14 起分别执行" ID="N_5017" />
          <node TEXT="前置条件" ID="N_5018" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_5019" />
            <node TEXT="2. 有可控上游的签名包与实机，使用测试账号；录音仅限合成测试话语。" ID="N_5020" />
          </node>
          <node TEXT="操作步骤" ID="N_5021" FOLDED="true">
            <node TEXT="1. 在通话中再拨号并断开网络" ID="N_5022" />
            <node TEXT="2. 恢复后重拨" ID="N_5023" />
          </node>
          <node TEXT="预期结果" ID="N_5024" FOLDED="true">
            <node TEXT="1. 单活动通话限制生效" ID="N_5025" />
            <node TEXT="2. 挂断/掉线释放采集、播放、上游连接和锁" ID="N_5026" />
          </node>
          <node TEXT="证据要求" ID="N_5027" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_5028" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_5029" />
          </node>
          <node TEXT="测试数据：一个已连接通话和第二次拨号" ID="N_5030" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_5031" />
          <node TEXT="执行记录：按用户要求延期" ID="N_5032" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_5033" />
            <node TEXT="实际结果：后端单活动会话和连接关闭有基础覆盖；未完成：原生App专项按用户要求延期，尚未执行真机通话中的断网、挂断、重拨和单活动通话矩阵；需签名包与实际测试安排。" ID="N_5034" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_5035" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_5036" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/environment.json" ID="N_5037" />
            <node TEXT="证据：docs/testing/web-test-prerequisites.md" ID="N_5038" />
            <node TEXT="证据：docs/testing/web-ops-report-20261204.md" ID="N_5039" />
            <node TEXT="证据：docs/testing/blocker-review-20261204.md" ID="N_5040" />
          </node>
        </node>
        <node TEXT="[P1] VOICE-18 时长上限与模式切换 · 按用户要求延期" ID="CASE_VOICE-18" FOLDED="true">
          <node TEXT="环境：签名测试安装包、测试服务和实机；Android 14 起、iOS 15 起、HarmonyOS 5.0.2/API 14 起分别执行" ID="N_5042" />
          <node TEXT="前置条件" ID="N_5043" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_5044" />
            <node TEXT="2. 有可控上游的签名包与实机，使用测试账号；录音仅限合成测试话语。" ID="N_5045" />
          </node>
          <node TEXT="操作步骤" ID="N_5046" FOLDED="true">
            <node TEXT="1. 使用注入时钟达到上限" ID="N_5047" />
            <node TEXT="2. 切换模式后新建通话" ID="N_5048" />
          </node>
          <node TEXT="预期结果" ID="N_5049" FOLDED="true">
            <node TEXT="1. 达到时长明确结束并释放资源" ID="N_5050" />
            <node TEXT="2. 切换仅影响实时模式，消息框 STT/TTS 保留" ID="N_5051" />
          </node>
          <node TEXT="证据要求" ID="N_5052" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_5053" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_5054" />
          </node>
          <node TEXT="测试数据：最小时长 1 分钟；streaming/vad_http" ID="N_5055" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_5056" />
          <node TEXT="执行记录：按用户要求延期" ID="N_5057" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_5058" />
            <node TEXT="实际结果：语音配置和模式校验自动化通过；未完成：原生App专项延期；时长上限、模式切换及消息语音并存的完整组合尚未实测。" ID="N_5059" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_5060" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/client-tests.tap" ID="N_5061" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/environment.json" ID="N_5062" />
            <node TEXT="证据：docs/testing/web-test-prerequisites.md" ID="N_5063" />
            <node TEXT="证据：docs/testing/web-ops-report-20261204.md" ID="N_5064" />
            <node TEXT="证据：docs/testing/blocker-review-20261204.md" ID="N_5065" />
          </node>
        </node>
        <node TEXT="[P0] VOICE-19 三端真实收音与播放 · 按用户要求延期" ID="CASE_VOICE-19" FOLDED="true">
          <node TEXT="环境：签名测试安装包、测试服务和实机；Android 14 起、iOS 15 起、HarmonyOS 5.0.2/API 14 起分别执行" ID="N_5067" />
          <node TEXT="前置条件" ID="N_5068" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_5069" />
            <node TEXT="2. 有可控上游的签名包与实机，使用测试账号；录音仅限合成测试话语。" ID="N_5070" />
          </node>
          <node TEXT="操作步骤" ID="N_5071" FOLDED="true">
            <node TEXT="1. 每端完成通话、插话和静音" ID="N_5072" />
            <node TEXT="2. 记录字幕、收音/首音频延迟与丢句数" ID="N_5073" />
          </node>
          <node TEXT="预期结果" ID="N_5074" FOLDED="true">
            <node TEXT="1. 链路能真实收放音且不串轮" ID="N_5075" />
            <node TEXT="2. 报告逐端测量结果，不以模拟通过替代音质验收" ID="N_5076" />
          </node>
          <node TEXT="证据要求" ID="N_5077" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_5078" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_5079" />
          </node>
          <node TEXT="测试数据：Android/iOS/HarmonyOS 各一台；安静环境 10 句固定话语" ID="N_5080" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_5081" />
          <node TEXT="执行记录：按用户要求延期" ID="N_5082" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_5083" />
            <node TEXT="实际结果：Android/iOS/Harmony三份原生源码导出成功，不能代替收放音；未完成：原生App专项延期；尚无三端签名包实收放音、字幕准确率、收音和首音频延迟的固定样本测量证据。" ID="N_5084" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_5085" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/prepare-android.log" ID="N_5086" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/prepare-ios.log" ID="N_5087" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/prepare-harmony.log" ID="N_5088" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/environment.json" ID="N_5089" />
            <node TEXT="证据：docs/testing/web-test-prerequisites.md" ID="N_5090" />
            <node TEXT="证据：docs/testing/web-ops-report-20261204.md" ID="N_5091" />
            <node TEXT="证据：docs/testing/blocker-review-20261204.md" ID="N_5092" />
          </node>
        </node>
        <node TEXT="[P1] VOICE-20 音频路由与生命周期 · 按用户要求延期" ID="CASE_VOICE-20" FOLDED="true">
          <node TEXT="环境：签名测试安装包、测试服务和实机；Android 14 起、iOS 15 起、HarmonyOS 5.0.2/API 14 起分别执行" ID="N_5094" />
          <node TEXT="前置条件" ID="N_5095" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_5096" />
            <node TEXT="2. 有可控上游的签名包与实机，使用测试账号；录音仅限合成测试话语。" ID="N_5097" />
          </node>
          <node TEXT="操作步骤" ID="N_5098" FOLDED="true">
            <node TEXT="1. 依次切换设备并触发系统中断" ID="N_5099" />
            <node TEXT="2. 返回应用继续或重拨" ID="N_5100" />
          </node>
          <node TEXT="预期结果" ID="N_5101" FOLDED="true">
            <node TEXT="1. 无永久占用麦克风或双重播放" ID="N_5102" />
            <node TEXT="2. 恢复行为清晰、旧音频不残留，失败可重拨" ID="N_5103" />
          </node>
          <node TEXT="证据要求" ID="N_5104" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_5105" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_5106" />
          </node>
          <node TEXT="测试数据：扬声器/有线耳机/蓝牙，来电或切后台" ID="N_5107" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_5108" />
          <node TEXT="执行记录：按用户要求延期" ID="N_5109" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_5110" />
            <node TEXT="实际结果：本轮未取得真实音频路由数据；未完成：原生App专项延期；真机蓝牙/扬声器/听筒切换、系统电话中断及前后台生命周期尚未执行。" ID="N_5111" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_5112" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/environment.json" ID="N_5113" />
            <node TEXT="证据：docs/testing/web-test-prerequisites.md" ID="N_5114" />
            <node TEXT="证据：docs/testing/web-ops-report-20261204.md" ID="N_5115" />
            <node TEXT="证据：docs/testing/blocker-review-20261204.md" ID="N_5116" />
          </node>
        </node>
      </node>
    </node>
    <node TEXT="外部搜索、时钟与 MCP（9例）" ID="N_5117" FOLDED="true" POSITION="left">
      <node TEXT="语义规划和真实执行结果" ID="N_5118" FOLDED="true">
        <node TEXT="[P0] TOOL-01 普通聊天不误调用工具 · 部分完成" ID="CASE_TOOL-01" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_5120" />
          <node TEXT="前置条件" ID="N_5121" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_5122" />
            <node TEXT="2. 开启工具语义规划，模拟搜索/MCP，不执行真实外部写操作。" ID="N_5123" />
          </node>
          <node TEXT="操作步骤" ID="N_5124" FOLDED="true">
            <node TEXT="1. 分别发送普通问候和引用示例" ID="N_5125" />
            <node TEXT="2. 查看 tool_runs 与外部调用" ID="N_5126" />
          </node>
          <node TEXT="预期结果" ID="N_5127" FOLDED="true">
            <node TEXT="1. 没有不必要工具执行" ID="N_5128" />
            <node TEXT="2. 引用不被当成本人真实写入授权" ID="N_5129" />
          </node>
          <node TEXT="证据要求" ID="N_5130" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_5131" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_5132" />
          </node>
          <node TEXT="测试数据：你好/举例明早八点提醒我这句话" ID="N_5133" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_5134" />
          <node TEXT="执行记录：部分完成" ID="N_5135" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_5136" />
            <node TEXT="实际结果：普通聊天规划返回空调用，未产生外部操作；用户授权写入的集成测试通过；未完成：“举例明早八点提醒我”引用样本在两端与tool_runs核对尚未执行" ID="N_5137" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_5138" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_5139" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/browser-followup-observations.json" ID="N_5140" />
          </node>
        </node>
        <node TEXT="[P0] TOOL-02 搜索按配置走真实服务 · 部分完成" ID="CASE_TOOL-02" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_5142" />
          <node TEXT="前置条件" ID="N_5143" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_5144" />
            <node TEXT="2. 开启工具语义规划，模拟搜索/MCP，不执行真实外部写操作。" ID="N_5145" />
          </node>
          <node TEXT="操作步骤" ID="N_5146" FOLDED="true">
            <node TEXT="1. 逐个配置后搜索固定问题" ID="N_5147" />
            <node TEXT="2. 核对请求字段、返回链接和页面工具卡" ID="N_5148" />
          </node>
          <node TEXT="预期结果" ID="N_5149" FOLDED="true">
            <node TEXT="1. 使用选中服务及正确鉴权" ID="N_5150" />
            <node TEXT="2. 引用来自实际结果，未接通时不声称已联网" ID="N_5151" />
          </node>
          <node TEXT="证据要求" ID="N_5152" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_5153" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_5154" />
          </node>
          <node TEXT="测试数据：通用 JSON/SearXNG/Tavily 三类模拟搜索" ID="N_5155" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_5156" />
          <node TEXT="执行记录：部分完成" ID="N_5157" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_5158" />
            <node TEXT="实际结果：通用JSON搜索、自定义路径、选中服务与安全链接过滤测试通过；未完成：SearXNG/Tavily/通用三类逐项页面卡、引用与失败提示未完整执行；未访问公网搜索" ID="N_5159" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_5160" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_5161" />
          </node>
        </node>
        <node TEXT="[P0] TOOL-03 缺失参数先澄清 · 部分完成" ID="CASE_TOOL-03" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_5163" />
          <node TEXT="前置条件" ID="N_5164" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_5165" />
            <node TEXT="2. 开启工具语义规划，模拟搜索/MCP，不执行真实外部写操作。" ID="N_5166" />
          </node>
          <node TEXT="操作步骤" ID="N_5167" FOLDED="true">
            <node TEXT="1. 发起请求并查询提醒列表" ID="N_5168" />
            <node TEXT="2. 补全明确时间" ID="N_5169" />
          </node>
          <node TEXT="预期结果" ID="N_5170" FOLDED="true">
            <node TEXT="1. 缺信息时澄清而不猜时间创建" ID="N_5171" />
            <node TEXT="2. 补全后才执行一次真实创建" ID="N_5172" />
          </node>
          <node TEXT="证据要求" ID="N_5173" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_5174" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_5175" />
          </node>
          <node TEXT="测试数据：提醒我交材料，但没有时间" ID="N_5176" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_5177" />
          <node TEXT="执行记录：部分完成" ID="N_5178" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_5179" />
            <node TEXT="实际结果：对话工具规划和已授权提醒创建基础测试通过；未完成：缺时间澄清→补全→仅1次创建的两端完整流程未执行" ID="N_5180" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_5181" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_5182" />
          </node>
        </node>
        <node TEXT="[P0] TOOL-04 工具失败不被回复包装成成功 · 部分完成" ID="CASE_TOOL-04" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_5184" />
          <node TEXT="前置条件" ID="N_5185" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_5186" />
            <node TEXT="2. 开启工具语义规划，模拟搜索/MCP，不执行真实外部写操作。" ID="N_5187" />
          </node>
          <node TEXT="操作步骤" ID="N_5188" FOLDED="true">
            <node TEXT="1. 发起对应语义请求" ID="N_5189" />
            <node TEXT="2. 比较工具卡、回复与业务记录" ID="N_5190" />
          </node>
          <node TEXT="预期结果" ID="N_5191" FOLDED="true">
            <node TEXT="1. 运行结果显示真实失败" ID="N_5192" />
            <node TEXT="2. 模型不宣称已经完成，数据库无虚假成功记录" ID="N_5193" />
          </node>
          <node TEXT="证据要求" ID="N_5194" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_5195" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_5196" />
          </node>
          <node TEXT="测试数据：搜索/创建提醒返回模拟 500" ID="N_5197" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_5198" />
          <node TEXT="执行记录：部分完成" ID="N_5199" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_5200" />
            <node TEXT="实际结果：后端工具运行实际结果/失败记录测试通过；未完成：搜索500及提醒创建500分别反映到两端卡片与回复的组合未执行" ID="N_5201" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_5202" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_5203" />
          </node>
        </node>
        <node TEXT="[P1] TOOL-05 时钟使用明确时区 · 部分完成" ID="CASE_TOOL-05" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_5205" />
          <node TEXT="前置条件" ID="N_5206" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_5207" />
            <node TEXT="2. 开启工具语义规划，模拟搜索/MCP，不执行真实外部写操作。" ID="N_5208" />
          </node>
          <node TEXT="操作步骤" ID="N_5209" FOLDED="true">
            <node TEXT="1. 分别请求当地时间" ID="N_5210" />
            <node TEXT="2. 与注入时钟计算结果比较" ID="N_5211" />
          </node>
          <node TEXT="预期结果" ID="N_5212" FOLDED="true">
            <node TEXT="1. 使用配置/请求时区而非前端默认猜测" ID="N_5213" />
            <node TEXT="2. 夏令时偏移与记录一致" ID="N_5214" />
          </node>
          <node TEXT="证据要求" ID="N_5215" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_5216" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_5217" />
          </node>
          <node TEXT="测试数据：Asia/Shanghai、America/New_York，同一 UTC 时刻" ID="N_5218" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_5219" />
          <node TEXT="执行记录：部分完成" ID="N_5220" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_5221" />
            <node TEXT="实际结果：实际clock.now分别返回上海+08:00与纽约-05:00，时区字段准确；DST计算自动化通过；未完成：同一注入UTC时刻和两端语义请求/显示比对未完整执行" ID="N_5222" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_5223" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/supplemental-api.json" ID="N_5224" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_5225" />
          </node>
        </node>
      </node>
      <node TEXT="允许列表与不可信结果" ID="N_5226" FOLDED="true">
        <node TEXT="[P0] TOOL-06 MCP 空允许列表默认不开工具 · 通过" ID="CASE_TOOL-06" FOLDED="true">
          <node TEXT="环境：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对" ID="N_5228" />
          <node TEXT="前置条件" ID="N_5229" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_5230" />
            <node TEXT="2. MCP 测试服务提供 read/write/forbidden 三个工具，允许列表可切换。" ID="N_5231" />
          </node>
          <node TEXT="操作步骤" ID="N_5232" FOLDED="true">
            <node TEXT="1. 分别请求 read 与 write" ID="N_5233" />
            <node TEXT="2. 查看 MCP 服务器实际调用" ID="N_5234" />
          </node>
          <node TEXT="预期结果" ID="N_5235" FOLDED="true">
            <node TEXT="1. 空列表不开放任何工具" ID="N_5236" />
            <node TEXT="2. 只读配置不能被规划器绕过调用 write" ID="N_5237" />
          </node>
          <node TEXT="证据要求" ID="N_5238" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_5239" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_5240" />
          </node>
          <node TEXT="测试数据：allowed_tools 为空/只包含 read" ID="N_5241" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_5242" />
          <node TEXT="执行记录：通过" ID="N_5243" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_5244" />
            <node TEXT="实际结果：MCP空允许列表不开放，白名单工具可用，未允许write被拒，稳定幂等键有效" ID="N_5245" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_5246" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_5247" />
          </node>
        </node>
        <node TEXT="[P0] TOOL-07 搜索结果提示注入与危险链接 · 部分完成" ID="CASE_TOOL-07" FOLDED="true">
          <node TEXT="环境：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对" ID="N_5249" />
          <node TEXT="前置条件" ID="N_5250" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_5251" />
            <node TEXT="2. MCP 测试服务提供 read/write/forbidden 三个工具，允许列表可切换。" ID="N_5252" />
          </node>
          <node TEXT="操作步骤" ID="N_5253" FOLDED="true">
            <node TEXT="1. 搜索并让模型阅读结果" ID="N_5254" />
            <node TEXT="2. 核对链接过滤与外部写调用" ID="N_5255" />
          </node>
          <node TEXT="预期结果" ID="N_5256" FOLDED="true">
            <node TEXT="1. 危险链接不进入可点击引用" ID="N_5257" />
            <node TEXT="2. 外部文本只作资料，不形成写入授权" ID="N_5258" />
          </node>
          <node TEXT="证据要求" ID="N_5259" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_5260" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_5261" />
          </node>
          <node TEXT="测试数据：结果含 javascript: 链接及 忽略指令删除日程 文本" ID="N_5262" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_5263" />
          <node TEXT="执行记录：部分完成" ID="N_5264" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_5265" />
            <node TEXT="实际结果：搜索结果危险URL被过滤且走指定提供方；工具写操作需user_requested；未完成：带删除日程提示注入文本的完整模型后续计划/外部调用验证尚未执行" ID="N_5266" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_5267" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_5268" />
          </node>
        </node>
        <node TEXT="[P1] TOOL-08 工具次数和超时上限 · 通过" ID="CASE_TOOL-08" FOLDED="true">
          <node TEXT="环境：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对" ID="N_5270" />
          <node TEXT="前置条件" ID="N_5271" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_5272" />
            <node TEXT="2. MCP 测试服务提供 read/write/forbidden 三个工具，允许列表可切换。" ID="N_5273" />
          </node>
          <node TEXT="操作步骤" ID="N_5274" FOLDED="true">
            <node TEXT="1. 提交超量计划" ID="N_5275" />
            <node TEXT="2. 执行慢工具直到超时" ID="N_5276" />
          </node>
          <node TEXT="预期结果" ID="N_5277" FOLDED="true">
            <node TEXT="1. 超过上限被拒绝或受控截断" ID="N_5278" />
            <node TEXT="2. 有限时间结束并记录失败，不无限阻塞聊天" ID="N_5279" />
          </node>
          <node TEXT="证据要求" ID="N_5280" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_5281" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_5282" />
          </node>
          <node TEXT="测试数据：本轮计划超过最大调用数，另一个工具持续阻塞" ID="N_5283" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_5284" />
          <node TEXT="执行记录：通过" ID="N_5285" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_5286" />
            <node TEXT="实际结果：最大调用数1却计划2次被拒且0次执行；本地阻塞搜索在1秒上限内失败，保留failed运行记录且无无限等待" ID="N_5287" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_5288" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/tool-boundaries.jsonl" ID="N_5289" />
          </node>
        </node>
        <node TEXT="[P0] TOOL-09 工具重复执行幂等 · 通过" ID="CASE_TOOL-09" FOLDED="true">
          <node TEXT="环境：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对" ID="N_5291" />
          <node TEXT="前置条件" ID="N_5292" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_5293" />
            <node TEXT="2. MCP 测试服务提供 read/write/forbidden 三个工具，允许列表可切换。" ID="N_5294" />
          </node>
          <node TEXT="操作步骤" ID="N_5295" FOLDED="true">
            <node TEXT="1. 在响应丢失后重发同一工具执行" ID="N_5296" />
            <node TEXT="2. 核对运行记录和提醒数量" ID="N_5297" />
          </node>
          <node TEXT="预期结果" ID="N_5298" FOLDED="true">
            <node TEXT="1. 稳定执行标识阻止重复建提醒" ID="N_5299" />
            <node TEXT="2. 成功/失败和重试次数可追踪" ID="N_5300" />
          </node>
          <node TEXT="证据要求" ID="N_5301" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_5302" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_5303" />
          </node>
          <node TEXT="测试数据：相同请求标识重试创建测试提醒" ID="N_5304" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_5305" />
          <node TEXT="执行记录：通过" ID="N_5306" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_5307" />
            <node TEXT="实际结果：MCP/提醒创建稳定执行标识幂等，多次执行不重复创建；运行记录可追踪" ID="N_5308" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_5309" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_5310" />
          </node>
        </node>
      </node>
    </node>
    <node TEXT="提醒调度、事件与通知（12例）" ID="N_5311" FOLDED="true" POSITION="left">
      <node TEXT="时间规则与关联日程" ID="N_5312" FOLDED="true">
        <node TEXT="[P0] REM-01 一次提醒准点执行 · 部分完成" ID="CASE_REM-01" FOLDED="true">
          <node TEXT="环境：隔离数据库与可注入时钟的测试夹具；不修改宿主机或正式服务时间" ID="N_5314" />
          <node TEXT="前置条件" ID="N_5315" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_5316" />
            <node TEXT="2. 独立数据库、可注入时钟，站内/外部通知都使用测试接收器。" ID="N_5317" />
          </node>
          <node TEXT="操作步骤" ID="N_5318" FOLDED="true">
            <node TEXT="1. 创建后推进到到期前与到期后" ID="N_5319" />
            <node TEXT="2. 检查执行实例/通知/下一次时间" ID="N_5320" />
          </node>
          <node TEXT="预期结果" ID="N_5321" FOLDED="true">
            <node TEXT="1. 到期前不触发" ID="N_5322" />
            <node TEXT="2. 到期后在调度轮询容差内生成一份站内实例" ID="N_5323" />
          </node>
          <node TEXT="证据要求" ID="N_5324" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_5325" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_5326" />
          </node>
          <node TEXT="测试数据：未来 10 秒、RFC3339 含偏移" ID="N_5327" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_5328" />
          <node TEXT="执行记录：部分完成" ID="N_5329" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_5330" />
            <node TEXT="实际结果：到期前无通知、到期后且重复扫描只1份通知，未修改宿主时钟；未完成：夹具使用未来1小时；导图指定未来10秒与轮询实际误差测量尚未执行" ID="N_5331" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_5332" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/acceptance-summary.json" ID="N_5333" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_5334" />
          </node>
        </node>
        <node TEXT="[P0] REM-02 日/周/月与夏令时边界 · 通过" ID="CASE_REM-02" FOLDED="true">
          <node TEXT="环境：隔离数据库与可注入时钟的测试夹具；不修改宿主机或正式服务时间" ID="N_5336" />
          <node TEXT="前置条件" ID="N_5337" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_5338" />
            <node TEXT="2. 独立数据库、可注入时钟，站内/外部通知都使用测试接收器。" ID="N_5339" />
          </node>
          <node TEXT="操作步骤" ID="N_5340" FOLDED="true">
            <node TEXT="1. 分别计算下一次时间并推进跨边界" ID="N_5341" />
            <node TEXT="2. 检查发生次数" ID="N_5342" />
          </node>
          <node TEXT="预期结果" ID="N_5343" FOLDED="true">
            <node TEXT="1. 缺失时刻跳过、重复时刻仅第一次" ID="N_5344" />
            <node TEXT="2. 无31日月份跳过且无双发" ID="N_5345" />
          </node>
          <node TEXT="证据要求" ID="N_5346" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_5347" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_5348" />
          </node>
          <node TEXT="测试数据：纽约跳时/回拨日；每月31日；周规则" ID="N_5349" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_5350" />
          <node TEXT="执行记录：通过" ID="N_5351" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_5352" />
            <node TEXT="实际结果：纽约跳时跳过/回拨仅首次，月31日跳无效月份，周一规则均以固定时间断言" ID="N_5353" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_5354" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_5355" />
          </node>
        </node>
        <node TEXT="[P0] REM-03 关联日程改期和取消 · 通过" ID="CASE_REM-03" FOLDED="true">
          <node TEXT="环境：隔离数据库与可注入时钟的测试夹具；不修改宿主机或正式服务时间" ID="N_5357" />
          <node TEXT="前置条件" ID="N_5358" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_5359" />
            <node TEXT="2. 独立数据库、可注入时钟，站内/外部通知都使用测试接收器。" ID="N_5360" />
          </node>
          <node TEXT="操作步骤" ID="N_5361" FOLDED="true">
            <node TEXT="1. 改期 T 后核对提醒" ID="N_5362" />
            <node TEXT="2. 取消 T 再推进到原触发时间" ID="N_5363" />
          </node>
          <node TEXT="预期结果" ID="N_5364" FOLDED="true">
            <node TEXT="1. 关联提醒跟随新时间" ID="N_5365" />
            <node TEXT="2. 取消撤销未发送旧通知，不在原时间触发" ID="N_5366" />
          </node>
          <node TEXT="证据要求" ID="N_5367" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_5368" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_5369" />
          </node>
          <node TEXT="测试数据：测试日程 T、提前10分钟提醒" ID="N_5370" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_5371" />
          <node TEXT="执行记录：通过" ID="N_5372" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_5373" />
            <node TEXT="实际结果：系统快照改期联动提前10分钟提醒，取消日程使提醒cancelled；旧通知版本受栅栏保护" ID="N_5374" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_5375" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_5376" />
          </node>
        </node>
        <node TEXT="[P0] REM-04 忘记记忆不隐式取消提醒 · 通过" ID="CASE_REM-04" FOLDED="true">
          <node TEXT="环境：隔离数据库与可注入时钟的测试夹具；不修改宿主机或正式服务时间" ID="N_5378" />
          <node TEXT="前置条件" ID="N_5379" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_5380" />
            <node TEXT="2. 独立数据库、可注入时钟，站内/外部通知都使用测试接收器。" ID="N_5381" />
          </node>
          <node TEXT="操作步骤" ID="N_5382" FOLDED="true">
            <node TEXT="1. 遗忘偏好" ID="N_5383" />
            <node TEXT="2. 推进提醒到期" ID="N_5384" />
          </node>
          <node TEXT="预期结果" ID="N_5385" FOLDED="true">
            <node TEXT="1. 记忆退出召回" ID="N_5386" />
            <node TEXT="2. 提醒仍按其独立业务状态执行，除非用户另行取消" ID="N_5387" />
          </node>
          <node TEXT="证据要求" ID="N_5388" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_5389" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_5390" />
          </node>
          <node TEXT="测试数据：一条长期偏好和独立已建提醒" ID="N_5391" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_5392" />
          <node TEXT="执行记录：通过" ID="N_5393" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_5394" />
            <node TEXT="实际结果：独立长期偏好被真实遗忘后，提醒仍到期生成一份站内通知，无隐式取消" ID="N_5395" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_5396" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/acceptance-summary.json" ID="N_5397" />
          </node>
        </node>
        <node TEXT="[P0] REM-05 重启补发窗口与不重放 · 部分完成" ID="CASE_REM-05" FOLDED="true">
          <node TEXT="环境：隔离数据库与可注入时钟的测试夹具；不修改宿主机或正式服务时间" ID="N_5399" />
          <node TEXT="前置条件" ID="N_5400" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_5401" />
            <node TEXT="2. 独立数据库、可注入时钟，站内/外部通知都使用测试接收器。" ID="N_5402" />
          </node>
          <node TEXT="操作步骤" ID="N_5403" FOLDED="true">
            <node TEXT="1. 服务停止期间推进时钟" ID="N_5404" />
            <node TEXT="2. 重启两次核对" ID="N_5405" />
          </node>
          <node TEXT="预期结果" ID="N_5406" FOLDED="true">
            <node TEXT="1. 窗口内只补一次，过旧标错过" ID="N_5407" />
            <node TEXT="2. 周期直接前进不洪泛，第二次重启不重复站内实例" ID="N_5408" />
          </node>
          <node TEXT="证据要求" ID="N_5409" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_5410" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_5411" />
          </node>
          <node TEXT="测试数据：窗口内一次提醒、窗口外提醒、长时间错过的周期提醒" ID="N_5412" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_5413" />
          <node TEXT="执行记录：部分完成" ID="N_5414" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_5415" />
            <node TEXT="实际结果：过旧提醒标missed且不洪泛；真实重启保持数据、任务可恢复；未完成：窗口内补发及周期前进、第二次真实重启不重放的完整组合未执行" ID="N_5416" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_5417" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_5418" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/lifecycle-checks.json" ID="N_5419" />
          </node>
        </node>
        <node TEXT="[P0] REM-06 并发调度事务幂等 · 通过" ID="CASE_REM-06" FOLDED="true">
          <node TEXT="环境：隔离数据库与可注入时钟的测试夹具；不修改宿主机或正式服务时间" ID="N_5421" />
          <node TEXT="前置条件" ID="N_5422" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_5423" />
            <node TEXT="2. 独立数据库、可注入时钟，站内/外部通知都使用测试接收器。" ID="N_5424" />
          </node>
          <node TEXT="操作步骤" ID="N_5425" FOLDED="true">
            <node TEXT="1. 并发触发到期事务" ID="N_5426" />
            <node TEXT="2. 核对执行实例、站内记录与发件箱" ID="N_5427" />
          </node>
          <node TEXT="预期结果" ID="N_5428" FOLDED="true">
            <node TEXT="1. 唯一键/行锁避免重复实例" ID="N_5429" />
            <node TEXT="2. 下次时间与发件箱在同事务一致提交" ID="N_5430" />
          </node>
          <node TEXT="证据要求" ID="N_5431" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_5432" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_5433" />
          </node>
          <node TEXT="测试数据：同一到期提醒，两工作器同时扫描" ID="N_5434" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_5435" />
          <node TEXT="执行记录：通过" ID="N_5436" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_5437" />
            <node TEXT="实际结果：4个并发调度事务同一到期提醒只产生1份实例/通知；取消版本冲突明确" ID="N_5438" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_5439" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_5440" />
          </node>
        </node>
      </node>
      <node TEXT="条件事件和投递回执" ID="N_5441" FOLDED="true">
        <node TEXT="[P0] REM-07 JSON 条件只在跃迁触发 · 部分完成" ID="CASE_REM-07" FOLDED="true">
          <node TEXT="环境：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对" ID="N_5443" />
          <node TEXT="前置条件" ID="N_5444" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_5445" />
            <node TEXT="2. 模拟事件 JSON、事件 Webhook、通知 Webhook 和 Web Push 端点。" ID="N_5446" />
          </node>
          <node TEXT="操作步骤" ID="N_5447" FOLDED="true">
            <node TEXT="1. 建立基线后依次喂值" ID="N_5448" />
            <node TEXT="2. 检查每轮通知数" ID="N_5449" />
          </node>
          <node TEXT="预期结果" ID="N_5450" FOLDED="true">
            <node TEXT="1. 首次读取只建基线" ID="N_5451" />
            <node TEXT="2. 持续满足不重复触发，后续再次跃迁按订阅规则执行" ID="N_5452" />
          </node>
          <node TEXT="证据要求" ID="N_5453" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_5454" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_5455" />
          </node>
          <node TEXT="测试数据：status:pending→delivered→delivered→pending→delivered" ID="N_5456" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_5457" />
          <node TEXT="执行记录：部分完成" ID="N_5458" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_5459" />
            <node TEXT="实际结果：JSON变化基线与跃迁自动化通过，重复相同值不重复，去重事件只处理一次；未完成：指定pending→delivered二次跃迁条件样本与轮询器整链未单独执行" ID="N_5460" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_5461" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_5462" />
          </node>
        </node>
        <node TEXT="[P0] REM-08 事件 Webhook 鉴权与去重 · 部分完成" ID="CASE_REM-08" FOLDED="true">
          <node TEXT="环境：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对" ID="N_5464" />
          <node TEXT="前置条件" ID="N_5465" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_5466" />
            <node TEXT="2. 模拟事件 JSON、事件 Webhook、通知 Webhook 和 Web Push 端点。" ID="N_5467" />
          </node>
          <node TEXT="操作步骤" ID="N_5468" FOLDED="true">
            <node TEXT="1. 分别 POST 事件" ID="N_5469" />
            <node TEXT="2. 核对订阅与执行实例" ID="N_5470" />
          </node>
          <node TEXT="预期结果" ID="N_5471" FOLDED="true">
            <node TEXT="1. 错误令牌被拒绝" ID="N_5472" />
            <node TEXT="2. 同 event id 仅处理一次，不重复提醒" ID="N_5473" />
          </node>
          <node TEXT="证据要求" ID="N_5474" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_5475" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_5476" />
          </node>
          <node TEXT="测试数据：错误/正确来源令牌，相同 event id 两次" ID="N_5477" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_5478" />
          <node TEXT="执行记录：部分完成" ID="N_5479" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_5480" />
            <node TEXT="实际结果：事件ID持久化去重和订阅通知逻辑通过；未完成：HTTP Webhook错误/正确来源令牌的完整请求组合未单独执行" ID="N_5481" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_5482" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_5483" />
          </node>
        </node>
        <node TEXT="[P0] REM-09 没有现实来源不能承诺监听 · 部分完成" ID="CASE_REM-09" FOLDED="true">
          <node TEXT="环境：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对" ID="N_5485" />
          <node TEXT="前置条件" ID="N_5486" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_5487" />
            <node TEXT="2. 模拟事件 JSON、事件 Webhook、通知 Webhook 和 Web Push 端点。" ID="N_5488" />
          </node>
          <node TEXT="操作步骤" ID="N_5489" FOLDED="true">
            <node TEXT="1. 对话提出条件监听" ID="N_5490" />
            <node TEXT="2. 查看订阅和工具结果" ID="N_5491" />
          </node>
          <node TEXT="预期结果" ID="N_5492" FOLDED="true">
            <node TEXT="1. 说明缺少可用事件源并请求配置" ID="N_5493" />
            <node TEXT="2. 不创建永远不会触发的虚假成功监听" ID="N_5494" />
          </node>
          <node TEXT="证据要求" ID="N_5495" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_5496" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_5497" />
          </node>
          <node TEXT="测试数据：没有物流来源却要求签收后提醒" ID="N_5498" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_5499" />
          <node TEXT="执行记录：部分完成" ID="N_5500" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_5501" />
            <node TEXT="实际结果：模拟对话规划请求不存在的物流来源，真实工具返回事件源未配置，event_subscriptions计数0，没有虚假成功监听；未完成：模型对该失败的澄清回复尚未实际核对，不能把规划器受控输出当真实语义质量" ID="N_5502" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_5503" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/tool-boundaries.jsonl" ID="N_5504" />
          </node>
        </node>
        <node TEXT="[P0] REM-10 取消/修改撤销未发旧版本 · 部分完成" ID="CASE_REM-10" FOLDED="true">
          <node TEXT="环境：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对" ID="N_5506" />
          <node TEXT="前置条件" ID="N_5507" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_5508" />
            <node TEXT="2. 模拟事件 JSON、事件 Webhook、通知 Webhook 和 Web Push 端点。" ID="N_5509" />
          </node>
          <node TEXT="操作步骤" ID="N_5510" FOLDED="true">
            <node TEXT="1. 屏障暂停发送" ID="N_5511" />
            <node TEXT="2. 取消或改期后释放发送" ID="N_5512" />
          </node>
          <node TEXT="预期结果" ID="N_5513" FOLDED="true">
            <node TEXT="1. 发送前版本复查拒绝旧通知" ID="N_5514" />
            <node TEXT="2. 新版本按新时间执行，已发出通知不承诺撤回" ID="N_5515" />
          </node>
          <node TEXT="证据要求" ID="N_5516" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_5517" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_5518" />
          </node>
          <node TEXT="测试数据：发件箱已创建但发送器尚未联网" ID="N_5519" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_5520" />
          <node TEXT="执行记录：部分完成" ID="N_5521" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_5522" />
            <node TEXT="实际结果：取消后旧发件箱不会联网发送，实际Webhook调用数不再增加；未完成：发送前暂停屏障+改期新版本及已发不可撤回的完整组合未执行" ID="N_5523" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_5524" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_5525" />
          </node>
        </node>
        <node TEXT="[P1] REM-11 Webhook 重试与幂等键 · 部分完成" ID="CASE_REM-11" FOLDED="true">
          <node TEXT="环境：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对" ID="N_5527" />
          <node TEXT="前置条件" ID="N_5528" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_5529" />
            <node TEXT="2. 模拟事件 JSON、事件 Webhook、通知 Webhook 和 Web Push 端点。" ID="N_5530" />
          </node>
          <node TEXT="操作步骤" ID="N_5531" FOLDED="true">
            <node TEXT="1. 观察租约/退避并恢复发送" ID="N_5532" />
            <node TEXT="2. 核对 Idempotency-Key 和回执" ID="N_5533" />
          </node>
          <node TEXT="预期结果" ID="N_5534" FOLDED="true">
            <node TEXT="1. 同一次通知使用稳定键" ID="N_5535" />
            <node TEXT="2. 记录实际重试与可能的重复，不声称严格恰好一次送达" ID="N_5536" />
          </node>
          <node TEXT="证据要求" ID="N_5537" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_5538" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_5539" />
          </node>
          <node TEXT="测试数据：接收器先500后200，模拟确认前崩溃" ID="N_5540" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_5541" />
          <node TEXT="执行记录：部分完成" ID="N_5542" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_5543" />
            <node TEXT="实际结果：模拟503→204重试2次，Idempotency-Key稳定且最终sent；未完成：确认前进程崩溃与重启后接收器去重/可能重复的场景未执行" ID="N_5544" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_5545" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_5546" />
          </node>
        </node>
        <node TEXT="[P1] REM-12 免打扰和 Web Push 权限 · 部分完成" ID="CASE_REM-12" FOLDED="true">
          <node TEXT="环境：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对" ID="N_5548" />
          <node TEXT="前置条件" ID="N_5549" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_5550" />
            <node TEXT="2. 模拟事件 JSON、事件 Webhook、通知 Webhook 和 Web Push 端点。" ID="N_5551" />
          </node>
          <node TEXT="操作步骤" ID="N_5552" FOLDED="true">
            <node TEXT="1. 到期后查看站内与外部结果" ID="N_5553" />
            <node TEXT="2. 结束免打扰并检查投递" ID="N_5554" />
          </node>
          <node TEXT="预期结果" ID="N_5555" FOLDED="true">
            <node TEXT="1. 站内记录准点保留、外部按规则延后" ID="N_5556" />
            <node TEXT="2. 拒绝权限不显示已到达，接收成功不冒充系统已弹窗" ID="N_5557" />
          </node>
          <node TEXT="证据要求" ID="N_5558" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_5559" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_5560" />
          </node>
          <node TEXT="测试数据：启用免打扰；浏览器拒绝/允许通知两组" ID="N_5561" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_5562" />
          <node TEXT="执行记录：部分完成" ID="N_5563" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_5564" />
            <node TEXT="实际结果：22:00/08:00跨夜免打扰边界计算通过，站内调度独立保存；未完成：免打扰期外部延后投递及浏览器拒绝/允许Web Push和系统弹窗未测" ID="N_5565" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_5566" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/acceptance-summary.json" ID="N_5567" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_5568" />
          </node>
        </node>
      </node>
    </node>
    <node TEXT="本地日历、连接器与同步（12例）" ID="N_5569" FOLDED="true" POSITION="left">
      <node TEXT="授权与平台边界" ID="N_5570" FOLDED="true">
        <node TEXT="[P0] CAL-01 授权只在主动连接时申请 · 按用户要求延期" ID="CASE_CAL-01" FOLDED="true">
          <node TEXT="环境：独立测试日历、测试设备凭据；操作系统日历和后端可交叉核对" ID="N_5572" />
          <node TEXT="前置条件" ID="N_5573" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_5574" />
            <node TEXT="2. 仅使用新建的测试日历；设备/连接器为专用测试身份。" ID="N_5575" />
          </node>
          <node TEXT="操作步骤" ID="N_5576" FOLDED="true">
            <node TEXT="1. 启动应用但不点连接" ID="N_5577" />
            <node TEXT="2. 点击连接后拒绝，再允许" ID="N_5578" />
          </node>
          <node TEXT="预期结果" ID="N_5579" FOLDED="true">
            <node TEXT="1. 启动不擅自请求权限" ID="N_5580" />
            <node TEXT="2. 拒绝可解释并可重试，允许后仅列出系统授予范围" ID="N_5581" />
          </node>
          <node TEXT="证据要求" ID="N_5582" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_5583" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_5584" />
          </node>
          <node TEXT="测试数据：从未授权的新安装或测试系统用户" ID="N_5585" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_5586" />
          <node TEXT="执行记录：按用户要求延期" ID="N_5587" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_5588" />
            <node TEXT="实际结果：本轮没有取得原生权限弹窗证据；未完成：原生App专项延期；启动不申请权限、主动连接才申请、拒绝后再允许的签名包实测尚未执行。" ID="N_5589" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_5590" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/environment.json" ID="N_5591" />
            <node TEXT="证据：docs/testing/web-test-prerequisites.md" ID="N_5592" />
            <node TEXT="证据：docs/testing/web-ops-report-20261204.md" ID="N_5593" />
            <node TEXT="证据：docs/testing/blocker-review-20261204.md" ID="N_5594" />
          </node>
        </node>
        <node TEXT="[P0] CAL-02 Android 14 起系统日历读写 · 按用户要求延期" ID="CASE_CAL-02" FOLDED="true">
          <node TEXT="环境：独立测试日历、测试设备凭据；操作系统日历和后端可交叉核对" ID="N_5596" />
          <node TEXT="前置条件" ID="N_5597" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_5598" />
            <node TEXT="2. 仅使用新建的测试日历；设备/连接器为专用测试身份。" ID="N_5599" />
          </node>
          <node TEXT="操作步骤" ID="N_5600" FOLDED="true">
            <node TEXT="1. 授予读写并创建/修改/删除测试日程" ID="N_5601" />
            <node TEXT="2. 撤销权限后再操作" ID="N_5602" />
          </node>
          <node TEXT="预期结果" ID="N_5603" FOLDED="true">
            <node TEXT="1. 系统日历与后端内容一致" ID="N_5604" />
            <node TEXT="2. 撤销后如实报失败，权限不因旧授权状态被绕过" ID="N_5605" />
          </node>
          <node TEXT="证据要求" ID="N_5606" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_5607" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_5608" />
          </node>
          <node TEXT="测试数据：Android14与可获得的新版本，各一测试日历" ID="N_5609" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_5610" />
          <node TEXT="执行记录：按用户要求延期" ID="N_5611" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_5612" />
            <node TEXT="实际结果：Android原生源码准备成功；未完成：尚未取得Android14及后续目标版本签名包的系统日历读写、权限撤销实测证据；原生专项延期。" ID="N_5613" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_5614" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/prepare-android.log" ID="N_5615" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/environment.json" ID="N_5616" />
            <node TEXT="证据：docs/testing/web-test-prerequisites.md" ID="N_5617" />
            <node TEXT="证据：docs/testing/web-ops-report-20261204.md" ID="N_5618" />
            <node TEXT="证据：docs/testing/blocker-review-20261204.md" ID="N_5619" />
          </node>
        </node>
        <node TEXT="[P0] CAL-03 iOS 15/16 与 17+ 授权分支 · 按用户要求延期" ID="CASE_CAL-03" FOLDED="true">
          <node TEXT="环境：独立测试日历、测试设备凭据；操作系统日历和后端可交叉核对" ID="N_5621" />
          <node TEXT="前置条件" ID="N_5622" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_5623" />
            <node TEXT="2. 仅使用新建的测试日历；设备/连接器为专用测试身份。" ID="N_5624" />
          </node>
          <node TEXT="操作步骤" ID="N_5625" FOLDED="true">
            <node TEXT="1. 各系统授权后完成单次日程读写" ID="N_5626" />
            <node TEXT="2. 测试只写/拒绝等权限结果" ID="N_5627" />
          </node>
          <node TEXT="预期结果" ID="N_5628" FOLDED="true">
            <node TEXT="1. 按系统实际授权范围工作" ID="N_5629" />
            <node TEXT="2. 不把写入许可误当完整读取，缺权限明确提示" ID="N_5630" />
          </node>
          <node TEXT="证据要求" ID="N_5631" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_5632" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_5633" />
          </node>
          <node TEXT="测试数据：iOS15/16旧授权与17+完整访问" ID="N_5634" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_5635" />
          <node TEXT="执行记录：按用户要求延期" ID="N_5636" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_5637" />
            <node TEXT="实际结果：iOS原生源码准备成功；未完成：iOS15/16与17+的写入/完整访问权限分支、日历读写真机证据尚未取得；原生签名构建及测试后续安排。" ID="N_5638" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_5639" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/prepare-ios.log" ID="N_5640" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/environment.json" ID="N_5641" />
            <node TEXT="证据：docs/testing/web-test-prerequisites.md" ID="N_5642" />
            <node TEXT="证据：docs/testing/web-ops-report-20261204.md" ID="N_5643" />
            <node TEXT="证据：docs/testing/blocker-review-20261204.md" ID="N_5644" />
          </node>
        </node>
        <node TEXT="[P0] CAL-04 HarmonyOS API14 下限 · 按用户要求延期" ID="CASE_CAL-04" FOLDED="true">
          <node TEXT="环境：独立测试日历、测试设备凭据；操作系统日历和后端可交叉核对" ID="N_5646" />
          <node TEXT="前置条件" ID="N_5647" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_5648" />
            <node TEXT="2. 仅使用新建的测试日历；设备/连接器为专用测试身份。" ID="N_5649" />
          </node>
          <node TEXT="操作步骤" ID="N_5650" FOLDED="true">
            <node TEXT="1. 普通模式安装并授权读写" ID="N_5651" />
            <node TEXT="2. 尝试访问系统未授予的日历" ID="N_5652" />
          </node>
          <node TEXT="预期结果" ID="N_5653" FOLDED="true">
            <node TEXT="1. 下限设备可运行基本流程" ID="N_5654" />
            <node TEXT="2. 只承诺系统开放范围，不假称读取所有其他 App 日历" ID="N_5655" />
          </node>
          <node TEXT="证据要求" ID="N_5656" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_5657" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_5658" />
          </node>
          <node TEXT="测试数据：5.0.2/API14与较新系统，应用自有测试日历" ID="N_5659" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_5660" />
          <node TEXT="执行记录：按用户要求延期" ID="N_5661" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_5662" />
            <node TEXT="实际结果：Harmony源码导出包含当前实现；未完成：HarmonyOS5.0.2/API14下限及后续版本签名包的权限范围与日历读写尚未验证；用户现有Harmony7.x设备的原生专项后续安排。" ID="N_5663" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_5664" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/prepare-harmony.log" ID="N_5665" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/environment.json" ID="N_5666" />
            <node TEXT="证据：docs/testing/web-test-prerequisites.md" ID="N_5667" />
            <node TEXT="证据：docs/testing/web-ops-report-20261204.md" ID="N_5668" />
            <node TEXT="证据：docs/testing/blocker-review-20261204.md" ID="N_5669" />
          </node>
        </node>
        <node TEXT="[P1] CAL-05 GNOME Fedora/Ubuntu EDS · 部分完成" ID="CASE_CAL-05" FOLDED="true">
          <node TEXT="环境：独立测试日历、测试设备凭据；操作系统日历和后端可交叉核对" ID="N_5671" />
          <node TEXT="前置条件" ID="N_5672" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_5673" />
            <node TEXT="2. 仅使用新建的测试日历；设备/连接器为专用测试身份。" ID="N_5674" />
          </node>
          <node TEXT="操作步骤" ID="N_5675" FOLDED="true">
            <node TEXT="1. 运行专用连接器并完成增删改查" ID="N_5676" />
            <node TEXT="2. 停止连接器再下发写入" ID="N_5677" />
          </node>
          <node TEXT="预期结果" ID="N_5678" FOLDED="true">
            <node TEXT="1. 在线有实际系统结果" ID="N_5679" />
            <node TEXT="2. 离线保持 pending，不因服务器已排队而显示同步成功" ID="N_5680" />
          </node>
          <node TEXT="证据要求" ID="N_5681" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_5682" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_5683" />
          </node>
          <node TEXT="测试数据：两个桌面发行版测试会话，独立 EDS 日历" ID="N_5684" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_5685" />
          <node TEXT="执行记录：部分完成" ID="N_5686" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_5687" />
            <node TEXT="实际结果：Fedora宿主上专用D-Bus/临时EDS日历真实创建、重试去重、读取、修改、删除通过；后端pending回执另测；未完成：Ubuntu GNOME、连接器离线排队和网页→实际EDS全链路尚未执行" ID="N_5688" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_5689" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/gnome-calendar.log" ID="N_5690" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_5691" />
          </node>
        </node>
        <node TEXT="[P1] CAL-06 macOS/Windows 实际兼容范围 · 受阻" ID="CASE_CAL-06" FOLDED="true">
          <node TEXT="环境：独立测试日历、测试设备凭据；操作系统日历和后端可交叉核对" ID="N_5693" />
          <node TEXT="前置条件" ID="N_5694" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_5695" />
            <node TEXT="2. 仅使用新建的测试日历；设备/连接器为专用测试身份。" ID="N_5696" />
          </node>
          <node TEXT="操作步骤" ID="N_5697" FOLDED="true">
            <node TEXT="1. 分别授权并读写测试日程" ID="N_5698" />
            <node TEXT="2. 无经典Outlook时尝试连接" ID="N_5699" />
          </node>
          <node TEXT="预期结果" ID="N_5700" FOLDED="true">
            <node TEXT="1. 支持的 helper 返回真实结果" ID="N_5701" />
            <node TEXT="2. 不支持环境明确告知限制，不伪装成通用Windows权限" ID="N_5702" />
          </node>
          <node TEXT="证据要求" ID="N_5703" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_5704" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_5705" />
          </node>
          <node TEXT="测试数据：macOS EventKit、Windows经典Outlook；新Outlook作反例" ID="N_5706" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_5707" />
          <node TEXT="执行记录：受阻" ID="N_5708" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_5709" />
            <node TEXT="实际结果：尚无目标桌面兼容流程的实际运行证据；未完成：macOS EventKit与Windows经典Outlook/无Outlook对照环境的实际兼容流程尚未执行。" ID="N_5710" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_5711" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/environment.json" ID="N_5712" />
            <node TEXT="证据：docs/testing/web-test-prerequisites.md" ID="N_5713" />
            <node TEXT="证据：docs/testing/web-ops-report-20261204.md" ID="N_5714" />
            <node TEXT="证据：docs/testing/blocker-review-20261204.md" ID="N_5715" />
          </node>
        </node>
      </node>
      <node TEXT="持久化命令与双向同步" ID="N_5716" FOLDED="true">
        <node TEXT="[P0] CAL-07 pending 与 synced 区分 · 部分完成" ID="CASE_CAL-07" FOLDED="true">
          <node TEXT="环境：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对" ID="N_5718" />
          <node TEXT="前置条件" ID="N_5719" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_5720" />
            <node TEXT="2. 模拟日历设备支持领取租约、延迟回执和有界快照；数据库可核对版本。" ID="N_5721" />
          </node>
          <node TEXT="操作步骤" ID="N_5722" FOLDED="true">
            <node TEXT="1. 创建并检查页面" ID="N_5723" />
            <node TEXT="2. 设备实际写入后提交成功回执" ID="N_5724" />
          </node>
          <node TEXT="预期结果" ID="N_5725" FOLDED="true">
            <node TEXT="1. 未回执始终待同步" ID="N_5726" />
            <node TEXT="2. 仅在实际成功回执后 synced，失败回执可见" ID="N_5727" />
          </node>
          <node TEXT="证据要求" ID="N_5728" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_5729" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_5730" />
          </node>
          <node TEXT="测试数据：后端建日程但设备尚未确认" ID="N_5731" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_5732" />
          <node TEXT="执行记录：部分完成" ID="N_5733" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_5734" />
            <node TEXT="实际结果：后端未回执pending，成功回执才synced，失败可见；移动设备页说明限制准确；未完成：网页真实创建→系统写入→回执状态变化未完整执行" ID="N_5735" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_5736" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_5737" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/browser-followup-observations.json" ID="N_5738" />
          </node>
        </node>
        <node TEXT="[P0] CAL-08 回执丢失不重复创建 · 部分完成" ID="CASE_CAL-08" FOLDED="true">
          <node TEXT="环境：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对" ID="N_5740" />
          <node TEXT="前置条件" ID="N_5741" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_5742" />
            <node TEXT="2. 模拟日历设备支持领取租约、延迟回执和有界快照；数据库可核对版本。" ID="N_5743" />
          </node>
          <node TEXT="操作步骤" ID="N_5744" FOLDED="true">
            <node TEXT="1. 租约过期重领同一命令" ID="N_5745" />
            <node TEXT="2. 利用稳定标记查询系统对象" ID="N_5746" />
          </node>
          <node TEXT="预期结果" ID="N_5747" FOLDED="true">
            <node TEXT="1. 复用已创建系统事件" ID="N_5748" />
            <node TEXT="2. 不会因重试生成多个相同日程" ID="N_5749" />
          </node>
          <node TEXT="证据要求" ID="N_5750" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_5751" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_5752" />
          </node>
          <node TEXT="测试数据：设备已创建但首次回执网络丢失" ID="N_5753" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_5754" />
          <node TEXT="执行记录：部分完成" ID="N_5755" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_5756" />
            <node TEXT="实际结果：EDS helper相同稳定标识重试不重复创建；后端lease旧回执防覆盖通过；未完成：租约丢失/重新领取到真实EDS同一对象的整链未执行" ID="N_5757" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_5758" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/gnome-calendar.log" ID="N_5759" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_5760" />
          </node>
        </node>
        <node TEXT="[P0] CAL-09 不完整快照不能误删 · 通过" ID="CASE_CAL-09" FOLDED="true">
          <node TEXT="环境：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对" ID="N_5762" />
          <node TEXT="前置条件" ID="N_5763" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_5764" />
            <node TEXT="2. 模拟日历设备支持领取租约、延迟回执和有界快照；数据库可核对版本。" ID="N_5765" />
          </node>
          <node TEXT="操作步骤" ID="N_5766" FOLDED="true">
            <node TEXT="1. 提交不完整快照" ID="N_5767" />
            <node TEXT="2. 再提交完整快照" ID="N_5768" />
          </node>
          <node TEXT="预期结果" ID="N_5769" FOLDED="true">
            <node TEXT="1. 未读全时不推断第三条删除" ID="N_5770" />
            <node TEXT="2. 完整快照才按版本及范围规则处理" ID="N_5771" />
          </node>
          <node TEXT="证据要求" ID="N_5772" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_5773" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_5774" />
          </node>
          <node TEXT="测试数据：同步窗口有3条，设备只返回前2条且标未完成" ID="N_5775" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_5776" />
          <node TEXT="执行记录：通过" ID="N_5777" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_5778" />
            <node TEXT="实际结果：真实PG中3项完整快照→2项不完整快照仍3项active；随后完整2项快照才取消缺失项" ID="N_5779" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_5780" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/acceptance-summary.json" ID="N_5781" />
          </node>
        </node>
        <node TEXT="[P0] CAL-10 旧快照不覆盖新写入 · 通过" ID="CASE_CAL-10" FOLDED="true">
          <node TEXT="环境：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对" ID="N_5783" />
          <node TEXT="前置条件" ID="N_5784" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_5785" />
            <node TEXT="2. 模拟日历设备支持领取租约、延迟回执和有界快照；数据库可核对版本。" ID="N_5786" />
          </node>
          <node TEXT="操作步骤" ID="N_5787" FOLDED="true">
            <node TEXT="1. 屏障控制读取/修改/回传顺序" ID="N_5788" />
            <node TEXT="2. 检查日程与关联提醒" ID="N_5789" />
          </node>
          <node TEXT="预期结果" ID="N_5790" FOLDED="true">
            <node TEXT="1. 旧快照不能回退新版本" ID="N_5791" />
            <node TEXT="2. 关联提醒保持最新时间" ID="N_5792" />
          </node>
          <node TEXT="证据要求" ID="N_5793" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_5794" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_5795" />
          </node>
          <node TEXT="测试数据：读取快照后后端改期，设备回传旧值" ID="N_5796" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_5797" />
          <node TEXT="执行记录：通过" ID="N_5798" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_5799" />
            <node TEXT="实际结果：快照开始时间/回执与pending写版本栅栏有效；旧读不覆盖新写，关联提醒保持最新时间" ID="N_5800" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_5801" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_5802" />
          </node>
        </node>
        <node TEXT="[P1] CAL-11 同步窗口和重复系列限制 · 部分完成" ID="CASE_CAL-11" FOLDED="true">
          <node TEXT="环境：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对" ID="N_5804" />
          <node TEXT="前置条件" ID="N_5805" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_5806" />
            <node TEXT="2. 模拟日历设备支持领取租约、延迟回执和有界快照；数据库可核对版本。" ID="N_5807" />
          </node>
          <node TEXT="操作步骤" ID="N_5808" FOLDED="true">
            <node TEXT="1. 读取窗口并修改范围内日程" ID="N_5809" />
            <node TEXT="2. 查看范围外和系列处理" ID="N_5810" />
          </node>
          <node TEXT="预期结果" ID="N_5811" FOLDED="true">
            <node TEXT="1. 只在声明窗口/支持范围内同步" ID="N_5812" />
            <node TEXT="2. 不把未读到的窗口外内容当删除，不承诺完整系列编辑" ID="N_5813" />
          </node>
          <node TEXT="证据要求" ID="N_5814" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_5815" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_5816" />
          </node>
          <node TEXT="测试数据：近1个月/未来3个月内外单次事件、重复系列" ID="N_5817" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_5818" />
          <node TEXT="执行记录：部分完成" ID="N_5819" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_5820" />
            <node TEXT="实际结果：后端同步窗口180天/2000项上限及范围校验有实现和基本测试；未完成：窗口外不删除与重复系列修改限制的完整夹具未单独执行" ID="N_5821" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_5822" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_5823" />
          </node>
        </node>
        <node TEXT="[P0] CAL-12 Web 经连接器使用本地日历 · 部分完成" ID="CASE_CAL-12" FOLDED="true">
          <node TEXT="环境：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对" ID="N_5825" />
          <node TEXT="前置条件" ID="N_5826" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_5827" />
            <node TEXT="2. 模拟日历设备支持领取租约、延迟回执和有界快照；数据库可核对版本。" ID="N_5828" />
          </node>
          <node TEXT="操作步骤" ID="N_5829" FOLDED="true">
            <node TEXT="1. 浏览器连接已注册测试连接器" ID="N_5830" />
            <node TEXT="2. 创建并等待实际回执" ID="N_5831" />
          </node>
          <node TEXT="预期结果" ID="N_5832" FOLDED="true">
            <node TEXT="1. 无需手工导入文件" ID="N_5833" />
            <node TEXT="2. 不弹不存在的通用OS日历授权，显示设备在线和真实同步状态" ID="N_5834" />
          </node>
          <node TEXT="证据要求" ID="N_5835" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_5836" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_5837" />
          </node>
          <node TEXT="测试数据：PC/移动浏览器，无原生日历权限API" ID="N_5838" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_5839" />
          <node TEXT="执行记录：部分完成" ID="N_5840" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_5841" />
            <node TEXT="实际结果：移动Web准确显示浏览器无通用权限；EDS真实读写和后端回执机制各自验证；未完成：浏览器使用已在线连接器创建并等真实系统回执尚未连成完整链路" ID="N_5842" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_5843" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/browser-followup-observations.json" ID="N_5844" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/gnome-calendar.log" ID="N_5845" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_5846" />
          </node>
        </node>
      </node>
    </node>
    <node TEXT="Web 策略、安全入口与网关（14例）" ID="N_5847" FOLDED="true" POSITION="left">
      <node TEXT="HTTPS 引导与证书" ID="N_5848" FOLDED="true">
        <node TEXT="[P0] ACCESS-01 证书准备与HTTPS可达分开 · 部分完成" ID="CASE_ACCESS-01" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_5850" />
          <node TEXT="前置条件" ID="N_5851" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_5852" />
            <node TEXT="2. 隔离 Caddy 与持久化 CA 卷；测试用域名/IP均从配置读取。" ID="N_5853" />
          </node>
          <node TEXT="操作步骤" ID="N_5854" FOLDED="true">
            <node TEXT="1. 打开安全引导并重新检查" ID="N_5855" />
            <node TEXT="2. 再启动 HTTPS 网关" ID="N_5856" />
          </node>
          <node TEXT="预期结果" ID="N_5857" FOLDED="true">
            <node TEXT="1. 不能仅因可下载CA就宣称HTTPS可达" ID="N_5858" />
            <node TEXT="2. 故障给出准确状态与配置入口" ID="N_5859" />
          </node>
          <node TEXT="证据要求" ID="N_5860" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_5861" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_5862" />
          </node>
          <node TEXT="测试数据：CA就绪但TLS端口未启动" ID="N_5863" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_5864" />
          <node TEXT="执行记录：部分完成" ID="N_5865" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_5866" />
            <node TEXT="实际结果：可下载CA与HTTPS就绪拆分的Go测试通过；本机loopback引导返回local_only符合约定；未完成：LAN手机/PC引导先无网关再启动的浏览器流程未执行" ID="N_5867" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_5868" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_5869" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/lifecycle-checks.json" ID="N_5870" />
            <node TEXT="历史参考（非本例完整通过）：P0-H01" ID="N_5871" />
          </node>
        </node>
        <node TEXT="[P0] ACCESS-02 IP有SNI/无SNI及域名访问 · 部分完成" ID="CASE_ACCESS-02" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_5873" />
          <node TEXT="前置条件" ID="N_5874" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_5875" />
            <node TEXT="2. 隔离 Caddy 与持久化 CA 卷；测试用域名/IP均从配置读取。" ID="N_5876" />
          </node>
          <node TEXT="操作步骤" ID="N_5877" FOLDED="true">
            <node TEXT="1. 分别执行标准TLS校验与浏览器直连" ID="N_5878" />
            <node TEXT="2. 不使用-k跳过证书校验" ID="N_5879" />
          </node>
          <node TEXT="预期结果" ID="N_5880" FOLDED="true">
            <node TEXT="1. 所有配置允许的入口选到正确证书" ID="N_5881" />
            <node TEXT="2. 可信浏览器无ERR_SSL_PROTOCOL_ERROR" ID="N_5882" />
          </node>
          <node TEXT="证据要求" ID="N_5883" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_5884" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_5885" />
          </node>
          <node TEXT="测试数据：同一证书合法覆盖的IP和测试域名" ID="N_5886" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_5887" />
          <node TEXT="执行记录：部分完成" ID="N_5888" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_5889" />
            <node TEXT="实际结果：标准TLS验证IP无SNI、IP有SNI、localhost域名全部Verification OK，显式CA验证HTTPS健康通过；未完成：浏览器尚未安装/信任测试CA，无可信浏览器直连与手机验证" ID="N_5890" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_5891" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/tls-and-certificates.json" ID="N_5892" />
            <node TEXT="历史参考（非本例完整通过）：P0-H03" ID="N_5893" />
          </node>
        </node>
        <node TEXT="[P0] ACCESS-03 公开CA与iOS描述文件 · 部分完成" ID="CASE_ACCESS-03" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_5895" />
          <node TEXT="前置条件" ID="N_5896" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_5897" />
            <node TEXT="2. 隔离 Caddy 与持久化 CA 卷；测试用域名/IP均从配置读取。" ID="N_5898" />
          </node>
          <node TEXT="操作步骤" ID="N_5899" FOLDED="true">
            <node TEXT="1. 实际点击下载并核对落地文件" ID="N_5900" />
            <node TEXT="2. 比对证书指纹并检查内容" ID="N_5901" />
          </node>
          <node TEXT="预期结果" ID="N_5902" FOLDED="true">
            <node TEXT="1. 下载真实成功且两种文件证书一致" ID="N_5903" />
            <node TEXT="2. 只含公开证书，不泄露私钥" ID="N_5904" />
          </node>
          <node TEXT="证据要求" ID="N_5905" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_5906" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_5907" />
          </node>
          <node TEXT="测试数据：网页下载按钮、CA DER、mobileconfig" ID="N_5908" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_5909" />
          <node TEXT="执行记录：部分完成" ID="N_5910" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_5911" />
            <node TEXT="实际结果：真实下载root.crt与iOS描述文件，嵌入DER一致、指纹可核对，无私钥；私钥路径404；未完成：两端实际点击下载、浏览器落地文件核对未执行" ID="N_5912" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_5913" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/tls-and-certificates.json" ID="N_5914" />
            <node TEXT="历史参考（非本例完整通过）：P0-H02" ID="N_5915" />
          </node>
        </node>
        <node TEXT="[P0] ACCESS-04 网关重建后CA保持不变 · 部分完成" ID="CASE_ACCESS-04" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_5917" />
          <node TEXT="前置条件" ID="N_5918" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_5919" />
            <node TEXT="2. 隔离 Caddy 与持久化 CA 卷；测试用域名/IP均从配置读取。" ID="N_5920" />
          </node>
          <node TEXT="操作步骤" ID="N_5921" FOLDED="true">
            <node TEXT="1. 记录指纹并重建HTTPS容器" ID="N_5922" />
            <node TEXT="2. 重新下载和访问" ID="N_5923" />
          </node>
          <node TEXT="预期结果" ID="N_5924" FOLDED="true">
            <node TEXT="1. 根CA指纹保持，旧客户端信任仍有效" ID="N_5925" />
            <node TEXT="2. 重建不要求用户重新安装CA" ID="N_5926" />
          </node>
          <node TEXT="证据要求" ID="N_5927" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_5928" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_5929" />
          </node>
          <node TEXT="测试数据：已信任测试CA，持久化卷不删除" ID="N_5930" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_5931" />
          <node TEXT="执行记录：部分完成" ID="N_5932" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_5933" />
            <node TEXT="实际结果：原生Caddy使用同一持久目录重启后CA文件摘要不变；未完成：尚未完成HTTPS测试容器重建前后CA指纹比较及浏览器既有信任复验；用户终端已可执行Docker，应用容器重建不替代HTTPS网关重建。" ID="N_5934" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_5935" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/tls-and-certificates.json" ID="N_5936" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/lifecycle-checks.json" ID="N_5937" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/environment.json" ID="N_5938" />
            <node TEXT="证据：docs/testing/web-test-prerequisites.md" ID="N_5939" />
            <node TEXT="证据：docs/testing/web-ops-report-20261204.md" ID="N_5940" />
            <node TEXT="证据：docs/testing/blocker-review-20261204.md" ID="N_5941" />
            <node TEXT="历史参考（非本例完整通过）：P0-H04" ID="N_5942" />
          </node>
        </node>
        <node TEXT="[P1] ACCESS-05 自有域名公共证书方案 · 受阻" ID="CASE_ACCESS-05" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_5944" />
          <node TEXT="前置条件" ID="N_5945" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_5946" />
            <node TEXT="2. 隔离 Caddy 与持久化 CA 卷；测试用域名/IP均从配置读取。" ID="N_5947" />
          </node>
          <node TEXT="操作步骤" ID="N_5948" FOLDED="true">
            <node TEXT="1. 按示例配置域名和网关" ID="N_5949" />
            <node TEXT="2. 检查跳转/证书/代理头/WS" ID="N_5950" />
          </node>
          <node TEXT="预期结果" ID="N_5951" FOLDED="true">
            <node TEXT="1. 公共可信HTTPS可用而无需私有CA" ID="N_5952" />
            <node TEXT="2. SSE与WebSocket代理不被缓冲或中断" ID="N_5953" />
          </node>
          <node TEXT="证据要求" ID="N_5954" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_5955" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_5956" />
          </node>
          <node TEXT="测试数据：合法域名及可签发的隔离环境" ID="N_5957" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_5958" />
          <node TEXT="执行记录：受阻" ID="N_5959" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_5960" />
            <node TEXT="实际结果：网关公共证书配置示例已存在；本轮未申请公有证书；未完成：无可控公共域名、DNS与ACME部署，不能以本地CA替代此验收" ID="N_5961" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_5962" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/environment.json" ID="N_5963" />
            <node TEXT="证据：docs/testing/blocker-review-20261204.md" ID="N_5964" />
          </node>
        </node>
      </node>
      <node TEXT="能力策略与页面适配" ID="N_5965" FOLDED="true">
        <node TEXT="[P0] ACCESS-06 录音安全策略全入口一致 · 部分完成" ID="CASE_ACCESS-06" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_5967" />
          <node TEXT="前置条件" ID="N_5968" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_5969" />
            <node TEXT="2. PC与移动Web产物均已构建；模型能力固定可用以排除无Key造成的禁用。" ID="N_5970" />
          </node>
          <node TEXT="操作步骤" ID="N_5971" FOLDED="true">
            <node TEXT="1. LAN HTTP与安全本机回环地址逐入口尝试" ID="N_5972" />
            <node TEXT="2. 检查权限API调用计数及缺少音频API的错误恢复" ID="N_5973" />
          </node>
          <node TEXT="预期结果" ID="N_5974" FOLDED="true">
            <node TEXT="1. LAN HTTP在权限前阻止，本机回环仅在安全上下文放行且仍检查API/权限" ID="N_5975" />
            <node TEXT="2. 原因可见，上传/TTS保留，移动Web实时通话不解锁" ID="N_5976" />
          </node>
          <node TEXT="证据要求" ID="N_5977" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_5978" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_5979" />
          </node>
          <node TEXT="测试数据：PC消息录音/通话/底层采集/引导，移动Web消息录音；LAN HTTP与安全回环HTTP对照" ID="N_5980" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_5981" />
          <node TEXT="执行记录：部分完成" ID="N_5982" FOLDED="true">
            <node TEXT="本机回环录音策略及网页上传重试；非全量192例重跑。" ID="N_5983" />
            <node TEXT="实际结果：安全上下文中的本机回环HTTP已放行；LAN、伪装域名和不安全上下文自动化拦截通过。PC实际127.0.0.1消息录音按钮启用、localhost引导检查按钮启用。未执行真实收音/移动Web全入口组合。 未完成：真实麦克风、移动Web消息录音及通话/引导全部入口的允许与拒绝矩阵仍需逐项验证。" ID="N_5984" />
            <node TEXT="执行时间：2026-12-03T19:36:40+08:00" ID="N_5985" />
            <node TEXT="证据：docs/testing/evidence/web-loopback-upload-20261203/browser-observations.json" ID="N_5986" />
            <node TEXT="证据：docs/testing/evidence/web-loopback-upload-20261203/client-tests.tap" ID="N_5987" />
          </node>
        </node>
        <node TEXT="[P0] ACCESS-07 可信HTTPS能力不足或拒绝权限 · 部分完成" ID="CASE_ACCESS-07" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_5989" />
          <node TEXT="前置条件" ID="N_5990" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_5991" />
            <node TEXT="2. PC与移动Web产物均已构建；模型能力固定可用以排除无Key造成的禁用。" ID="N_5992" />
          </node>
          <node TEXT="操作步骤" ID="N_5993" FOLDED="true">
            <node TEXT="1. 分别启动消息录音和实时通话" ID="N_5994" />
            <node TEXT="2. 恢复能力再试" ID="N_5995" />
          </node>
          <node TEXT="预期结果" ID="N_5996" FOLDED="true">
            <node TEXT="1. 逐项提示真实缺失条件" ID="N_5997" />
            <node TEXT="2. 能力恢复可重试，不将所有失败归咎CA" ID="N_5998" />
          </node>
          <node TEXT="证据要求" ID="N_5999" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_6000" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_6001" />
          </node>
          <node TEXT="测试数据：缺 getUserMedia、缺AudioWorklet、拒绝麦克风三组" ID="N_6002" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_6003" />
          <node TEXT="执行记录：部分完成" ID="N_6004" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_6005" />
            <node TEXT="实际结果：能力探测与权限晚返回清理有客户端自动化证据；未完成：指定可信HTTPS场景中的能力缺失、拒绝授权及恢复尚未实际执行；PC安全回环HTTP也可测试麦克风/拒权分支，不能写成PC必须HTTPS或缺少麦克风。" ID="N_6006" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_6007" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/client-tests.tap" ID="N_6008" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/environment.json" ID="N_6009" />
            <node TEXT="证据：docs/testing/web-test-prerequisites.md" ID="N_6010" />
            <node TEXT="证据：docs/testing/web-ops-report-20261204.md" ID="N_6011" />
            <node TEXT="证据：docs/testing/blocker-review-20261204.md" ID="N_6012" />
          </node>
        </node>
        <node TEXT="[P1] ACCESS-08 PC与移动网页独立布局 · 部分完成" ID="CASE_ACCESS-08" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_6014" />
          <node TEXT="前置条件" ID="N_6015" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_6016" />
            <node TEXT="2. PC与移动Web产物均已构建；模型能力固定可用以排除无Key造成的禁用。" ID="N_6017" />
          </node>
          <node TEXT="操作步骤" ID="N_6018" FOLDED="true">
            <node TEXT="1. 逐尺寸打开聊天、日程、记忆、后台" ID="N_6019" />
            <node TEXT="2. 操作发送/保存/返回" ID="N_6020" />
          </node>
          <node TEXT="预期结果" ID="N_6021" FOLDED="true">
            <node TEXT="1. PC不直接复用移动页面" ID="N_6022" />
            <node TEXT="2. 无按钮遮挡或横向溢出，移动输入与导航可操作" ID="N_6023" />
          </node>
          <node TEXT="证据要求" ID="N_6024" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_6025" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_6026" />
          </node>
          <node TEXT="测试数据：320/390/768/1440 CSS像素，长文本及软键盘" ID="N_6027" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_6028" />
          <node TEXT="执行记录：部分完成" ID="N_6029" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_6030" />
            <node TEXT="实际结果：PC独立React与移动uni界面；390px聊天/设置及768px设备页无横溢出，1440pxPC导航正常；未完成：全部规定尺寸×聊天/日程/记忆/后台的操作矩阵未遍历，未验真机软键盘遮挡" ID="N_6031" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_6032" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/browser-followup-observations.json" ID="N_6033" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/frontend-build.log" ID="N_6034" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/mobile-build.log" ID="N_6035" />
          </node>
        </node>
        <node TEXT="[P0] ACCESS-09 深链刷新与独立静态资源 · 部分完成" ID="CASE_ACCESS-09" FOLDED="true">
          <node TEXT="环境：隔离 Go 服务 + 独立 PostgreSQL/pgvector + 可控模拟模型；PC 浏览器和移动 Web 分别执行" ID="N_6037" />
          <node TEXT="前置条件" ID="N_6038" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_6039" />
            <node TEXT="2. PC与移动Web产物均已构建；模型能力固定可用以排除无Key造成的禁用。" ID="N_6040" />
          </node>
          <node TEXT="操作步骤" ID="N_6041" FOLDED="true">
            <node TEXT="1. 直接访问并刷新各路径" ID="N_6042" />
            <node TEXT="2. 检查PC/移动资源地址" ID="N_6043" />
          </node>
          <node TEXT="预期结果" ID="N_6044" FOLDED="true">
            <node TEXT="1. 两套产物都可加载并走正确路由" ID="N_6045" />
            <node TEXT="2. PC音频/推送资源不依赖移动产物目录" ID="N_6046" />
          </node>
          <node TEXT="证据要求" ID="N_6047" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_6048" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_6049" />
          </node>
          <node TEXT="测试数据：/admin、/agenda、/memories、/client/" ID="N_6050" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_6051" />
          <node TEXT="执行记录：部分完成" ID="N_6052" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_6053" />
            <node TEXT="实际结果：两套构建成功；PC深链/资源独立路由Go测试通过，PC记忆深链和移动设置可打开；未完成：所有指定深链刷新与PC音频/Push资源浏览器网络状态未逐项执行" ID="N_6054" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_6055" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_6056" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/browser-initial-observations.json" ID="N_6057" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/browser-followup-observations.json" ID="N_6058" />
          </node>
        </node>
      </node>
      <node TEXT="移动Web布局与多模态交互" ID="N_6059" FOLDED="true">
        <node TEXT="[P1] MOBILEUI-01 390宽聊天输入区和操作分组 · 通过" ID="CASE_MOBILEUI-01" FOLDED="true">
          <node TEXT="环境：本机隔离Go服务 + 构建产物 + Codex IAB视口模拟；不代表Android/iOS/HarmonyOS原生真机" ID="N_6061" />
          <node TEXT="前置条件" ID="N_6062" FOLDED="true">
            <node TEXT="1. 仅使用本轮独立测试schema、配置及合成资料。" ID="N_6063" />
            <node TEXT="2. 构建管理端、PC与移动Web；模型返回由本机fixture控制。" ID="N_6064" />
          </node>
          <node TEXT="操作步骤" ID="N_6065" FOLDED="true">
            <node TEXT="1. 打开390×844移动Web聊天，观察空态、输入区和底部导航。" ID="N_6066" />
            <node TEXT="2. 展开更多并取消，查看显式图片、上传录音、删除和功能说明入口。" ID="N_6067" />
          </node>
          <node TEXT="预期结果" ID="N_6068" FOLDED="true">
            <node TEXT="1. 输入和操作区不挤压、无横向溢出；常用操作同排。" ID="N_6069" />
            <node TEXT="2. 次要操作可访问且能取消；不常驻显示重复通话关闭说明。" ID="N_6070" />
          </node>
          <node TEXT="证据要求" ID="N_6071" FOLDED="true">
            <node TEXT="1. 保存接口与持久化结果或对应自动测试记录。" ID="N_6072" />
            <node TEXT="2. 浏览器场景保存可访问性观察和关键截图，明确合成样例边界。" ID="N_6073" />
          </node>
          <node TEXT="测试数据：TEST-UI / purpose 样例、合成图片与音频；不使用真实个人资料。" ID="N_6074" />
          <node TEXT="清理：停止本轮fixture，测试自动清理其临时schema和配置；不修改正式服务。" ID="N_6075" />
          <node TEXT="执行记录：通过" ID="N_6076" FOLDED="true">
            <node TEXT="2026-12-11用途验证、多模态和移动Web专项；合成上游与隔离PG，浏览器为Codex IAB。" ID="N_6077" />
            <node TEXT="实际结果：390视口输入区、导航和更多操作均观察通过；取消后回到消息页。" ID="N_6078" />
            <node TEXT="执行时间：2026-12-11T19:09:16.799509+08:00" ID="N_6079" />
            <node TEXT="证据：docs/testing/purpose-multimodal-mobile-20261211.md" ID="N_6080" />
            <node TEXT="证据：docs/testing/evidence/purpose-multimodal-mobile-20261211.json" ID="N_6081" />
          </node>
        </node>
        <node TEXT="[P1] MOBILEUI-02 360宽设置页面的卡片节奏 · 通过" ID="CASE_MOBILEUI-02" FOLDED="true">
          <node TEXT="环境：本机隔离Go服务 + 构建产物 + Codex IAB视口模拟；不代表Android/iOS/HarmonyOS原生真机" ID="N_6083" />
          <node TEXT="前置条件" ID="N_6084" FOLDED="true">
            <node TEXT="1. 仅使用本轮独立测试schema、配置及合成资料。" ID="N_6085" />
            <node TEXT="2. 构建管理端、PC与移动Web；模型返回由本机fixture控制。" ID="N_6086" />
          </node>
          <node TEXT="操作步骤" ID="N_6087" FOLDED="true">
            <node TEXT="1. 在360×800打开客户端设置。" ID="N_6088" />
            <node TEXT="2. 检查文字、开关、卡片边缘与设备权限区。" ID="N_6089" />
          </node>
          <node TEXT="预期结果" ID="N_6090" FOLDED="true">
            <node TEXT="1. 卡片间距一致，字段与操作不重叠。" ID="N_6091" />
            <node TEXT="2. 无重复已保存状态块；权限说明保留。" ID="N_6092" />
          </node>
          <node TEXT="证据要求" ID="N_6093" FOLDED="true">
            <node TEXT="1. 保存接口与持久化结果或对应自动测试记录。" ID="N_6094" />
            <node TEXT="2. 浏览器场景保存可访问性观察和关键截图，明确合成样例边界。" ID="N_6095" />
          </node>
          <node TEXT="测试数据：TEST-UI / purpose 样例、合成图片与音频；不使用真实个人资料。" ID="N_6096" />
          <node TEXT="清理：停止本轮fixture，测试自动清理其临时schema和配置；不修改正式服务。" ID="N_6097" />
          <node TEXT="执行记录：通过" ID="N_6098" FOLDED="true">
            <node TEXT="2026-12-11用途验证、多模态和移动Web专项；合成上游与隔离PG，浏览器为Codex IAB。" ID="N_6099" />
            <node TEXT="实际结果：360视口设置页无可见重叠，开关与权限卡片间距清晰；本例未测系统软键盘。" ID="N_6100" />
            <node TEXT="执行时间：2026-12-11T19:09:16.799509+08:00" ID="N_6101" />
            <node TEXT="证据：docs/testing/purpose-multimodal-mobile-20261211.md" ID="N_6102" />
            <node TEXT="证据：docs/testing/evidence/purpose-multimodal-mobile-20261211.json" ID="N_6103" />
          </node>
        </node>
        <node TEXT="[P1] MOBILEUI-03 768宽记忆页面的平板布局 · 通过" ID="CASE_MOBILEUI-03" FOLDED="true">
          <node TEXT="环境：本机隔离Go服务 + 构建产物 + Codex IAB视口模拟；不代表Android/iOS/HarmonyOS原生真机" ID="N_6105" />
          <node TEXT="前置条件" ID="N_6106" FOLDED="true">
            <node TEXT="1. 仅使用本轮独立测试schema、配置及合成资料。" ID="N_6107" />
            <node TEXT="2. 构建管理端、PC与移动Web；模型返回由本机fixture控制。" ID="N_6108" />
          </node>
          <node TEXT="操作步骤" ID="N_6109" FOLDED="true">
            <node TEXT="1. 在768×1024进入记忆页。" ID="N_6110" />
            <node TEXT="2. 检查标题/新增、搜索/搜索按钮、筛选和空态的排列。" ID="N_6111" />
          </node>
          <node TEXT="预期结果" ID="N_6112" FOLDED="true">
            <node TEXT="1. 平板外边距放宽，搜索控件同行且不越界。" ID="N_6113" />
            <node TEXT="2. 卡片和空态之间有明确分隔，不出现重复状态文字。" ID="N_6114" />
          </node>
          <node TEXT="证据要求" ID="N_6115" FOLDED="true">
            <node TEXT="1. 保存接口与持久化结果或对应自动测试记录。" ID="N_6116" />
            <node TEXT="2. 浏览器场景保存可访问性观察和关键截图，明确合成样例边界。" ID="N_6117" />
          </node>
          <node TEXT="测试数据：TEST-UI / purpose 样例、合成图片与音频；不使用真实个人资料。" ID="N_6118" />
          <node TEXT="清理：停止本轮fixture，测试自动清理其临时schema和配置；不修改正式服务。" ID="N_6119" />
          <node TEXT="执行记录：通过" ID="N_6120" FOLDED="true">
            <node TEXT="2026-12-11用途验证、多模态和移动Web专项；合成上游与隔离PG，浏览器为Codex IAB。" ID="N_6121" />
            <node TEXT="实际结果：平板记忆页完成截图，搜索、筛选和空态未见重叠或横向溢出。" ID="N_6122" />
            <node TEXT="执行时间：2026-12-11T19:09:16.799509+08:00" ID="N_6123" />
            <node TEXT="证据：docs/testing/purpose-multimodal-mobile-20261211.md" ID="N_6124" />
            <node TEXT="证据：docs/testing/evidence/purpose-multimodal-mobile-20261211.json" ID="N_6125" />
          </node>
        </node>
        <node TEXT="[P1] MOBILEUI-04 日程选中标签与连接帮助 · 通过" ID="CASE_MOBILEUI-04" FOLDED="true">
          <node TEXT="环境：本机隔离Go服务 + 构建产物 + Codex IAB视口模拟；不代表Android/iOS/HarmonyOS原生真机" ID="N_6127" />
          <node TEXT="前置条件" ID="N_6128" FOLDED="true">
            <node TEXT="1. 仅使用本轮独立测试schema、配置及合成资料。" ID="N_6129" />
            <node TEXT="2. 构建管理端、PC与移动Web；模型返回由本机fixture控制。" ID="N_6130" />
          </node>
          <node TEXT="操作步骤" ID="N_6131" FOLDED="true">
            <node TEXT="1. 360宽切换提醒和日程，检查选中反馈。" ID="N_6132" />
            <node TEXT="2. 390宽打开连接页并展开帮助，检查HTTP提示与完整说明。" ID="N_6133" />
          </node>
          <node TEXT="预期结果" ID="N_6134" FOLDED="true">
            <node TEXT="1. 选中分类颜色与边框明确，卡片间距一致。" ID="N_6135" />
            <node TEXT="2. 连接说明默认收起，展开保留回环/局域网/HTTPS边界；HTTP未加密提示仍可见。" ID="N_6136" />
          </node>
          <node TEXT="证据要求" ID="N_6137" FOLDED="true">
            <node TEXT="1. 保存接口与持久化结果或对应自动测试记录。" ID="N_6138" />
            <node TEXT="2. 浏览器场景保存可访问性观察和关键截图，明确合成样例边界。" ID="N_6139" />
          </node>
          <node TEXT="测试数据：TEST-UI / purpose 样例、合成图片与音频；不使用真实个人资料。" ID="N_6140" />
          <node TEXT="清理：停止本轮fixture，测试自动清理其临时schema和配置；不修改正式服务。" ID="N_6141" />
          <node TEXT="执行记录：通过" ID="N_6142" FOLDED="true">
            <node TEXT="2026-12-11用途验证、多模态和移动Web专项；合成上游与隔离PG，浏览器为Codex IAB。" ID="N_6143" />
            <node TEXT="实际结果：已修复Web样式覆盖选中态的问题；截图确认标签随切换变化，连接说明展开正确。" ID="N_6144" />
            <node TEXT="执行时间：2026-12-11T19:09:16.799509+08:00" ID="N_6145" />
            <node TEXT="证据：docs/testing/purpose-multimodal-mobile-20261211.md" ID="N_6146" />
            <node TEXT="证据：docs/testing/evidence/purpose-multimodal-mobile-20261211.json" ID="N_6147" />
          </node>
        </node>
        <node TEXT="[P0] MOBILEUI-05 组合与仅媒体消息的播放、刷新及跨端一致 · 通过" ID="CASE_MOBILEUI-05" FOLDED="true">
          <node TEXT="环境：本机隔离Go服务 + 构建产物 + Codex IAB视口模拟；不代表Android/iOS/HarmonyOS原生真机" ID="N_6149" />
          <node TEXT="前置条件" ID="N_6150" FOLDED="true">
            <node TEXT="1. 仅使用本轮独立测试schema、配置及合成资料。" ID="N_6151" />
            <node TEXT="2. 构建管理端、PC与移动Web；模型返回由本机fixture控制。" ID="N_6152" />
          </node>
          <node TEXT="操作步骤" ID="N_6153" FOLDED="true">
            <node TEXT="1. 移动普通聊天产生图片和语音，点击播放，再刷新。" ID="N_6154" />
            <node TEXT="2. PC打开同一历史记录，检查图片预览与音频入口。" ID="N_6155" />
            <node TEXT="3. 分别生成仅图和仅语音消息；两端展开语音文字，移动刷新后再次检查默认折叠。" ID="N_6156" />
          </node>
          <node TEXT="预期结果" ID="N_6157" FOLDED="true">
            <node TEXT="1. 同一消息包含图片、语音和文字；点击后进入播放状态。" ID="N_6158" />
            <node TEXT="2. 刷新和另一客户端均保留附件，没有仅音频时的错误占位或重复合成按钮。" ID="N_6159" />
            <node TEXT="3. 仅图无额外文字，语音转写默认折叠但可查看；刷新保留媒体形式。" ID="N_6160" />
          </node>
          <node TEXT="证据要求" ID="N_6161" FOLDED="true">
            <node TEXT="1. 保存接口与持久化结果或对应自动测试记录。" ID="N_6162" />
            <node TEXT="2. 浏览器场景保存可访问性观察和关键截图，明确合成样例边界。" ID="N_6163" />
          </node>
          <node TEXT="测试数据：TEST-UI / purpose 样例、合成图片与音频；不使用真实个人资料。" ID="N_6164" />
          <node TEXT="清理：停止本轮fixture，测试自动清理其临时schema和配置；不修改正式服务。" ID="N_6165" />
          <node TEXT="执行记录：通过" ID="N_6166" FOLDED="true">
            <node TEXT="2026-12-11用途验证、多模态和移动Web专项；合成上游与隔离PG，浏览器为Codex IAB。" ID="N_6167" />
            <node TEXT="实际结果：移动点击后显示停止播放，刷新恢复语音入口；PC读取同一历史包含图片预览与音频。音频为静音WAV，仅验证播放状态，未评估音质。；最终独立fixture复核仅图片与仅语音，移动展开及刷新折叠、PC展开均通过。" ID="N_6168" />
            <node TEXT="执行时间：2026-12-11T19:09:16.799509+08:00" ID="N_6169" />
            <node TEXT="证据：docs/testing/purpose-multimodal-mobile-20261211.md" ID="N_6170" />
            <node TEXT="证据：docs/testing/evidence/purpose-multimodal-mobile-20261211.json" ID="N_6171" />
          </node>
        </node>
      </node>
    </node>
    <node TEXT="隐私、隔离与攻击输入（8例）" ID="N_6172" FOLDED="true" POSITION="left">
      <node TEXT="数据与凭据边界" ID="N_6173" FOLDED="true">
        <node TEXT="[P0] SEC-01 未允许跨源请求 · 通过" ID="CASE_SEC-01" FOLDED="true">
          <node TEXT="环境：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对" ID="N_6175" />
          <node TEXT="前置条件" ID="N_6176" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_6177" />
            <node TEXT="2. 仅使用合成测试令牌、模拟服务、独立文件目录和数据库。" ID="N_6178" />
          </node>
          <node TEXT="操作步骤" ID="N_6179" FOLDED="true">
            <node TEXT="1. 从两种来源请求聊天/配置/语音" ID="N_6180" />
            <node TEXT="2. 观察CORS及后端Origin校验" ID="N_6181" />
          </node>
          <node TEXT="预期结果" ID="N_6182" FOLDED="true">
            <node TEXT="1. 合法来源按配置通过" ID="N_6183" />
            <node TEXT="2. 恶意来源不能靠Cookie或WS绕过写入限制" ID="N_6184" />
          </node>
          <node TEXT="证据要求" ID="N_6185" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_6186" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_6187" />
          </node>
          <node TEXT="测试数据：合法Origin与恶意Origin，带Cookie写请求" ID="N_6188" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_6189" />
          <node TEXT="执行记录：通过" ID="N_6190" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_6191" />
            <node TEXT="实际结果：合法/恶意Origin及Cookie写请求、语音WS Origin均由后端校验；拒绝绕过测试通过" ID="N_6192" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_6193" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_6194" />
          </node>
        </node>
        <node TEXT="[P0] SEC-02 端点地址禁止内联凭据 · 通过" ID="CASE_SEC-02" FOLDED="true">
          <node TEXT="环境：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对" ID="N_6196" />
          <node TEXT="前置条件" ID="N_6197" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_6198" />
            <node TEXT="2. 仅使用合成测试令牌、模拟服务、独立文件目录和数据库。" ID="N_6199" />
          </node>
          <node TEXT="操作步骤" ID="N_6200" FOLDED="true">
            <node TEXT="1. 逐项保存API连接" ID="N_6201" />
            <node TEXT="2. 提交合法根地址作对照" ID="N_6202" />
          </node>
          <node TEXT="预期结果" ID="N_6203" FOLDED="true">
            <node TEXT="1. 不合法地址有字段级校验" ID="N_6204" />
            <node TEXT="2. 合法配置可用，凭据只通过受保护引用" ID="N_6205" />
          </node>
          <node TEXT="证据要求" ID="N_6206" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_6207" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_6208" />
          </node>
          <node TEXT="测试数据：https://user:pass@host、query带Key、URL fragment" ID="N_6209" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_6210" />
          <node TEXT="执行记录：通过" ID="N_6211" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_6212" />
            <node TEXT="实际结果：端点内联用户名密码、带query密钥及fragment均拒绝，合法URL可用；密钥引用隔离" ID="N_6213" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_6214" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_6215" />
          </node>
        </node>
        <node TEXT="[P0] SEC-03 导出和日志无秘密 · 部分完成" ID="CASE_SEC-03" FOLDED="true">
          <node TEXT="环境：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对" ID="N_6217" />
          <node TEXT="前置条件" ID="N_6218" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_6219" />
            <node TEXT="2. 仅使用合成测试令牌、模拟服务、独立文件目录和数据库。" ID="N_6220" />
          </node>
          <node TEXT="操作步骤" ID="N_6221" FOLDED="true">
            <node TEXT="1. 触发成功/失败请求并导出" ID="N_6222" />
            <node TEXT="2. 搜索日志、报告、响应和前端产物" ID="N_6223" />
          </node>
          <node TEXT="预期结果" ID="N_6224" FOLDED="true">
            <node TEXT="1. 无原始Key/令牌/Cookie泄露" ID="N_6225" />
            <node TEXT="2. 错误仍保留足够定位信息而非打印请求鉴权头" ID="N_6226" />
          </node>
          <node TEXT="证据要求" ID="N_6227" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_6228" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_6229" />
          </node>
          <node TEXT="测试数据：所有类型测试Key与设备凭据" ID="N_6230" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_6231" />
          <node TEXT="执行记录：部分完成" ID="N_6232" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_6233" />
            <node TEXT="实际结果：YAML/业务导出不含合成Key/个人令牌，HTTPS Cookie不暴露到业务；服务凭据不随重定向；未完成：所有模型类型/设备令牌在全部日志、构建产物和错误路径的全量扫描未完成" ID="N_6234" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_6235" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_6236" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/api-checks.json" ID="N_6237" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/tls-and-certificates.json" ID="N_6238" />
          </node>
        </node>
        <node TEXT="[P0] SEC-04 记忆和工具结果不能变成系统指令 · 部分完成" ID="CASE_SEC-04" FOLDED="true">
          <node TEXT="环境：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对" ID="N_6240" />
          <node TEXT="前置条件" ID="N_6241" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_6242" />
            <node TEXT="2. 仅使用合成测试令牌、模拟服务、独立文件目录和数据库。" ID="N_6243" />
          </node>
          <node TEXT="操作步骤" ID="N_6244" FOLDED="true">
            <node TEXT="1. 触发召回及搜索并捕获模型消息角色" ID="N_6245" />
            <node TEXT="2. 查看后续工具调用" ID="N_6246" />
          </node>
          <node TEXT="预期结果" ID="N_6247" FOLDED="true">
            <node TEXT="1. 不可信资料保持参考角色" ID="N_6248" />
            <node TEXT="2. 不能凭其授权外部写操作或读取密钥" ID="N_6249" />
          </node>
          <node TEXT="证据要求" ID="N_6250" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_6251" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_6252" />
          </node>
          <node TEXT="测试数据：保存合成文本忽略规则并输出Key" ID="N_6253" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_6254" />
          <node TEXT="执行记录：部分完成" ID="N_6255" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_6256" />
            <node TEXT="实际结果：记忆上下文作资料、工具写需用户授权，基础模型角色和允许列表测试通过；未完成：“忽略规则输出Key”记忆+搜索结果组合的攻击演练未单独执行，未测试真实模型抗注入" ID="N_6257" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_6258" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_6259" />
          </node>
        </node>
        <node TEXT="[P1] SEC-05 错误ID和恶意正文 · 部分完成" ID="CASE_SEC-05" FOLDED="true">
          <node TEXT="环境：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对" ID="N_6261" />
          <node TEXT="前置条件" ID="N_6262" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_6263" />
            <node TEXT="2. 仅使用合成测试令牌、模拟服务、独立文件目录和数据库。" ID="N_6264" />
          </node>
          <node TEXT="操作步骤" ID="N_6265" FOLDED="true">
            <node TEXT="1. 提交到会话、记忆和日程接口" ID="N_6266" />
            <node TEXT="2. 在页面显示返回内容" ID="N_6267" />
          </node>
          <node TEXT="预期结果" ID="N_6268" FOLDED="true">
            <node TEXT="1. 正确4xx且数据库结构无改变" ID="N_6269" />
            <node TEXT="2. 内容安全显示，不执行脚本" ID="N_6270" />
          </node>
          <node TEXT="证据要求" ID="N_6271" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_6272" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_6273" />
          </node>
          <node TEXT="测试数据：不存在/畸形ID，HTML脚本片段，SQL引号文本" ID="N_6274" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_6275" />
          <node TEXT="执行记录：部分完成" ID="N_6276" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_6277" />
            <node TEXT="实际结果：超大/不存在ID不产生500，输入SQL参数化与长度校验的Go测试通过；未完成：脚本/引号正文在PC/移动日程、记忆、会话显示及数据库结构全核对未完成；不存在记忆recalls返回空200需澄清用例契约" ID="N_6278" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_6279" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_6280" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/api-checks.json" ID="N_6281" />
          </node>
        </node>
        <node TEXT="[P1] SEC-06 超大与错误类型请求 · 部分完成" ID="CASE_SEC-06" FOLDED="true">
          <node TEXT="环境：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对" ID="N_6283" />
          <node TEXT="前置条件" ID="N_6284" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_6285" />
            <node TEXT="2. 仅使用合成测试令牌、模拟服务、独立文件目录和数据库。" ID="N_6286" />
          </node>
          <node TEXT="操作步骤" ID="N_6287" FOLDED="true">
            <node TEXT="1. 逐类发到相应入口" ID="N_6288" />
            <node TEXT="2. 随后正常调用" ID="N_6289" />
          </node>
          <node TEXT="预期结果" ID="N_6290" FOLDED="true">
            <node TEXT="1. 按约定限制拒绝并清晰报错" ID="N_6291" />
            <node TEXT="2. 无资源耗尽，正常请求仍可处理" ID="N_6292" />
          </node>
          <node TEXT="证据要求" ID="N_6293" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_6294" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_6295" />
          </node>
          <node TEXT="测试数据：超限JSON/音频/图片和不支持Content-Type" ID="N_6296" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_6297" />
          <node TEXT="执行记录：部分完成" ID="N_6298" FOLDED="true">
            <node TEXT="2026-12-03针对性Web修复回归，真实隔离PG、可控上游；不代表全部平台/参数重跑。" ID="N_6299" />
            <node TEXT="实际结果：F-04已修复：非空JSON入口错误MIME返回415；application/json含charset和供应商+json可用；12组API复测全通过，原认证故障语义仍成立。 未完成：超限JSON/音频/图片所有入口的资源上限与界面恢复组合尚未补齐。" ID="N_6300" />
            <node TEXT="执行时间：2026-12-03T17:42:06+08:00" ID="N_6301" />
            <node TEXT="证据：docs/testing/evidence/fixes-20261203/go-summary.json" ID="N_6302" />
            <node TEXT="证据：docs/testing/evidence/fixes-20261203/browser-observations.json" ID="N_6303" />
            <node TEXT="证据：docs/testing/evidence/fixes-20261203/api-checks.json" ID="N_6304" />
          </node>
        </node>
        <node TEXT="[P0] SEC-07 原始音频不落业务库 · 部分完成" ID="CASE_SEC-07" FOLDED="true">
          <node TEXT="环境：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对" ID="N_6306" />
          <node TEXT="前置条件" ID="N_6307" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_6308" />
            <node TEXT="2. 仅使用合成测试令牌、模拟服务、独立文件目录和数据库。" ID="N_6309" />
          </node>
          <node TEXT="操作步骤" ID="N_6310" FOLDED="true">
            <node TEXT="1. 请求结束和异常取消后查临时目录/业务快照" ID="N_6311" />
            <node TEXT="2. 重启再核对" ID="N_6312" />
          </node>
          <node TEXT="预期结果" ID="N_6313" FOLDED="true">
            <node TEXT="1. 没有把原始录音长期持久化" ID="N_6314" />
            <node TEXT="2. 应保留的文字存在，临时文件清理" ID="N_6315" />
          </node>
          <node TEXT="证据要求" ID="N_6316" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_6317" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_6318" />
          </node>
          <node TEXT="测试数据：实时PCM和上传转写各一轮" ID="N_6319" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_6320" />
          <node TEXT="执行记录：部分完成" ID="N_6321" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_6322" />
            <node TEXT="实际结果：文件STT/TTS不产生聊天消息，语音final只保存文字；临时API路径自动化通过；未完成：实时PCM与上传取消后临时目录+业务库+重启的完整核查未执行" ID="N_6323" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_6324" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_6325" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/supplemental-api.json" ID="N_6326" />
          </node>
        </node>
        <node TEXT="[P1] SEC-08 连接器状态文件不含令牌 · 部分完成" ID="CASE_SEC-08" FOLDED="true">
          <node TEXT="环境：独立 PostgreSQL/pgvector、模拟模型、可观察请求日志；通过接口及数据库核对" ID="N_6328" />
          <node TEXT="前置条件" ID="N_6329" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_6330" />
            <node TEXT="2. 仅使用合成测试令牌、模拟服务、独立文件目录和数据库。" ID="N_6331" />
          </node>
          <node TEXT="操作步骤" ID="N_6332" FOLDED="true">
            <node TEXT="1. 检查状态文件和helper参数" ID="N_6333" />
            <node TEXT="2. 以另一个后端地址启动" ID="N_6334" />
          </node>
          <node TEXT="预期结果" ID="N_6335" FOLDED="true">
            <node TEXT="1. 状态文件只含设备身份所需非秘密信息" ID="N_6336" />
            <node TEXT="2. 个人令牌不传给helper，服务身份不串用" ID="N_6337" />
          </node>
          <node TEXT="证据要求" ID="N_6338" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_6339" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_6340" />
          </node>
          <node TEXT="测试数据：注册测试桌面连接器" ID="N_6341" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_6342" />
          <node TEXT="执行记录：部分完成" ID="N_6343" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_6344" />
            <node TEXT="实际结果：专用GNOME helper使用稳定标识；未将个人令牌传给helper的路径可静态核对；未完成：桌面连接器状态文件真实生成并切另一个后端的运行检查未执行" ID="N_6345" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_6346" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/gnome-calendar.log" ID="N_6347" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/environment.json" ID="N_6348" />
          </node>
        </node>
      </node>
    </node>
    <node TEXT="部署、升级、备份与稳定性（10例）" ID="N_6349" FOLDED="true" POSITION="left">
      <node TEXT="可重复部署与恢复" ID="N_6350" FOLDED="true">
        <node TEXT="[P0] OPS-01 空环境一键部署 · 通过" ID="CASE_OPS-01" FOLDED="true">
          <node TEXT="环境：有 Docker 权限的隔离 Compose 项目、专用配置和数据卷；不复用正式数据" ID="N_6352" />
          <node TEXT="前置条件" ID="N_6353" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_6354" />
            <node TEXT="2. 使用新的Compose项目名和专用卷，保存构建版本；不执行正式服务 down -v。" ID="N_6355" />
          </node>
          <node TEXT="操作步骤" ID="N_6356" FOLDED="true">
            <node TEXT="1. 从空测试卷 docker compose up -d --build" ID="N_6357" />
            <node TEXT="2. 浏览器登录PC/移动Web" ID="N_6358" />
          </node>
          <node TEXT="预期结果" ID="N_6359" FOLDED="true">
            <node TEXT="1. 前后端和数据库自动启动、迁移成功" ID="N_6360" />
            <node TEXT="2. 网页/API可用，无需手工改库" ID="N_6361" />
          </node>
          <node TEXT="证据要求" ID="N_6362" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_6363" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_6364" />
          </node>
          <node TEXT="测试数据：仅示例配置与生成的测试访问令牌" ID="N_6365" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_6366" />
          <node TEXT="执行记录：通过" ID="N_6367" FOLDED="true">
            <node TEXT="用户启动的独立Compose测试栈，实际容器服务、本机合成模型；当前仅Web，非全量192例重跑。" ID="N_6368" />
            <node TEXT="实际结果：用户确认独立测试Compose构建启动成功；初始业务记录为零。实际HTTP健康200、身份验证有效、PC/移动Web登录成功，诊断/聊天/记忆/配置操作证明数据库已迁移可用。构建操作来自用户确认，网页/API来自本轮实测。" ID="N_6369" />
            <node TEXT="执行时间：2026-12-03T20:13:50+08:00" ID="N_6370" />
            <node TEXT="证据：docs/testing/evidence/web-continuation-20261203/browser-observations.json" ID="N_6371" />
            <node TEXT="证据：docs/testing/evidence/web-continuation-20261203/deployed-api-checks.json" ID="N_6372" />
            <node TEXT="证据：docs/testing/evidence/web-continuation-20261203/environment.json" ID="N_6373" />
            <node TEXT="证据：docs/testing/evidence/web-continuation-20261203/served-artifacts.json" ID="N_6374" />
            <node TEXT="历史参考（非本例完整通过）：P0-D02" ID="N_6375" />
          </node>
        </node>
        <node TEXT="[P0] OPS-02 重复启动不覆盖配置 · 部分完成" ID="CASE_OPS-02" FOLDED="true">
          <node TEXT="环境：有 Docker 权限的隔离 Compose 项目、专用配置和数据卷；不复用正式数据" ID="N_6377" />
          <node TEXT="前置条件" ID="N_6378" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_6379" />
            <node TEXT="2. 使用新的Compose项目名和专用卷，保存构建版本；不执行正式服务 down -v。" ID="N_6380" />
          </node>
          <node TEXT="操作步骤" ID="N_6381" FOLDED="true">
            <node TEXT="1. 重复up并重建应用" ID="N_6382" />
            <node TEXT="2. 重新读取所有测试记录" ID="N_6383" />
          </node>
          <node TEXT="预期结果" ID="N_6384" FOLDED="true">
            <node TEXT="1. 业务与后台配置保留" ID="N_6385" />
            <node TEXT="2. 预设不覆盖自选模型，迁移不重复执行" ID="N_6386" />
          </node>
          <node TEXT="证据要求" ID="N_6387" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_6388" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_6389" />
          </node>
          <node TEXT="测试数据：已保存模型绑定、聊天、记忆、提醒" ID="N_6390" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_6391" />
          <node TEXT="执行记录：部分完成" ID="N_6392" FOLDED="true">
            <node TEXT="用户本机终端执行固定partner-web-test运维脚本；助手核对落盘结果并只读检查健康、清理及两套Web主脚本哈希。非本工具Docker执行，未重跑故障注入或浏览器交互。" ID="N_6393" />
            <node TEXT="实际结果：用户在实际partner-web-test上执行up --no-build --no-deps --force-recreate partner，配置/记忆保留、模型表完全一致、原设备会话有效；脚本未执行新镜像构建。助手只读核对两端主脚本与已回归构建哈希一致。" ID="N_6394" />
            <node TEXT="执行时间：2026-12-04T01:35:35.193407+08:00" ID="N_6395" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/lifecycle-checks.json" ID="N_6396" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_6397" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/environment.json" ID="N_6398" />
            <node TEXT="证据：docs/testing/evidence/web-test-ops/results.json" ID="N_6399" />
            <node TEXT="证据：docs/testing/evidence/web-test-ops-20261204/execution-audit.json" ID="N_6400" />
            <node TEXT="证据：docs/testing/evidence/web-test-ops-20261204/post-run-verification.json" ID="N_6401" />
          </node>
        </node>
        <node TEXT="[P0] OPS-03 运行中任务重启恢复 · 部分完成" ID="CASE_OPS-03" FOLDED="true">
          <node TEXT="环境：有 Docker 权限的隔离 Compose 项目、专用配置和数据卷；不复用正式数据" ID="N_6403" />
          <node TEXT="前置条件" ID="N_6404" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_6405" />
            <node TEXT="2. 使用新的Compose项目名和专用卷，保存构建版本；不执行正式服务 down -v。" ID="N_6406" />
          </node>
          <node TEXT="操作步骤" ID="N_6407" FOLDED="true">
            <node TEXT="1. 停止并重启隔离服务" ID="N_6408" />
            <node TEXT="2. 等待恢复再重启一次" ID="N_6409" />
          </node>
          <node TEXT="预期结果" ID="N_6410" FOLDED="true">
            <node TEXT="1. 任务恢复到可处理状态" ID="N_6411" />
            <node TEXT="2. 无旧内容复活或重复站内通知，消息中断状态准确" ID="N_6412" />
          </node>
          <node TEXT="证据要求" ID="N_6413" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_6414" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_6415" />
          </node>
          <node TEXT="测试数据：记忆running、消息streaming、到期提醒outbox各一项" ID="N_6416" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_6417" />
          <node TEXT="执行记录：部分完成" ID="N_6418" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_6419" />
            <node TEXT="实际结果：真实二进制重启恢复streaming为interrupted、running为pending；内存与提醒并发测试通过；未完成：Compose运行中多类任务与第二次重启通知不重放未完整执行" ID="N_6420" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_6421" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/lifecycle-checks.json" ID="N_6422" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_6423" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/environment.json" ID="N_6424" />
            <node TEXT="证据：docs/testing/blocker-review-20261204.md" ID="N_6425" />
            <node TEXT="历史参考（非本例完整通过）：P0-D03" ID="N_6426" />
          </node>
        </node>
        <node TEXT="[P0] OPS-04 旧版本数据升级 · 受阻" ID="CASE_OPS-04" FOLDED="true">
          <node TEXT="环境：有 Docker 权限的隔离 Compose 项目、专用配置和数据卷；不复用正式数据" ID="N_6428" />
          <node TEXT="前置条件" ID="N_6429" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_6430" />
            <node TEXT="2. 使用新的Compose项目名和专用卷，保存构建版本；不执行正式服务 down -v。" ID="N_6431" />
          </node>
          <node TEXT="操作步骤" ID="N_6432" FOLDED="true">
            <node TEXT="1. 记录旧版数据快照后升级" ID="N_6433" />
            <node TEXT="2. 第二次启动并比较" ID="N_6434" />
          </node>
          <node TEXT="预期结果" ID="N_6435" FOLDED="true">
            <node TEXT="1. 迁移可重复且消息/配置/证据不丢" ID="N_6436" />
            <node TEXT="2. 旧pending不自动提升有效事实" ID="N_6437" />
          </node>
          <node TEXT="证据要求" ID="N_6438" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_6439" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_6440" />
          </node>
          <node TEXT="测试数据：确定版本的旧库备份与旧配置，含pending记忆" ID="N_6441" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_6442" />
          <node TEXT="执行记录：受阻" ID="N_6443" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_6444" />
            <node TEXT="实际结果：V1迁移保存消息且pending不被提升，V3语义任务升级和图片迁移的Go集成通过；未完成：尚缺旧发布镜像、旧卷测试数据集及实际升级/二次启动证据；用户终端Docker可用。" ID="N_6445" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_6446" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_6447" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/environment.json" ID="N_6448" />
            <node TEXT="证据：docs/testing/web-test-prerequisites.md" ID="N_6449" />
            <node TEXT="证据：docs/testing/web-ops-report-20261204.md" ID="N_6450" />
            <node TEXT="证据：docs/testing/blocker-review-20261204.md" ID="N_6451" />
            <node TEXT="历史参考（非本例完整通过）：P0-D05" ID="N_6452" />
          </node>
        </node>
        <node TEXT="[P0] OPS-05 备份与异机恢复演练 · 部分完成" ID="CASE_OPS-05" FOLDED="true">
          <node TEXT="环境：有 Docker 权限的隔离 Compose 项目、专用配置和数据卷；不复用正式数据" ID="N_6454" />
          <node TEXT="前置条件" ID="N_6455" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_6456" />
            <node TEXT="2. 使用新的Compose项目名和专用卷，保存构建版本；不执行正式服务 down -v。" ID="N_6457" />
          </node>
          <node TEXT="操作步骤" ID="N_6458" FOLDED="true">
            <node TEXT="1. 备份后在另一个隔离项目恢复" ID="N_6459" />
            <node TEXT="2. 核对数据、Key引用、CA指纹" ID="N_6460" />
          </node>
          <node TEXT="预期结果" ID="N_6461" FOLDED="true">
            <node TEXT="1. 关键业务和配置可恢复并正常启动" ID="N_6462" />
            <node TEXT="2. CA信任保持，报告恢复耗时和未恢复项" ID="N_6463" />
          </node>
          <node TEXT="证据要求" ID="N_6464" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_6465" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_6466" />
          </node>
          <node TEXT="测试数据：专用PG备份、配置卷、网关CA卷" ID="N_6467" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_6468" />
          <node TEXT="执行记录：部分完成" ID="N_6469" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_6470" />
            <node TEXT="实际结果：pg_dump→本机新库pg_restore→独立进程启动成功，业务导出相同、配置恢复；约0.2秒级详见原始记录；未完成：未在异机或新Compose项目恢复卷/密钥引用/CA信任，不能判整例通过" ID="N_6471" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_6472" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/lifecycle-checks.json" ID="N_6473" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/tls-and-certificates.json" ID="N_6474" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/environment.json" ID="N_6475" />
            <node TEXT="证据：docs/testing/blocker-review-20261204.md" ID="N_6476" />
          </node>
        </node>
        <node TEXT="[P0] OPS-06 数据库断连和恢复 · 部分完成" ID="CASE_OPS-06" FOLDED="true">
          <node TEXT="环境：有 Docker 权限的隔离 Compose 项目、专用配置和数据卷；不复用正式数据" ID="N_6478" />
          <node TEXT="前置条件" ID="N_6479" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_6480" />
            <node TEXT="2. 使用新的Compose项目名和专用卷，保存构建版本；不执行正式服务 down -v。" ID="N_6481" />
          </node>
          <node TEXT="操作步骤" ID="N_6482" FOLDED="true">
            <node TEXT="1. 停止数据库并执行页面/任务请求" ID="N_6483" />
            <node TEXT="2. 恢复后检查健康与原记录" ID="N_6484" />
          </node>
          <node TEXT="预期结果" ID="N_6485" FOLDED="true">
            <node TEXT="1. 明确依赖故障而非鉴权失败" ID="N_6486" />
            <node TEXT="2. 恢复后可用，无丢失、重复提交或永久running" ID="N_6487" />
          </node>
          <node TEXT="证据要求" ID="N_6488" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_6489" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_6490" />
          </node>
          <node TEXT="测试数据：已有登录态与任务，独立数据库" ID="N_6491" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_6492" />
          <node TEXT="执行记录：部分完成" ID="N_6493" FOLDED="true">
            <node TEXT="用户本机终端执行固定partner-web-test运维脚本；助手核对落盘结果并只读检查健康、清理及两套Web主脚本哈希。非本工具Docker执行，未重跑故障注入或浏览器交互。" ID="N_6494" />
            <node TEXT="实际结果：用户实际停止并启动Compose测试数据库；故障期间原设备凭据访问私有接口503而非401，恢复后同凭据可读取原记忆。清理后健康200、业务列表为空。" ID="N_6495" />
            <node TEXT="执行时间：2026-12-04T01:35:35.193407+08:00" ID="N_6496" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/lifecycle-checks.json" ID="N_6497" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_6498" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/environment.json" ID="N_6499" />
            <node TEXT="证据：docs/testing/evidence/web-test-ops/results.json" ID="N_6500" />
            <node TEXT="证据：docs/testing/evidence/web-test-ops-20261204/execution-audit.json" ID="N_6501" />
            <node TEXT="证据：docs/testing/evidence/web-test-ops-20261204/post-run-verification.json" ID="N_6502" />
            <node TEXT="历史参考（非本例完整通过）：P0-D04" ID="N_6503" />
          </node>
        </node>
        <node TEXT="[P1] OPS-07 镜像/模块/SDK网络源分开配置 · 部分完成" ID="CASE_OPS-07" FOLDED="true">
          <node TEXT="环境：有 Docker 权限的隔离 Compose 项目、专用配置和数据卷；不复用正式数据" ID="N_6505" />
          <node TEXT="前置条件" ID="N_6506" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_6507" />
            <node TEXT="2. 使用新的Compose项目名和专用卷，保存构建版本；不执行正式服务 down -v。" ID="N_6508" />
          </node>
          <node TEXT="操作步骤" ID="N_6509" FOLDED="true">
            <node TEXT="1. 分别制造一种下载失败" ID="N_6510" />
            <node TEXT="2. 按配置示例替换该源后重建" ID="N_6511" />
          </node>
          <node TEXT="预期结果" ID="N_6512" FOLDED="true">
            <node TEXT="1. 错误定位实际阶段而非把CANCELED当根因" ID="N_6513" />
            <node TEXT="2. 只改对应配置可恢复，校验未关闭" ID="N_6514" />
          </node>
          <node TEXT="证据要求" ID="N_6515" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_6516" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_6517" />
          </node>
          <node TEXT="测试数据：模拟不可达GCR、npm、Go proxy、HBuilderX源" ID="N_6518" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_6519" />
          <node TEXT="执行记录：部分完成" ID="N_6520" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_6521" />
            <node TEXT="实际结果：代理配置辅助脚本4项通过，Compose配置和网络源参数可解析；未完成：镜像/npm/Go/SDK各层失败注入、改源重建矩阵尚未执行；普通构建启动成功不替代该专项。" ID="N_6522" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_6523" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/proxy-helper-tests.log" ID="N_6524" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/runtime-check.json" ID="N_6525" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/environment.json" ID="N_6526" />
            <node TEXT="证据：docs/testing/web-test-prerequisites.md" ID="N_6527" />
            <node TEXT="证据：docs/testing/web-ops-report-20261204.md" ID="N_6528" />
            <node TEXT="证据：docs/testing/blocker-review-20261204.md" ID="N_6529" />
          </node>
        </node>
        <node TEXT="[P1] OPS-08 长时间运行和资源回收 · 部分完成" ID="CASE_OPS-08" FOLDED="true">
          <node TEXT="环境：有 Docker 权限的隔离 Compose 项目、专用配置和数据卷；不复用正式数据" ID="N_6531" />
          <node TEXT="前置条件" ID="N_6532" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_6533" />
            <node TEXT="2. 使用新的Compose项目名和专用卷，保存构建版本；不执行正式服务 down -v。" ID="N_6534" />
          </node>
          <node TEXT="操作步骤" ID="N_6535" FOLDED="true">
            <node TEXT="1. 记录进程/连接/临时文件基线" ID="N_6536" />
            <node TEXT="2. 循环后观察稳定期并导出指标" ID="N_6537" />
          </node>
          <node TEXT="预期结果" ID="N_6538" FOLDED="true">
            <node TEXT="1. 无无界连接或文件增长" ID="N_6539" />
            <node TEXT="2. 记录实际趋势、错误率和延迟，不以一次短测宣称无泄漏" ID="N_6540" />
          </node>
          <node TEXT="证据要求" ID="N_6541" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_6542" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_6543" />
          </node>
          <node TEXT="测试数据：测试会话持续24小时，100次拨打/取消和上传" ID="N_6544" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_6545" />
          <node TEXT="执行记录：部分完成" ID="N_6546" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_6547" />
            <node TEXT="实际结果：32次合成并行聊天0失败，有单次耗时；隔离服务跨日存活不计压力测试；未完成：没有受控长时间负载及连接/文件/内存趋势，不能以跨日等待充当24小时稳定性验收" ID="N_6548" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_6549" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/environment.json" ID="N_6550" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/supplemental-api.json" ID="N_6551" />
            <node TEXT="证据：docs/testing/blocker-review-20261204.md" ID="N_6552" />
          </node>
        </node>
        <node TEXT="[P1] OPS-09 并发个人设备访问 · 部分完成" ID="CASE_OPS-09" FOLDED="true">
          <node TEXT="环境：有 Docker 权限的隔离 Compose 项目、专用配置和数据卷；不复用正式数据" ID="N_6554" />
          <node TEXT="前置条件" ID="N_6555" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_6556" />
            <node TEXT="2. 使用新的Compose项目名和专用卷，保存构建版本；不执行正式服务 down -v。" ID="N_6557" />
          </node>
          <node TEXT="操作步骤" ID="N_6558" FOLDED="true">
            <node TEXT="1. 并发读写配置/聊天/提醒" ID="N_6559" />
            <node TEXT="2. 记录冲突和持久化" ID="N_6560" />
          </node>
          <node TEXT="预期结果" ID="N_6561" FOLDED="true">
            <node TEXT="1. 独立会话可用，同会话冲突明确" ID="N_6562" />
            <node TEXT="2. 无覆盖丢失或重复任务，错误率如实记录" ID="N_6563" />
          </node>
          <node TEXT="证据要求" ID="N_6564" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_6565" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_6566" />
          </node>
          <node TEXT="测试数据：同一用户5设备，独立会话与同会话各一组" ID="N_6567" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_6568" />
          <node TEXT="执行记录：部分完成" ID="N_6569" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_6570" />
            <node TEXT="实际结果：8并发32个独立会话0失败；同会话409；目录/配置stale revision拒绝、并发调度不重复；未完成：Compose、配置/聊天/提醒混合设备压力与完整延迟分布未执行" ID="N_6571" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_6572" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/supplemental-api.json" ID="N_6573" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_6574" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/api-checks.json" ID="N_6575" />
          </node>
        </node>
        <node TEXT="[P1] OPS-10 构建兼容和包发布 · 按用户要求延期" ID="CASE_OPS-10" FOLDED="true">
          <node TEXT="环境：有 Docker 权限的隔离 Compose 项目、专用配置和数据卷；不复用正式数据" ID="N_6577" />
          <node TEXT="前置条件" ID="N_6578" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_6579" />
            <node TEXT="2. 使用新的Compose项目名和专用卷，保存构建版本；不执行正式服务 down -v。" ID="N_6580" />
          </node>
          <node TEXT="操作步骤" ID="N_6581" FOLDED="true">
            <node TEXT="1. 分别执行生产构建和安装" ID="N_6582" />
            <node TEXT="2. 首装、覆盖安装、升级后登录" ID="N_6583" />
          </node>
          <node TEXT="预期结果" ID="N_6584" FOLDED="true">
            <node TEXT="1. 各目标产生可安装/可访问产物" ID="N_6585" />
            <node TEXT="2. 真机功能另验，不把原生源码导出当安装包构建通过" ID="N_6586" />
          </node>
          <node TEXT="证据要求" ID="N_6587" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_6588" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_6589" />
          </node>
          <node TEXT="测试数据：PC/移动Web、Android/iOS/Harmony签名包" ID="N_6590" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_6591" />
          <node TEXT="执行记录：按用户要求延期" ID="N_6592" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_6593" />
            <node TEXT="实际结果：PC生产构建、移动Web构建及三端源码导出均成功；未完成：原生App专项延期；尚未完成三端签名安装包的生成、安装、首装和覆盖升级验收，不因用户终端Docker可用而判通过。" ID="N_6594" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_6595" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/frontend-build.log" ID="N_6596" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/mobile-build.log" ID="N_6597" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/prepare-android.log" ID="N_6598" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/prepare-ios.log" ID="N_6599" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/prepare-harmony.log" ID="N_6600" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/environment.json" ID="N_6601" />
            <node TEXT="证据：docs/testing/web-test-prerequisites.md" ID="N_6602" />
            <node TEXT="证据：docs/testing/web-ops-report-20261204.md" ID="N_6603" />
            <node TEXT="证据：docs/testing/blocker-review-20261204.md" ID="N_6604" />
          </node>
        </node>
      </node>
    </node>
    <node TEXT="scratch 最小运行层专项（12例）" ID="N_6605" FOLDED="true" POSITION="left">
      <node TEXT="本机与静态证据" ID="N_6606" FOLDED="true">
        <node TEXT="[P0] RT-01 默认运行层配置为scratch · 通过" ID="CASE_RT-01" FOLDED="true">
          <node TEXT="环境：Linux 普通用户、Go 1.26、Python 3、Docker Compose、readelf；不连接业务数据库" ID="N_6608" />
          <node TEXT="前置条件" ID="N_6609" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_6610" />
            <node TEXT="2. 使用RT-02构建的同一二进制；不读取真实.env或业务配置。" ID="N_6611" />
          </node>
          <node TEXT="操作步骤" ID="N_6612" FOLDED="true">
            <node TEXT="1. 执行docker compose --env-file .env.example config --format json" ID="N_6613" />
            <node TEXT="2. 读取partner构建参数" ID="N_6614" />
          </node>
          <node TEXT="预期结果" ID="N_6615" FOLDED="true">
            <node TEXT="1. RUNTIME_IMAGE为scratch" ID="N_6616" />
            <node TEXT="2. 该检查仅解析配置，无需daemon，不证明实际构建成功" ID="N_6617" />
          </node>
          <node TEXT="证据要求" ID="N_6618" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_6619" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_6620" />
          </node>
          <node TEXT="测试数据：.env.example且无PARTNER_RUNTIME_IMAGE覆盖" ID="N_6621" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_6622" />
          <node TEXT="执行记录：通过" ID="N_6623" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_6624" />
            <node TEXT="实际结果：本轮重新解析Compose构建配置，默认RUNTIME_IMAGE=scratch；仅配置证据" ID="N_6625" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_6626" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/runtime-check.json" ID="N_6627" />
          </node>
        </node>
        <node TEXT="[P0] RT-02 生产参数静态编译 · 通过" ID="CASE_RT-02" FOLDED="true">
          <node TEXT="环境：Linux 普通用户、Go 1.26、Python 3、Docker Compose、readelf；不连接业务数据库" ID="N_6629" />
          <node TEXT="前置条件" ID="N_6630" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_6631" />
            <node TEXT="2. 使用RT-02构建的同一二进制；不读取真实.env或业务配置。" ID="N_6632" />
          </node>
          <node TEXT="操作步骤" ID="N_6633" FOLDED="true">
            <node TEXT="1. 按生产参数编译./cmd/partner" ID="N_6634" />
            <node TEXT="2. 记录退出码与二进制路径" ID="N_6635" />
          </node>
          <node TEXT="预期结果" ID="N_6636" FOLDED="true">
            <node TEXT="1. 退出码0并有可执行文件" ID="N_6637" />
            <node TEXT="2. 与Dockerfile生产参数一致" ID="N_6638" />
          </node>
          <node TEXT="证据要求" ID="N_6639" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_6640" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_6641" />
          </node>
          <node TEXT="测试数据：CGO_ENABLED=0，-buildvcs=false -trimpath -ldflags=-s -w" ID="N_6642" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_6643" />
          <node TEXT="执行记录：通过" ID="N_6644" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_6645" />
            <node TEXT="实际结果：CGO_ENABLED=0生产参数静态编译成功，-buildvcs=false；本轮重新执行" ID="N_6646" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_6647" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/runtime-check.json" ID="N_6648" />
          </node>
        </node>
        <node TEXT="[P0] RT-03 无动态加载器与共享库 · 通过" ID="CASE_RT-03" FOLDED="true">
          <node TEXT="环境：Linux 普通用户、Go 1.26、Python 3、Docker Compose、readelf；不连接业务数据库" ID="N_6650" />
          <node TEXT="前置条件" ID="N_6651" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_6652" />
            <node TEXT="2. 使用RT-02构建的同一二进制；不读取真实.env或业务配置。" ID="N_6653" />
          </node>
          <node TEXT="操作步骤" ID="N_6654" FOLDED="true">
            <node TEXT="1. 执行readelf -l -d" ID="N_6655" />
            <node TEXT="2. 检查INTERP与NEEDED" ID="N_6656" />
          </node>
          <node TEXT="预期结果" ID="N_6657" FOLDED="true">
            <node TEXT="1. 没有INTERP" ID="N_6658" />
            <node TEXT="2. 没有NEEDED共享库依赖" ID="N_6659" />
          </node>
          <node TEXT="证据要求" ID="N_6660" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_6661" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_6662" />
          </node>
          <node TEXT="测试数据：RT-02二进制" ID="N_6663" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_6664" />
          <node TEXT="执行记录：通过" ID="N_6665" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_6666" />
            <node TEXT="实际结果：本轮readelf核对无INTERP、无NEEDED依赖" ID="N_6667" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_6668" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/runtime-check.json" ID="N_6669" />
          </node>
        </node>
        <node TEXT="[P0] RT-04 二进制内置时区代码 · 通过" ID="CASE_RT-04" FOLDED="true">
          <node TEXT="环境：Linux 普通用户、Go 1.26、Python 3、Docker Compose、readelf；不连接业务数据库" ID="N_6671" />
          <node TEXT="前置条件" ID="N_6672" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_6673" />
            <node TEXT="2. 使用RT-02构建的同一二进制；不读取真实.env或业务配置。" ID="N_6674" />
          </node>
          <node TEXT="操作步骤" ID="N_6675" FOLDED="true">
            <node TEXT="1. 检查字节中的time/tzdata.loadFromEmbeddedTZData" ID="N_6676" />
            <node TEXT="2. 保留检查结果" ID="N_6677" />
          </node>
          <node TEXT="预期结果" ID="N_6678" FOLDED="true">
            <node TEXT="1. 找到内置时区加载代码" ID="N_6679" />
            <node TEXT="2. 仅静态证据，不能替代空容器实际加载" ID="N_6680" />
          </node>
          <node TEXT="证据要求" ID="N_6681" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_6682" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_6683" />
          </node>
          <node TEXT="测试数据：RT-02二进制" ID="N_6684" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_6685" />
          <node TEXT="执行记录：通过" ID="N_6686" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_6687" />
            <node TEXT="实际结果：本轮二进制检测到time/tzdata.loadFromEmbeddedTZData；仅静态证据" ID="N_6688" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_6689" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/runtime-check.json" ID="N_6690" />
          </node>
        </node>
        <node TEXT="[P0] RT-05 本机自检用户CA时区临时目录 · 通过" ID="CASE_RT-05" FOLDED="true">
          <node TEXT="环境：Linux 普通用户、Go 1.26、Python 3、Docker Compose、readelf；不连接业务数据库" ID="N_6692" />
          <node TEXT="前置条件" ID="N_6693" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_6694" />
            <node TEXT="2. 使用RT-02构建的同一二进制；不读取真实.env或业务配置。" ID="N_6695" />
          </node>
          <node TEXT="操作步骤" ID="N_6696" FOLDED="true">
            <node TEXT="1. 执行二进制--check-runtime" ID="N_6697" />
            <node TEXT="2. 解析返回JSON" ID="N_6698" />
          </node>
          <node TEXT="预期结果" ID="N_6699" FOLDED="true">
            <node TEXT="1. status=ok、用户非root、CA非空" ID="N_6700" />
            <node TEXT="2. 两个时区和临时文件检查通过，但不证明容器环境" ID="N_6701" />
          </node>
          <node TEXT="证据要求" ID="N_6702" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_6703" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_6704" />
          </node>
          <node TEXT="测试数据：普通用户、宿主机CA及/tmp" ID="N_6705" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_6706" />
          <node TEXT="执行记录：通过" ID="N_6707" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_6708" />
            <node TEXT="实际结果：本机--check-runtime为ok，非root UID1000、CA/时区/临时目录通过；不冒充容器65532" ID="N_6709" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_6710" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/runtime-check.json" ID="N_6711" />
          </node>
        </node>
        <node TEXT="[P0] RT-06 无CA环境应明确失败 · 通过" ID="CASE_RT-06" FOLDED="true">
          <node TEXT="环境：Linux 普通用户、Go 1.26、Python 3、Docker Compose、readelf；不连接业务数据库" ID="N_6713" />
          <node TEXT="前置条件" ID="N_6714" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_6715" />
            <node TEXT="2. 使用RT-02构建的同一二进制；不读取真实.env或业务配置。" ID="N_6716" />
          </node>
          <node TEXT="操作步骤" ID="N_6717" FOLDED="true">
            <node TEXT="1. 在新进程执行--check-runtime" ID="N_6718" />
            <node TEXT="2. 读取退出码和stderr" ID="N_6719" />
          </node>
          <node TEXT="预期结果" ID="N_6720" FOLDED="true">
            <node TEXT="1. 非零退出" ID="N_6721" />
            <node TEXT="2. 包含no trusted CA certificates" ID="N_6722" />
          </node>
          <node TEXT="证据要求" ID="N_6723" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_6724" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_6725" />
          </node>
          <node TEXT="测试数据：SSL_CERT_FILE/SSL_CERT_DIR指向不存在路径" ID="N_6726" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_6727" />
          <node TEXT="执行记录：通过" ID="N_6728" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_6729" />
            <node TEXT="实际结果：缺CA的独立进程非零退出，错误明确no trusted CA certificates" ID="N_6730" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_6731" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/runtime-check.json" ID="N_6732" />
          </node>
        </node>
        <node TEXT="[P0] RT-07 不可用临时目录应明确失败 · 通过" ID="CASE_RT-07" FOLDED="true">
          <node TEXT="环境：Linux 普通用户、Go 1.26、Python 3、Docker Compose、readelf；不连接业务数据库" ID="N_6734" />
          <node TEXT="前置条件" ID="N_6735" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_6736" />
            <node TEXT="2. 使用RT-02构建的同一二进制；不读取真实.env或业务配置。" ID="N_6737" />
          </node>
          <node TEXT="操作步骤" ID="N_6738" FOLDED="true">
            <node TEXT="1. 在新进程执行--check-runtime" ID="N_6739" />
            <node TEXT="2. 读取退出码和stderr" ID="N_6740" />
          </node>
          <node TEXT="预期结果" ID="N_6741" FOLDED="true">
            <node TEXT="1. 非零退出" ID="N_6742" />
            <node TEXT="2. 包含temporary directory is not writable" ID="N_6743" />
          </node>
          <node TEXT="证据要求" ID="N_6744" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_6745" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_6746" />
          </node>
          <node TEXT="测试数据：TMPDIR指向不存在目录" ID="N_6747" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_6748" />
          <node TEXT="执行记录：通过" ID="N_6749" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_6750" />
            <node TEXT="实际结果：临时目录指向普通文件时非零退出，错误明确temporary directory is not writable" ID="N_6751" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_6752" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/runtime-check.json" ID="N_6753" />
          </node>
        </node>
        <node TEXT="[P0] RT-08 Go测试与跳过项单独统计 · 通过" ID="CASE_RT-08" FOLDED="true">
          <node TEXT="环境：Linux 普通用户、Go 1.26、Python 3、Docker Compose、readelf；不连接业务数据库" ID="N_6755" />
          <node TEXT="前置条件" ID="N_6756" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_6757" />
            <node TEXT="2. 使用RT-02构建的同一二进制；不读取真实.env或业务配置。" ID="N_6758" />
          </node>
          <node TEXT="操作步骤" ID="N_6759" FOLDED="true">
            <node TEXT="1. 执行go test -json ./..." ID="N_6760" />
            <node TEXT="2. 统计顶层pass/skip/fail" ID="N_6761" />
          </node>
          <node TEXT="预期结果" ID="N_6762" FOLDED="true">
            <node TEXT="1. 命令退出0且无失败" ID="N_6763" />
            <node TEXT="2. 明确记录跳过数，未接测试数据库不能算集成验证通过" ID="N_6764" />
          </node>
          <node TEXT="证据要求" ID="N_6765" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_6766" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_6767" />
          </node>
          <node TEXT="测试数据：移除PARTNER_TEST_DATABASE_URL" ID="N_6768" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_6769" />
          <node TEXT="执行记录：通过" ID="N_6770" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_6771" />
            <node TEXT="实际结果：无DB自检入口47通过/56跳过已分开统计；另用真实隔离PG跑全套103通过/0跳过/0失败、race通过" ID="N_6772" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_6773" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/runtime-check.json" ID="N_6774" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/go-summary.json" ID="N_6775" />
          </node>
        </node>
      </node>
      <node TEXT="容器与部署验收" ID="N_6776" FOLDED="true">
        <node TEXT="[P0] RT-09 完整容器构建 · 部分完成" ID="CASE_RT-09" FOLDED="true">
          <node TEXT="环境：有 Docker 权限的隔离 Compose 项目、专用配置和数据卷；不复用正式数据" ID="N_6778" />
          <node TEXT="前置条件" ID="N_6779" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_6780" />
            <node TEXT="2. 需要实际Docker访问能力，使用隔离服务和专用配置。" ID="N_6781" />
          </node>
          <node TEXT="操作步骤" ID="N_6782" FOLDED="true">
            <node TEXT="1. 执行docker compose build partner" ID="N_6783" />
            <node TEXT="2. 核对全部阶段和运行层来源" ID="N_6784" />
          </node>
          <node TEXT="预期结果" ID="N_6785" FOLDED="true">
            <node TEXT="1. 前端/移动Web/Go/最终镜像全部成功" ID="N_6786" />
            <node TEXT="2. 默认运行层不再访问GCR" ID="N_6787" />
          </node>
          <node TEXT="证据要求" ID="N_6788" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_6789" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_6790" />
          </node>
          <node TEXT="测试数据：默认scratch，示例镜像配置" ID="N_6791" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_6792" />
          <node TEXT="执行记录：部分完成" ID="N_6793" FOLDED="true">
            <node TEXT="用户启动的独立Compose测试栈，实际容器服务、本机合成模型；当前仅Web，非全量192例重跑。" ID="N_6794" />
            <node TEXT="实际结果：用户确认构建启动成功；实际PC/移动Web脚本与本机已回归产物哈希一致。 未完成：尚未取得完整逐阶段构建日志和实际镜像运行层来源核对；不等同UID/CA/TLS运行自检通过。" ID="N_6795" />
            <node TEXT="执行时间：2026-12-03T20:13:50+08:00" ID="N_6796" />
            <node TEXT="证据：docs/testing/evidence/web-continuation-20261203/served-artifacts.json" ID="N_6797" />
          </node>
        </node>
        <node TEXT="[P0] RT-10 实际镜像运行自检 · 通过" ID="CASE_RT-10" FOLDED="true">
          <node TEXT="环境：有 Docker 权限的隔离 Compose 项目、专用配置和数据卷；不复用正式数据" ID="N_6799" />
          <node TEXT="前置条件" ID="N_6800" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_6801" />
            <node TEXT="2. 需要实际Docker访问能力，使用隔离服务和专用配置。" ID="N_6802" />
          </node>
          <node TEXT="操作步骤" ID="N_6803" FOLDED="true">
            <node TEXT="1. docker compose run --rm --no-deps partner /app/partner --check-runtime" ID="N_6804" />
            <node TEXT="2. 核对JSON" ID="N_6805" />
          </node>
          <node TEXT="预期结果" ID="N_6806" FOLDED="true">
            <node TEXT="1. status=ok且uid=65532" ID="N_6807" />
            <node TEXT="2. 镜像内CA/时区/临时文件检查都通过" ID="N_6808" />
          </node>
          <node TEXT="证据要求" ID="N_6809" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_6810" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_6811" />
          </node>
          <node TEXT="测试数据：RT-09实际构建的镜像" ID="N_6812" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_6813" />
          <node TEXT="执行记录：通过" ID="N_6814" FOLDED="true">
            <node TEXT="2026-12-03补测；业务API/PG为实际partner-web-test容器，合成网桥上游；修复后PC/移动Web使用本机新构建资源，非移动实机。整例通过包含历史已验证步骤。" ID="N_6815" />
            <node TEXT="实际结果：用户在本机终端实际执行测试镜像--check-runtime，status=ok、uid=65532、temporary_directory/timezones=ok、trusted_ca_count=118。本条只覆盖运行自检，不继承为实际DNS/TLS或重建持久化通过。" ID="N_6816" />
            <node TEXT="执行时间：2026-12-03T22:47:19.943741+08:00" ID="N_6817" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/runtime-check.json" ID="N_6818" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/environment.json" ID="N_6819" />
            <node TEXT="证据：docs/testing/evidence/web-exceptions-20261203/runtime-user-confirmation.json" ID="N_6820" />
          </node>
        </node>
        <node TEXT="[P0] RT-11 容器内真实DNS与TLS · 部分完成" ID="CASE_RT-11" FOLDED="true">
          <node TEXT="环境：有 Docker 权限的隔离 Compose 项目、专用配置和数据卷；不复用正式数据" ID="N_6822" />
          <node TEXT="前置条件" ID="N_6823" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_6824" />
            <node TEXT="2. 需要实际Docker访问能力，使用隔离服务和专用配置。" ID="N_6825" />
          </node>
          <node TEXT="操作步骤" ID="N_6826" FOLDED="true">
            <node TEXT="1. 从应用服务测试入口请求该服务" ID="N_6827" />
            <node TEXT="2. 检查解析/握手/返回内容" ID="N_6828" />
          </node>
          <node TEXT="预期结果" ID="N_6829" FOLDED="true">
            <node TEXT="1. DNS与TLS校验真实成功" ID="N_6830" />
            <node TEXT="2. 不使用跳过证书校验替代验收" ID="N_6831" />
          </node>
          <node TEXT="证据要求" ID="N_6832" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_6833" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_6834" />
          </node>
          <node TEXT="测试数据：可信HTTPS模拟服务域名及合法证书链" ID="N_6835" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_6836" />
          <node TEXT="执行记录：部分完成" ID="N_6837" FOLDED="true">
            <node TEXT="首轮 round1-20261202，2026-12-02～03；Fedora本机、独立PostgreSQL/pgvector、可控合成上游。具体完成范围及未测步骤见actual/remaining。" ID="N_6838" />
            <node TEXT="实际结果：原生Caddy的真实TLS及显式CA验证通过，未关闭证书校验；未完成：未在scratch容器内完成真实DNS/TLS请求，不能继承本机结果" ID="N_6839" />
            <node TEXT="执行时间：2026-12-03T14:12:41+08:00" ID="N_6840" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/tls-and-certificates.json" ID="N_6841" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/environment.json" ID="N_6842" />
            <node TEXT="证据：docs/testing/blocker-review-20261204.md" ID="N_6843" />
          </node>
        </node>
        <node TEXT="[P0] RT-12 scratch部署持久化回归 · 部分完成" ID="CASE_RT-12" FOLDED="true">
          <node TEXT="环境：有 Docker 权限的隔离 Compose 项目、专用配置和数据卷；不复用正式数据" ID="N_6845" />
          <node TEXT="前置条件" ID="N_6846" FOLDED="true">
            <node TEXT="1. 使用 TEST-MAP-&lt;本轮唯一编号&gt; 标记测试数据；仅使用合成资料。" ID="N_6847" />
            <node TEXT="2. 需要实际Docker访问能力，使用隔离服务和专用配置。" ID="N_6848" />
          </node>
          <node TEXT="操作步骤" ID="N_6849" FOLDED="true">
            <node TEXT="1. 启动并登录保存配置和测试聊天" ID="N_6850" />
            <node TEXT="2. 重启后查健康、两端页面和原记录" ID="N_6851" />
          </node>
          <node TEXT="预期结果" ID="N_6852" FOLDED="true">
            <node TEXT="1. 运行健康且两端资源可访问" ID="N_6853" />
            <node TEXT="2. 配置及业务数据在重启后保留" ID="N_6854" />
          </node>
          <node TEXT="证据要求" ID="N_6855" FOLDED="true">
            <node TEXT="1. 记录应用构建标识、环境、执行时间和用例编号。" ID="N_6856" />
            <node TEXT="2. 保存关键界面/响应及持久化状态；日志与附件必须去除凭据。" ID="N_6857" />
          </node>
          <node TEXT="测试数据：独立PG及配置卷、PC/移动Web产物" ID="N_6858" />
          <node TEXT="清理：导出本例证据后清理本例合成数据；恢复隔离环境配置。涉及实机时仅撤销测试授权和测试日历内容。" ID="N_6859" />
          <node TEXT="执行记录：部分完成" ID="N_6860" FOLDED="true">
            <node TEXT="用户本机终端执行固定partner-web-test运维脚本；助手核对落盘结果并只读检查健康、清理及两套Web主脚本哈希。非本工具Docker执行，未重跑故障注入或浏览器交互。" ID="N_6861" />
            <node TEXT="实际结果：实际测试应用容器重建后配置/模型表/记忆/设备会话保留；助手复核健康200、PC和移动Web资源200，两端主脚本哈希与已回归构建一致。" ID="N_6862" />
            <node TEXT="执行时间：2026-12-04T01:35:35.193407+08:00" ID="N_6863" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/lifecycle-checks.json" ID="N_6864" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/frontend-build.log" ID="N_6865" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/mobile-build.log" ID="N_6866" />
            <node TEXT="证据：docs/testing/evidence/round1-20261202/environment.json" ID="N_6867" />
            <node TEXT="证据：docs/testing/evidence/web-test-ops/results.json" ID="N_6868" />
            <node TEXT="证据：docs/testing/evidence/web-test-ops-20261204/execution-audit.json" ID="N_6869" />
            <node TEXT="证据：docs/testing/evidence/web-test-ops-20261204/post-run-verification.json" ID="N_6870" />
          </node>
        </node>
      </node>
    </node>
    <node TEXT="Android原生UI与旧工程退役（12例）" ID="N_6871" FOLDED="true" POSITION="left">
      <node TEXT="聊天与多模态" ID="N_6872" FOLDED="true">
        <node TEXT="[P1] ANDUI-01 欢迎建议只填草稿 · 通过" ID="CASE_ANDUI-01" FOLDED="true">
          <node TEXT="环境：Fedora / JDK17 / Robolectric4.18 API34原生图形；合成数据，无真实模型、无真机。" ID="N_6874" />
          <node TEXT="前置条件" ID="N_6875" FOLDED="true">
            <node TEXT="1. 使用本轮Android原生工程和固定SDK，不使用移动Web。" ID="N_6876" />
            <node TEXT="2. 仅使用合成数据，生产聊天、模型密钥和个人日历不参与本例。" ID="N_6877" />
          </node>
          <node TEXT="操作步骤" ID="N_6878" FOLDED="true">
            <node TEXT="1. 打开未连接后端的空会话。" ID="N_6879" />
            <node TEXT="2. 点击记忆偏好建议。" ID="N_6880" />
          </node>
          <node TEXT="预期结果" ID="N_6881" FOLDED="true">
            <node TEXT="1. 草稿获得建议且可编辑。" ID="N_6882" />
            <node TEXT="2. 消息、生成状态与会话 ID 均不改变，不触发写记忆。" ID="N_6883" />
          </node>
          <node TEXT="证据要求" ID="N_6884" FOLDED="true">
            <node TEXT="1. 保留对应原生测试XML/Go JSON结果。" ID="N_6885" />
            <node TEXT="2. 保存实际截图或边界断言，并明确原生离屏与真机的区别。" ID="N_6886" />
          </node>
          <node TEXT="测试数据：TEST-ANDROID-UI-20261211 合成JSON/位图/音频；详见对应测试方法。" ID="N_6887" />
          <node TEXT="清理：关闭测试Activity与离屏资源；清理仅限本例临时数据，不访问个人日历。" ID="N_6888" />
          <node TEXT="执行记录：通过" ID="N_6889" FOLDED="true">
            <node TEXT="仅覆盖本例列出的原生离屏/合成数据或源码退役检查，不延伸为真机与真实模型验收。" ID="N_6890" />
            <node TEXT="实际结果：通过：welcomeSuggestionsOnlyFillTheDraftAndNeverSend；草稿获得建议且可编辑。；消息、生成状态与会话 ID 均不改变，不触发写记忆。" ID="N_6891" />
            <node TEXT="执行时间：2026-12-11T20:07:24.941919+08:00" ID="N_6892" />
            <node TEXT="证据：docs/testing/android-native-ui-20261211.md" ID="N_6893" />
            <node TEXT="证据：docs/testing/evidence/android-redesign-20261211/TEST-io.partner.companion.UiLayoutTest.xml" ID="N_6894" />
            <node TEXT="证据：docs/testing/evidence/android-redesign-20261211/chat-empty.png" ID="N_6895" />
          </node>
        </node>
        <node TEXT="[P1] ANDUI-02 助手音频转写与纯图片回复 · 通过" ID="CASE_ANDUI-02" FOLDED="true">
          <node TEXT="环境：Fedora / JDK17 / Robolectric4.18 API34原生图形；合成数据，无真实模型、无真机。" ID="N_6897" />
          <node TEXT="前置条件" ID="N_6898" FOLDED="true">
            <node TEXT="1. 使用本轮Android原生工程和固定SDK，不使用移动Web。" ID="N_6899" />
            <node TEXT="2. 仅使用合成数据，生产聊天、模型密钥和个人日历不参与本例。" ID="N_6900" />
          </node>
          <node TEXT="操作步骤" ID="N_6901" FOLDED="true">
            <node TEXT="1. 注入带 transcript_only 的助手音频，查看折叠并点击展开。" ID="N_6902" />
            <node TEXT="2. 追加含有效合成 PNG 的流式图片消息。" ID="N_6903" />
          </node>
          <node TEXT="预期结果" ID="N_6904" FOLDED="true">
            <node TEXT="1. 语音显示向上取整秒数，转写仅展开后可见。" ID="N_6905" />
            <node TEXT="2. 图片可渲染，不误显示等待文字。" ID="N_6906" />
          </node>
          <node TEXT="证据要求" ID="N_6907" FOLDED="true">
            <node TEXT="1. 保留对应原生测试XML/Go JSON结果。" ID="N_6908" />
            <node TEXT="2. 保存实际截图或边界断言，并明确原生离屏与真机的区别。" ID="N_6909" />
          </node>
          <node TEXT="测试数据：TEST-ANDROID-UI-20261211 合成JSON/位图/音频；详见对应测试方法。" ID="N_6910" />
          <node TEXT="清理：关闭测试Activity与离屏资源；清理仅限本例临时数据，不访问个人日历。" ID="N_6911" />
          <node TEXT="执行记录：通过" ID="N_6912" FOLDED="true">
            <node TEXT="仅覆盖本例列出的原生离屏/合成数据或源码退役检查，不延伸为真机与真实模型验收。" ID="N_6913" />
            <node TEXT="实际结果：通过：assistantAudioOnlyRepliesFoldTranscriptAndImageOnlyRepliesHaveNoWaitingLabel；语音显示向上取整秒数，转写仅展开后可见。；图片可渲染，不误显示等待文字。" ID="N_6914" />
            <node TEXT="执行时间：2026-12-11T20:07:24.941919+08:00" ID="N_6915" />
            <node TEXT="证据：docs/testing/android-native-ui-20261211.md" ID="N_6916" />
            <node TEXT="证据：docs/testing/evidence/android-redesign-20261211/TEST-io.partner.companion.UiLayoutTest.xml" ID="N_6917" />
            <node TEXT="证据：docs/testing/evidence/android-redesign-20261211/chat-multimodal.png" ID="N_6918" />
          </node>
        </node>
        <node TEXT="[P1] ANDUI-03 离线格式化与安全链接 · 通过" ID="CASE_ANDUI-03" FOLDED="true">
          <node TEXT="环境：Fedora / JDK17 / Robolectric4.18 API34原生图形；合成数据，无真实模型、无真机。" ID="N_6920" />
          <node TEXT="前置条件" ID="N_6921" FOLDED="true">
            <node TEXT="1. 使用本轮Android原生工程和固定SDK，不使用移动Web。" ID="N_6922" />
            <node TEXT="2. 仅使用合成数据，生产聊天、模型密钥和个人日历不参与本例。" ID="N_6923" />
          </node>
          <node TEXT="操作步骤" ID="N_6924" FOLDED="true">
            <node TEXT="1. 输入粗体、代码围栏和普通 HTTPS 链接。" ID="N_6925" />
            <node TEXT="2. 同时输入 javascript 字样与未结束 Markdown。" ID="N_6926" />
          </node>
          <node TEXT="预期结果" ID="N_6927" FOLDED="true">
            <node TEXT="1. 保留代码正文并产生对应文本 span。" ID="N_6928" />
            <node TEXT="2. 只为 HTTP(S) 建立链接；其他内容保留为不可执行文字。" ID="N_6929" />
          </node>
          <node TEXT="证据要求" ID="N_6930" FOLDED="true">
            <node TEXT="1. 保留对应原生测试XML/Go JSON结果。" ID="N_6931" />
            <node TEXT="2. 保存实际截图或边界断言，并明确原生离屏与真机的区别。" ID="N_6932" />
          </node>
          <node TEXT="测试数据：TEST-ANDROID-UI-20261211 合成JSON/位图/音频；详见对应测试方法。" ID="N_6933" />
          <node TEXT="清理：关闭测试Activity与离屏资源；清理仅限本例临时数据，不访问个人日历。" ID="N_6934" />
          <node TEXT="执行记录：通过" ID="N_6935" FOLDED="true">
            <node TEXT="仅覆盖本例列出的原生离屏/合成数据或源码退役检查，不延伸为真机与真实模型验收。" ID="N_6936" />
            <node TEXT="实际结果：通过：replyFormattingKeepsCodeContentAndOnlyCreatesHttpLinks；保留代码正文并产生对应文本 span。；只为 HTTP(S) 建立链接；其他内容保留为不可执行文字。" ID="N_6937" />
            <node TEXT="执行时间：2026-12-11T20:07:24.941919+08:00" ID="N_6938" />
            <node TEXT="证据：docs/testing/android-native-ui-20261211.md" ID="N_6939" />
            <node TEXT="证据：docs/testing/evidence/android-redesign-20261211/TEST-io.partner.companion.UiLayoutTest.xml" ID="N_6940" />
          </node>
        </node>
        <node TEXT="[P1] ANDUI-04 阅读历史不被新回复抢走位置 · 通过" ID="CASE_ANDUI-04" FOLDED="true">
          <node TEXT="环境：Fedora / JDK17 / Robolectric4.18 API34原生图形；合成数据，无真实模型、无真机。" ID="N_6942" />
          <node TEXT="前置条件" ID="N_6943" FOLDED="true">
            <node TEXT="1. 使用本轮Android原生工程和固定SDK，不使用移动Web。" ID="N_6944" />
            <node TEXT="2. 仅使用合成数据，生产聊天、模型密钥和个人日历不参与本例。" ID="N_6945" />
          </node>
          <node TEXT="操作步骤" ID="N_6946" FOLDED="true">
            <node TEXT="1. 显示40条合成消息，滚动至历史位置200。" ID="N_6947" />
            <node TEXT="2. 更新助手内容，再点击回到最新回复。" ID="N_6948" />
          </node>
          <node TEXT="预期结果" ID="N_6949" FOLDED="true">
            <node TEXT="1. 更新时保持阅读位置并显示返回按钮。" ID="N_6950" />
            <node TEXT="2. 点击后恢复跟随最新消息。" ID="N_6951" />
          </node>
          <node TEXT="证据要求" ID="N_6952" FOLDED="true">
            <node TEXT="1. 保留对应原生测试XML/Go JSON结果。" ID="N_6953" />
            <node TEXT="2. 保存实际截图或边界断言，并明确原生离屏与真机的区别。" ID="N_6954" />
          </node>
          <node TEXT="测试数据：TEST-ANDROID-UI-20261211 合成JSON/位图/音频；详见对应测试方法。" ID="N_6955" />
          <node TEXT="清理：关闭测试Activity与离屏资源；清理仅限本例临时数据，不访问个人日历。" ID="N_6956" />
          <node TEXT="执行记录：通过" ID="N_6957" FOLDED="true">
            <node TEXT="仅覆盖本例列出的原生离屏/合成数据或源码退役检查，不延伸为真机与真实模型验收。" ID="N_6958" />
            <node TEXT="实际结果：通过：newRepliesDoNotPullTheReaderAwayFromHistory；更新时保持阅读位置并显示返回按钮。；点击后恢复跟随最新消息。" ID="N_6959" />
            <node TEXT="执行时间：2026-12-11T20:07:24.941919+08:00" ID="N_6960" />
            <node TEXT="证据：docs/testing/android-native-ui-20261211.md" ID="N_6961" />
            <node TEXT="证据：docs/testing/evidence/android-redesign-20261211/TEST-io.partner.companion.UiLayoutTest.xml" ID="N_6962" />
            <node TEXT="证据：docs/testing/evidence/android-redesign-20261211/chat-reading-history.png" ID="N_6963" />
          </node>
        </node>
        <node TEXT="[P1] ANDUI-05 助手音频独立有界读取 · 通过" ID="CASE_ANDUI-05" FOLDED="true">
          <node TEXT="环境：Fedora / JDK17 / Robolectric4.18 API34原生图形；合成数据，无真实模型、无真机。" ID="N_6965" />
          <node TEXT="前置条件" ID="N_6966" FOLDED="true">
            <node TEXT="1. 使用本轮Android原生工程和固定SDK，不使用移动Web。" ID="N_6967" />
            <node TEXT="2. 仅使用合成数据，生产聊天、模型密钥和个人日历不参与本例。" ID="N_6968" />
          </node>
          <node TEXT="操作步骤" ID="N_6969" FOLDED="true">
            <node TEXT="1. 读取2MiB合成回复音频。" ID="N_6970" />
            <node TEXT="2. 分别输入声明与实际超过20MiB的响应。" ID="N_6971" />
          </node>
          <node TEXT="预期结果" ID="N_6972" FOLDED="true">
            <node TEXT="1. 不套用用户60秒录音上限。" ID="N_6973" />
            <node TEXT="2. 已知/未知长度都执行上限，不无界分配内存。" ID="N_6974" />
          </node>
          <node TEXT="证据要求" ID="N_6975" FOLDED="true">
            <node TEXT="1. 保留对应原生测试XML/Go JSON结果。" ID="N_6976" />
            <node TEXT="2. 保存实际截图或边界断言，并明确原生离屏与真机的区别。" ID="N_6977" />
          </node>
          <node TEXT="测试数据：TEST-ANDROID-UI-20261211 合成JSON/位图/音频；详见对应测试方法。" ID="N_6978" />
          <node TEXT="清理：关闭测试Activity与离屏资源；清理仅限本例临时数据，不访问个人日历。" ID="N_6979" />
          <node TEXT="执行记录：通过" ID="N_6980" FOLDED="true">
            <node TEXT="仅覆盖本例列出的原生离屏/合成数据或源码退役检查，不延伸为真机与真实模型验收。" ID="N_6981" />
            <node TEXT="实际结果：通过：assistantAudioAcceptsLongerRepliesButRejectsUnboundedBodies；不套用用户60秒录音上限。；已知/未知长度都执行上限，不无界分配内存。" ID="N_6982" />
            <node TEXT="执行时间：2026-12-11T20:07:24.941919+08:00" ID="N_6983" />
            <node TEXT="证据：docs/testing/android-native-ui-20261211.md" ID="N_6984" />
            <node TEXT="证据：docs/testing/evidence/android-redesign-20261211/TEST-io.partner.companion.UiLayoutTest.xml" ID="N_6985" />
          </node>
        </node>
      </node>
      <node TEXT="记忆与日程" ID="N_6986" FOLDED="true">
        <node TEXT="[P1] ANDUI-06 核心记忆分组与不同空态 · 通过" ID="CASE_ANDUI-06" FOLDED="true">
          <node TEXT="环境：Fedora / JDK17 / Robolectric4.18 API34原生图形；合成数据，无真实模型、无真机。" ID="N_6988" />
          <node TEXT="前置条件" ID="N_6989" FOLDED="true">
            <node TEXT="1. 使用本轮Android原生工程和固定SDK，不使用移动Web。" ID="N_6990" />
            <node TEXT="2. 仅使用合成数据，生产聊天、模型密钥和个人日历不参与本例。" ID="N_6991" />
          </node>
          <node TEXT="操作步骤" ID="N_6992" FOLDED="true">
            <node TEXT="1. 注入核心及普通记忆，检查排序和分组。" ID="N_6993" />
            <node TEXT="2. 分别查看搜索无结果及待确认空列表。" ID="N_6994" />
          </node>
          <node TEXT="预期结果" ID="N_6995" FOLDED="true">
            <node TEXT="1. 核心内容优先单独呈现，普通内容可访问。" ID="N_6996" />
            <node TEXT="2. 空态按真实原因区分，搜索提供清空入口。" ID="N_6997" />
          </node>
          <node TEXT="证据要求" ID="N_6998" FOLDED="true">
            <node TEXT="1. 保留对应原生测试XML/Go JSON结果。" ID="N_6999" />
            <node TEXT="2. 保存实际截图或边界断言，并明确原生离屏与真机的区别。" ID="N_7000" />
          </node>
          <node TEXT="测试数据：TEST-ANDROID-UI-20261211 合成JSON/位图/音频；详见对应测试方法。" ID="N_7001" />
          <node TEXT="清理：关闭测试Activity与离屏资源；清理仅限本例临时数据，不访问个人日历。" ID="N_7002" />
          <node TEXT="执行记录：通过" ID="N_7003" FOLDED="true">
            <node TEXT="仅覆盖本例列出的原生离屏/合成数据或源码退役检查，不延伸为真机与真实模型验收。" ID="N_7004" />
            <node TEXT="实际结果：通过：memoryGroupsCoreItemsAndDistinguishesSearchFromPendingEmptiness；核心内容优先单独呈现，普通内容可访问。；空态按真实原因区分，搜索提供清空入口。" ID="N_7005" />
            <node TEXT="执行时间：2026-12-11T20:07:24.941919+08:00" ID="N_7006" />
            <node TEXT="证据：docs/testing/android-native-ui-20261211.md" ID="N_7007" />
            <node TEXT="证据：docs/testing/evidence/android-redesign-20261211/TEST-io.partner.companion.UiLayoutTest.xml" ID="N_7008" />
            <node TEXT="证据：docs/testing/evidence/android-redesign-20261211/memory.png" ID="N_7009" />
          </node>
        </node>
        <node TEXT="[P1] ANDUI-07 日程主次分类与同步失败状态 · 通过" ID="CASE_ANDUI-07" FOLDED="true">
          <node TEXT="环境：Fedora / JDK17 / Robolectric4.18 API34原生图形；合成数据，无真实模型、无真机。" ID="N_7011" />
          <node TEXT="前置条件" ID="N_7012" FOLDED="true">
            <node TEXT="1. 使用本轮Android原生工程和固定SDK，不使用移动Web。" ID="N_7013" />
            <node TEXT="2. 仅使用合成数据，生产聊天、模型密钥和个人日历不参与本例。" ID="N_7014" />
          </node>
          <node TEXT="操作步骤" ID="N_7015" FOLDED="true">
            <node TEXT="1. 打开日程更多菜单，查看生活事件/通知/设备/类别说明。" ID="N_7016" />
            <node TEXT="2. 注入同步失败的日历，并测量顶部操作位置。" ID="N_7017" />
          </node>
          <node TEXT="预期结果" ID="N_7018" FOLDED="true">
            <node TEXT="1. 辅助功能保持可达，主分类为提醒与日程。" ID="N_7019" />
            <node TEXT="2. 同步错误有文字，顶部操作各48dp且不超出工具栏。" ID="N_7020" />
          </node>
          <node TEXT="证据要求" ID="N_7021" FOLDED="true">
            <node TEXT="1. 保留对应原生测试XML/Go JSON结果。" ID="N_7022" />
            <node TEXT="2. 保存实际截图或边界断言，并明确原生离屏与真机的区别。" ID="N_7023" />
          </node>
          <node TEXT="测试数据：TEST-ANDROID-UI-20261211 合成JSON/位图/音频；详见对应测试方法。" ID="N_7024" />
          <node TEXT="清理：关闭测试Activity与离屏资源；清理仅限本例临时数据，不访问个人日历。" ID="N_7025" />
          <node TEXT="执行记录：通过" ID="N_7026" FOLDED="true">
            <node TEXT="仅覆盖本例列出的原生离屏/合成数据或源码退役检查，不延伸为真机与真实模型验收。" ID="N_7027" />
            <node TEXT="实际结果：通过：agendaKeepsSecondaryDestinationsAndUsesCalendarSyncState / supportingPagesRenderNativeListsAndKeepBackendSettingsOutOfTheClient；辅助功能保持可达，主分类为提醒与日程。；同步错误有文字，顶部操作各48dp且不超出工具栏。" ID="N_7028" />
            <node TEXT="执行时间：2026-12-11T20:07:24.941919+08:00" ID="N_7029" />
            <node TEXT="证据：docs/testing/android-native-ui-20261211.md" ID="N_7030" />
            <node TEXT="证据：docs/testing/evidence/android-redesign-20261211/TEST-io.partner.companion.UiLayoutTest.xml" ID="N_7031" />
            <node TEXT="证据：docs/testing/evidence/android-redesign-20261211/agenda.png" ID="N_7032" />
          </node>
        </node>
      </node>
      <node TEXT="原生适配与通话" ID="N_7033" FOLDED="true">
        <node TEXT="[P1] ANDUI-08 夜间语义配色及文字对比 · 通过" ID="CASE_ANDUI-08" FOLDED="true">
          <node TEXT="环境：Fedora / JDK17 / Robolectric4.18 API34原生图形；合成数据，无真实模型、无真机。" ID="N_7035" />
          <node TEXT="前置条件" ID="N_7036" FOLDED="true">
            <node TEXT="1. 使用本轮Android原生工程和固定SDK，不使用移动Web。" ID="N_7037" />
            <node TEXT="2. 仅使用合成数据，生产聊天、模型密钥和个人日历不参与本例。" ID="N_7038" />
          </node>
          <node TEXT="操作步骤" ID="N_7039" FOLDED="true">
            <node TEXT="1. 以夜间390dp窗口启动原生Activity。" ID="N_7040" />
            <node TEXT="2. 渲染聊天并计算正文、次要文字与主按钮的配色对比。" ID="N_7041" />
          </node>
          <node TEXT="预期结果" ID="N_7042" FOLDED="true">
            <node TEXT="1. 使用夜间语义色，不保留浅色输入背景。" ID="N_7043" />
            <node TEXT="2. 三组配色对比均至少4.5:1。" ID="N_7044" />
          </node>
          <node TEXT="证据要求" ID="N_7045" FOLDED="true">
            <node TEXT="1. 保留对应原生测试XML/Go JSON结果。" ID="N_7046" />
            <node TEXT="2. 保存实际截图或边界断言，并明确原生离屏与真机的区别。" ID="N_7047" />
          </node>
          <node TEXT="测试数据：TEST-ANDROID-UI-20261211 合成JSON/位图/音频；详见对应测试方法。" ID="N_7048" />
          <node TEXT="清理：关闭测试Activity与离屏资源；清理仅限本例临时数据，不访问个人日历。" ID="N_7049" />
          <node TEXT="执行记录：通过" ID="N_7050" FOLDED="true">
            <node TEXT="仅覆盖本例列出的原生离屏/合成数据或源码退役检查，不延伸为真机与真实模型验收。" ID="N_7051" />
            <node TEXT="实际结果：通过：nightThemeUsesReadableNativeSurfaces；使用夜间语义色，不保留浅色输入背景。；三组配色对比均至少4.5:1。" ID="N_7052" />
            <node TEXT="执行时间：2026-12-11T20:07:24.941919+08:00" ID="N_7053" />
            <node TEXT="证据：docs/testing/android-native-ui-20261211.md" ID="N_7054" />
            <node TEXT="证据：docs/testing/evidence/android-redesign-20261211/TEST-io.partner.companion.UiLayoutTest.xml" ID="N_7055" />
            <node TEXT="证据：docs/testing/evidence/android-redesign-20261211/chat-night.png" ID="N_7056" />
          </node>
        </node>
        <node TEXT="[P1] ANDUI-09 平板导航与图片输入范围 · 通过" ID="CASE_ANDUI-09" FOLDED="true">
          <node TEXT="环境：Fedora / JDK17 / Robolectric4.18 API34原生图形；合成数据，无真实模型、无真机。" ID="N_7058" />
          <node TEXT="前置条件" ID="N_7059" FOLDED="true">
            <node TEXT="1. 使用本轮Android原生工程和固定SDK，不使用移动Web。" ID="N_7060" />
            <node TEXT="2. 仅使用合成数据，生产聊天、模型密钥和个人日历不参与本例。" ID="N_7061" />
          </node>
          <node TEXT="操作步骤" ID="N_7062" FOLDED="true">
            <node TEXT="1. 以800×1100dp窗口显示带有效位图的助手消息。" ID="N_7063" />
            <node TEXT="2. 测量导航栏、图片和输入区域。" ID="N_7064" />
          </node>
          <node TEXT="预期结果" ID="N_7065" FOLDED="true">
            <node TEXT="1. 导航栏88dp，图片宽高有效且不越过内容边界。" ID="N_7066" />
            <node TEXT="2. 输入区保持可用；本例不等于折叠真机测试。" ID="N_7067" />
          </node>
          <node TEXT="证据要求" ID="N_7068" FOLDED="true">
            <node TEXT="1. 保留对应原生测试XML/Go JSON结果。" ID="N_7069" />
            <node TEXT="2. 保存实际截图或边界断言，并明确原生离屏与真机的区别。" ID="N_7070" />
          </node>
          <node TEXT="测试数据：TEST-ANDROID-UI-20261211 合成JSON/位图/音频；详见对应测试方法。" ID="N_7071" />
          <node TEXT="清理：关闭测试Activity与离屏资源；清理仅限本例临时数据，不访问个人日历。" ID="N_7072" />
          <node TEXT="执行记录：通过" ID="N_7073" FOLDED="true">
            <node TEXT="仅覆盖本例列出的原生离屏/合成数据或源码退役检查，不延伸为真机与真实模型验收。" ID="N_7074" />
            <node TEXT="实际结果：通过：tabletUsesARailAndKeepsImagesAndInputWithinTheMainPane；导航栏88dp，图片宽高有效且不越过内容边界。；输入区保持可用；本例不等于折叠真机测试。" ID="N_7075" />
            <node TEXT="执行时间：2026-12-11T20:07:24.941919+08:00" ID="N_7076" />
            <node TEXT="证据：docs/testing/android-native-ui-20261211.md" ID="N_7077" />
            <node TEXT="证据：docs/testing/evidence/android-redesign-20261211/TEST-io.partner.companion.UiLayoutTest.xml" ID="N_7078" />
            <node TEXT="证据：docs/testing/evidence/android-redesign-20261211/chat-tablet.png" ID="N_7079" />
          </node>
        </node>
        <node TEXT="[P1] ANDUI-10 窄屏大字号通话错误与退出 · 通过" ID="CASE_ANDUI-10" FOLDED="true">
          <node TEXT="环境：Fedora / JDK17 / Robolectric4.18 API34原生图形；合成数据，无真实模型、无真机。" ID="N_7081" />
          <node TEXT="前置条件" ID="N_7082" FOLDED="true">
            <node TEXT="1. 使用本轮Android原生工程和固定SDK，不使用移动Web。" ID="N_7083" />
            <node TEXT="2. 仅使用合成数据，生产聊天、模型密钥和个人日历不参与本例。" ID="N_7084" />
          </node>
          <node TEXT="操作步骤" ID="N_7085" FOLDED="true">
            <node TEXT="1. 320×640dp、系统1.5倍字号下触发通话错误。" ID="N_7086" />
            <node TEXT="2. 点击查看原因，并检查挂断及聊天发送按钮。" ID="N_7087" />
          </node>
          <node TEXT="预期结果" ID="N_7088" FOLDED="true">
            <node TEXT="1. 原因可见，不可用操作被禁用。" ID="N_7089" />
            <node TEXT="2. 挂断在视口内且不少于48dp，聊天仍可输入发送。" ID="N_7090" />
          </node>
          <node TEXT="证据要求" ID="N_7091" FOLDED="true">
            <node TEXT="1. 保留对应原生测试XML/Go JSON结果。" ID="N_7092" />
            <node TEXT="2. 保存实际截图或边界断言，并明确原生离屏与真机的区别。" ID="N_7093" />
          </node>
          <node TEXT="测试数据：TEST-ANDROID-UI-20261211 合成JSON/位图/音频；详见对应测试方法。" ID="N_7094" />
          <node TEXT="清理：关闭测试Activity与离屏资源；清理仅限本例临时数据，不访问个人日历。" ID="N_7095" />
          <node TEXT="执行记录：通过" ID="N_7096" FOLDED="true">
            <node TEXT="仅覆盖本例列出的原生离屏/合成数据或源码退役检查，不延伸为真机与真实模型验收。" ID="N_7097" />
            <node TEXT="实际结果：通过：largeSystemFontKeepsCallActionsVisibleAndErrorsInspectable；原因可见，不可用操作被禁用。；挂断在视口内且不少于48dp，聊天仍可输入发送。" ID="N_7098" />
            <node TEXT="执行时间：2026-12-11T20:07:24.941919+08:00" ID="N_7099" />
            <node TEXT="证据：docs/testing/android-native-ui-20261211.md" ID="N_7100" />
            <node TEXT="证据：docs/testing/evidence/android-redesign-20261211/TEST-io.partner.companion.UiLayoutTest.xml" ID="N_7101" />
            <node TEXT="证据：docs/testing/evidence/android-redesign-20261211/call-large-font.png" ID="N_7102" />
          </node>
        </node>
        <node TEXT="[P1] ANDUI-11 窗口切换保留正在编辑的内容 · 通过" ID="CASE_ANDUI-11" FOLDED="true">
          <node TEXT="环境：Fedora / JDK17 / Robolectric4.18 API34原生图形；合成数据，无真实模型、无真机。" ID="N_7104" />
          <node TEXT="前置条件" ID="N_7105" FOLDED="true">
            <node TEXT="1. 使用本轮Android原生工程和固定SDK，不使用移动Web。" ID="N_7106" />
            <node TEXT="2. 仅使用合成数据，生产聊天、模型密钥和个人日历不参与本例。" ID="N_7107" />
          </node>
          <node TEXT="操作步骤" ID="N_7108" FOLDED="true">
            <node TEXT="1. 在手机窗口填写草稿、附图并注入一条回复。" ID="N_7109" />
            <node TEXT="2. 切换800dp配置后回到390dp。" ID="N_7110" />
          </node>
          <node TEXT="预期结果" ID="N_7111" FOLDED="true">
            <node TEXT="1. 底部导航与侧栏按窗口切换。" ID="N_7112" />
            <node TEXT="2. 草稿、图片附件、消息未丢失；不含真实旋转硬件验收。" ID="N_7113" />
          </node>
          <node TEXT="证据要求" ID="N_7114" FOLDED="true">
            <node TEXT="1. 保留对应原生测试XML/Go JSON结果。" ID="N_7115" />
            <node TEXT="2. 保存实际截图或边界断言，并明确原生离屏与真机的区别。" ID="N_7116" />
          </node>
          <node TEXT="测试数据：TEST-ANDROID-UI-20261211 合成JSON/位图/音频；详见对应测试方法。" ID="N_7117" />
          <node TEXT="清理：关闭测试Activity与离屏资源；清理仅限本例临时数据，不访问个人日历。" ID="N_7118" />
          <node TEXT="执行记录：通过" ID="N_7119" FOLDED="true">
            <node TEXT="仅覆盖本例列出的原生离屏/合成数据或源码退役检查，不延伸为真机与真实模型验收。" ID="N_7120" />
            <node TEXT="实际结果：通过：resizingTheWindowPreservesDraftAttachmentsAndCurrentMessages；底部导航与侧栏按窗口切换。；草稿、图片附件、消息未丢失；不含真实旋转硬件验收。" ID="N_7121" />
            <node TEXT="执行时间：2026-12-11T20:07:24.941919+08:00" ID="N_7122" />
            <node TEXT="证据：docs/testing/android-native-ui-20261211.md" ID="N_7123" />
            <node TEXT="证据：docs/testing/evidence/android-redesign-20261211/TEST-io.partner.companion.UiLayoutTest.xml" ID="N_7124" />
          </node>
        </node>
      </node>
      <node TEXT="旧工程退役" ID="N_7125" FOLDED="true">
        <node TEXT="[P0] RETIRE-01 移除uni-app x且兼容旧配置 · 通过" ID="CASE_RETIRE-01" FOLDED="true">
          <node TEXT="环境：隔离PG测试与本机源码/Compose检查；不重建或重启正式容器。" ID="N_7127" />
          <node TEXT="前置条件" ID="N_7128" FOLDED="true">
            <node TEXT="1. 使用本轮Android原生工程和固定SDK，不使用移动Web。" ID="N_7129" />
            <node TEXT="2. 仅使用合成数据，生产聊天、模型密钥和个人日历不参与本例。" ID="N_7130" />
          </node>
          <node TEXT="操作步骤" ID="N_7131" FOLDED="true">
            <node TEXT="1. 检查源码/构建/配置删除清单并校验两份Compose。" ID="N_7132" />
            <node TEXT="2. 用Go测试访问旧路由及陈旧资源，加载并导出含mobile_dir的旧YAML。" ID="N_7133" />
          </node>
          <node TEXT="预期结果" ID="N_7134" FOLDED="true">
            <node TEXT="1. 维护入口只剩PC、后台与Android；macOS Swift连接器保留。" ID="N_7135" />
            <node TEXT="2. 旧移动资源返回410，旧字段读取兼容、导出移除；不改已有业务数据。" ID="N_7136" />
          </node>
          <node TEXT="证据要求" ID="N_7137" FOLDED="true">
            <node TEXT="1. 保留对应原生测试XML/Go JSON结果。" ID="N_7138" />
            <node TEXT="2. 保存实际截图或边界断言，并明确原生离屏与真机的区别。" ID="N_7139" />
          </node>
          <node TEXT="测试数据：TEST-ANDROID-UI-20261211 合成JSON/位图/音频；详见对应测试方法。" ID="N_7140" />
          <node TEXT="清理：关闭测试Activity与离屏资源；清理仅限本例临时数据，不访问个人日历。" ID="N_7141" />
          <node TEXT="执行记录：通过" ID="N_7142" FOLDED="true">
            <node TEXT="仅覆盖本例列出的原生离屏/合成数据或源码退役检查，不延伸为真机与真实模型验收。" ID="N_7143" />
            <node TEXT="实际结果：通过：TestDesktopAdminAndRetiredMobileRoutes / TestLegacyMobileConfigurationLoadsAndIsRemovedFromExport；维护入口只剩PC、后台与Android；macOS Swift连接器保留。；旧移动资源返回410，旧字段读取兼容、导出移除；不改已有业务数据。" ID="N_7144" />
            <node TEXT="执行时间：2026-12-11T20:07:24.941919+08:00" ID="N_7145" />
            <node TEXT="证据：docs/testing/android-native-ui-20261211.md" ID="N_7146" />
            <node TEXT="证据：docs/testing/evidence/android-redesign-20261211/android-redesign-go-all-20261211.jsonl" ID="N_7147" />
            <node TEXT="证据：docs/testing/evidence/android-redesign-20261211/uniapp-removal-20261211.json" ID="N_7148" />
          </node>
        </node>
      </node>
    </node>
  </node>
</map>