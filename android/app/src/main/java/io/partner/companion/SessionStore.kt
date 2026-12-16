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

data class Connection(val base: String, val token: String, val revision: Long)

class SessionStore(context: Context) {
    val preferences = context.getSharedPreferences("partner-client", Context.MODE_PRIVATE)
    private var revision = 0L
    private var cachedBase = ""
    private var cachedEnvelope = ""
    private var cachedToken = ""
    private val alias = "partner-device-session-v1"
    private fun key(): SecretKey {
        val store = KeyStore.getInstance("AndroidKeyStore").apply { load(null) }
        return (store.getKey(alias, null) as? SecretKey) ?: KeyGenerator.getInstance(KeyProperties.KEY_ALGORITHM_AES, "AndroidKeyStore").apply {
            init(KeyGenParameterSpec.Builder(alias, KeyProperties.PURPOSE_ENCRYPT or KeyProperties.PURPOSE_DECRYPT).setBlockModes(KeyProperties.BLOCK_MODE_GCM).setEncryptionPaddings(KeyProperties.ENCRYPTION_PADDING_NONE).build())
        }.generateKey()
    }
    @Synchronized fun current(): Connection {
        val base = preferences.getString("server", "") ?: ""
        val token = runCatching {
            if (Instant.parse(preferences.getString("expires", "1970-01-01T00:00:00Z")).isBefore(Instant.now())) return@runCatching ""
            val envelope=preferences.getString("credential", "").orEmpty()
            if(base==cachedBase && envelope==cachedEnvelope && cachedToken.isNotEmpty())return@runCatching cachedToken
            val raw = Base64.decode(envelope, Base64.NO_WRAP)
            if (raw.size < 29) return@runCatching ""
            val cipher = Cipher.getInstance("AES/GCM/NoPadding").apply { init(Cipher.DECRYPT_MODE, key(), GCMParameterSpec(128, raw.copyOfRange(0, 12))); updateAAD(base.toByteArray()) }
            String(cipher.doFinal(raw.copyOfRange(12, raw.size)), Charsets.UTF_8).also { cachedBase=base;cachedEnvelope=envelope;cachedToken=it }
        }.getOrDefault("")
        return Connection(base, token, revision)
    }
    @Synchronized fun remember(base: String, token: String, expires: String) {
        require(token.matches(Regex("ps_[a-f0-9]{64}")) && Instant.parse(expires).isAfter(Instant.now())) { "设备凭据无效" }
        val cipher = Cipher.getInstance("AES/GCM/NoPadding").apply { init(Cipher.ENCRYPT_MODE, key()); updateAAD(base.toByteArray()) }
        val encrypted = cipher.doFinal(token.toByteArray())
        check(preferences.edit().putString("server", base).putString("expires", expires).putString("credential", Base64.encodeToString(cipher.iv + encrypted, Base64.NO_WRAP)).commit()) { "无法保存设备登录" }
        revision++
    }
    @Synchronized fun disconnect() { check(preferences.edit().remove("credential").remove("expires").commit()) { "设备无法清理本机登录，请检查存储空间。" }; revision++ }
    fun enabled(name: String, default: Boolean = true) = preferences.getBoolean(name, default)
    fun fontSize() = preferences.getInt("fontSize", 16).coerceIn(14, 24)
}
