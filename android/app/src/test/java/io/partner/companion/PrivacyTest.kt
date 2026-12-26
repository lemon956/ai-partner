package io.partner.companion

import android.Manifest
import android.content.pm.PackageManager
import org.junit.Assert.*
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.Robolectric
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf
import org.robolectric.annotation.Config
import org.json.JSONObject

@RunWith(RobolectricTestRunner::class)
@Config(sdk=[34])
class PrivacyTest {
    private fun activity(test:(MainActivity)->Unit){val controller=Robolectric.buildActivity(MainActivity::class.java).setup();try{test(controller.get())}finally{controller.pause().stop().destroy()}}
    // 通话开始后系统权限依然可能改变，重新读取的快照也要及时同步给当前会话。
    @Test fun activeCallGetsNewSnapshotOnManualAndSystemPermissionChanges()=activity {host->
        val updates=mutableListOf<JSONObject>()
        host.call=object:VoiceSession {
            override fun refreshContext(){updates.add(host.privacy.snapshot())}
            override fun start(){};override fun stop(){};override fun mute(value:Boolean){};override fun interrupt(){}
        }
        host.requestPrivacyGrant("calendar")
        shadowOf(host.application).grantPermissions(Manifest.permission.READ_CALENDAR,Manifest.permission.WRITE_CALENDAR)
        host.onRequestPermissionsResult(80,arrayOf(Manifest.permission.READ_CALENDAR,Manifest.permission.WRITE_CALENDAR),intArrayOf(0,0))
        assertEquals("granted",updates.last().getJSONObject("permissions").getJSONObject("calendar").getString("state"))
        host.disablePrivacyAccess("calendar")
        assertEquals("disabled",updates.last().getJSONObject("permissions").getJSONObject("calendar").getString("state"))
        host.requestPrivacyGrant("calendar")
        assertEquals("granted",updates.last().getJSONObject("permissions").getJSONObject("calendar").getString("state"))
        host.call=null
    }
    // 授权被拒绝时不应继续执行需要该权限的系统操作。
    @Test fun deniedPermissionDoesNotExecuteActionAndPreservesDraft()=activity {host->
        host.draft="留住这段话";host.composer!!.setText(host.draft);var executed=false
        host.requestPrivacyGrant("microphone"){executed=true}
        host.onRequestPermissionsResult(80,arrayOf(Manifest.permission.RECORD_AUDIO),intArrayOf(PackageManager.PERMISSION_DENIED))
        assertFalse(executed);assertFalse(host.privacy.allowed("microphone"));assertEquals("留住这段话",host.draft)
    }
    @Test fun systemRevocationAndLocalSwitchBothAffectReportedState()=activity {host->
        shadowOf(host.application).grantPermissions(Manifest.permission.READ_CALENDAR,Manifest.permission.WRITE_CALENDAR)
        host.privacy.set("calendar",true);assertTrue(host.privacy.allowed("calendar"))
        shadowOf(host.application).denyPermissions(Manifest.permission.WRITE_CALENDAR)
        assertEquals("denied",host.privacy.snapshot().getJSONObject("permissions").getJSONObject("calendar").getString("state"))
        host.privacy.set("calendar",false);assertEquals("disabled",host.privacy.state("calendar"))
    }
    @Test fun selectedMediaDoesNotClaimWholeLibraryRuntimePermission()=activity {host->
        val values=host.privacy.snapshot().getJSONObject("permissions")
        for(id in listOf("photos","files","camera")){assertEquals("selection",values.getJSONObject(id).getString("kind"))}
        host.privacy.set("photos",false);host.media.chooseImages();assertTrue(host.permissionRequests.containsKey("photos"));assertNull(shadowOf(host).lastRequestedPermission)
    }
    @Test fun permissionRequestFromAnotherDeviceOrUnknownFeatureCannotCreateControl()=activity {host->
        fun run(device:String,id:String)=obj("name" to "device.request_permission","state" to "succeeded","result" to obj("status" to "permission_required","device_id" to device,"permission" to id,"reason" to "合成测试"))
        host.acceptPermissionTool(run("other-phone","calendar"));host.acceptPermissionTool(run(host.privacy.deviceID,"contacts_all"));assertTrue(host.permissionRequests.isEmpty())
        host.acceptPermissionTool(run(host.privacy.deviceID,"calendar"));assertEquals(1,host.permissionRequests.size);assertNull(shadowOf(host).lastRequestedPermission)
    }

    @Test fun userInitiatedChatMicAsksSystemDirectly()=activity {host->
        shadowOf(host.application).denyPermissions(Manifest.permission.RECORD_AUDIO)
        host.requirePrivacyAccess("microphone","录音"){fail("not granted")}
        assertEquals("microphone",host.permissionID)
        assertNotNull(shadowOf(host).lastRequestedPermission)
        assertTrue(host.permissionRequests.isEmpty())
    }
    @Test fun liveToolIsScopedAndNeverReasksOnReplay()=activity {host->
        shadowOf(host.application).denyPermissions(Manifest.permission.ACCESS_COARSE_LOCATION,Manifest.permission.ACCESS_FINE_LOCATION)
        val request=obj("name" to "device.get_location","state" to "succeeded","result" to obj(
            "device_id" to host.privacy.deviceID,"status" to "pending","action" to "device.get_location","action_id" to "fix",
            "expires_at" to java.time.Instant.now().plusSeconds(60).toString(),"permission" to "location",
            "conversation_id" to "chat","source_message_id" to "now"))
        host.promptLiveTool(request,"other","now")
        host.promptLiveTool(request,"chat","old")
        assertNull(host.permissionID)
        host.promptLiveTool(request,"chat","now")
        assertEquals("location",host.permissionID)
        host.onRequestPermissionsResult(80,emptyArray(),intArrayOf())
        host.promptLiveTool(request,"chat","now")
        assertNull(host.permissionID)
    }
}
