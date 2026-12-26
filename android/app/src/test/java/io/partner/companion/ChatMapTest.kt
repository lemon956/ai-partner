package io.partner.companion

import android.graphics.Bitmap
import android.graphics.BitmapFactory
import android.graphics.Canvas
import android.net.Uri
import android.os.Looper
import android.view.MotionEvent
import android.view.View
import android.view.ViewGroup
import android.widget.TextView
import okhttp3.*
import okhttp3.ResponseBody.Companion.toResponseBody
import okhttp3.MediaType.Companion.toMediaType
import org.json.JSONObject
import org.junit.Assert.*
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.Robolectric
import org.robolectric.RobolectricTestRunner
import org.robolectric.RuntimeEnvironment
import org.robolectric.Shadows.shadowOf
import org.robolectric.annotation.Config
import org.robolectric.annotation.GraphicsMode
import org.robolectric.annotation.LooperMode
import org.robolectric.shadows.ShadowDialog
import org.robolectric.shadows.ShadowGeocoder
import java.io.ByteArrayOutputStream
import java.io.File
import java.time.Duration
import java.time.Instant
import java.util.concurrent.atomic.AtomicInteger
import kotlin.math.*

// Robolectric's default two-argument constructor only stores the listener.
// Run Android's detector implementation against actual multi-pointer events.
@org.robolectric.annotation.Implements(android.view.ScaleGestureDetector::class)
class PlatformPinchDetector

