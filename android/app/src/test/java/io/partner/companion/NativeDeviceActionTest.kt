package io.partner.companion

import android.app.Activity
import android.content.ContentProvider
import android.content.ContentValues
import android.content.Intent
import android.content.pm.ProviderInfo
import android.database.MatrixCursor
import android.net.Uri
import android.os.Looper
import android.provider.AlarmClock
import android.provider.ContactsContract
import android.provider.Settings
import android.view.View
import android.view.ViewGroup
import android.widget.TextView
import okhttp3.mockwebserver.Dispatcher
import okhttp3.mockwebserver.MockResponse
import okhttp3.mockwebserver.MockWebServer
import okhttp3.mockwebserver.RecordedRequest
import org.json.JSONArray
import org.json.JSONObject
import org.junit.Assert.*
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.Robolectric
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf
import org.robolectric.annotation.Config
import org.robolectric.annotation.LooperMode
import org.robolectric.shadows.ShadowContentResolver
import org.robolectric.shadows.ShadowDialog
import org.robolectric.util.ReflectionHelpers
import java.time.Duration
import java.time.Instant
import java.util.concurrent.CopyOnWriteArrayList
import java.util.concurrent.CountDownLatch
import java.util.concurrent.TimeUnit

class ChosenContactProvider:ContentProvider(){
    var queries=0
    override fun onCreate()=true
    override fun getType(uri:Uri)=ContactsContract.CommonDataKinds.Phone.CONTENT_ITEM_TYPE
    override fun query(uri:Uri,p:Array<out String>?,s:String?,a:Array<out String>?,o:String?)=MatrixCursor(p?:emptyArray()).apply {queries++;addRow(arrayOf("测试联系人","+8613800000000"))}
    override fun insert(uri:Uri,v:ContentValues?)=null
    override fun update(uri:Uri,v:ContentValues?,s:String?,a:Array<out String>?)=0
    override fun delete(uri:Uri,s:String?,a:Array<out String>?)=0
}
@RunWith(RobolectricTestRunner::class)
@Config(sdk=[34],qualifiers="w390dp-h844dp-port-mdpi")
@LooperMode(LooperMode.Mode.PAUSED)
class NativeDeviceActionTest {
    private fun advance(){shadowOf(Looper.getMainLooper()).idleFor(Duration.ofMillis(32))}
    private fun waitFor(check:()->Boolean){val end=System.nanoTime()+5_000_000_000;while(!check()&&System.nanoTime()<end){advance();Thread.sleep(10)};assertTrue("等待合成手机操作",check())}
    private fun views(v:View):List<View> = listOf(v)+if(v is ViewGroup)(0 until v.childCount).flatMap {views(v.getChildAt(it))}else emptyList()
    private fun activity(block:(MainActivity)->Unit){val c=Robolectric.buildActivity(MainActivity::class.java).setup();try{advance();block(c.get())}finally{c.pause().stop().destroy()}}
    private fun session(host:MainActivity,base:String){host.store.preferences.edit().putString("server",base).putString("credential","fixture-envelope").putString("expires","2099-01-01T00:00:00Z").putString("actions.backend",base).apply();ReflectionHelpers.setField(host.store,"cachedBase",base);ReflectionHelpers.setField(host.store,"cachedEnvelope","fixture-envelope");ReflectionHelpers.setField(host.store,"cachedToken","ps_"+"c".repeat(64));host.selected="native-conversation"}
    private fun action(host:MainActivity,name:String="device.open_settings",p:JSONObject=obj("section" to "wifi"))=obj("action_id" to "native-action","device_id" to host.privacy.deviceID,"conversation_id" to host.selected,"source_message_id" to "native-user","action" to name,"title" to "测试手机操作","permission" to NativeActionIntents.permissions.getValue(name),"parameters" to p,"status" to "pending","expires_at" to Instant.now().plusSeconds(120).toString())
    private fun backend(host:MainActivity,body:JSONObject,blocked:CountDownLatch?=null):Triple<MockWebServer,MutableList<RecordedRequest>,()->String> {
        val requests=CopyOnWriteArrayList<RecordedRequest>();var status="pending";val server=MockWebServer();server.dispatcher=object:Dispatcher(){override fun dispatch(r:RecordedRequest):MockResponse {
            requests.add(r)
            return when {
                r.path?.endsWith("/claim")==true->{blocked?.await(4,TimeUnit.SECONDS);if(status!="pending")MockResponse().setResponseCode(409).setBody("""{"detail":"已领取"}""")else {status="claimed";MockResponse().setBody(obj("action" to JSONObject(body.toString()).put("status",status),"claim_token" to "fixture-proof").toString())}}
                r.path?.endsWith("/receipt")==true->{val v=JSONObject(r.body.clone().readUtf8());status=v.getString("status");MockResponse().setBody(JSONObject(body.toString()).put("status",status).put("fallback",v.optBoolean("fallback")).toString())}
                r.path?.endsWith("/tool-runs")==true->MockResponse().setBody(JSONArray().put(obj("id" to "native-action","name" to body.getString("action"),"state" to "succeeded","result" to JSONObject(body.toString()).put("status",status))).toString())
                r.path?.endsWith("/messages")==true->MockResponse().setBody("[]")
                r.path?.endsWith("/native-conversation")==true->MockResponse().setBody("{}")
                else->MockResponse().setBody("{}")
            }
        }};server.start();session(host,server.url("/").toString().trimEnd('/'));return Triple(server,requests,{status})
    }
    // 验证模型指定的动作只能转换成应用支持的系统入口，不能随意控制目标和参数。
    @Test fun clockMapDialerAndAllSettingsUseBoundedPublicIntents()=activity {host->
        val alarm=NativeActionIntents.candidates(host,"device.create_alarm",obj("hour" to 7,"minute" to 30,"weekdays" to JSONArray(listOf(2,3)))).single()
        assertEquals(AlarmClock.ACTION_SET_ALARM,alarm.action);assertEquals(7,alarm.getIntExtra(AlarmClock.EXTRA_HOUR,-1));assertFalse(alarm.getBooleanExtra(AlarmClock.EXTRA_SKIP_UI,true));assertEquals(listOf(2,3),alarm.getIntegerArrayListExtra(AlarmClock.EXTRA_DAYS))
        assertThrows(IllegalArgumentException::class.java){NativeActionIntents.candidates(host,"device.start_timer",obj("seconds" to -1))}
        val query="地址 & q=other;intent://evil";val map=NativeActionIntents.candidates(host,"device.open_map",obj("query" to query)).single();assertEquals("geo",map.data!!.scheme);assertEquals("geo:0,0?q="+Uri.encode(query),map.data.toString())
        val dial=NativeActionIntents.candidates(host,"device.open_dialer",obj("phone" to "+86 138-0000-0000")).single();assertEquals(Intent.ACTION_DIAL,dial.action);assertNotEquals(Intent.ACTION_CALL,dial.action)
        assertThrows(IllegalArgumentException::class.java){NativeActionIntents.candidates(host,"device.open_dialer",obj("phone" to "*#06#"))}
        assertEquals(23,NativeActionIntents.settings.size)
        NativeActionIntents.settings.keys.forEach {key->val values=NativeActionIntents.candidates(host,"device.open_settings",obj("section" to key));if(key!="home")assertEquals(Settings.ACTION_SETTINGS,values.last().action)}
        val privacy=NativeActionIntents.candidates(host,"device.open_settings",obj("section" to "app_permissions")).first();assertEquals("package:"+host.packageName,privacy.data.toString())
        assertThrows(IllegalStateException::class.java){NativeActionIntents.candidates(host,"device.open_settings",obj("section" to "arbitrary.intent"))}
    }
    @Test fun legacyBackendSnapshotStaysCompatibleAndNewPermissionsAreExplicit()=activity {host->
        assertFalse(host.privacy.snapshot().has("actions"));assertEquals(7,host.privacy.snapshot().getJSONObject("permissions").length())
        host.store.preferences.edit().putString("server","https://fixture.invalid").putString("actions.backend","https://fixture.invalid").apply()
        val value=host.privacy.snapshot();assertEquals(6,value.getJSONObject("actions").length());assertEquals(13,value.getJSONObject("permissions").length())
        assertEquals("selection",value.getJSONObject("permissions").getJSONObject("contacts").getString("kind"))
        assertEquals(android.content.pm.PackageManager.PERMISSION_DENIED,host.checkSelfPermission(android.Manifest.permission.READ_CONTACTS));assertEquals(android.content.pm.PackageManager.PERMISSION_DENIED,host.checkSelfPermission(android.Manifest.permission.CALL_PHONE))
    }
    @Test fun alarmClaimChecksValuesAndIdentityRegardlessOfJsonOrder()=activity {host->
        host.selected="call-one"
        val preview=action(host,"device.create_alarm",JSONObject("""{"label":"起床","minute":0,"hour":7,"weekdays":[2,3]}"""))
        val claimed=JSONObject(preview.toString()).put("status","claimed")
            .put("parameters",JSONObject("""{"hour":7,"minute":0,"label":"起床","weekdays":[2,3]}"""))
        assertTrue(NativeActionIntents.matchesClaim(preview,claimed))
        for(field in listOf("action_id","conversation_id","source_message_id","permission","action","device_id"))
            assertFalse(NativeActionIntents.matchesClaim(preview,JSONObject(claimed.toString()).put(field,"other")))
        claimed.getJSONObject("parameters").put("hour",8)
        assertFalse(NativeActionIntents.matchesClaim(preview,claimed))
    }
    @Test fun claimPrecedesLaunchAndRepeatedTapCannotLaunchAgain()=activity {host->
        host.selected="native-conversation";val a=action(host);val (server,requests,status)=backend(host,a);val launches=mutableListOf<Intent>()
        try {host.nativeActions=NativeDeviceActions(host){intent,_->assertTrue(requests.any {it.path?.endsWith("/claim")==true});launches.add(intent)}
            host.nativeActions.execute(a);host.nativeActions.execute(a);waitFor {status()=="opened"};assertEquals(1,launches.size)
            host.nativeActions.execute(a);Thread.sleep(40);advance();assertEquals(1,launches.size)
        }finally{server.shutdown()}
    }
    @Test fun settingsFallbackReportsHomeAndRevokedPermissionCannotLaunch()=activity {host->
        host.selected="native-conversation";val a=action(host);val(server,requests,status)=backend(host,a);val launches=mutableListOf<Intent>()
        try {host.nativeActions=NativeDeviceActions(host){intent,_->if(intent.action!=Settings.ACTION_SETTINGS)throw android.content.ActivityNotFoundException();launches.add(intent)}
            host.nativeActions.execute(a);waitFor {status()=="opened"};val receipt=JSONObject(requests.last {it.path?.endsWith("/receipt")==true}.body.clone().readUtf8());assertTrue(receipt.getBoolean("fallback"));assertEquals(Settings.ACTION_SETTINGS,launches.single().action)
        }finally{server.shutdown()}
    }
    @Test fun permissionRevokedWhileClaimIsInFlightDoesNotStartSystemActivity()=activity {host->
        host.selected="native-conversation";val a=action(host);val gate=CountDownLatch(1);val(server,requests,status)=backend(host,a,gate);var launches=0
        try {host.nativeActions=NativeDeviceActions(host){_,_->launches++};host.nativeActions.execute(a);waitFor {requests.any {it.path?.endsWith("/claim")==true}};host.privacy.set("system_settings",false);gate.countDown();waitFor {status()=="interrupted"};assertEquals(0,launches)}finally{gate.countDown();server.shutdown()}
    }
    @Test fun contactSelectionReadsOnlyChosenRecordAndDoesNotUploadTheNumber()=activity {host->
        host.selected="native-conversation";val a=action(host,"device.pick_contact",obj("purpose" to "dial"));val(server,requests,status)=backend(host,a);var requestCode:Int?=null
        val provider=ChosenContactProvider();provider.attachInfo(host,ProviderInfo().apply {authority="chosen-contact"});ShadowContentResolver.registerProviderInternal("chosen-contact",provider)
        try {host.nativeActions=NativeDeviceActions(host){_,code->requestCode=code};host.composer!!.setText("保留原草稿");host.nativeActions.execute(a);waitFor {requestCode==210}
            host.nativeActions.result(210,Activity.RESULT_OK,Intent().setData(Uri.parse("content://chosen-contact/one")));waitFor {status()=="selected"};assertEquals(1,provider.queries)
            assertEquals("保留原草稿",host.composer!!.text.toString());assertTrue(requests.filter {it.path?.endsWith("/receipt")==true}.none {it.body.clone().readUtf8().contains("13800000000")})
            host.nativeActions.resume();advance();val dialog=ShadowDialog.getLatestDialog();val add=views(dialog.window!!.decorView).filterIsInstance<TextView>().first {it.text.toString()=="加入聊天草稿"};add.performClick();advance();assertTrue(host.composer!!.text.toString().contains("+8613800000000"));assertTrue(host.composer!!.text.toString().contains("保留原草稿"))
        }finally{server.shutdown()}
    }
    @Test fun wrongDeviceAndExpiredCardsCannotRequestOrLaunch()=activity {host->
        host.selected="native-conversation";val a=action(host);val(server,requests,_)=backend(host,a);var launches=0
        try {host.nativeActions=NativeDeviceActions(host){_,_->launches++};host.nativeActions.execute(JSONObject(a.toString()).put("device_id","other"));host.nativeActions.execute(JSONObject(a.toString()).put("expires_at",Instant.now().minusSeconds(1).toString()));advance();assertEquals(0,launches);assertEquals(0,requests.size)}finally{server.shutdown()}
    }
    @Test fun pendingReceiptRecoveryDoesNotLaunchTheSystemAppAgain(){
        val controller=Robolectric.buildActivity(MainActivity::class.java).setup();var host=controller.get();host.selected="native-conversation";val a=action(host);val(server,requests,status)=backend(host,a)
        ReflectionHelpers.setField(host.store,"cachedToken","")
        var attempts=0;val original=server.dispatcher;server.dispatcher=object:Dispatcher(){override fun dispatch(r:RecordedRequest):MockResponse {if(r.path?.endsWith("/receipt")==true&&attempts++==0){requests.add(r);return MockResponse().setResponseCode(503).setBody("{\"detail\":\"合成断网\"}")};return original.dispatch(r)}}
        var launches=0
        try {host.nativeActions=NativeDeviceActions(host){_,_->launches++};host.nativeActions.execute(a);waitFor {attempts==1};waitFor {host.store.preferences.getString("actions.receipts","[]")!!.contains("receipt")};controller.recreate();host=controller.get();waitFor {status()=="opened"};assertEquals(1,launches);assertEquals(1,requests.count {it.path?.endsWith("/claim")==true});assertNull(shadowOf(host).nextStartedActivity)}finally{controller.pause().stop().destroy();server.shutdown()}
    }

