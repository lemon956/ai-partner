package io.partner.companion

import android.graphics.Canvas
import android.graphics.Paint
import android.graphics.Rect
import android.os.SystemClock
import android.view.View
import android.widget.LinearLayout
import org.json.JSONArray
import org.json.JSONObject

// 执行和最终判定由服务端负责，此处只观察当前聊天中的操作结果，页面重建不能重新触发工具。
/** The server owns execution. This view only observes receipts for the active chat. */
class ChatOperations(private val host: MainActivity) {
    private var generation = 0L
    private var checking = false
    private var failures = 0
    private var acknowledged: String? = null
    private val denied = mutableSetOf<String>()
    private val tick = Runnable { check() }

    // 离开会话时移除定时任务并增加代次，已在网络途中的旧结果随后会被忽略。
    fun stop() {
        host.main.removeCallbacks(tick)
        generation++
        checking = false
        failures = 0
        acknowledged = null
        denied.clear()
    }

    // 把本机拒绝的权限关联回具体请求，防止同名权限的其他请求被一起标成拒绝。
    fun denied(permission: String) {
        host.toolEvents.firstOrNull {
            val p = it.optJSONObject("result")
            it.optString("name") == "device.request_permission" && p?.optString("permission") == permission &&
                p.optString("status") == "permission_required" && p.optString("device_id") == host.privacy.deviceID
        }?.optString("id")?.let { denied.add(it) }
        schedule()
    }

    // 仅对未完成操作排队，网络失败时逐步延长间隔，同一时间只保留一次检查。
    fun schedule() {
        if (checking || host.main.hasCallbacks(tick) || host.page != "chat" || host.selected.isBlank()) return
        if (host.messages.any { it.optJSONObject("operation") != null }) {
            host.main.postDelayed(tick, when (failures) { 0 -> 1500L; 1 -> 3000L; else -> 6500L })
        }
    }

    // 批量提交待核对的消息标识和本机权限快照，正在接收流式更新的气泡暂不由轮询接管。
    private fun check() {
        if (checking || !host.foreground || host.page != "chat" || host.isDestroyed) return
        val ids = host.messages.filter { it.optJSONObject("operation") != null && (!host.sending || it.optString("status") != "streaming") }
            .map { it.getString("id") }.take(32)
        if (ids.isEmpty()) return
        val conversation = host.selected
        val revision = generation
        val c = host.store.current()
        val rejected = denied.take(32)
        val body = obj("ids" to JSONArray(ids), "client_context" to host.privacy.snapshot(), "denied" to JSONArray(rejected))
        checking = true
        host.io.execute {
            val updates = runCatching {
                host.api.objectValue(c, "/conversations/$conversation/operations", "POST", body)
                    .getJSONArray("updates").objects()
            }.getOrNull()
            host.main.post {
                if (generation != revision || host.isDestroyed) return@post
                checking = false
                if (host.foreground && host.page == "chat" && conversation == host.selected && c.revision == host.store.current().revision) {
                    val offline = failures > 0
                    if (updates == null) {
                        failures++
                        if (!offline) host.renderMessages()
                    } else {
                        failures = 0
                        denied.removeAll(rejected.toSet())
                        apply(updates, offline)
                    }
                }
                schedule()
            }
        }
    }

    internal fun apply(updates: List<JSONObject>, redraw: Boolean = false) {
        var changed = redraw
        for (update in updates) {
            val id = update.optString("id")
            val msg = host.messages.firstOrNull { it.optString("id") == id } ?: continue
            val before = msg.optJSONObject("operation") ?: continue
            if (update.optString("status")=="streaming") continue
            val next = update.optJSONObject("operation")
            if (next != null && next.toString() == before.toString()) continue
            if (next == null) {
                msg.remove("operation")
                msg.put("content", update.optString("content")).put("status", update.optString("status","completed"))
                if (before.optString("kind") == "permission") {
                    val source = host.messages.getOrNull(host.messages.indexOf(msg)-1)?.optString("id")
                    host.permissionRequests.entries.removeAll {
                        it.value.optString("source_message_id") == source && !host.privacy.allowed(it.key)
                    }
                }
                if (!host.followChat || msg !== host.messages.lastOrNull()) acknowledged = id
            } else msg.put("operation",next)
            changed = true
        }
        if (changed) host.renderMessages()
    }

