package io.partner.companion

import android.Manifest
import android.app.AlarmManager
import android.app.Application
import android.app.NotificationManager
import org.json.JSONObject
import org.junit.Assert.*
import org.junit.Before
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.RuntimeEnvironment
import org.robolectric.Shadows.shadowOf
import org.robolectric.annotation.Config
import org.robolectric.shadows.ShadowAlarmManager
import java.time.Instant

@RunWith(RobolectricTestRunner::class)
@Config(sdk=[34])
class ReminderNotificationTest {
    private lateinit var app:Application
    private lateinit var store:SessionStore
    private val base="http://192.0.2.1:8000"
    @Before fun setup(){
        app=RuntimeEnvironment.getApplication();store=SessionStore(app);store.preferences.edit().clear().commit()
        shadowOf(app.getSystemService(NotificationManager::class.java)).setNotificationsEnabled(true)
        shadowOf(app).grantPermissions(Manifest.permission.POST_NOTIFICATIONS)
    }
    private fun notice(id:String="n1",at:String="2026-12-12T00:06:00+08:00")=obj("id" to id,"reminder_id" to "r1","scheduled_at" to at,"title" to "去睡觉","body" to "休息一下")
    private fun reminder(id:String="r1",at:Instant=Instant.now().plusSeconds(300),version:Int=1)=obj("id" to id,"title" to "去睡觉","body" to "休息一下","status" to "active","version" to version,"next_run_at" to at.toString(),"channels" to org.json.JSONArray(listOf("in_app")))
    // 用户未授权时保留未消费记录，避免下次恢复授权后丢失本应显示的通知。
    @Test fun deniedPermissionDoesNotConsumeTheNotificationAndGrantRetries(){
        shadowOf(app).denyPermissions(Manifest.permission.POST_NOTIFICATIONS)
        val delivery=ReminderDelivery(app,store)
        assertFalse(delivery.post(base,notice()))
        assertEquals(0L,delivery.lastSubmitted(base,"r1"))
        shadowOf(app).grantPermissions(Manifest.permission.POST_NOTIFICATIONS)
        assertTrue(delivery.post(base,notice()))
        assertTrue(delivery.lastSubmitted(base,"r1")>0)
        assertEquals(1,shadowOf(app.getSystemService(NotificationManager::class.java)).size())
        assertEquals(android.app.Notification.CATEGORY_REMINDER,shadowOf(app.getSystemService(NotificationManager::class.java)).allNotifications.last().category)
    }
    // 即使应用侧开关允许，系统通知受阻时也不能写入已提交回执。
    @Test fun blockedSystemNotificationsDoNotProduceAReceipt(){
        shadowOf(app.getSystemService(NotificationManager::class.java)).setNotificationsEnabled(false)
        val delivery=ReminderDelivery(app,store)
        assertFalse(delivery.post(base,notice()))
        assertEquals(0L,delivery.lastSubmitted(base,"r1"))
    }
    @Test fun localAlarmAndServerFeedDeduplicateTheSameOccurrenceAcrossTimezones(){
        val delivery=ReminderDelivery(app,store)
        assertTrue(delivery.post(base,notice("local-r1")))
        assertTrue(delivery.post(base,notice("server-n1","2026-12-11T16:06:00Z")))
        assertEquals(1,shadowOf(app.getSystemService(NotificationManager::class.java)).size())
        assertTrue(delivery.post(base,notice("server-next","2026-12-12T16:06:00Z")))
        assertEquals(2,shadowOf(app.getSystemService(NotificationManager::class.java)).size())
    }
    @Test fun upgradeCleanupDoesNotScheduleNewTimers(){
        store.preferences.edit().putString("reminder.alarms.v1.test","[]").putBoolean("reminder.exact.v1.test",true).apply()
        LegacyReminderCleanup.run(app,store.preferences)
        assertFalse(store.preferences.contains("reminder.alarms.v1.test"))
        assertFalse(store.preferences.contains("reminder.exact.v1.test"))
        assertTrue(shadowOf(app.getSystemService(AlarmManager::class.java)).scheduledAlarms.isEmpty())
    }
}
