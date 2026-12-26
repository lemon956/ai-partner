package io.partner.companion

import org.junit.Assert.*
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config

@RunWith(RobolectricTestRunner::class)
@Config(sdk=[34])
class DefaultCalendarSelectionTest {
    private fun calendar(id:String,local:Boolean=false,primary:Boolean=false,writable:Boolean=true,reminders:Boolean=true)=obj("id" to id,"name" to "合成日历$id","account_type" to if(local)"LOCAL"else "work.example","is_primary" to primary,"writable" to writable,"supports_reminders" to reminders)
    // 多个账户都声明默认日历时，优先尊重本机系统日历，避免直接选中列表中的首个云账户。
    @Test fun systemLocalCalendarWinsOverAnotherAccountsPrimaryCalendar(){
        val local=calendar("9",local=true);val work=calendar("1",primary=true)
        assertEquals("9",defaultSystemCalendar(listOf(work,local))?.getString("id"))
        assertEquals("9",defaultSystemCalendar(listOf(local,work))?.getString("id"))
    }
    @Test fun vendorPrimaryAndStableOrderWorkWhenLocalOrOptionalMetadataAreUnavailable(){
        assertEquals("3",defaultSystemCalendar(listOf(calendar("1"),calendar("3",primary=true)))?.getString("id"))
        val items=listOf(calendar("10"),calendar("2"));items.forEach {it.remove("account_type");it.remove("is_primary")}
        assertEquals("2",defaultSystemCalendar(items)?.getString("id"));assertEquals("2",defaultSystemCalendar(items.reversed())?.getString("id"))
    }
    @Test fun readOnlyAndNoAlarmCalendarsAreNeverChosenAndMissingCalendarDoesNotCreateAFakeOne(){
        assertNull(defaultSystemCalendar(emptyList()))
        assertNull(defaultSystemCalendar(listOf(calendar("1",local=true,primary=true,writable=false),calendar("2",local=true,reminders=false))))
        assertEquals("3",defaultSystemCalendar(listOf(calendar("1",local=true,writable=false),calendar("3")))?.getString("id"))
    }
}
