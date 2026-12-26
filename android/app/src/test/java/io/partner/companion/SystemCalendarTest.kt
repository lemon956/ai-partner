package io.partner.companion

import android.content.ContentProvider
import android.content.ContentProviderOperation
import android.content.ContentProviderResult
import android.content.ContentValues
import android.content.pm.ProviderInfo
import android.database.Cursor
import android.database.MatrixCursor
import android.net.Uri
import android.provider.CalendarContract as CC
import io.partner.companion.calendar.PartnerCalendarNative
import org.json.JSONObject
import org.junit.Assert.*
import org.junit.Before
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.RuntimeEnvironment
import org.robolectric.annotation.Config
import org.robolectric.shadows.ShadowContentResolver

class TestCalendarProvider:ContentProvider(){
    val calendars=mutableListOf<MutableMap<String,Any?>>()
    val events=mutableListOf<MutableMap<String,Any?>>()
    val reminders=mutableListOf<MutableMap<String,Any?>>()
    var failReminder=false;var hideAlarms=false;var batches=0;var optionalColumns=true;var primaryColumn=true;var sqlColumnError=false;var nullEventQuery=false;var nullCalendarQuery=false
    private var next=10L
    override fun onCreate()=true
    override fun getType(uri:Uri)="vnd.android.cursor.dir/event"
    private fun rows(uri:Uri)=when(uri.pathSegments.first()){ "calendars"->calendars;"reminders"->reminders;else->events }
    private fun matches(row:Map<String,Any?>,uri:Uri,selection:String?,args:Array<out String>?):Boolean{
        val id=uri.lastPathSegment?.toLongOrNull()
        if(uri.pathSegments.size==2&&id!=null&&row["_id"].toString()!=id.toString())return false
        val names=Regex("([a-zA-Z_]+)\\s*=\\s*\\?").findAll(selection?:"").map {it.groupValues[1]}.toList()
        if(names.indices.any {row[names[it]].toString()!=args?.get(it)})return false
        if(selection?.contains("deleted=0")==true&&row["deleted"].toString()!="0")return false
        return true
    }
    override fun query(uri:Uri,projection:Array<out String>?,selection:String?,args:Array<out String>?,order:String?):Cursor? {
        if((nullEventQuery&&uri.pathSegments.first()=="events")||(nullCalendarQuery&&uri.pathSegments.first()=="calendars"))return null
        if(!primaryColumn&&projection?.contains(CC.Calendars.IS_PRIMARY)==true)throw IllegalArgumentException("vendor primary column absent")
        if(!optionalColumns&&uri.pathSegments.first()=="calendars"&&(projection?.size?:0)>3){if(sqlColumnError)throw android.database.sqlite.SQLiteException("vendor column absent") else throw IllegalArgumentException("vendor column absent")}
        val columns=projection?:arrayOf("_id")
        val out=MatrixCursor(columns)
        if(hideAlarms&&uri.pathSegments.first()=="reminders")return out
        for(row in rows(uri).filter {matches(it,uri,selection,args)})out.addRow(columns.map {row[it]}.toTypedArray())
        return out
    }
    override fun insert(uri:Uri,values:ContentValues?):Uri {
        if(failReminder&&uri.pathSegments.first()=="reminders")error("provider rejected alarm")
        val row=mutableMapOf<String,Any?>("_id" to next++,"deleted" to 0,"rrule" to null)
        values?.valueSet()?.forEach {row[it.key]=it.value};rows(uri).add(row)
        return android.content.ContentUris.withAppendedId(uri,row["_id"] as Long)
    }
    override fun update(uri:Uri,values:ContentValues?,selection:String?,args:Array<out String>?):Int{
        val chosen=rows(uri).filter {matches(it,uri,selection,args)};for(row in chosen)values?.valueSet()?.forEach {row[it.key]=it.value};return chosen.size
    }
    override fun delete(uri:Uri,selection:String?,args:Array<out String>?):Int {val rows=rows(uri);val chosen=rows.filter {matches(it,uri,selection,args)};rows.removeAll(chosen.toSet());return chosen.size}
    override fun applyBatch(operations:ArrayList<ContentProviderOperation>):Array<ContentProviderResult>{
        batches++;val beforeEvents=events.map {it.toMutableMap()};val beforeReminders=reminders.map {it.toMutableMap()}
        try{return super.applyBatch(operations)}catch(e:Exception){events.clear();events.addAll(beforeEvents);reminders.clear();reminders.addAll(beforeReminders);throw e}
    }
}
@RunWith(RobolectricTestRunner::class)
@Config(sdk=[34])
class SystemCalendarTest {
    private lateinit var provider:TestCalendarProvider
    private val context get()=RuntimeEnvironment.getApplication()
    @Before fun setup(){
        provider=TestCalendarProvider();provider.attachInfo(context,ProviderInfo().apply {authority=CC.AUTHORITY})
        ShadowContentResolver.registerProviderInternal(CC.AUTHORITY,provider)
        provider.calendars.add(mutableMapOf("_id" to 1L,"calendar_displayName" to "本地日历","calendar_access_level" to CC.Calendars.CAL_ACCESS_OWNER,"maxReminders" to 5,"allowedReminders" to "0,1","account_name" to "本地","account_type" to "LOCAL","deleted" to 0))
    }
    private fun request(action:String="upsert",minutes:Int=0)=obj("action" to action,"calendar_id" to "1","marker" to "partner:test-event","event" to obj("title" to "去睡觉","description" to "合成日程","starts_at" to "2030-12-12T15:00:00Z","ends_at" to "2030-12-12T15:01:00Z","timezone" to "Asia/Shanghai","remind_before_minutes" to minutes))
    // 部分厂商的日历提供方缺少可选字段，查询失败后仍应能发现可用的本机账户。
    @Test fun missingVendorPrimaryColumnRetainsLocalAccountAndAlarmMetadata(){
        provider.primaryColumn=false
        val calendars=PartnerCalendarNative.execute(context,obj("action" to "authorize")) as org.json.JSONArray
        val calendar=calendars.getJSONObject(0)
        assertEquals("LOCAL",calendar.getString("account_type"));assertEquals("本地",calendar.getString("account_name"))
        assertTrue(calendar.getBoolean("supports_reminders"));assertFalse(calendar.getBoolean("is_primary"))
    }
    @Test fun defaultAlarmIsAtomicVerifiedAndEditsDoNotDuplicate(){
        val result=PartnerCalendarNative.execute(context,request()) as JSONObject
        assertTrue(result.getBoolean("verified"));assertEquals(1,provider.batches);assertEquals(1,provider.events.size);assertEquals(1,provider.reminders.size)
        assertEquals(1,provider.events.single()[CC.Events.HAS_ALARM]);assertEquals(0,provider.reminders.single()[CC.Reminders.MINUTES])
        val id=result.getString("external_id")
        val changed=PartnerCalendarNative.execute(context,request(minutes=10)) as JSONObject
        assertEquals(id,changed.getString("external_id"));assertEquals(1,provider.events.size);assertEquals(1,provider.reminders.size);assertEquals(10,provider.reminders.single()[CC.Reminders.MINUTES])
        PartnerCalendarNative.execute(context,request("delete"));assertTrue(provider.events.isEmpty());assertTrue(provider.reminders.isEmpty())
        PartnerCalendarNative.execute(context,request("delete"));assertTrue(provider.events.isEmpty())
    }
    @Test fun reminderFailureRollsBackEventAndDoesNotClaimSuccess(){
        provider.failReminder=true
        assertTrue(runCatching {PartnerCalendarNative.execute(context,request())}.isFailure)
        assertTrue(provider.events.isEmpty());assertTrue(provider.reminders.isEmpty())
    }
    @Test fun accountWithOnlyDefaultMethodUsesDefaultInsteadOfHardcodedAlert(){
        provider.calendars.single()["allowedReminders"]="0"
        PartnerCalendarNative.execute(context,request())
        assertEquals(CC.Reminders.METHOD_DEFAULT,provider.reminders.single()[CC.Reminders.METHOD])
    }
    @Test fun readOnlyAndNonReminderAccountsAreRejectedBeforeWriting(){
        provider.calendars.single()["calendar_access_level"]=CC.Calendars.CAL_ACCESS_READ
        assertTrue(runCatching {PartnerCalendarNative.execute(context,request())}.isFailure);assertEquals(0,provider.batches)
        provider.calendars.single()["calendar_access_level"]=CC.Calendars.CAL_ACCESS_OWNER
        provider.calendars.single()["allowedReminders"]="2,3"
        assertTrue(runCatching {PartnerCalendarNative.execute(context,request())}.isFailure);assertEquals(0,provider.batches)
    }
    @Test fun missingVendorOptionalColumnsUseTheStandardFallback(){
        provider.optionalColumns=false
        val result=PartnerCalendarNative.execute(context,request()) as JSONObject
        assertTrue(result.getBoolean("verified"))
    }
    @Test fun missingOptionalVendorColumnCanBeReportedAsASQLiteError(){
        provider.optionalColumns=false;provider.sqlColumnError=true
        assertTrue((PartnerCalendarNative.execute(context,request()) as JSONObject).getBoolean("verified"))
    }
    @Test fun unavailableProviderNeverClaimsDeletionOrWriteSuccess(){
        provider.nullCalendarQuery=true
        assertTrue(runCatching {PartnerCalendarNative.execute(context,obj("action" to "authorize"))}.isFailure)
        provider.nullCalendarQuery=false;provider.nullEventQuery=true
        assertTrue(runCatching {PartnerCalendarNative.execute(context,request("delete"))}.isFailure)
        assertTrue(runCatching {PartnerCalendarNative.execute(context,request())}.isFailure)
        assertEquals(0,provider.batches)
    }
    @Test fun missingAlarmReadbackIsAFailureAndRetryKeepsTheSameEvent(){
        provider.hideAlarms=true
        assertTrue(runCatching {PartnerCalendarNative.execute(context,request())}.isFailure)
        assertEquals(1,provider.events.size)
        provider.hideAlarms=false
        val result=PartnerCalendarNative.execute(context,request()) as JSONObject
        assertTrue(result.getBoolean("verified"));assertEquals(1,provider.events.size);assertEquals(1,provider.reminders.size)
    }
}
