package io.partner.companion

import android.content.Context
import android.security.keystore.KeyGenParameterSpec
import android.security.keystore.KeyProperties
import android.util.Base64
import java.security.KeyStore
import java.time.Instant
import javax.crypto.Cipher
import javax.crypto.KeyGenerator
import javax.crypto.SecretKey
import javax.crypto.spec.GCMParameterSpec

// 连接快照携带版本信息，异步任务可以判断原服务是否仍然是用户当前选中的服务。
data class Connection(val base: String, val token: String, val revision: Long)

data class SavedService(val base:String,val label:String,val connected:Boolean)

// 本机保存多个个人服务及客户端偏好，访问凭据的生命周期与对应服务记录绑定。
class SessionStore(context: Context) {
    val preferences = context.getSharedPreferences("partner-client", Context.MODE_PRIVATE)
    private var revision = 0L
    private var cachedBase = ""
    private var cachedEnvelope = ""
    private var cachedToken = ""
    private val alias = "partner-device-session-v1"
    private val deviceKey=lazy {
        val store = KeyStore.getInstance("AndroidKeyStore").apply { load(null) }
        (store.getKey(alias, null) as? SecretKey) ?: KeyGenerator.getInstance(KeyProperties.KEY_ALGORITHM_AES, "AndroidKeyStore").apply {
            init(KeyGenParameterSpec.Builder(alias, KeyProperties.PURPOSE_ENCRYPT or KeyProperties.PURPOSE_DECRYPT).setBlockModes(KeyProperties.BLOCK_MODE_GCM).setEncryptionPaddings(KeyProperties.ENCRYPTION_PADDING_NONE).build())
        }.generateKey()
    }
    private fun readRecord(data:org.json.JSONObject):Connection {
        val base=data.optString("base")
        val token=runCatching {
            if(!Instant.parse(data.optString("expires")).isAfter(Instant.now())) return@runCatching ""
            val envelope=data.optString("credential")
            if(base==cachedBase && envelope==cachedEnvelope && cachedToken.isNotEmpty())return@runCatching cachedToken
            val raw=Base64.decode(envelope,Base64.NO_WRAP)
            if(raw.size<29)return@runCatching ""
            val cipher=Cipher.getInstance("AES/GCM/NoPadding").apply {
                init(Cipher.DECRYPT_MODE,deviceKey.value,GCMParameterSpec(128,raw.copyOfRange(0,12)))
                updateAAD(base.toByteArray())
            }
            String(cipher.doFinal(raw.copyOfRange(12,raw.size)),Charsets.UTF_8).also {
                cachedBase=base;cachedEnvelope=envelope;cachedToken=it
            }
        }.getOrDefault("")
        return Connection(base,token,revision)
    }
    // Keep the original active record readable by background workers and older installs.
    // 当前连接单独提供给请求层，管理列表可同时显示其他已保存的服务。
    private fun active()=obj("base" to preferences.getString("server",""),"label" to preferences.getString("service.label",""),
        "credential" to preferences.getString("credential",""),"expires" to preferences.getString("expires",""))
    private fun others()=runCatching {org.json.JSONArray(preferences.getString("services","[]")).objects()}.getOrDefault(emptyList())
    @Synchronized fun current()=readRecord(active())
    @Synchronized fun services():List<SavedService> {
        val active=active()
        return (listOf(active)+others()).filter {it.optString("base").isNotBlank()}.distinctBy {it.optString("base")}.map {
            SavedService(it.getString("base"),it.optString("label"),it===active&&current().token.isNotEmpty())
        }
    }
    @Synchronized fun saved(base:String):Connection {
        if(active().optString("base")==base)return current()
        return others().find { it.optString("base")==base }?.let {readRecord(it)} ?: Connection(base,"",revision)
    }
    @Synchronized fun renameService(base:String,label:String) {
        val edit=preferences.edit()
        if(active().optString("base")==base) edit.putString("service.label",label.trim())
        else {
            val list=others()
            val item=list.firstOrNull {it.optString("base")==base} ?: error("地址已移除")
            item.put("label",label.trim())
            edit.putString("services",org.json.JSONArray(list).toString())
        }
        check(edit.commit()){"无法保存服务名称"}
    }
    @Synchronized fun forget(base:String) {
        val edit=preferences.edit()
        if(base==active().optString("base")){
            check(current().token.isBlank()){"请先退出当前服务"}
            edit.remove("server").remove("credential").remove("expires").remove("service.label")
        }
        check(edit.putString("services",org.json.JSONArray(others().filterNot {it.optString("base")==base}).toString()).commit())
        if(cachedBase==base){cachedEnvelope="";cachedToken=""}
    }
    // 切换活动服务后更新连接版本，旧请求的返回值不能再写入新服务页面。
    private fun activate(record:org.json.JSONObject) {
        val base=record.getString("base")
        val rest=(listOf(active())+others()).filter {it.optString("base").isNotEmpty()&&it.optString("base")!=base}.distinctBy {it.optString("base")}
        check(preferences.edit().putString("server",base).putString("expires",record.getString("expires"))
            .putString("credential",record.getString("credential")).putString("service.label",record.optString("label"))
            .putString("services",org.json.JSONArray(rest).toString()).commit()){"无法保存设备登录"}
        revision++
    }
    @Synchronized fun selectVerified(candidate:Connection) {
        val record=others().firstOrNull {it.optString("base")==candidate.base} ?: error("服务已移除")
        check(candidate.token.isNotEmpty() && candidate==readRecord(record)){"登录状态已变化，请重新验证"}
        activate(record)
    }
    @Synchronized fun remember(base: String, token: String, expires: String,label:String="") {
        require(token.matches(Regex("ps_[a-f0-9]{64}")) && Instant.parse(expires).isAfter(Instant.now())) { "设备凭据无效" }
        val cipher = Cipher.getInstance("AES/GCM/NoPadding").apply { init(Cipher.ENCRYPT_MODE, deviceKey.value); updateAAD(base.toByteArray()) }
        val encrypted = cipher.doFinal(token.toByteArray())
        activate(obj("base" to base,"label" to label.trim(),"expires" to expires,"credential" to Base64.encodeToString(cipher.iv+encrypted,Base64.NO_WRAP)))
    }
    @Synchronized fun disconnect() {
        check(preferences.edit().remove("credential").remove("expires").commit()) { "设备无法清理本机登录，请检查存储空间。" }
        cachedToken="";cachedEnvelope="";revision++
    }
    fun enabled(name: String, default: Boolean = true) = preferences.getBoolean(name, default)
    val skyTheme get()=preferences.getString("appearance.theme",null)=="sky"
    val showScenery get()=skyTheme && enabled("appearance.scenery")
    fun fontSize() = preferences.getInt("fontSize", 16).coerceIn(14, 24)
}
