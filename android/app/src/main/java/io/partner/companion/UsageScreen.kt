package io.partner.companion

import android.view.Gravity
import android.widget.*
import org.json.JSONArray
import org.json.JSONObject
import java.time.LocalDate

private data class UsageDashboard(val report:JSONObject,val trend:JSONObject,val settings:JSONObject,val conversations:JSONArray)
fun MainActivity.showUsage(group:String="model",days:Int=30) {
    pageVersion++;body.removeAllViews();setToolbar("用量与费用")
    if(needConnection())return
    usageSection(body,group,days)
}

// Filters only replace this region, so profile information and in-flight edits survive changes.
// 个人页和用量详情共用报表加载逻辑，时间范围与分组选择共同决定请求参数。
fun MainActivity.usageSection(parent:LinearLayout,initialGroup:String="model",initialDays:Int=30) {
    val section=column()
    parent.addView(section,LinearLayout.LayoutParams(-1,-2))
    val groups=listOf("model" to "模型","provider" to "供应商","conversation" to "会话","purpose" to "能力用途","day" to "每日")
    val periods=listOf(1 to "24 小时",7 to "7 天",30 to "30 天",90 to "90 天")
    var request=0
    fun refresh(group:String,days:Int) {
        val id=++request
        section.removeAllViews()
        val filters=row()
        filters.addView(chip("近 "+periods.first {it.first==days}.second+"  ﹀",true) {
            choose("时间范围",periods.map {it.second}){refresh(group,periods[it].first)}
        })
        filters.addView(chip("按"+groups.first {it.first==group}.second+"  ﹀",true) {
            choose("统计维度",groups.map {it.second}){refresh(groups[it].first,days)}
        })
        section.addView(HorizontalScrollView(this).apply {isHorizontalScrollBarEnabled=false;addView(filters)})
        val content=column();section.addView(content)
        if(store.current().token.isEmpty()) {content.addView(caption("连接个人服务后查看用量。"));return}
        content.addView(caption("正在读取统计…"))
        val from=java.net.URLEncoder.encode(java.time.Instant.now().minusSeconds(days.toLong()*86400).toString(),"UTF-8")
        task({c -> runCatching {
            val report=api.objectValue(c,"/usage?group=$group&from=$from")
            val trend=if(group=="day")report else api.objectValue(c,"/usage?group=day&from=$from")
            val config=if(group in listOf("model","provider") && settings.length()==0)api.objectValue(c,"/settings") else settings
            val conversations=if(group=="conversation")api.array(c,"/conversations?kind=all") else JSONArray()
            UsageDashboard(report,trend,config,conversations)
        }}) {result ->
            if(id!=request)return@task
            content.removeAllViews()
            result.onSuccess {v ->renderUsageReport(content,group,v.report,v.settings,v.conversations,v.trend)}
                .onFailure {emptyState("暂时无法读取用量","请检查服务连接。","usage",content,"重试"){refresh(group,days)}}
        }
    }
    refresh(initialGroup,initialDays)
}
private fun knownTokenCount(item:JSONObject,field:String,missing:String):String {
    val unknown=item.optLong(missing,item.optLong("unknown_tokens"));val requests=item.optLong("requests")
    return if(requests>0&&unknown>=requests)"—" else (if(unknown>0)"≥" else "")+item.optLong(field).toString()
}
private fun compactUsage(value:Double):String = when {value>=1_000_000->"%.2fM".format(value/1_000_000);value>=1000->"%.1fk".format(value/1000);value>=1->"%.0f".format(value);value==0.0->"0";else->"%.4f".format(value)}
// 将后端聚合值转换为摘要、图表和表格，区分已知金额和缺少计量的调用。
fun MainActivity.renderUsageReport(parent:LinearLayout,group:String,report:JSONObject,config:JSONObject=JSONObject(),chats:JSONArray=JSONArray(),trendReport:JSONObject=JSONObject()) {
    report.optJSONArray("historical_estimates")?.objects()?.forEach { item ->
        parent.addView(label("历史参考费用　"+item.optString("currency")+" "+"%.6f".format(item.optDouble("estimated_cost")),16,true))
        parent.addView(caption(item.optInt("requests").toString()+" 次缺少原报价的调用按当前价估算，未扣免费额度，不计入预算。"+
            (if(item.optBoolean("peak_reference")) "方舟 DeepSeek 按高峰价估算。" else "")+
            (if(item.optBoolean("limited")) "仅核对最近 1 万条。" else "")))
    }
    val pools=report.optJSONArray("allowances")?.objects().orEmpty()
    if(pools.isNotEmpty())listRow(parent,"当前余额与额度","查看供应商最近一次同步结果","usage"){
        sheet("当前余额与额度"){_ ->pools.forEach {pool ->
            addView(label(pool.optString("label"),16,true))
            val state=if(pool.optBoolean("stale"))"上次成功同步" else "更新于"
            addView(caption(pool.optString("remaining")+" "+pool.optString("unit")+" · "+state+" "+displayDate(pool.optString("updated_at"))))
            divider(this)
        }}
    }
    val totals=report.optJSONArray("totals")?.objects().orEmpty()
    if(totals.isEmpty()){emptyState("从下一次对话开始记录","实际费用以供应商账单为准。","usage",parent);return}
    val content=column();parent.addView(content)
    var currency=totals.first().optString("currency");var metric="tokens";var ascending=false;var tableLimit=100
    fun name(key:String):String=when(group) {
        "model"->config.optJSONArray("profiles")?.objects()?.find {it.optString("id")==key}?.optString("name") ?: key
        "provider"->config.optJSONArray("endpoints")?.objects()?.find {it.optString("id")==key}?.optString("name") ?: key
        "conversation"->chats.objects().find {it.optString("id")==key}?.let {(if(it.optString("kind")=="call")"电话 · " else "文字 · ")+it.optString("title")} ?: key.ifEmpty {"后台独立调用"}
        "purpose"->mapOf("chat" to "陪伴对话","tools" to "工具规划","memory" to "记忆整理","intent" to "语义判断","stt" to "语音识别","tts" to "语音合成","realtime_stt" to "流式识别","realtime_tts" to "流式合成","embedding" to "向量检索","rerank" to "召回重排")[key] ?: key
        else->key
    }
    fun point(item:JSONObject,label:String):UsagePoint {
        val requests=item.optLong("requests");val unknown=item.optLong(if(metric=="cost")"unknown_cost" else "unknown_tokens")
        val number=when(metric){"cost"->item.optDouble("estimated_cost");"requests"->requests.toDouble();else->item.optDouble("total_tokens")}
        return UsagePoint(label,if(metric!="requests"&&requests>0&&unknown>=requests)null else number,metric!="requests"&&unknown>0&&unknown<requests)
    }
    fun render() {
        content.removeAllViews()
        if(totals.size>1){val currencies=row();totals.forEach {total ->val code=total.optString("currency");currencies.addView(chip(code.ifEmpty {"未计价"},currency==code){currency=code;render()})};content.addView(HorizontalScrollView(this).apply {isHorizontalScrollBarEnabled=false;addView(currencies)},LinearLayout.LayoutParams(-1,-2).apply {topMargin=dp(12);bottomMargin=dp(8)})}
        val total=totals.first {it.optString("currency")==currency};val partial=total.optLong("unknown_cost")>0;val unknown=partial&&total.optLong("unknown_cost")>=total.optLong("requests")
        val summary=column().apply {
            background=rounded(Palette.inset,20);setPadding(dp(18),dp(16),dp(18),dp(16))
            addView(caption("预估费用  ·  "+currency.ifEmpty {"未计价"}))
            val amount=if(unknown)"—" else (if(partial)"≥ " else "")+"%.4f".format(total.optDouble("estimated_cost"))
            addView(label(amount,30,true))
            addView(label(knownTokenCount(total,"total_tokens","unknown_tokens")+" Token   ·   "+total.optLong("requests")+" 次调用",14))
            if(partial||total.optLong("unknown_tokens")>0)addView(caption("未知用量 "+total.optLong("unknown_tokens")+" 次 · 未知费用 "+total.optLong("unknown_cost")+" 次"))
        }
        content.addView(summary,LinearLayout.LayoutParams(-1,-2).apply {topMargin=dp(12);bottomMargin=dp(14)})
        val dimensions=row();listOf("tokens" to "Token","cost" to "费用","requests" to "调用次数").forEach {(id,title)->dimensions.addView(chip(title,metric==id){metric=id;render()})};content.addView(HorizontalScrollView(this).apply {isHorizontalScrollBarEnabled=false;addView(dimensions)},LinearLayout.LayoutParams(-1,-2).apply {bottomMargin=dp(8)})
        val valueFormat:(Double)->String=if(metric=="cost"){{v ->if(v==0.0)"0" else "%.4f".format(v)}} else ::compactUsage
        val dayGroups=(trendReport.optJSONArray("groups") ?: if(group=="day")report.optJSONArray("groups") else null)?.objects().orEmpty().filter {it.optString("currency")==currency}
        content.addView(label("每日趋势 · "+when(metric){"cost"->currency;"requests"->"次";else->"Token"},18,true))
        if(dayGroups.isNotEmpty()) {
            val byDay=dayGroups.associateBy {it.optString("key").take(10)};val zone=runCatching {java.time.ZoneId.of(trendReport.optString("timezone",report.optString("timezone","Asia/Shanghai")))}.getOrDefault(java.time.ZoneId.of("Asia/Shanghai"));val from=runCatching {java.time.Instant.parse(trendReport.optString("from").ifEmpty {report.optString("from")}).atZone(zone).toLocalDate()}.getOrElse {LocalDate.parse(byDay.keys.min())}
            val to=runCatching {java.time.Instant.parse(trendReport.optString("to").ifEmpty {report.optString("to")}).atZone(zone).toLocalDate()}.getOrElse {LocalDate.parse(byDay.keys.max())}
            val days=mutableListOf<UsagePoint>();var date=from
            while(!date.isAfter(to)&&days.size<93){val key=date.toString();val value=byDay[key];days.add(if(value==null)UsagePoint(key,0.0) else point(value,key));date=date.plusDays(1)}
            val chart=UsageChart(this,days,false,valueFormat);content.addView(HorizontalScrollView(this).apply {isHorizontalScrollBarEnabled=false;addView(chart,android.view.ViewGroup.LayoutParams(maxOf(resources.displayMetrics.widthPixels-dp(44),dp(days.size*14+60)),dp(222)))})
        } else content.addView(caption("当前范围还没有每日明细。"))
        val entries=report.optJSONArray("groups")?.objects().orEmpty().filter {it.optString("currency")==currency}
        val sorted=entries.sortedWith(compareBy<JSONObject> {point(it,name(it.optString("key"))).value ?: Double.NEGATIVE_INFINITY}.let {if(ascending)it else it.reversed()})
        content.addView(label("分类对比 · 前8项",18,true));val chartPoints=sorted.take(8).map {point(it,name(it.optString("key")))}
        if(chartPoints.isNotEmpty())content.addView(UsageChart(this,chartPoints,true,valueFormat),LinearLayout.LayoutParams(-1,dp(chartPoints.size*42+32)))
        content.addView(caption("柱形从0开始，单位与上方筛选一致；≥表示仍有未知用量。点击柱形查看数值。"))
        val heading=row();heading.addView(label("统计明细",18,true),LinearLayout.LayoutParams(0,-2,1f));heading.addView(button(if(ascending)"升序 ↑" else "降序 ↓"){ascending=!ascending;render()});content.addView(heading)
        val table=TableLayout(this);val widths=intArrayOf(178,80,106,106,106,106,132,150)
        fun tableRow(values:List<String>,header:Boolean=false):TableRow {
            val row=TableRow(this).apply {if(header)background=rounded(Palette.inset,12)}
            values.forEachIndexed {i,text ->row.addView(label(text,if(header)12 else 13,header).apply {setPadding(dp(12),dp(12),dp(12),dp(12));gravity=if(i==0)Gravity.START else Gravity.END;maxLines=2;ellipsize=android.text.TextUtils.TruncateAt.END},TableRow.LayoutParams(dp(widths[i]),-2))};table.addView(row);return row
        }
        tableRow(listOf("维度","调用","输入Token","输出Token","缓存Token","总Token","已知费用 $currency","未知Token／费用"),true)
        sorted.take(tableLimit).forEach {item ->val requests=item.optLong("requests");val knownCost=if(item.optLong("unknown_cost")>=requests&&requests>0)"—" else "%.6f".format(item.optDouble("estimated_cost"));val knownTokens=if(item.optLong("unknown_tokens")>=requests&&requests>0)"—" else (if(item.optLong("unknown_tokens")>0)"≥" else "")+item.optLong("total_tokens").toString()
            val row=tableRow(listOf(name(item.optString("key")),requests.toString(),knownTokenCount(item,"input_tokens","unknown_input"),knownTokenCount(item,"output_tokens","unknown_output"),knownTokenCount(item,"cached_tokens","unknown_cached"),knownTokens,knownCost,"${item.optLong("unknown_tokens")}／${item.optLong("unknown_cost")}"));row.background=ripple();row.setOnClickListener {sheet(name(item.optString("key"))){_ ->addView(label("${requests}次调用 · ${item.optLong("failed")}次失败",18));addView(caption("输入 ${item.optLong("input_tokens")} · 输出 ${item.optLong("output_tokens")} · 缓存 ${item.optLong("cached_tokens")} Token\n已知费用 $knownCost $currency\n未知Token ${item.optLong("unknown_tokens")}次 · 未知费用 ${item.optLong("unknown_cost")}次"))}}
        }
        content.addView(caption("向右滑动查看全部列 →"));content.addView(HorizontalScrollView(this).apply {isHorizontalScrollBarEnabled=true;addView(table)})
        content.addView(caption("表格可左右滑动。展示当前分组前${minOf(tableLimit,sorted.size)}项；费用按币种分开，实际费用以供应商账单为准。报价来源与预算阈值在管理后台设置。"))
        if(sorted.size>tableLimit)content.addView(button("再显示100项"){tableLimit+=100;render()})
        val calls=report.optJSONArray("calls")?.objects().orEmpty().filter {it.optString("currency")==currency}
        if(calls.isNotEmpty())listRow(content,"最近调用明细","本范围最多100条调用记录。","usage"){sheet("调用明细"){_ ->calls.forEach {call ->addView(label(call.optString("model"),16,true));addView(caption("${displayDate(call.optString("started_at"))} · ${call.optString("purpose")}\n${call.optString("provider")} · ${call.optString("status")}\nToken ${if(call.isNull("total_tokens"))"未知" else call.optString("total_tokens")} · 费用 ${if(call.isNull("estimated_cost"))"未知" else call.optString("estimated_cost")} $currency"));divider(this)}}}
    };render()
}
