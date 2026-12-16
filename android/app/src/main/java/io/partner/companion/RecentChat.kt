package io.partner.companion
import org.json.JSONObject
import java.security.MessageDigest
object RecentChat {
 private fun key(host:MainActivity)="recent.chat."+MessageDigest.getInstance("SHA-256").digest((host.store.current().base+"\u0000"+host.store.current().token).toByteArray()).joinToString(""){"%02x".format(it)}
 fun read(host:MainActivity):JSONObject?=runCatching {JSONObject(host.store.preferences.getString(key(host),null)?:return null)}.getOrNull()
 fun remember(host:MainActivity){if(host.companionID.isBlank()||host.store.current().token.isBlank())return;host.store.preferences.edit().putString(key(host),obj("companion_id" to host.companionID,"name" to host.activeCompanionName,"conversation_id" to host.selected).toString()).apply()}
 fun clear(host:MainActivity){host.store.preferences.edit().remove(key(host)).apply()}
}
