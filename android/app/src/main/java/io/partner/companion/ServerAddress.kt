package io.partner.companion

import java.net.URI

object ServerAddress {
    // 将主机端口和完整地址整理为统一的服务入口，保留用户选择的 HTTP 或 HTTPS 访问方式。
    fun normalize(input: String): String {
        val text = input.trim().trimEnd('/').removeSuffix("/api")
        val uri = runCatching { URI(text) }.getOrElse { error("服务地址格式无效") }
        require(uri.scheme == "http" || uri.scheme == "https") { "服务地址须以 http:// 或 https:// 开头" }
        require(!uri.host.isNullOrBlank() && uri.rawUserInfo == null && uri.rawQuery == null && uri.rawFragment == null) { "地址不能包含账号、密码、查询参数或片段" }
        require(uri.port == -1 || uri.port in 1..65535) { "端口须为1–65535" }
        require(!text.any { it <= ' ' || it == '\\' }) { "地址不能包含空格或控制字符" }
        val host = uri.host.removeSurrounding("[", "]")
        if (host.matches(Regex("[0-9.]+"))) require(host.split('.').let { it.size == 4 && it.all { part -> part.toIntOrNull() in 0..255 } }) { "IPv4地址无效" }
        require(uri.path.split('/').none { it == "." || it == ".." } && !uri.path.any { it < ' ' || it == '\\' }) { "服务路径无效" }
        return uri.toASCIIString().trimEnd('/')
    }
    fun fromHost(host: String, port: String): String {
        require(port.toIntOrNull() in 1..65535) { "端口须为1–65535" }
        require(!host.contains('/') && !host.contains('@')) { "请单独填写主机或IP" }
        return normalize("http://${host.trim()}:${port.trim()}")
    }
}
