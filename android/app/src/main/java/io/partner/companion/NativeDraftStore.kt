package io.partner.companion

import android.util.AtomicFile
import org.json.JSONArray
import org.json.JSONObject
import java.io.File
import java.security.MessageDigest

/** Device-private media drafts; never place base64 media in Android saved-instance Bundles. */
object NativeDraftStore {
    private fun digest(value:String)=MessageDigest.getInstance("SHA-256").digest(value.toByteArray()).joinToString(""){"%02x".format(it)}
    // 以连接和会话信息划分草稿存储范围，避免切换账号、机器人后出现上一段未发送内容。
    private fun scope(host:MainActivity)=digest(host.store.current().base+"\u0000"+host.store.current().token)
    private fun directory(host:MainActivity)=File(host.filesDir,"chat-drafts").apply {mkdirs()}
    private fun key(host:MainActivity)=digest(scope(host)+":"+host.selected.ifBlank {"new:"+host.companionID})
    // 保留重建输入框所需的文字与媒体信息，发送完成后由调用方清除对应草稿。
    fun save(host:MainActivity){
        if(host.page!="chat")return
        val text=host.composer?.text?.toString()?:host.draft
        if(text.isBlank()&&host.images.isEmpty()&&host.pendingFiles.isEmpty()){clear(host);return}
        runCatching {
            val data=obj("scope" to scope(host),"conversation" to host.selected,"companion" to host.companionID,"name" to host.activeCompanionName,"text" to text,"images" to JSONArray(host.images),"files" to JSONArray(host.pendingFiles)).toString().toByteArray()
            require(data.size<=16*1024*1024)
            val id=key(host);val atomic=AtomicFile(File(directory(host),id+".json"));val stream=atomic.startWrite()
            try {stream.write(data);atomic.finishWrite(stream)}catch(e:Exception){atomic.failWrite(stream);throw e}
            host.store.preferences.edit().putString("draft.last."+scope(host),id).apply()
        }
    }
    fun restore(host:MainActivity,explicit:Boolean){
        runCatching {
            val id=if(explicit)key(host)else host.store.preferences.getString("draft.last."+scope(host),null)?:host.store.preferences.getString("draft.last",null)?:return
            require(id.matches(Regex("[a-f0-9]{64}")));val file=File(directory(host),id+".json")
            if(!file.isFile||file.length()>16*1024*1024||System.currentTimeMillis()-file.lastModified()>86400_000)return
            val value=JSONObject(file.readText());if(value.optString("scope")!=scope(host))return
            if(explicit&&value.optString("conversation")!=host.selected)return
            host.selected=value.optString("conversation");host.companionID=value.optString("companion","default");host.activeCompanionName=value.optString("name");host.draft=value.optString("text")
            host.images.clear();host.images.addAll(value.optJSONArray("images")?.objects().orEmpty().take(4));host.pendingFiles.clear();host.pendingFiles.addAll(value.optJSONArray("files")?.objects().orEmpty().take(4))
        }
    }
    fun clear(host:MainActivity){val id=key(host);AtomicFile(File(directory(host),id+".json")).delete();for(k in listOf("draft.last."+scope(host),"draft.last"))if(host.store.preferences.getString(k,null)==id)host.store.preferences.edit().remove(k).apply()}
}
