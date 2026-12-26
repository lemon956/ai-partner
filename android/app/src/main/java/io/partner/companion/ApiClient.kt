package io.partner.companion

import okhttp3.*
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.RequestBody.Companion.toRequestBody
import org.json.JSONArray
import org.json.JSONObject
import org.json.JSONTokener
import java.io.IOException
import java.util.concurrent.TimeUnit

fun obj(vararg values: Pair<String, Any?>) = JSONObject().apply { values.forEach { put(it.first, it.second ?: JSONObject.NULL) } }
fun JSONArray.objects(): List<JSONObject> = (0 until length()).mapNotNull { optJSONObject(it) }
class ApiException(val status: Int, message: String) : IOException(message)

// 以发起请求时的连接快照构建 HTTP 请求，避免切换服务时混用地址和访问凭据。
class ApiClient {
    // No redirect may forward an owner/device credential to an unselected destination.
    val http = OkHttpClient.Builder().connectTimeout(15, TimeUnit.SECONDS).readTimeout(180, TimeUnit.SECONDS).writeTimeout(30, TimeUnit.SECONDS).followRedirects(false).followSslRedirects(false).build()
    fun request(connection: Connection, path: String, method: String = "GET", value: JSONObject? = null, body: RequestBody? = null): Call {
        require(connection.base.isNotEmpty()) { "请先配置后端连接" }
        require(connection.token.length<=4096 && connection.token.none { it<' ' || it=='\u007f' }) { "访问令牌格式无效" }
        val builder = Request.Builder().url(connection.base + "/api" + path)
        if (connection.token.isNotEmpty()) builder.header("Authorization", "Bearer " + connection.token)
        builder.method(method, if (method == "GET" || method == "HEAD") null else body ?: (value?.toString() ?: "{}").toRequestBody("application/json".toMediaType()))
        return http.newCall(builder.build())
    }
    // 验证响应状态并提取服务端可展示的错误，成功的响应体由调用方负责消费和关闭。
    fun checked(response: Response): Response {
        if (!response.isSuccessful) {
            val text = response.body?.string().orEmpty()
            val message = runCatching { JSONObject(text).optString("detail") }.getOrDefault("")
            response.close()
            throw ApiException(response.code, message.ifEmpty { "请求未完成（HTTP ${response.code}）" })
        }
        return response
    }
    fun json(connection: Connection, path: String, method: String = "GET", value: JSONObject? = null): Any = checked(request(connection, path, method, value).execute()).use {
        if (it.code == 204) JSONObject() else JSONTokener(it.body?.string() ?: "{}").nextValue()
    }
    fun objectValue(c: Connection, path: String, method: String = "GET", value: JSONObject? = null) = json(c, path, method, value) as JSONObject
    fun array(c: Connection, path: String) = json(c, path) as JSONArray
    fun cancelAll() = http.dispatcher.cancelAll()
}
