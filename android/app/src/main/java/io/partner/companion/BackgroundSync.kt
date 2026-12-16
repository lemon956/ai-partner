package io.partner.companion

import android.app.job.JobInfo
import android.app.job.JobParameters
import android.app.job.JobScheduler
import android.app.job.JobService
import android.content.ComponentName
import android.content.Context
import java.util.concurrent.Executors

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