@RunWith(RobolectricTestRunner::class)
@Config(sdk=[34],qualifiers="w390dp-h844dp-port-mdpi")
@GraphicsMode(GraphicsMode.Mode.NATIVE)
@LooperMode(LooperMode.Mode.PAUSED)
class ChatMapTest {
    private val main get()=shadowOf(Looper.getMainLooper())
    private fun all(view:View):List<View> = listOf(view)+if(view is ViewGroup)(0 until view.childCount).flatMap {all(view.getChildAt(it))}else emptyList()
    private fun capture(view:View,name:String,w:Int=390,h:Int=844){
        view.measure(View.MeasureSpec.makeMeasureSpec(w,View.MeasureSpec.EXACTLY),View.MeasureSpec.makeMeasureSpec(h,View.MeasureSpec.EXACTLY))
        view.layout(0,0,w,h)
        val bitmap=Bitmap.createBitmap(w,h,Bitmap.Config.ARGB_8888)
        view.draw(Canvas(bitmap))
        val file=File(System.getProperty("partner.ui.output"),"map-$name.png")
        file.parentFile?.mkdirs()
        file.outputStream().use {bitmap.compress(Bitmap.CompressFormat.PNG,100,it)}
        bitmap.recycle()
    }
    // Optional public documentation samples, never requested by the test.
    // Without local samples use a plain colour; no invented streets or labels.
    private class Fixture:TileStore {
        var reads=0
        private val samples=MapSource.entries.associateWith { s->
            val filename=if(s==MapSource.EOX)"eox.jpg" else "${s.path.removePrefix("/").ifEmpty {s.host}}.png"
            val path=File(System.getProperty("partner.ui.output"),"../../map-probes/$filename")
            if(path.exists())BitmapFactory.decodeFile(path.canonicalPath) else null
        }
        private val edges=listOf(5582,5584).associateWith {row->
            val path=File(System.getProperty("partner.ui.output"),"../../map-probes/visible-$row.png")
            if(path.exists())BitmapFactory.decodeFile(path.canonicalPath) else null
        }
        private val blank=Bitmap.createBitmap(256,256,Bitmap.Config.ARGB_8888).apply {eraseColor(0xffe1ebdb.toInt())}
        override fun peek(key:MapTile):Bitmap {
            reads++
            if(key.source==MapSource.STREET&&key.z==14&&key.x==8695)edges[key.y]?.let {return it}
            return if(key.z==14&&key.x==8695&&key.y==5583)samples[key.source]?:blank else blank
        }
        override fun fetch(key:MapTile,done:(Boolean)->Unit)=error("test must not reach network")
    }
    private fun activity(block:(MainActivity,Fixture)->Unit){
        val c=Robolectric.buildActivity(MainActivity::class.java).setup()
        try {
            val host=c.get();val fixture=Fixture()
            host.chatMaps.tiles=fixture
            host.selected="chat"
            host.activeCompanionName="清禾"
            host.updateChrome()
            host.store.preferences.edit().remove("maps.source").apply()
            host.privacy.set("maps",true)
            main.idle()
            block(host,fixture)
        }finally{c.pause().stop().destroy()}
    }
    private fun turn(host:MainActivity,id:String,user:String,reply:String){
        host.messages.add(obj("id" to id,"role" to "user","content" to user,"status" to "completed"))
        host.messages.add(obj("id" to "reply-$id","role" to "assistant","content" to reply,"status" to "completed"))
    }
    private fun action(host:MainActivity,status:String="pending",id:String="a",source:String="u",name:String="device.get_location"):JSONObject{
        val fix=obj("latitude" to Math.toDegrees(atan(sinh(Math.PI*(1-2*5583.5/16384)))),
            "longitude" to (8695.5/16384*360-180),"accuracy_meters" to 150,"measured_at" to "2026-12-13T04:01:00Z")
        val a=obj("action_id" to id,"source_message_id" to source,"conversation_id" to "chat","device_id" to host.privacy.deviceID,
            "permission" to NativeActionIntents.permissions[name],"action" to name,"parameters" to obj("query" to "上海市人民公园"),
            "status" to status,"expires_at" to Instant.now().plusSeconds(120).toString())
        if(status=="located")a.put("location",fix)
        host.toolEvents.add(obj("name" to name,"id" to id,"state" to "succeeded","result" to a))
        return a
    }
    // 审批操作过期后不应停留在聊天底部，重建消息视图时也不能重复生成审批入口。
    @Test fun approvalExpiresAndIsNeitherPinnedNorDuplicated()=activity {host,fixture->
        turn(host,"u","我现在在哪儿？","可以用手机定位一次。")
        val a=action(host).put("expires_at",Instant.now().plusSeconds(3).toString())
        host.toolEvents.add(host.toolEvents.first())
        action(host,id="foreign").put("device_id","other")
        action(host,id="hidden").put("conversation_id","other")
        action(host,id="old").put("expires_at",Instant.now().minusSeconds(1).toString())
        action(host,id="denied",status="cancelled")
        host.renderMessages();capture(host.root,"approval")
        val line=all(host.root).single {it.contentDescription=="位置请求"}
        assertTrue("height ${line.height}",line.height in 48..68)
        assertTrue(all(line).filter {it.isClickable}.all {it.width>=48 && it.height>=48})
        assertEquals(0,fixture.reads)
        main.idleFor(Duration.ofSeconds(4));assertEquals(View.GONE,line.visibility)
        a.put("expires_at",Instant.now().plusSeconds(50).toString())
        turn(host,"next","继续聊聊吧","好呀。");host.renderMessages()
        assertFalse(all(host.root).any {it.contentDescription=="位置请求"})
        assertNull(shadowOf(host).nextStartedActivity)
    }
    @Test fun historyIsBoundToItsSourceAndViewerPreservesPin()=activity {host,fixture->
        turn(host,"u","我现在在哪儿？","这是这次的定位。")
        action(host,"located").put("expires_at",Instant.now().minusSeconds(1000).toString())
        turn(host,"next","附近有什么好玩的？","想散步，还是找个地方坐坐？")
        host.renderMessages();capture(host.root,"chat")
        val views=all(host.root)
        val card=views.single {it.contentDescription?.startsWith("查看全屏地图")==true}
        assertTrue(views.indexOf(card)<views.indexOf(host.messageTexts.getValue("next")))
        assertTrue("thumbnail should paint",fixture.reads>0)
        assertEquals(1,views.filterIsInstance<PlaceMapView>().size)
        assertTrue(card.performClick())
        val dialog=ShadowDialog.getLatestDialog();assertTrue(dialog.isShowing)
        main.idle()
        val decor=dialog.window!!.decorView
        capture(decor,"full")
        val map=all(decor).filterIsInstance<PlaceMapView>().single()
        val camera=map.camera!!;val initial=camera.zoom
        val now=android.os.SystemClock.uptimeMillis()
        fun touch(kind:Int,x:Float,t:Long){val e=MotionEvent.obtain(now,now+t,kind,x,240f,0);map.onTouchEvent(e);e.recycle()}
        touch(MotionEvent.ACTION_DOWN,270f,0);touch(MotionEvent.ACTION_MOVE,90f,65);touch(MotionEvent.ACTION_UP,85f,85)
        assertTrue(abs(camera.markerX)>40)
        val before=camera.pin
        fun tap(desc:String)=all(decor).single {it.contentDescription==desc}.performClick()
        tap("放大地图");assertTrue(camera.zoom>initial)
        tap("回到标记位置");assertEquals(0.0,camera.markerX,1e-6);assertEquals(initial,camera.zoom,0.0)
        assertEquals(before,camera.pin)
        val handoff=all(decor).single {it.contentDescription=="使用手机地图应用打开"}
        val rect=android.graphics.Rect();handoff.getGlobalVisibleRect(rect)
        assertTrue("handoff at bottom right: $rect",rect.right>=360 && rect.bottom>=800)
        assertNull(shadowOf(host).nextStartedActivity)
        tap("切换地图来源")
        val chooser=ShadowDialog.getLatestDialog() as android.app.AlertDialog
        chooser.listView.performItemClick(null,1,1)
        assertEquals(MapSource.TOPO,map.source)
        assertEquals(MapSource.TOPO,host.chatMaps.source)
        assertEquals(before,map.camera!!.pin)
        tap("返回对话");main.idle();assertFalse(dialog.isShowing)
        capture(host.root,"topo")
        assertEquals(MapSource.TOPO,all(host.root).filterIsInstance<PlaceMapView>().single().source)
        host.privacy.set("maps",false);host.renderMessages()
        assertFalse(all(host.root).any {it is PlaceMapView})
    }
    @Test @Config(qualifiers="w320dp-h640dp-port-night-mdpi")
    fun largeTextDarkApprovalAndPlaceViewerFitNarrowScreens(){
        RuntimeEnvironment.setFontScale(1.5f)
        try{activity {host,_->
            turn(host,"u","查看这个地点","可以在地图上查看。")
            val a=action(host,name="device.open_map")
            a.getJSONObject("parameters").put("query","很长的地点名".repeat(25))
            host.renderMessages();capture(host.root,"narrow",320,640)
            val line=all(host.root).single {it.contentDescription=="位置请求"}
            assertTrue(line.height<=96)
            for(v in all(line).filter {it.isClickable})assertTrue("target ${v.width} x ${v.height}",v.width>=48&&v.height>=48)
            host.chatMaps.show(MapPlace("测试地点",MapPoint(31.0,121.0)))
            val dialog=ShadowDialog.getLatestDialog()
            main.idle()
            val decor=dialog.window!!.decorView;capture(decor,"narrow-full",320,640)
            val target=all(decor).single {it.contentDescription=="使用手机地图应用打开"}
            val rect=android.graphics.Rect();assertTrue("not visible $rect",target.getGlobalVisibleRect(rect));assertTrue("out of bounds $rect",rect.right<=320&&rect.width()>=48)
            assertTrue(Palette.dark);dialog.dismiss()
        }}finally{RuntimeEnvironment.setFontScale(1f)}
    }
    @Test fun separatePermissionRequestIsDismissibleAndReplacedByTheAction()=activity {host,_->
        turn(host,"u","定位一下","需要允许一次定位。")
        val run=obj("name" to "device.request_permission","state" to "succeeded","created_at" to Instant.now().toString(),
            "result" to obj("status" to "permission_required","device_id" to host.privacy.deviceID,"permission" to "location","conversation_id" to "chat","source_message_id" to "u"))
        host.acceptPermissionTool(run);host.renderMessages()
        all(host.root).single {it.contentDescription=="取消位置请求"}.performClick()
        host.acceptPermissionTool(run);host.renderMessages()
        assertFalse(all(host.root).any {it.contentDescription=="位置请求"})
        action(host);host.renderMessages()
        assertEquals(1,all(host.root).count {it.contentDescription=="位置请求"})
    }
    @Test fun unavailableGeocoderNeverMakesUpCoordinatesOrRequestsTiles()=activity {host,fixture->
        ShadowGeocoder.setIsPresent(false)
        turn(host,"u","查看这个地点","请查看地图。")
        action(host,"opened",name="device.open_map")
        host.renderMessages();capture(host.root,"unresolved");main.idle()
        assertTrue(all(host.root).filterIsInstance<TextView>().any {it.text.contains("未找到地点")})
        assertEquals(0,fixture.reads)
        assertNull(all(host.root).filterIsInstance<PlaceMapView>().single().camera)
    }
    @Test fun geoIntentsAreEncodedAndUseOriginalWgs84Coordinates(){
        val place=MapPlace("地点 & dev=0?hello#there",MapPoint(31.2,121.5))
        val (amap,baidu)=MapApps.markers(place)
        assertEquals("1",amap.data!!.getQueryParameter("dev"))
        assertEquals(place.title,amap.data!!.getQueryParameter("poiname"))
        assertEquals("wgs84",baidu.data!!.getQueryParameter("coord_type"))
        assertEquals("31.200000,121.500000",baidu.data!!.getQueryParameter("location"))
        assertEquals("geo:0,0?q="+Uri.encode("31.200000,121.500000(${place.title})"),MapApps.geo(place).data.toString())
        assertNull(MapPoint.parse("91,0"));assertNull(MapPoint.parse("NaN,0"))
        assertNull(MapPoint.parse("0,181"));assertEquals(place.point,MapPoint.parse("31.2，121.5"))
        assertTrue(MapApps.markers(place.copy(point=null)).isEmpty())
    }
    @Test fun cameraWrapsAndPreservesFocalPointOnPinch(){
        val c=MapCamera(MapPoint(0.0,179.99999),2f,5.0,19)
        c.pan(100.0,22.0)
        assertTrue(c.x in 0.0..0.5)
        val focus=c.x+44/c.world
        c.scale(0.65,44.0,-21.0)
        assertEquals(focus,c.x+44/c.world,1e-9)
        c.scale(20.0,0.0,0.0);assertEquals(19.0,c.zoom,0.0)
        c.scale(-100.0,0.0,0.0);assertEquals(2.0,c.zoom,0.0)
        assertTrue(MapCamera(c.pin,2f,9000.0,19).zoom<12.0)
    }
    @Test @Config(shadows=[PlatformPinchDetector::class])
    fun twoFingerGestureAndFailedTileRetryWorkWithoutAnInstalledApp()=activity {host,fixture->
        var fail=true
        host.chatMaps.tiles=object:TileStore{
            override fun peek(key:MapTile)=if(fail)null else fixture.peek(key)
            override fun fetch(key:MapTile,done:(Boolean)->Unit){done(false)}
        }
        host.chatMaps.show(MapPlace("标记位置",MapPoint(31.0,121.0)))
        val dialog=ShadowDialog.getLatestDialog()
        main.idle()
        val root=dialog.window!!.decorView
        capture(root,"retry");main.idle()
        capture(root,"retry");main.idle()
        val retry=all(root).filterIsInstance<TextView>().single {it.text.contains("重试")}
        fail=false;retry.performClick();capture(root,"retry");main.idle()
        assertEquals(View.GONE,retry.visibility)
        val map=all(root).filterIsInstance<PlaceMapView>().single()
        val zoom=map.camera!!.zoom
        val now=android.os.SystemClock.uptimeMillis()
        fun send(kind:Int,count:Int,radius:Float,delta:Long){
            val props=Array(count){i->MotionEvent.PointerProperties().apply {id=i;toolType=MotionEvent.TOOL_TYPE_FINGER}}
            val coords=Array(count){i->MotionEvent.PointerCoords().apply {x=180f+if(i==0)-radius else radius;y=230f;pressure=1f;size=1f}}
            val event=MotionEvent.obtain(now,now+delta,kind,count,props,coords,0,0,1f,1f,0,0,android.view.InputDevice.SOURCE_TOUCHSCREEN,0)
            map.onTouchEvent(event)
            event.recycle()
        }
        send(MotionEvent.ACTION_DOWN,1,42f,0)
        send(MotionEvent.ACTION_POINTER_DOWN or (1 shl MotionEvent.ACTION_POINTER_INDEX_SHIFT),2,42f,12)
        send(MotionEvent.ACTION_MOVE,2,80f,26)
        send(MotionEvent.ACTION_MOVE,2,132f,40)
        // The first wide span starts the gesture. Later moves supply its scale.
        send(MotionEvent.ACTION_MOVE,2,151f,54)
        send(MotionEvent.ACTION_MOVE,2,169f,70)
        send(MotionEvent.ACTION_POINTER_UP or (1 shl MotionEvent.ACTION_POINTER_INDEX_SHIFT),2,169f,88)
        send(MotionEvent.ACTION_UP,1,169f,99)
        assertTrue(map.camera!!.zoom>zoom)
        dialog.dismiss()
    }
    @Test fun publicAndSelfHostedSourcesNeverReceiveCredentials(){
        val options=MapOptions.from(obj("tianditu" to true,"xyz_base_url" to "http://192.168.1.10:8000/styles/basic/256/",
            "xyz_attribution" to "© Example", "xyz_max_zoom" to 16))
        val session=Connection("https://server.example/partner","private-device",1)
        val expected=mapOf(
            MapSource.STREET to "https://tile.openstreetmap.org/14/8695/5583.png",
            MapSource.TOPO to "https://a.tile.opentopomap.org/14/8695/5583.png",
            MapSource.HIKING to "https://tile.openmaps.fr/openhikingmap/14/8695/5583.png",
            MapSource.RELIEF to "https://tile.openmaps.fr/opentopomap/14/8695/5583.png",
            MapSource.EOX to "https://tiles.maps.eox.at/wmts/1.0.0/s2cloudless-2025_3857/default/g/14/5583/8695.jpg",
            MapSource.XYZ to "http://192.168.1.10:8000/styles/basic/256/14/8695/5583.png",
            MapSource.TDT_STREET to "https://server.example/partner/api/maps/tianditu/street/14/8695/5583",
            MapSource.TDT_IMAGE to "https://server.example/partner/api/maps/tianditu/satellite/14/8695/5583"
        )
        for(source in MapSource.entries){
            val tile=MapTile(source,14,8695,5583)
            val request=tile.request(options,session)!!
            assertEquals(expected.getValue(source),request.url.toString())
            assertEquals(if(request.url.host=="server.example")"Bearer private-device" else null,request.header("Authorization"))
            assertTrue(request.header("User-Agent")!!.startsWith("Qiban-Companion/"))
            if(source.serverStyle.isNotEmpty()){
                assertTrue(request.cacheControl.noStore)
                assertNull(tile.request(options,null))
            }
            assertEquals(source.host.isNotEmpty(),tile.request(MapOptions.from(null),session)!=null)
            assertNull(tile.copy(x=-1).request(options,session))
        }
        for(bad in listOf("http://public.example","https://a:b@host.example","https://host.example/?secret=1","http://192.169.1.1","https://server.example/{z}")){
            assertFalse(MapOptions.from(obj("xyz_base_url" to bad,"xyz_attribution" to "test")).available(MapSource.XYZ))
        }
        assertFalse(MapOptions.from(obj("xyz_base_url" to "https://maps.example")).available(MapSource.XYZ))
    }

