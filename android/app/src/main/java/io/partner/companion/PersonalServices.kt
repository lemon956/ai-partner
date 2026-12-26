package io.partner.companion

import android.content.ClipData
import android.content.ClipboardManager
import android.content.Context
import org.json.JSONObject

private fun MainActivity.editService(base:String="") {
    serviceEditorBase=base
    navigate("service_editor")
}

// 将正在使用的服务和其余已保存的连接分开展示，支持后续添加或切换。
fun MainActivity.showConnection() {
    val records=store.services()
    if(records.isEmpty()){showConnectionForm();return}
    setToolbar("个人服务")
    val current=records.firstOrNull {it.connected}
    val other=records.filterNot {it.connected}
    if(current!=null){
        sectionTitle("当前使用")
        serviceRow(current)
    }
    if(other.isNotEmpty()){
        sectionTitle("已保存的服务")
        other.forEach {serviceRow(it)}
    }
    body.addView(primaryButton("添加服务"){editService()})
}

private fun MainActivity.serviceRow(item:SavedService) {
    val title=item.label.ifBlank {item.base}
    val subtitle=if(item.label.isEmpty()) "" else item.base
    listRow(body,title,subtitle,if(item.connected)"check" else "server") {
        sheet(item.label.ifEmpty {if(item.connected)"当前服务" else "已保存的服务"}) {dialog->
            addView(label(item.base,15).apply {setTextIsSelectable(true)})
            if(!item.connected)addView(primaryButton("切换到此服务"){dialog.dismiss();switchService(item.base)})
            listRow(this,"编辑服务",glyph="server"){dialog.dismiss();editService(item.base)}
            listRow(this,"复制管理后台地址",glyph="link"){
                (getSystemService(Context.CLIPBOARD_SERVICE) as ClipboardManager).setPrimaryClip(ClipData.newPlainText("管理后台",item.base+"/admin/"))
                toast("已复制管理后台地址");dialog.dismiss()
            }
            if(item.connected)listRow(this,"退出登录",glyph="close"){
                dialog.dismiss()
                confirm("退出当前服务？","撤销本机的登录，保留服务地址。"){
                    task({ api.json(it,"/auth/session","DELETE") }) {store.disconnect();finishServiceChange()}
                }
            } else listRow(this,"移除本机配置",glyph="close"){
                dialog.dismiss()
                confirm("移除这项服务？","只删除本机保存的地址和登录信息。服务器上的数据会保留。"){
                    store.forget(item.base);navigate("connection")
                }
            }
        }
    }
    divider(body)
}

// 切换前检查目标连接，成功后统一处理旧请求、页面缓存和新服务的初始状态。
private fun MainActivity.switchService(base:String) {
    val candidate=store.saved(base)
    if(candidate.token.isEmpty()){toast("请验证此服务");editService(base);return}
    pageVersion++
    body.removeAllViews()
    body.addView(caption("正在验证连接…"))
    task({runCatching {api.objectValue(candidate,"/settings")}}){result->
        result.onSuccess {
            store.selectVerified(candidate)
            finishServiceChange()
        }.onFailure {
            if(it is ApiException && it.status==401) {
                toast("登录已过期，请重新验证")
                editService(base)
            } else {
                navigate("connection")
                alert("未切换服务",friendly(it as? Exception ?: Exception(it)))
            }
        }
    }
}

// Run only after the new device session has been verified and persisted.
fun MainActivity.finishServiceChange() {
    nativeActions.discardContact();stopGeneration();stopCall();media.stopAll();calendar.stop();notices.stop();api.cancelAll()
    selected="";companionID="default";activeCompanionName="";companions.clear();restoreRecentChat=true
    draft="";chatScrollY=0;followChat=true
    images.clear();pendingFiles.clear();pendingVoice=null;companionDrafts.clear()
    messages.clear();toolEvents.clear();messageTexts.clear();expandedTranscripts.clear()
    settings=JSONObject();userAvatar="";capabilities=JSONObject();permissionRequests.clear();permissionActions.clear()
    permissionCallback=null;pendingPrivacyAction=null;permissionID=null;promptedTurn=""
    assistant="";imageMode=false;voiceInputMode=false;agendaTab="calendar";serviceEditorBase=""
    if(store.current().token.isEmpty()){
        BackgroundSync.cancel(this);navigate("connection");return
    }
    RecentChat.read(this)?.let {selected=it.optString("conversation_id");companionID=it.optString("companion_id","default");activeCompanionName=it.optString("name")}
    NativeDraftStore.restore(this,selected.isNotBlank())
    calendar.start();notices.start();BackgroundSync.schedule(this)
    toast("已连接个人服务");navigate("chat")
}
