package io.partner.companion

import android.Manifest
import android.app.Notification
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.PendingIntent
import android.content.Context
import android.content.Intent
import android.content.pm.PackageManager
import android.net.Uri
import org.json.JSONObject
import java.security.MessageDigest
import java.time.Instant

// 本地回执表示已向系统提交通知，无法证明用户已经阅读。
/** Local submission receipt, not proof that a person read the notification. */
class ReminderDelivery(private val context:Context,private val store:SessionStore) {
    private val manager=context.getSystemService(NotificationManager::class.java)
    fun blockedReason():String? {
        if(!DevicePrivacy(context).enabled("notifications"))return "本机通知开关已关闭"
        if(context.checkSelfPermission(Manifest.permission.POST_NOTIFICATIONS)!=PackageManager.PERMISSION_GRANTED || !manager.areNotificationsEnabled())return "系统尚未允许栖伴发送通知"
        manager.createNotificationChannel(NotificationChannel(CHANNEL,"关心与费用消息",NotificationManager.IMPORTANCE_DEFAULT))
        if(manager.getNotificationChannel(CHANNEL)?.importance==NotificationManager.IMPORTANCE_NONE)return "系统已关闭关心与费用消息通知渠道"
        return null
    }
    // 按服务和触发实例去重，权限受阻或投递失败时不应提前标记为已提交。
    fun post(base:String,notice:JSONObject):Boolean = synchronized(lock) {
        if(blockedReason()!=null)return false
        val occurrence=occurrence(notice)
        val key="notice.posted.v2."+scope(base)
        val posted=runCatching { JSONObject(store.preferences.getString(key,"{}")!!) }.getOrDefault(JSONObject())
        if(posted.has(occurrence))return true
        val intent=Intent(context,MainActivity::class.java).setData(Uri.parse("partner://notice/"+scope(base)+"/"+occurrence))
            .putExtra("conversation",notice.optString("conversation_id")).putExtra("server",base)
            .addFlags(Intent.FLAG_ACTIVITY_CLEAR_TOP or Intent.FLAG_ACTIVITY_SINGLE_TOP)
        val pending=PendingIntent.getActivity(context,0,intent,PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE)
        manager.notify(occurrence,0,Notification.Builder(context,CHANNEL).setSmallIcon(R.drawable.ic_partner)
            .setContentTitle(notice.optString("title")).setContentText(notice.optString("body")).setCategory(Notification.CATEGORY_REMINDER)
            .setStyle(Notification.BigTextStyle().bigText(notice.optString("body"))).setContentIntent(pending).setAutoCancel(true).build())
        // Never acknowledge fetched, blocked or failed notifications as displayed.
        posted.put(occurrence,System.currentTimeMillis())
        if(posted.length()>1000)posted.keys().asSequence().toList().sortedBy { posted.optLong(it) }.take(posted.length()-1000).forEach { posted.remove(it) }
        store.preferences.edit().putString(key,posted.toString()).apply()
        val reminder=notice.optString("reminder_id")
        if(reminder.isNotBlank())store.preferences.edit().putLong("reminder.posted."+scope(base)+"."+reminder,System.currentTimeMillis()).apply()
        true
    }
    fun lastSubmitted(base:String,reminder:String):Long=store.preferences.getLong("reminder.posted."+scope(base)+"."+reminder,0L)
    companion object {
        const val CHANNEL="partner-reminders"
        private val lock=Any()
        fun scope(base:String):String=MessageDigest.getInstance("SHA-256").digest(base.toByteArray()).take(12).joinToString("") { "%02x".format(it) }
        fun occurrence(notice:JSONObject):String {
            val reminder=notice.optString("reminder_id")
            val at=runCatching { Instant.parse(notice.optString("scheduled_at")).toEpochMilli() }.getOrNull()
            return if(reminder.isNotBlank()&&at!=null)"$reminder-$at" else notice.getString("id")
        }
    }
}
