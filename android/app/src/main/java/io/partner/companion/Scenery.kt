package io.partner.companion

import android.graphics.Canvas
import android.graphics.ColorFilter
import android.graphics.PixelFormat
import android.graphics.drawable.Drawable

// 根据本机主题选择装饰插画，在背景层绘制，不参与消息布局测量和手势处理。
/** Decorative backgrounds never participate in measuring the conversation or receiving touch. */
internal class Scenery(private val host: MainActivity, private val meadow: Boolean) : Drawable() {
    private val art = requireNotNull(host.getDrawable(
        if (meadow) R.drawable.qiban_meadow else R.drawable.qiban_sky
    ))
    private val base = Palette.canvas

    override fun draw(canvas: Canvas) {
        val height = if (meadow) {
            val room = bounds.height() - (host.messageList?.bottom ?: 0) - host.dp(8)
            if (room < host.dp(80)) return
            minOf(room, bounds.width() * 612 / 936, host.dp(260))
        } else {
            canvas.drawColor(base)
            minOf(bounds.height() / 3, bounds.width() * 612 / 936, host.dp(320))
        }
        val top = if (meadow) bounds.bottom - height else bounds.top
        // Center-crop the panorama, keeping the sun round on wide screens.
        val width = if (meadow) height * art.intrinsicWidth / art.intrinsicHeight else bounds.width()
        val left = bounds.centerX() - width / 2
        art.setBounds(left, top, left + width, top + height)
        art.draw(canvas)
    }

    override fun setAlpha(alpha: Int) { art.alpha = alpha }
    override fun setColorFilter(filter: ColorFilter?) { art.colorFilter = filter }
    override fun getOpacity() = PixelFormat.TRANSLUCENT
}
