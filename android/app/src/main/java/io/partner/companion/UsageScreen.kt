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
private fun compactUsage(value:Double):String = when {value>=1_000_000->"%.2fM".format(value/1_000_000);value>=1000->"%.1fk".format(value/1000);value>=1->"%.0f".format(value);value==0.0->"0";else->"%.4f".format(value)}
// 将后端聚合值转换为摘要、图表和表格，区分已知金额和缺少计量的调用。
fun MainActivity.renderUsageReport(parent:LinearLayout,group:String,report:JSONObject,config:JSONObject=JSONObject(),chats:JSONArray=JSONArray(),trendReport:JSONObject=JSONObject()) {
    val pools=report.optJSONArray("allowances")?.objects().orEmpty()
    if(pools.isNotEmpty())listRow(parent,"当前余额与额度","查看供应商最近一次同步结果","usage"){
        sheet("当前余额与额度"){_ ->pools.forEach {pool ->
            addView(label(pool.optString("label"),16,true))
            val state=if(pool.optBoolean("stale"))"上次成功同步" else "更新于"
            val unit=pool.optString("unit")
            val remaining=if(unit=="CNY"||unit=="USD")usageMoney(pool.optDouble("remaining"),unit) else pool.optString("remaining")+" "+unit
            addView(caption(remaining+" · "+state+" "+displayDate(pool.optString("updated_at"))))
            divider(this)
        }}
    }
    // 直接使用完整总计。分组明细有条数上限，不能拿它反算总用量。
    val total=UsageLine()
    report.optJSONArray("totals")?.objects()?.forEach(total::add)
    if(total.requests==0L){emptyState("这段时间还没有用量记录","可切换时间范围查看。","usage",parent);return}
    val entries=groupedUsage(report.optJSONArray("groups")?.objects().orEmpty())
    val dayGroups=if(group=="day")entries else groupedUsage(trendReport.optJSONArray("groups")?.objects().orEmpty())
    val metrics=linkedMapOf<String,String>()
    if(total.tokens!=null)metrics["tokens"]="Token"
    for(code in total.amounts.keys)metrics[code]=if(total.amounts.size==1)"费用" else "费用 ${usageSymbol(code).trim()}"
    metrics["requests"]="调用次数"
    var metric=metrics.keys.first()
    var ascending=false
    var tableLimit=100
    val content=column();parent.addView(content)
    fun name(key:String):String=when(group) {
        "model"->config.optJSONArray("profiles")?.objects()?.find {it.optString("id")==key}?.optString("name") ?: key
        "provider"->config.optJSONArray("endpoints")?.objects()?.find {it.optString("id")==key}?.optString("name") ?: key
        "conversation"->chats.objects().find {it.optString("id")==key}?.let {(if(it.optString("kind")=="call")"电话 · " else "文字 · ")+it.optString("title")} ?: key.ifEmpty {"后台独立调用"}
        "purpose"->mapOf("chat" to "陪伴对话","tools" to "工具规划","memory" to "记忆整理","information" to "信息提取","summary" to "会话摘要","intent" to "语义判断","stt" to "语音识别","tts" to "语音合成","realtime_stt" to "流式识别","realtime_tts" to "流式合成","embedding" to "向量检索","rerank" to "召回重排")[key] ?: key
        else->key
    }
    val summary=column().apply {
        background=rounded(Palette.inset,20);setPadding(dp(18),dp(16),dp(18),dp(16))
        if(total.priced>0){
            val coverage=if(total.priced<total.requests)" · 来自 ${usageCount(total.priced)} 次调用" else ""
            addView(caption("费用小计$coverage"))
            addView(label(total.fees("\n"),if(total.amounts.size>1)23 else 28,true))
        }
        val tokens=if(total.tokens!=null)"   ·   ${usageCount(total.tokens)} Token" else ""
        addView(label("${usageCount(total.requests)} 次调用$tokens",if(total.priced>0)14 else 17,total.priced==0L))
    }
    content.addView(summary,LinearLayout.LayoutParams(-1,-2).apply {topMargin=dp(12);bottomMargin=dp(14)})
    val charts=column();content.addView(charts)
    fun render() {
        charts.removeAllViews()
        if(metrics.size>1){
            val dimensions=row()
            metrics.forEach {(id,title)->dimensions.addView(chip(title,metric==id){metric=id;render()})}
            charts.addView(HorizontalScrollView(this).apply {isHorizontalScrollBarEnabled=false;addView(dimensions)},
                LinearLayout.LayoutParams(-1,-2).apply {bottomMargin=dp(8)})
        }
        // 同一次绘制共享指标和单位，切换时重新计算每日数值和分类排序。
        val selected=metric
        val isCost=selected in total.amounts
        val valueFormat:(Double)->String=if(isCost){{v ->usageMoney(v,selected).removePrefix(usageSymbol(selected))}} else ::compactUsage
        val unit=when(selected){"requests"->"次";"tokens"->"Token";else->usageSymbol(selected).trim()}
        val title=if(isCost)"费用（$unit）" else metrics.getValue(selected)
        charts.addView(label("每日趋势 · $title",18,true))
        if(dayGroups.isNotEmpty()) {
            val byDay=dayGroups.associateBy {it.key.take(10)}
            val zone=runCatching {java.time.ZoneId.of(trendReport.optString("timezone",report.optString("timezone","Asia/Shanghai")))}.getOrDefault(java.time.ZoneId.of("Asia/Shanghai"))
            fun date(field:String,fallback:String)=runCatching {
                java.time.Instant.parse(trendReport.optString(field).ifEmpty {report.optString(field)}).atZone(zone).toLocalDate()
            }.getOrElse {LocalDate.parse(fallback)}
            val to=date("to",byDay.keys.max())
            val days=mutableListOf<UsagePoint>()
            var day=date("from",byDay.keys.min())
            while(!day.isAfter(to)&&days.size<93){
                val key=day.toString()
                val line=byDay[key]
                // 无调用的日期为零，有调用但该指标缺测则留空。
                days.add(UsagePoint(key,if(line==null)0.0 else line.value(selected)))
                day=day.plusDays(1)
            }
            val chart=UsageChart(this,days,false,valueFormat)
            charts.addView(HorizontalScrollView(this).apply {
                isHorizontalScrollBarEnabled=false
                addView(chart,android.view.ViewGroup.LayoutParams(maxOf(resources.displayMetrics.widthPixels-dp(44),dp(days.size*14+60)),dp(222)))
            })
        } else charts.addView(caption("当前范围还没有每日明细。"))
        val sorted=entries.sortedWith(compareBy<UsageLine>{it.value(selected)==null}.thenBy {
            (it.value(selected) ?: 0.0)*(if(ascending)1 else -1)
        })
        val chartPoints=sorted.filter {it.value(selected)!=null}.take(8).map {UsagePoint(name(it.key),it.value(selected))}
        if(chartPoints.isNotEmpty()){
            charts.addView(label("分类对比 · $unit",18,true))
            charts.addView(UsageChart(this,chartPoints,true,valueFormat),LinearLayout.LayoutParams(-1,dp(chartPoints.size*42+32)))
        }
        val heading=row()
        heading.addView(label("统计明细",18,true),LinearLayout.LayoutParams(0,-2,1f))
        heading.addView(button(if(ascending)"升序 ↑" else "降序 ↓"){ascending=!ascending;render()})
        charts.addView(heading)
        val table=TableLayout(this)
        // 常用四列优先放在一屏，计量细分列仍可横滑查看。
        val widths=mapOf("分组" to 98,"调用" to 52,"Token" to 86,"费用小计" to 100)
        val headers=mutableListOf("分组","调用")
        if(total.tokens!=null)headers.add("Token")
        if(total.priced>0)headers.add("费用小计")
        if(total.input!=null)headers.add("输入")
        if(total.output!=null)headers.add("输出")
        if(total.cached!=null)headers.add("缓存")
        fun tableRow(values:List<String>,header:Boolean=false):TableRow {
            val row=TableRow(this).apply {if(header)background=rounded(Palette.inset,12)}
            values.forEachIndexed {i,text ->row.addView(label(text,if(header)12 else 13,header).apply {
                setPadding(dp(4),dp(12),dp(4),dp(12))
                gravity=if(i==0)Gravity.START else Gravity.END
                if(i==0){maxLines=2;ellipsize=android.text.TextUtils.TruncateAt.END}
            },TableRow.LayoutParams(dp(widths[headers[i]] ?: 100),-2))}
            table.addView(row)
            return row
        }
        tableRow(headers,true)
        sorted.take(tableLimit).forEach {item ->
            val values=mutableListOf(name(item.key),usageCount(item.requests))
            if(total.tokens!=null)values.add(usageCount(item.tokens))
            if(total.priced>0)values.add(item.fees("\n"))
            if(total.input!=null)values.add(usageCount(item.input))
            if(total.output!=null)values.add(usageCount(item.output))
            if(total.cached!=null)values.add(usageCount(item.cached))
            val row=tableRow(values)
            row.background=ripple()
            row.setOnClickListener {sheet(name(item.key)){_ ->
                addView(label("${usageCount(item.requests)} 次调用 · ${usageCount(item.failed)} 次失败或中断",18))
                if(item.priced>0)addView(caption("费用小计 ${item.fees()} · 来自 ${usageCount(item.priced)} 次调用"))
                if(item.tokens!=null)addView(caption("Token ${usageCount(item.tokens)}"))
                item.input?.let {addView(caption("输入 ${usageCount(it)}"))}
                item.output?.let {addView(caption("输出 ${usageCount(it)}"))}
                item.cached?.let {addView(caption("缓存 ${usageCount(it)}"))}
            }}
        }
        if(headers.sumOf { dp(widths[it] ?: 100) }>resources.displayMetrics.widthPixels-dp(40))
            charts.addView(caption("向右滑动查看全部列 →"))
        charts.addView(HorizontalScrollView(this).apply {isHorizontalScrollBarEnabled=true;addView(table)})
        if(sorted.size>tableLimit)charts.addView(button("再显示100项"){tableLimit+=100;render()})
    }
    render()
    val calls=report.optJSONArray("calls")?.objects().orEmpty()
    if(calls.isNotEmpty())listRow(content,"最近调用明细","查看 ${calls.size} 条调用记录","usage"){
        sheet("调用明细"){_ ->calls.forEach {call ->
            addView(label(call.optString("model"),16,true))
            addView(caption("${displayDate(call.optString("started_at"))} · ${call.optString("purpose")}\n${call.optString("provider")} · ${call.optString("status")}"))
            val details=mutableListOf<String>()
            if(!call.isNull("total_tokens"))details.add("${usageCount(call.optLong("total_tokens"))} Token")
            val code=call.usageCurrency()
            val amount=call.optDouble("estimated_cost")
            if(code.isNotEmpty()&&amount.isFinite())details.add(usageMoney(amount,code))
            if(details.isNotEmpty())addView(caption(details.joinToString(" · ")))
            divider(this)
        }}
    }
}
