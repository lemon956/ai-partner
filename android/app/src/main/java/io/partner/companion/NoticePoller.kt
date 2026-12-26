package io.partner.companion

import android.content.Context
import org.json.JSONArray
import java.time.Instant
import java.util.concurrent.Executors
import java.util.concurrent.ScheduledFuture
import java.util.concurrent.TimeUnit

class NoticePoller(private val context:Context,private val store:SessionStore,private val api:ApiClient) {
    private val worker=Executors.newSingleThreadScheduledExecutor()
    private var scheduled:ScheduledFuture<*>?=null
    fun start() { stop();scheduled=worker.scheduleWithFixedDelay({runCatching {poll()}},0,8,TimeUnit.SECONDS) }
    fun refresh() {if(!worker.isShutdown)worker.execute {runCatching {poll()}}}
    fun stop() {scheduled?.cancel(false);scheduled=null}
    fun close() {stop();worker.shutdown()}
    // 拉取服务端通知记录交给本机投递模块，网络请求成功不代表系统已经显示通知。
    fun poll() {synchronized(lock) {
        val c=store.current();if(c.base.isEmpty()||c.token.isEmpty())return
        val values=api.array(c,"/notifications").objects()
        if(store.current().revision!=c.revision)return
        val delivery=ReminderDelivery(context,store)
        if(delivery.blockedReason()!=null)return // Do not consume unread notices while permission/channel is blocked.
        val key="notice.observed.v2."+ReminderDelivery.scope(c.base)
        val observed=runCatching {JSONArray(store.preferences.getString(key,"[]")).let {a->(0 until a.length()).map {a.getString(it)}.toSet()}}.getOrDefault(emptySet())
        // Resume with the newest missed notice, rather than replaying an old backlog.
        val eligible=values.filter {it.optString("origin","user")!="user"&&!it.optBoolean("read")&&it.getString("id") !in observed&&runCatching {Instant.parse(it.optString("created_at")).isAfter(Instant.now().minusSeconds(86400))}.getOrDefault(false)}
            .maxByOrNull {it.optString("created_at")}
        if(eligible!=null&&!delivery.post(c.base,eligible))return
        // Observed is only a feed cursor; actual submission receipts are separate,
        // shared with the local alarm receiver and written only after notify().
        store.preferences.edit().putString(key,JSONArray((observed+values.map {it.getString("id")}).toList().takeLast(1000)).toString()).apply()
    }}
    companion object {private val lock=Any()}
}
