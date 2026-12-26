package io.partner.companion

import android.app.AlarmManager
import android.app.PendingIntent
import android.content.ComponentName
import android.content.Context
import android.content.Intent
import android.content.SharedPreferences
import android.net.Uri
import org.json.JSONArray
import java.time.Instant

// 清理旧版提醒方案遗留的本地任务，避免升级后与系统日历提醒重复触发。
/** Upgrade cleanup only: this code never schedules an alarm. */
object LegacyReminderCleanup {
    fun run(context:Context,preferences:SharedPreferences) {
        val alarms=context.getSystemService(AlarmManager::class.java)
        val edit=preferences.edit()
        for((key,value) in preferences.all)if(key.startsWith("reminder.alarms.v1.")) {
            val scope=key.removePrefix("reminder.alarms.v1.")
            runCatching {JSONArray(value as? String ?: "[]").objects().forEach {row->
                val at=Instant.parse(row.getString("next_run_at")).toEpochMilli()
                val intent=Intent("io.partner.companion.REMINDER_DUE").setComponent(ComponentName(context.packageName,"io.partner.companion.ReminderAlarmReceiver"))
                    .setData(Uri.parse("partner://reminder/$scope/${row.getString("id")}/$at"))
                PendingIntent.getBroadcast(context,0,intent,PendingIntent.FLAG_NO_CREATE or PendingIntent.FLAG_IMMUTABLE)?.let {alarms.cancel(it);it.cancel()}
            }}
            edit.remove(key)
        }
        preferences.all.keys.filter {it.startsWith("reminder.exact.v1.")}.forEach {edit.remove(it)}
        edit.apply()
    }
}
