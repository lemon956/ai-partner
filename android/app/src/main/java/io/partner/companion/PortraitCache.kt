package io.partner.companion

import android.content.SharedPreferences
import java.io.File
import java.io.InputStream
import java.security.MessageDigest
import java.util.concurrent.TimeUnit
import org.json.JSONObject

// 管理从个人服务同步的自定义模型文件，内置默认形象可在没有网络时独立加载。
/** One atomic, content-verified cache per connection and robot. No private imports are uploaded. */
internal class PortraitCache(dir:File, private val settings:SharedPreferences, base:String, val bot:String) {
    val key="call-sync-"+hex(MessageDigest.getInstance("SHA-256").digest((base+"\u0000"+bot).toByteArray()))
    val model=File(dir,"$key.glb")
    val name:String get()=settings.getString("$key-name",null)?:"小芽"
    val frame:String get()=settings.getString("$key-frame","custom")?:"custom"
    val mode:String get()=when {
        settings.getString(key,"")=="off"->"off"
        model.isFile && settings.contains("$key-id")->"custom"
        else->"builtin"
    }
    private fun hex(data:ByteArray)=data.joinToString(""){"%02x".format(it)}
    fun sync(api:ApiClient,connection:Connection):Boolean {
        require(bot.matches(Regex("[a-zA-Z0-9_-]{1,72}")))
        val path="/companions/$bot/portrait"
        fun get(url:String)=api.checked(api.request(connection,url).apply{timeout().timeout(if(url==path)25L else 120L,TimeUnit.SECONDS)}.execute())
        val info=get(path).use{JSONObject(it.body!!.string())}
        return update(info.getString("id"),info.getString("name"),info.getLong("size"),info.optString("frame","custom")){
            get("$path/"+info.getString("id")).body!!.byteStream()
        }
    }
    // 下载并核对缓存内容，更新时需避免将未完成文件暴露给渲染器。
    @Synchronized
    fun update(id:String,label:String,size:Long,framing:String="custom",download:()->InputStream):Boolean {
        if(id.isEmpty()){
            if(!settings.contains("$key-id")&&!model.isFile)return false
            if(model.exists())check(model.delete())
            settings.edit().remove("$key-frame").remove("$key-id").remove("$key-name").remove("$key-angle").remove("$key-zoom").apply()
            return true
        }
        require(id.matches(Regex("[a-f0-9]{64}")) && size in 1L..100L*1024*1024)
        val next=if(framing=="full" || framing=="bust")framing else "custom"
        if(settings.getString("$key-id","")==id && model.length()==size){
            if(next==frame)return false
            settings.edit().putString("$key-frame",next).remove("$key-angle").remove("$key-zoom").apply()
            return true
        }
        val tmp=File.createTempFile("avatar-", ".part",model.parentFile)
        try {
            val digest=MessageDigest.getInstance("SHA-256")
            download().use{input->
                tmp.outputStream().use{out->
                    val buffer=ByteArray(32768)
                    var bytes=0L
                    while(true){
                        val n=input.read(buffer)
                        if(n<0)break
                        bytes+=n
                        require(bytes<=size)
                        digest.update(buffer,0,n)
                        out.write(buffer,0,n)
                    }
                    require(bytes==size && hex(digest.digest())==id)
                }
            }
            check(tmp.renameTo(model))
            settings.edit().putString("$key-frame",next).putString("$key-id",id).putString("$key-name",label).remove("$key-angle").remove("$key-zoom").apply()
            return true
        }finally{tmp.delete()}
    }
}