    @Test fun pickerAndOpenMapsCreditsOnBothSurfaces()=activity {host,_->
        turn(host,"u","我现在在哪儿？","这是这次的定位。")
        action(host,"located")
        host.renderMessages()
        all(host.root).single {it.contentDescription?.startsWith("查看全屏地图")==true}.performClick()
        val viewer=ShadowDialog.getLatestDialog()
        main.idle()
        val root=viewer.window!!.decorView
        val map=all(root).filterIsInstance<PlaceMapView>().single()
        val original=map.camera!!.pin
        for(source in listOf(MapSource.HIKING,MapSource.RELIEF)){
            all(root).single {it.contentDescription=="切换地图来源"}.performClick()
            val choices=ShadowDialog.getLatestDialog() as android.app.AlertDialog
            main.idle()
            assertEquals(MapSource.entries.size,choices.listView.count)
            if(source==MapSource.HIKING)capture(choices.window!!.decorView,"sources",350,665)
            choices.listView.performItemClick(null,source.ordinal,source.ordinal.toLong())
            main.idle()
            assertEquals(source,map.source)
            assertEquals(original,map.camera!!.pin)
            val credit=all(root).filterIsInstance<TextView>().single {it.text.contains("支持图源")}.text as android.text.Spanned
            assertTrue(credit.toString().contains(source.credit))
            assertEquals(3,credit.getSpans(0,credit.length,android.text.style.ClickableSpan::class.java).size)
        }
        viewer.dismiss();main.idle()
        capture(host.root,"relief")
        assertTrue(all(host.root).filterIsInstance<TextView>().any {it.text.contains("© OpenTopoMap-R") && it.text.contains("支持图源")})
        assertEquals(MapSource.RELIEF,all(host.root).filterIsInstance<PlaceMapView>().single().source)
    }

