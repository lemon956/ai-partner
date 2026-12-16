package io.partner.companion

import java.io.BufferedReader

/** BufferedReader decodes UTF-8 across byte boundaries; SSE records end at a blank line. */
object EventStream {
    fun read(reader: BufferedReader, receive: (String, String) -> Unit) {
        var type = "message"
        val data = StringBuilder()
        var first = true
        while (true) {
            var line = reader.readLine() ?: break
            if (first) { line = line.removePrefix("\uFEFF"); first = false }
            if (line.isEmpty()) {
                if (data.isNotEmpty()) receive(type, data.toString().removeSuffix("\n"))
                data.setLength(0); type = "message"; continue
            }
            if (line.startsWith(':')) continue
            val key = line.substringBefore(':')
            val value = line.substringAfter(':', "").removePrefix(" ")
            when (key) { "event" -> type = value; "data" -> data.append(value).append('\n') }
            require(data.length <= 24 * 1024 * 1024) { "消息片段超过上限" }
        }
        // An unterminated record is not evidence that the operation completed.
    }
}
