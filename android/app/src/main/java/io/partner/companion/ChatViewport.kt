package io.partner.companion

import android.view.MotionEvent
import android.view.View
import android.view.ViewTreeObserver
import android.widget.ScrollView

// 控制消息列表是否跟随最新内容。用户上滑查看历史时暂停自动滚动，主动发送时再回到末尾。
/** Layout, keyboard changes and scroll restoration must not look like a user drag. */
@android.annotation.SuppressLint("ViewConstructor") // Created in code with the activity that owns chat layout and follow state.
class ChatViewport(private val host: MainActivity) : ScrollView(host) {
    private var touching = false
    private var pending = false
    private var explicit = false

    // 分别观察内容高度和可视区域变化，键盘收起、图片加载和流式换行都可能改变底部位置。
    fun bind() {
        val resized = View.OnLayoutChangeListener { _, _, top, _, bottom, _, oldTop, _, oldBottom ->
            if (bottom-top != oldBottom-oldTop) follow()
        }
        addOnLayoutChangeListener(resized)
        host.body.addOnLayoutChangeListener(resized)
        setOnScrollChangeListener { _, _, y, _, old ->
            if (host.page != "chat") return@setOnScrollChangeListener
            val previous = host.followChat
            val awayFromEnd = host.body.height - height - y > host.dp(48)
            if (touching && y < old || !isInLayout && !isLayoutRequested && y != old && awayFromEnd && !explicit) {
                host.followChat = false
                explicit = false
            } else if (y > old && host.body.height-height-y <= host.dp(18)) {
                host.followChat = true
            }
            host.latestButton?.visibility = if (!host.followChat) VISIBLE else GONE
            if (previous != host.followChat) post {
                if (host.page == "chat" && host.scroll === this) host.chatOperations.dock()
            }
        }
    }

    // 记录触摸期间的滚动意图，避免把布局变化引起的位移误判为用户上滑。
    override fun dispatchTouchEvent(event: MotionEvent): Boolean {
        if (event.actionMasked == MotionEvent.ACTION_DOWN) touching = true
        val handled = super.dispatchTouchEvent(event)
        if (event.actionMasked == MotionEvent.ACTION_UP || event.actionMasked == MotionEvent.ACTION_CANCEL) touching = false
        return handled
    }

    // 将短时间内的大量文字更新合并到绘制前的一次定位，使用最终测量高度且不改变输入焦点。
    // Coalesce token bursts into one adjustment after both the bubble and
    // composer have a final height. fullScroll would also move keyboard focus.
    fun follow(force: Boolean = false) {
        if (host.page != "chat") return
        if (force) {
            explicit = true
            host.followChat = true
            host.latestButton?.visibility = GONE
            if (height > 0 && host.body.height > height) scrollTo(0,host.body.height-height)
        }
        if (pending || !host.followChat || (!explicit && !host.store.enabled("autoScroll"))) return
        pending = true
        val version = host.pageVersion
        viewTreeObserver.addOnPreDrawListener(object : ViewTreeObserver.OnPreDrawListener {
            // 回调执行时页面可能已经换掉，只有原视图仍在显示且允许跟随时才调整偏移量。
            override fun onPreDraw(): Boolean {
                if (viewTreeObserver.isAlive) viewTreeObserver.removeOnPreDrawListener(this)
                pending = false
                if (host.scroll === this@ChatViewport && host.pageVersion == version &&
                    host.page == "chat" && host.followChat && (explicit || host.store.enabled("autoScroll"))) {
                    scrollTo(0, (host.body.bottom-height+paddingBottom).coerceAtLeast(0))
                }
                explicit = false
                return true
            }
        })
        invalidate()
    }
}

fun MainActivity.followLatest(force: Boolean = false) {
    (scroll as? ChatViewport)?.follow(force)
}
