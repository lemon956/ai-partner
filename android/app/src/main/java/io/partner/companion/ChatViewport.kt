package io.partner.companion

import android.view.MotionEvent
import android.view.View
import android.view.ViewTreeObserver
import android.widget.ScrollView

/** Layout, keyboard changes and scroll restoration must not look like a user drag. */
@android.annotation.SuppressLint("ViewConstructor") // Created in code with the activity that owns chat layout and follow state.
class ChatViewport(private val host: MainActivity) : ScrollView(host) {
    private var touching = false
    private var pending = false
    private var explicit = false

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

    override fun dispatchTouchEvent(event: MotionEvent): Boolean {
        if (event.actionMasked == MotionEvent.ACTION_DOWN) touching = true
        val handled = super.dispatchTouchEvent(event)
        if (event.actionMasked == MotionEvent.ACTION_UP || event.actionMasked == MotionEvent.ACTION_CANCEL) touching = false
        return handled
    }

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
