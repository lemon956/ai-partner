package io.partner.companion

import android.app.job.JobInfo
import android.app.job.JobParameters
import android.app.job.JobScheduler
import android.app.job.JobService
import android.content.ComponentName
import android.content.Context
import java.util.concurrent.Executors

// 使用系统作业调度器安排后台同步，系统可能根据联网和电量状态推迟执行。
object BackgroundSync {
    fun cancel(context:Context) { context.getSystemService(JobScheduler::class.java).cancel(42001);LegacyReminderCleanup.run(context,SessionStore(context).preferences) }
    fun schedule(context:Context) {
        context.getSystemService(JobScheduler::class.java).schedule(JobInfo.Builder(42001,ComponentName(context,CompanionSyncJob::class.java)).setRequiredNetworkType(JobInfo.NETWORK_TYPE_ANY).setPeriodic(15*60*1000L).setPersisted(true).build())
    }
}
class CompanionSyncJob:JobService() {
    private val worker=Executors.newSingleThreadExecutor()
    private var api:ApiClient?=null
    @Volatile private var stopped=false
    // 在工作线程中运行同步，作业被系统停止时取消仍在进行的请求。
    override fun onStartJob(params:JobParameters):Boolean {
        stopped=false
        worker.execute {
            val service=ApiClient();api=service;val store=SessionStore(this)
            val calendar=CalendarSync(this,store,service);val notices=NoticePoller(this,store,service)
            try { if(!stopped)runCatching { calendar.poll() };if(!stopped)runCatching { notices.poll() } }
            finally { calendar.close();notices.close();if(!stopped)jobFinished(params,false) }
        };return true
    }
    override fun onStopJob(params:JobParameters):Boolean { stopped=true;api?.cancelAll();return true }
    override fun onDestroy() { stopped=true;api?.cancelAll();worker.shutdown();super.onDestroy() }
}
