package io.partner.companion

import org.json.JSONObject
import java.text.NumberFormat
import java.util.Locale

// /usage 按分组和币种返回多行。同一个模型或同一天只展示一行，只有金额需要区分币种。
internal class UsageLine(val key:String="") {
    var requests=0L
    var failed=0L
    var tokens:Long?=null
    var input:Long?=null
    var output:Long?=null
    var cached:Long?=null
    var priced=0L
    val amounts=linkedMapOf<String,Double>()

    fun add(row:JSONObject) {
        val count=row.optLong("requests")
        requests+=count
        failed+=row.optLong("failed")
        // 全部缺测时 SQL 聚合值也是 0，需要用样本数区分缺测和确实为零。
        fun accumulate(current:Long?,field:String,missing:String):Long? {
            if(row.isNull(field)||count<=row.optLong(missing,row.optLong("unknown_tokens")))return current
            return (current ?: 0L)+row.optLong(field)
        }
        tokens=accumulate(tokens,"total_tokens","unknown_tokens")
        input=accumulate(input,"input_tokens","unknown_input")
        output=accumulate(output,"output_tokens","unknown_output")
        cached=accumulate(cached,"cached_tokens","unknown_cached")
        val code=row.usageCurrency()
        val known=count-row.optLong("unknown_cost")
        val amount=row.optDouble("estimated_cost")
        if(code.isNotEmpty()&&known>0&&amount.isFinite()){
            priced+=known
            amounts[code]=(amounts[code] ?: 0.0)+amount
        }
    }

    fun value(metric:String):Double?=when(metric) {
        "requests" -> requests.toDouble()
        "tokens" -> tokens?.toDouble()
        else -> amounts[metric]
    }

    fun fees(separator:String="  ")=amounts.entries.joinToString(separator) { usageMoney(it.value,it.key) }.ifEmpty {"—"}
}

internal fun groupedUsage(rows:List<JSONObject>):List<UsageLine> {
    val lines=linkedMapOf<String,UsageLine>()
    for(row in rows){
        val key=row.optString("key")
        lines.getOrPut(key){UsageLine(key)}.add(row)
    }
    return lines.values.toList()
}

internal fun JSONObject.usageCurrency()=if(isNull("currency"))"" else optString("currency").trim().uppercase(Locale.ROOT)
internal fun usageSymbol(code:String)=when(code){"CNY"->"¥";"USD"->"US$";else->"$code "}
internal fun usageCount(n:Long?)=n?.let {NumberFormat.getIntegerInstance(Locale.CHINA).format(it)} ?: "—"
internal fun usageMoney(amount:Double,code:String):String {
    val symbol=usageSymbol(code)
    if(amount>0 && amount<0.000001)return "< ${symbol}0.000001"
    return symbol+NumberFormat.getNumberInstance(Locale.CHINA).apply {
        minimumFractionDigits=2
        maximumFractionDigits=if(kotlin.math.abs(amount)<0.001)6 else 4
    }.format(amount)
}