    @Test fun approvedPlaceOpensNativeViewerBeforeAnyExternalHandoff()=activity {host->
        host.selected="native-conversation"
        host.chatMaps.tiles=object:TileStore {
            override fun peek(key:MapTile):android.graphics.Bitmap?=null
            override fun fetch(key:MapTile,done:(Boolean)->Unit){done(false)}
        }
        val a=action(host,"device.open_map",obj("query" to "31.2,121.5"))
        val (server,requests,status)=backend(host,a)
        try {
            assertTrue(host.privacy.snapshot().getJSONObject("actions").getBoolean("device.open_map"))
            host.nativeActions.execute(a)
            waitFor {status()=="opened"}
            assertNull(shadowOf(host).nextStartedActivity)
            val viewer=ShadowDialog.getLatestDialog()
            assertTrue(viewer.isShowing)
            assertTrue(views(viewer.window!!.decorView).any {it is PlaceMapView})
            val receipt=JSONObject(requests.single {it.path?.endsWith("/receipt")==true}.body.clone().readUtf8())
            assertTrue(receipt.isNull("location"))
            assertEquals("opened",receipt.getString("status"))
            views(viewer.window!!.decorView).single {it.contentDescription=="使用手机地图应用打开"}.performClick()
            val launched=shadowOf(host).nextStartedActivity
            assertEquals("geo",launched.data!!.scheme)
            assertTrue(Uri.decode(launched.dataString).contains("31.200000,121.500000"))
            viewer.dismiss()
        }finally{server.shutdown()}
    }
    @Test fun oneTimeLocationAcceptsApproximatePermissionAndOnlyReportsAfterALocation()=activity {host->
        host.selected="native-conversation";val a=action(host,"device.get_location",JSONObject());val (server,requests,status)=backend(host,a)
        try {
            host.store.preferences.edit().putInt("actions.version",2).apply()
            shadowOf(host.application).grantPermissions(android.Manifest.permission.ACCESS_COARSE_LOCATION)
            host.privacy.set("location",true);assertTrue(host.privacy.allowed("location"))
            assertFalse(host.privacy.snapshot().getJSONObject("permissions").has("voiceprint"))
            val manager=host.getSystemService(android.location.LocationManager::class.java);val system=shadowOf(manager);system.setLocationEnabled(true);system.setProviderEnabled(android.location.LocationManager.NETWORK_PROVIDER,true)
            host.nativeActions.execute(a);waitFor {status()=="claimed"};advance()
            val fix=android.location.Location(android.location.LocationManager.NETWORK_PROVIDER).apply {latitude=31.23;longitude=121.47;accuracy=900f;time=System.currentTimeMillis();elapsedRealtimeNanos=android.os.SystemClock.elapsedRealtimeNanos()}
            system.simulateLocation(fix);waitFor {status()=="located"}
            val receipt=JSONObject(requests.last {it.path?.endsWith("/receipt")==true}.body.clone().readUtf8());assertEquals(31.23,receipt.getJSONObject("location").getDouble("latitude"),1e-5);assertEquals(900.0,receipt.getJSONObject("location").getDouble("accuracy_meters"),0.0)
            assertNull(shadowOf(host).nextStartedActivity)
        }finally{server.shutdown()}
    }

}
