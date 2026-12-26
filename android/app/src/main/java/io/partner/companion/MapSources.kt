package io.partner.companion

import android.app.AlertDialog
import android.content.Intent
import android.content.res.ColorStateList
import android.net.Uri
import android.text.SpannableStringBuilder
import android.text.Spanned
import android.text.method.LinkMovementMethod
import android.text.style.ClickableSpan
import android.text.style.ForegroundColorSpan
import android.text.style.RelativeSizeSpan
import android.view.Gravity
import android.view.View
import android.view.ViewGroup
import android.widget.ArrayAdapter
import android.widget.CheckedTextView
import android.widget.TextView

private fun MapSource.description(options:MapOptions):String = when(this){
    MapSource.STREET -> "全球街道 · 免密钥"
    MapSource.TOPO -> "全球地形 · 免密钥"
    MapSource.TDT_STREET,MapSource.TDT_IMAGE -> if(options.tianditu)"国内 · 经栖伴后端" else "国内 · 待配置服务端密钥"
    MapSource.HIKING -> "徒步 · OpenMaps.fr · 免密钥"
    MapSource.RELIEF -> "地形晕渲 · OpenMaps.fr · 免密钥"
    MapSource.EOX -> "全球卫星影像 · 2025 年 · 免密钥"
    MapSource.XYZ -> if(options.xyzBase.isBlank())"局域网或自有服务 · 待配置"
        else "手机直连 · "+Uri.parse(options.xyzBase).authority
}

// 选择地图来源时同时说明可用条件及来源信息，选择结果只作用于客户端展示。
internal fun MainActivity.pickMapSource(selected:MapSource,options:MapOptions,onPick:(MapSource)->Unit){
    val sources=MapSource.entries
    val indicator=obtainStyledAttributes(intArrayOf(android.R.attr.listChoiceIndicatorSingle))
    val drawableID=try {indicator.getResourceId(0,0)} finally {indicator.recycle()}
    val rows=object:ArrayAdapter<MapSource>(this,0,sources){
        override fun getView(position:Int,convertView:View?,parent:ViewGroup):View {
            val source=sources[position]
            val view=convertView as? CheckedTextView ?: CheckedTextView(context).apply {
                textSize=16f;gravity=Gravity.CENTER_VERTICAL;minimumHeight=dp(62)
                setPaddingRelative(dp(22),dp(9),dp(18),dp(9))
                if(drawableID!=0)setCheckMarkDrawable(drawableID)
                checkMarkTintList=ColorStateList.valueOf(Palette.accentText)
                setLineSpacing(dp(2).toFloat(),1f)
            }
            val text=SpannableStringBuilder(source.title).append('\n')
            val start=text.length
            text.append(source.description(options))
            text.setSpan(RelativeSizeSpan(0.81f),start,text.length,Spanned.SPAN_EXCLUSIVE_EXCLUSIVE)
            text.setSpan(ForegroundColorSpan(Palette.muted),start,text.length,Spanned.SPAN_EXCLUSIVE_EXCLUSIVE)
            view.setTextColor(if(options.available(source))Palette.ink else Palette.muted)
            view.text=text
            return view
        }
    }
    AlertDialog.Builder(this).setTitle("地图来源")
        .setSingleChoiceItems(rows,sources.indexOf(selected)){dialog,index->
            val source=sources[index]
            if(!options.available(source)){
                (dialog as AlertDialog).listView.setItemChecked(sources.indexOf(selected),true)
                val field=if(source==MapSource.XYZ)"填写自建地图地址与版权署名" else "启用天地图并填写服务端密钥"
                alert("尚未配置${source.title}","请在管理后台「工具与通知 → 地图服务」$field。保存后重新进入聊天，或先选免密钥图源。")
            }else{
                dialog.dismiss()
                onPick(source)
            }
        }
        .setNeutralButton("地图版权"){_,_->
            alert("地图版权",listOf(
                "© OpenStreetMap contributors (ODbL)\nhttps://www.openstreetmap.org/copyright",
                "地形数据 SRTM · © OpenTopoMap (CC BY-SA)\nhttps://services.opentopomap.org/about",
                "© OpenHikingMap / OpenTopoMap-R\nOpenMaps.fr 供免费、非商业项目限量使用\nhttps://openmaps.fr/tile-usage-policy.html",
                "EOxCloudless · 2025 年合成影像，限非商业使用 (CC BY-NC-SA 4.0)\nhttps://cloudless.eox.at/license-non-commercial",
                options.credit(MapSource.TDT_STREET)+"\nhttps://www.tianditu.gov.cn/",
                options.xyzCredit
            ).filter {it.isNotBlank()}.joinToString("\n\n"))
        }.setNegativeButton("取消",null).show()
}

// Keep required links visible on the map, including in chat.
internal fun TextView.mapCredits(host:MainActivity,source:MapSource,options:MapOptions) {
    val style=when(source) {
        MapSource.HIKING->"https://wiki.openstreetmap.org/wiki/OpenHikingMap"
        MapSource.RELIEF->"https://github.com/sletuffe/OpenTopoMap"
        else->null
    }
    if(style==null && source!=MapSource.EOX){
        movementMethod=null;isClickable=false;isLongClickable=false;isFocusable=false
        text=options.credit(source)
        return
    }
    val credits=SpannableStringBuilder()
    fun link(label:String,url:String){
        val start=credits.length
        credits.append(label)
        credits.setSpan(object:ClickableSpan(){
            override fun onClick(widget:View) {
                runCatching {host.startActivity(Intent(Intent.ACTION_VIEW,Uri.parse(url)))}
                    .onFailure {host.toast("没有可用的浏览器")}
            }
        },start,credits.length,Spanned.SPAN_EXCLUSIVE_EXCLUSIVE)
    }
    if(style!=null){
        link(source.credit,style)
        credits.append("   ")
        link("支持图源","https://openmaps.fr/donate")
        credits.append("   ")
        link("© OpenStreetMap","https://www.openstreetmap.org/copyright")
    }else{
        credits.append("EOxCloudless ")
        link("https://cloudless.eox.at","https://cloudless.eox.at")
        credits.append(" by ")
        link("EOX IT Services GmbH","https://eox.at")
        credits.append(" (Contains modified Copernicus Sentinel data 2025) · ")
        link("CC BY-NC-SA 4.0","https://creativecommons.org/licenses/by-nc-sa/4.0/")
    }
    setLinkTextColor(Palette.accentText)
    text=credits
    movementMethod=LinkMovementMethod.getInstance()
}