    @Test fun satelliteAttributionIsVisibleInChat()=activity {host,_->
        turn(host,"u","我现在在哪？","可以看看这一带的卫星图。")
        action(host,"located")
        host.chatMaps.chooseSource {}
        val chooser=ShadowDialog.getLatestDialog() as android.app.AlertDialog
        val index=MapSource.EOX.ordinal
        chooser.listView.performItemClick(null,index,index.toLong())
        host.renderMessages();capture(host.root,"satellite")
        val credit=all(host.root).filterIsInstance<TextView>().single {it.text.contains("Sentinel data 2025")}
        assertTrue(credit.text.contains("CC BY-NC-SA 4.0"))
        assertTrue(credit.text.contains("https://cloudless.eox.at"))
        assertEquals(3,(credit.text as android.text.Spanned).getSpans(0,credit.text.length,android.text.style.ClickableSpan::class.java).size)
        assertEquals(MapSource.EOX,all(host.root).filterIsInstance<PlaceMapView>().single().source)
    }

    @Test @Config(qualifiers="w320dp-h640dp-port-night-mdpi")
    fun narrowMapChoicesScroll()=activity {host,_->
        host.chatMaps.chooseSource {}
        val chooser=ShadowDialog.getLatestDialog() as android.app.AlertDialog
        main.idle()
        capture(chooser.window!!.decorView,"sources-narrow",310,540)
        assertTrue(chooser.listView.canScrollVertically(1))
        assertEquals(MapSource.entries.size,chooser.listView.count)
        chooser.dismiss()
    }

