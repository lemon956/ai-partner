package io.partner.companion

import okhttp3.mockwebserver.MockResponse
import okhttp3.mockwebserver.MockWebServer
import org.junit.Assert.*
import org.junit.Test
import java.io.ByteArrayInputStream
import java.io.InputStreamReader

class ProtocolTest {
    // 对照真实 WAV 文件结构检查录音编码和长度，避免文件后缀正确但数据无法解码。
    @Test fun compatibilityRecordingHasActualPcmWavFormatAndLength() {
        val pcm=byteArrayOf(1,0,-1,-1)
        val value=SegmentedVoice.wav(pcm)
        val header=java.nio.ByteBuffer.wrap(value).order(java.nio.ByteOrder.LITTLE_ENDIAN)
        assertEquals("RIFF",String(value.copyOfRange(0,4)))
        assertEquals(16000,header.getInt(24));assertEquals(32000,header.getInt(28));assertEquals(4,header.getInt(40))
        assertArrayEquals(pcm,value.copyOfRange(44,value.size))
    }
    // 规范化连接地址时保留反向代理前缀，拒绝把登录凭据写在 URL 里。
    @Test fun addressesKeepProxyRootAndRejectEmbeddedCredentialsOrRelativePaths() {
        assertEquals("http://192.168.0.100:8000",ServerAddress.fromHost("192.168.0.100","8000"))
        assertEquals("https://example.org:8443/partner",ServerAddress.normalize(" https://example.org:8443/partner/api/ "))
        for(value in listOf("ftp://host","https://user:secret@host","https://host?key=value","http://999.1.1.1:8000","http://host:65536","https://host/a/%2e%2e/private","https://host/%0dheader")) {
            assertTrue("accepted $value",runCatching { ServerAddress.normalize(value) }.isFailure)
        }
    }
    @Test fun sseHandlesSplitUtf8CrLfCommentsAndMultilineDataWithoutDispatchingIncompleteTail() {
        val text="\uFEFF:keepalive\r\nevent: delta\r\ndata: 中文🙂\r\ndata: 第二行\r\n\r\nevent: done\r\ndata: {}\r\n\r\nevent: error\ndata: incomplete"
        val input=object:ByteArrayInputStream(text.toByteArray()) { override fun read(bytes:ByteArray,offset:Int,length:Int)=super.read(bytes,offset,minOf(1,length)) }
        val received=mutableListOf<Pair<String,String>>()
        EventStream.read(InputStreamReader(input,Charsets.UTF_8).buffered()) { kind,data -> received.add(kind to data) }
        assertEquals(listOf("delta" to "中文🙂\n第二行","done" to "{}"),received)
    }
    @Test fun credentialsAreHeadersAndRedirectsNeverReachAnUnselectedServer() {
        MockWebServer().use { selected -> MockWebServer().use { other ->
            selected.start();other.start()
            selected.enqueue(MockResponse().setResponseCode(302).addHeader("Location",other.url("/capture")))
            val api=ApiClient()
            val c=Connection(selected.url("/").toString().trimEnd('/'),"ps_fixture_device",1)
            api.request(c,"/settings").execute().use { assertEquals(302,it.code) }
            val sent=selected.takeRequest();assertEquals("Bearer ps_fixture_device",sent.getHeader("Authorization"));assertEquals("/api/settings",sent.path)
            assertEquals(0,other.requestCount)
            selected.enqueue(MockResponse().setBody("ok"))
            api.request(c.copy(token=""),"/health").execute().close()
            assertNull(selected.takeRequest().getHeader("Authorization"))
        } }
    }
}