    // 为进行中的消息绘制就地状态，结果到达后由原消息内容替换。
    fun indicator(op: JSONObject): LinearLayout = with(host) {
        val approval = op.optString("phase") == "approval"
        val title = op.optString("title","确认操作")
        val caption = when {
            failures > 0 -> "重新连接中"
            approval -> "等待确认"
            op.optString("phase") == "running" -> "处理中"
            else -> "正在跟踪"
        }
        val tint = if (Palette.dark) 0xFFAECDFB.toInt() else 0xFF305786.toInt()
        val marker = if (approval) icon("bell", tint, 22)
            else ReceiptBeacon(host,tint,AppMotion.enabled() && store.enabled("motion"))
        row().apply {
            background = rounded(Palette.receivedBubble,20)
            setPadding(dp(12),dp(9),dp(14),dp(9))
            contentDescription = "$title，$caption"
            accessibilityLiveRegion = View.ACCESSIBILITY_LIVE_REGION_POLITE
            addView(marker,LinearLayout.LayoutParams(dp(26),dp(26)))
            val labels = column()
            labels.addView(label(title,15,true))
            labels.addView(label(caption,12).apply { setTextColor(tint) })
            addView(labels,LinearLayout.LayoutParams(-2,-2).apply { leftMargin = dp(10) })
        }
    }

    // Keep a way back to an older operation without forcing the user to
    // leave a newer turn or interrupting the draft in the composer.
    // 用户向上查看历史时仍可通过悬浮入口关注未完成操作，入口要与回到底部控件协调位置。
    fun dock(): Unit = with(host) {
        val anchor = latestButton ?: return@with
        val old = composerDock.findViewWithTag<View>("operation-jump")
        if (old != null) composerDock.removeView(old)
        val receipt = messages.firstOrNull { it.optString("id") == acknowledged }
        val target = receipt ?: messages.lastOrNull { it.optJSONObject("operation") != null &&
            (it !== messages.lastOrNull() || !followChat) } ?: return@with
        val id = target.optString("id")
        val title = receipt?.optString("content") ?: target.getJSONObject("operation").optString("title")
        val jump = button(title) {
            val lane = messageList?.findViewWithTag<View>("turn-$id") ?: return@button
            acknowledged = null
            val rect = Rect()
            lane.getDrawingRect(rect)
            scroll.offsetDescendantRectToMyCoords(lane,rect)
            followChat = target === messages.lastOrNull()
            scroll.scrollTo(0,(rect.top-dp(12)).coerceAtLeast(0))
            if (followChat) followLatest(true)
            dock()
        }.apply {
            tag="operation-jump"
            maxLines=1
            ellipsize=android.text.TextUtils.TruncateAt.END
            contentDescription="查看操作消息，$title"
            setTextColor(Palette.accentText)
            setCompoundDrawablesRelative(Glyph(if(receipt != null) "chat" else "bell",Palette.accentText).apply {
                setBounds(0,0,dp(18),dp(18))
            },null,null,null)
            compoundDrawablePadding=dp(8)
            background=ripple(Palette.inset,22)
        }
        composerDock.addView(jump,composerDock.indexOfChild(anchor),LinearLayout.LayoutParams(-2,dp(48)).apply {bottomMargin=dp(8)})
    }
}

// A static centre and an orbiting arc remain legible even at the first frame.
// 通过绘制进度与透明度变化表达等待状态，无需不断重建整条消息。
@android.annotation.SuppressLint("ViewConstructor") // Inflating from XML would omit the current palette and motion preference.
private class ReceiptBeacon(host: MainActivity, color: Int, private val animate: Boolean) : View(host) {
    private val stroke = Paint(Paint.ANTI_ALIAS_FLAG).apply { this.color = color; strokeCap = Paint.Cap.ROUND }
    override fun onDraw(canvas: Canvas) {
        val c = width * .5f
        val r = c * .72f
        stroke.style = Paint.Style.STROKE
        stroke.strokeWidth = c * .15f
        stroke.alpha = 48
        canvas.drawCircle(c,c,r,stroke)
        stroke.alpha = 255
        val angle = if (animate) (SystemClock.uptimeMillis() % 1800L) * .2f else -72f
        canvas.drawArc(c-r,c-r,c+r,c+r,angle,112f,false,stroke)
        stroke.style = Paint.Style.FILL
        canvas.drawCircle(c,c,c*.25f,stroke)
        if (animate && isShown) postInvalidateOnAnimation()
    }
}
