package io.partner.companion

import android.view.View
import android.view.ViewGroup
import android.webkit.WebView
import android.widget.TextView
import android.widget.FrameLayout
import org.junit.Assert.*
import org.junit.Assume.assumeTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.Robolectric
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config
import org.robolectric.annotation.LooperMode

@RunWith(RobolectricTestRunner::class)
@Config(sdk=[34])
@LooperMode(LooperMode.Mode.PAUSED)
class CallPortraitTest {
    @Test fun cameraMenuTracksRenderedModel(){
        assertTrue(portraitChoices("head").isEmpty())
        assertTrue(portraitChoices("off").isEmpty())
        assertEquals(listOf("auto","close","near","bust","manual"),portraitChoices("bust").map{it.first})
        assertTrue(portraitChoices("whole").any{it.first=="whole"})
    }

    private fun flatten(v:View):List<View> = listOf(v)+if(v is ViewGroup)(0 until v.childCount).flatMap {flatten(v.getChildAt(it))} else emptyList()

    @Test fun backendAssignmentIsScopedVerifiedAndCached(){
        val controller=Robolectric.buildActivity(MainActivity::class.java).setup()
        val host=controller.get()
        try{
            fun cache(bot:String="a",base:String="test")=PortraitCache(host.noBackupFilesDir,host.store.preferences,base,bot)
            val current=cache()
            val bytes="v 0 0 0\nv 1 0 0\nv 0 1 0\nf 1 2 3".toByteArray()
            val id=java.security.MessageDigest.getInstance("SHA-256").digest(bytes).joinToString(""){"%02x".format(it)}
            val size=bytes.size.toLong()
            assertTrue(current.update(id,"model",size){bytes.inputStream()})
            assertEquals("custom",cache().mode)
            assertEquals("builtin",cache("b").mode)
            assertEquals("builtin",cache("a","other").mode)
            assertFalse(cache().update(id,"model",size){error("unexpected download")})
            assertTrue(runCatching{cache().update("0".repeat(64),"bad",size){bytes.inputStream()}}.isFailure)
            assertTrue(runCatching{cache().update("0".repeat(64),"bad",size+1){bytes.inputStream()}}.isFailure)
            assertTrue(current.update(id,"model",size,"full"){error("frame should not need download")})
            assertEquals("full",cache().frame)
            assertArrayEquals(bytes,current.model.readBytes())
            host.store.preferences.edit().putString(current.key,"off").apply()
            assertTrue(current.update("","小芽",0){error("unexpected download")})
            assertEquals("off",current.mode)
            assertFalse(current.model.exists())
            host.store.preferences.edit().remove(current.key).apply()
            assertEquals("builtin",current.mode)
        }finally{controller.pause().stop().destroy()}
    }

    @Test fun debugPortraitIsLocalAndDetachedWithCall() {
        val controller=Robolectric.buildActivity(MainActivity::class.java).setup()
        val host=controller.get()
        try {
            assumeTrue(CallPortrait.available(host))
            host.navigate("call_settings")
            assertTrue(flatten(host.body).filterIsInstance<TextView>().any {it.text.toString()=="通话形象"})
            val call=CallScene(host,"小芽",true,{},{},{},{})
            val view=flatten(call.view).filterIsInstance<WebView>().single()
            assertFalse(view.settings.allowContentAccess)
            assertFalse(view.settings.allowFileAccess)
            assertTrue(view.settings.blockNetworkLoads)
            assertTrue(view.url.orEmpty().startsWith("https://portrait.invalid/"))
            call.phase("正在听你说…")
            call.phase("正在说…")
            call.close()
            assertNull(view.parent)
        }finally{controller.pause().stop().destroy()}
    }
}