    @Test fun unconfiguredSourceCannotReplaceUserSelection()=activity {host,_->
        host.chatMaps.chooseSource {fail("should not select an unavailable provider")}
        val chooser=ShadowDialog.getLatestDialog() as android.app.AlertDialog
        chooser.listView.performItemClick(null,MapSource.TDT_STREET.ordinal,2)
        assertEquals(MapSource.STREET,host.chatMaps.source)
        assertEquals(0,chooser.listView.checkedItemPosition)
        val help=ShadowDialog.getLatestDialog()
        assertTrue(all(help.window!!.decorView).filterIsInstance<TextView>().any {it.text.contains("工具与通知 → 地图服务")})
        help.dismiss();chooser.dismiss()
    }

    @Test fun customMapNeedsReselectionAfterHostChangeAndRespectsZoomLimit()=activity {host,fixture->
        val maps=obj("xyz_base_url" to "https://maps.example/custom","xyz_attribution" to "© Example", "xyz_max_zoom" to 9)
        host.capabilities=obj("maps" to maps)
        fun pick(){
            val chooser=ShadowDialog.getLatestDialog() as android.app.AlertDialog
            chooser.listView.performItemClick(null,MapSource.XYZ.ordinal,MapSource.XYZ.ordinal.toLong())
        }
        host.chatMaps.chooseSource {}
        pick()
        val place=MapPlace("标记",MapPoint(31.0,121.0))
        host.chatMaps.show(place)
        val first=ShadowDialog.getLatestDialog()
        val map=all(first.window!!.decorView).filterIsInstance<PlaceMapView>().single()
        assertEquals(9.0,map.camera!!.zoom,0.0)
        map.recenter()
        assertEquals(9.0,map.camera!!.zoom,0.0)
        first.dismiss();main.idle()
        maps.put("xyz_base_url","https://new.example/custom")
        host.chatMaps.show(place)
        val root=ShadowDialog.getLatestDialog().window!!.decorView
        main.idle()
        val before=fixture.reads
        capture(root,"xyz-changed");main.idle()
        assertEquals(before,fixture.reads)
        val prompt=all(root).filterIsInstance<TextView>().single {it.text.contains("切换地图来源")}
        prompt.performClick();pick();main.idle()
        capture(root,"xyz-confirmed");main.idle()
        assertTrue(fixture.reads>before)
    }

