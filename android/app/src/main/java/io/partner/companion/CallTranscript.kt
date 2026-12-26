package io.partner.companion

import org.json.JSONObject

/** A call has its own transcript and never updates the text composer's messages. */
class CallTranscript {
    val messages=mutableListOf<JSONObject>()
    private var assistant=""
    // 按通话事件更新当前语句，临时识别文字可以被最终识别结果替换。
    fun accept(type:String,data:JSONObject) {
        when(type) {
            "start"->{data.optJSONObject("user")?.takeIf { it.optString("id").isNotEmpty() }?.let { user ->if(messages.none { it.optString("id")==user.optString("id") })messages.add(user) };data.optJSONObject("assistant")?.let { reply ->assistant=reply.optString("id");messages.removeAll { it.optString("id")==assistant };messages.add(reply) }}
            "delta"->messages.find { it.optString("id")==assistant }?.let { it.put("content",it.optString("content")+data.optString("text")) }
            "done"->messages.find { it.optString("id")==assistant }?.put("status",data.optString("status","completed"))
        }
    }
    fun reply()=messages.lastOrNull { it.optString("role")=="assistant" }?.optString("content").orEmpty()
}
