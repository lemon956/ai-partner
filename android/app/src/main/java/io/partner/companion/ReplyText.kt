package io.partner.companion

import android.graphics.Typeface
import android.text.Spannable
import android.text.SpannableStringBuilder
import android.text.style.BackgroundColorSpan
import android.text.style.StyleSpan
import android.text.style.TypefaceSpan
import android.text.style.URLSpan

// 为回复中的可交互片段添加样式与点击处理，展示层无需改写服务端保存的原文。
/** Small, offline inline renderer. Original content stays intact for context/copy. */
fun replySpans(value:String):CharSequence {
    val output=SpannableStringBuilder()
    val parts=Regex("```[\\s\\S]*?```|\\*\\*[^*]+\\*\\*|`[^`\\n]+`|\\[[^]\\n]+]\\(https?://[^\\s)]+\\)")
    var through=0
    for(part in parts.findAll(value)) {
        output.append(value.substring(through,part.range.first))
        val raw=part.value;val start=output.length
        when {
            raw.startsWith("```") -> {
                var code=raw.removePrefix("```").removeSuffix("```")
                if(code.substringBefore('\n').matches(Regex("[A-Za-z0-9_+-]{1,20}")))code=code.substringAfter('\n')
                output.append(code);output.setSpan(TypefaceSpan("monospace"),start,output.length,Spannable.SPAN_EXCLUSIVE_EXCLUSIVE)
            }
            raw.startsWith("**") -> {output.append(raw.removeSurrounding("**"));output.setSpan(StyleSpan(Typeface.BOLD),start,output.length,Spannable.SPAN_EXCLUSIVE_EXCLUSIVE)}
            raw.startsWith("`") -> {output.append(raw.removeSurrounding("`"));output.setSpan(TypefaceSpan("monospace"),start,output.length,Spannable.SPAN_EXCLUSIVE_EXCLUSIVE);output.setSpan(BackgroundColorSpan(Palette.inset),start,output.length,Spannable.SPAN_EXCLUSIVE_EXCLUSIVE)}
            else -> {output.append(raw.substringAfter('[').substringBefore("]("));output.setSpan(URLSpan(raw.substringAfter("](").removeSuffix(")")),start,output.length,Spannable.SPAN_EXCLUSIVE_EXCLUSIVE)}
        }
        through=part.range.last+1
    }
    output.append(value.substring(through))
    return output
}