    @Test fun tileRequestsCoalesceAndNeverSendChatCredentials(){
        val png=ByteArrayOutputStream()
        Bitmap.createBitmap(256,256,Bitmap.Config.ARGB_8888).compress(Bitmap.CompressFormat.PNG,100,png)
        val hits=AtomicInteger()
        var request:Request?=null
        val client=OkHttpClient.Builder().addInterceptor {chain->
            hits.incrementAndGet();request=chain.request()
            Response.Builder().request(chain.request()).protocol(Protocol.HTTP_1_1).code(200).message("OK")
                .body(png.toByteArray().toResponseBody("image/png".toMediaType())).build()
        }.build()
        val store=MapTileStore(client);val key=MapTile(MapSource.STREET,14,8695,5583)
        var loaded=0
        repeat(2){store.fetch(key){if(it)loaded++}}
        for(n in 1..150){if(loaded==2)break;Thread.sleep(10);main.idle()}
        assertEquals(2,loaded);assertNotNull(store.peek(key));assertEquals(1,hits.get())
        assertNull(request!!.header("Authorization"));assertTrue(request!!.header("User-Agent")!!.contains("Qiban"))
        assertEquals("https://tile.openstreetmap.org/14/8695/5583.png",request!!.url.toString())
        assertNotEquals(key.url,key.copy(source=MapSource.TOPO).url)
    }
}
