package io.partner.companion

import org.json.JSONArray
import org.json.JSONObject

fun MainActivity.companionDisplayName()=companions.firstOrNull {it.optString("id")==companionID}?.optString("name")?.takeIf {it.isNotBlank()}?:activeCompanionName.ifBlank {settings.optJSONArray("robots")?.objects()?.firstOrNull {it.optString("id")==companionID}?.optString("name")?.takeIf {it.isNotBlank()}?:"聊天"}

// 在切换机器人时同步更新当前聊天和本机最近使用记录，后续发送应引用新选择的机器人。
fun MainActivity.switchCompanion(item:JSONObject) {
    val id=item.optString("id","default");if(sending){toast("请先停止当前回复");return}
    if(id==companionID&&selected.isNotBlank()){historyDialog?.dismiss();navigate("chat");return}
    companionDrafts[companionID]=obj("draft" to (composer?.text?.toString()?:draft),"images" to JSONArray(images),"files" to JSONArray(pendingFiles),"voice" to pendingVoice,"conversation" to selected)
    stopGeneration();stopCall();media.stopAll();historyDialog?.dismiss();permissionRequests.clear();permissionActions.clear()
    companionID=id;activeCompanionName=item.optString("name");val saved=companionDrafts[id]
    selected=item.optString("conversation_id")
    draft=saved?.optString("draft").orEmpty();images.clear();pendingFiles.clear();pendingVoice=saved?.optJSONObject("voice")
    saved?.optJSONArray("images")?.objects()?.let {images.addAll(it)};saved?.optJSONArray("files")?.objects()?.let {pendingFiles.addAll(it)}
    messages.clear();toolEvents.clear();composer=null;imageMode=false;voiceInputMode=false;restoreRecentChat=false;RecentChat.remember(this);navigate("chat")
}
fun MainActivity.companionIsEnabled()=companions.firstOrNull {it.optString("id")==companionID}?.optBoolean("archived")!=true
