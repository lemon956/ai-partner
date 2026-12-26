package io.partner.companion

import android.content.Context
import android.content.Intent
import android.content.pm.PackageManager
import android.graphics.Bitmap
import android.graphics.BitmapFactory
import android.location.Address
import android.location.Geocoder
import android.net.Uri
import android.os.Handler
import android.os.Looper
import android.util.LruCache
import okhttp3.*
import okhttp3.HttpUrl.Companion.toHttpUrlOrNull
import org.json.JSONObject
import java.io.File
import java.io.IOException
import java.time.Instant
import java.time.ZoneId
import java.time.format.DateTimeFormatter
import java.util.Locale
import java.util.concurrent.TimeUnit
import kotlin.math.roundToInt

internal enum class MapSource(val title:String, val host:String, val maxZoom:Int, val credit:String,
                              val path:String="", val serverStyle:String="") {
    STREET("OpenStreetMap", "tile.openstreetmap.org", 19, "© OpenStreetMap contributors"),
    TOPO("OpenTopoMap", "a.tile.opentopomap.org", 17,
        "© OpenStreetMap contributors, SRTM\n© OpenTopoMap (CC BY-SA)"),
    TDT_STREET("天地图 · 街道","",18,"© 天地图",serverStyle="street"),
    TDT_IMAGE("天地图 · 影像","",18,"© 天地图",serverStyle="satellite"),
    HIKING("OpenHikingMap","tile.openmaps.fr",17,"© OpenHikingMap","/openhikingmap"),
    RELIEF("OpenTopoMap-R","tile.openmaps.fr",17,"© OpenTopoMap-R","/opentopomap"),
    EOX("EOxCloudless","tiles.maps.eox.at",15,"EOxCloudless","/wmts/1.0.0/s2cloudless-2025_3857/default/g"),
    XYZ("自建地图","",18,"")
}

// 汇总地图来源的可用性、最大缩放层级和署名信息，缩略图与详情共用。
internal data class MapOptions(
    val tianditu:Boolean=false,val tdtCredit:String="",val xyzBase:String="",
    val xyzCredit:String="", val xyzZoom:Int=18
){
    fun available(source:MapSource)=when {
        source.serverStyle.isNotEmpty()->tianditu
        source==MapSource.XYZ->xyzBase.isNotEmpty()
        else->true
    }
    fun maxZoom(source:MapSource)=if(source==MapSource.XYZ)xyzZoom else source.maxZoom
    fun credit(source:MapSource)=when {
        source.serverStyle.isNotEmpty()->listOf(source.credit,tdtCredit).filter(String::isNotBlank).joinToString(" · ")
        source==MapSource.XYZ->xyzCredit
        else->source.credit
    }
    companion object {
        // Accept a prefix only. Third-party endpoints never receive a device credential.
        private fun prefix(value:String):String {
            if(value.length>1024 || value.any { it in "\\{}?# " || it.isISOControl() })return ""
            val url=value.toHttpUrlOrNull()?:return ""
            if(url.username.isNotBlank() || url.password.isNotBlank() ||
                url.pathSegments.any { part->part.any {it in "\\{}" || it.isISOControl()} })return ""
            if(!url.isHttps){
                val ip=url.host.split('.').map {it.toIntOrNull()?:return ""}
                if(ip.size!=4 || ip.any {it !in 0..255} || !(ip[0]==10 ||
                    ip[0]==172&&ip[1] in 16..31 || ip[0]==192&&ip[1]==168))return ""
            }
            return url.toString().trimEnd('/')
        }
        fun from(maps:JSONObject?):MapOptions {
            maps?:return MapOptions()
            val credit=maps.optString("xyz_attribution").trim().take(100)
            return MapOptions(maps.optBoolean("tianditu"),maps.optString("tianditu_attribution").trim().take(100),
                if(credit.isBlank())"" else prefix(maps.optString("xyz_base_url").trim()),
                credit,maps.optInt("xyz_max_zoom",18).coerceIn(2,19))
        }
    }
}

internal data class MapPoint(val lat:Double, val lon:Double) {
    val coords get() = String.format(Locale.US, "%.6f,%.6f",lat,lon)
    companion object {
        fun valid(lat:Double,lon:Double) = if (lat in -90.0..90.0 && lon in -180.0..180.0) MapPoint(lat,lon) else null
        fun parse(query:String):MapPoint? {
            val pair=query.split(',', '，').map { it.trim().toDoubleOrNull() }
            if(pair.size!=2)return null
            return valid(pair[0]?:return null,pair[1]?:return null)
        }
    }
}

internal data class MapPlace(val title:String, val point:MapPoint?, val detail:String="", val accuracy:Double?=null) {
    companion object {
        fun fromAction(a:JSONObject):MapPlace? {
            if(a.optString("action")=="device.open_map"){
                val query=a.optJSONObject("parameters")?.optString("query")?.trim()?.takeIf { it.length in 1..500 } ?: return null
                return MapPlace(query, MapPoint.parse(query))
            }
            if(a.optString("action")!="device.get_location" || a.optString("status")!="located")return null
            val fix=a.optJSONObject("location")?:return null
            val point=MapPoint.valid(fix.optDouble("latitude"),fix.optDouble("longitude"))?:return null
            val meters=fix.optDouble("accuracy_meters").takeIf { it in 0.0..100000.0 }
            val time=runCatching {
                Instant.parse(fix.getString("measured_at")).atZone(ZoneId.systemDefault())
                    .format(DateTimeFormatter.ofPattern("MM月dd日 HH:mm"))
            }.getOrNull()
            val detail=listOfNotNull(time,meters?.let {"精度约 ${it.roundToInt().coerceAtLeast(1)} 米"}).joinToString("  ")
            return MapPlace("我的位置",point,detail,meters)
        }
    }
}

// Names go only to the device's geocoder after an explicit map action. A phone fix
// already has coordinates and never needs to be submitted for reverse geocoding.
// 通过本机地理编码服务获取位置说明，地名解析失败时坐标仍可用于地图定位。
internal class PlaceLookup(private val context:Context, private val main:Handler) {
    private val resolved=LruCache<String,MapPlace>(48)
    private val pending=mutableMapOf<String,MutableList<(MapPlace?)->Unit>>()
    fun resolve(place:MapPlace, result:(MapPlace?)->Unit) {
        if(place.point!=null){result(place);return}
        val name=place.title
        resolved.get(name)?.let {result(it);return}
        pending[name]?.let {it.add(result);return}
        val callbacks=mutableListOf(result)
        pending[name]=callbacks
        fun finish(answer:MapPlace?) {
            if(pending[name]!==callbacks)return
            pending.remove(name)
            if(answer!=null)resolved.put(name,answer)
            callbacks.forEach { it(answer) }
            callbacks.clear()
        }
        val timeout=Runnable {finish(null)}
        main.postDelayed(timeout,8500)
        try {
            if(!Geocoder.isPresent()){main.removeCallbacks(timeout);finish(null);return}
            Geocoder(context.applicationContext).getFromLocationName(name,1,object:Geocoder.GeocodeListener {
                override fun onGeocode(addresses:MutableList<Address>) {
                    val answer=addresses.firstOrNull()?.let { address ->
                        if(!address.hasLatitude() || !address.hasLongitude())return@let null
                        val point=MapPoint.valid(address.latitude,address.longitude)?:return@let null
                        place.copy(point=point,detail=address.getAddressLine(0)?.take(160).orEmpty().ifBlank {"地点搜索结果"})
                    }
                    main.post { main.removeCallbacks(timeout);finish(answer) }
                }
                override fun onError(errorMessage:String?){main.post {main.removeCallbacks(timeout);finish(null)}}
            })
        }catch(_:Exception){main.removeCallbacks(timeout);finish(null)}
    }
    fun clear(){pending.values.forEach {it.clear()};pending.clear();resolved.evictAll()}
}

internal data class MapTile(val source:MapSource,val z:Int,val x:Int,val y:Int) {
    val suffix get()="/$z/$x/$y.png"
    // EOX uses WMTS row/column order instead of the usual XYZ path.
    val url get()="https://${source.host}${source.path}"+if(source==MapSource.EOX)"/$z/$y/$x.jpg" else suffix
    fun request(options:MapOptions,connection:Connection?):Request? {
        if(!options.available(source) || z !in 2..options.maxZoom(source) ||
            x !in 0 until (1 shl z) || y !in 0 until (1 shl z))return null
        val request=Request.Builder().header("User-Agent","Qiban-Companion/${BuildConfig.VERSION_NAME} (Android; ${BuildConfig.APPLICATION_ID})")
        when {
            source.serverStyle.isNotEmpty()->{
                if(connection==null || connection.base.isEmpty() || connection.token.isEmpty())return null
                request.url(connection.base.trimEnd('/')+"/api/maps/tianditu/${source.serverStyle}/$z/$x/$y")
                    .header("Authorization","Bearer "+connection.token)
                    .cacheControl(CacheControl.Builder().noStore().noCache().build())
            }
            source==MapSource.XYZ->request.url(options.xyzBase+suffix)
            else->request.url(url)
        }
        return request.build()
    }
}

internal interface TileStore {
    fun peek(key:MapTile):Bitmap?
    fun fetch(key:MapTile, done:(Boolean)->Unit)
}

// Share only the HTTP cache. In-memory pixels and pending requests belong to
// a specific backend session and provider configuration.
// 在缓存和网络之间复用瓦片请求，异步返回后通知对应的绘制区域重新显示。
internal class MapTileStore(private val http:OkHttpClient,private val options:MapOptions=MapOptions(),
                            private val connection:Connection?=null):TileStore {
    private val memory=LruCache<MapTile,Bitmap>(80)
    private val main=Handler(Looper.getMainLooper())
    private val loading=mutableMapOf<MapTile,MutableList<(Boolean)->Unit>>()
    override fun peek(key:MapTile)=memory.get(key)
    override fun fetch(key:MapTile,done:(Boolean)->Unit){
        loading[key]?.let {it.add(done);return}
        loading[key]=mutableListOf(done)
        fun complete(bitmap:Bitmap?){main.post {
            if(bitmap!=null)memory.put(key,bitmap)
            loading.remove(key)?.forEach {it(bitmap!=null)}
        }}
        val request=runCatching {key.request(options,connection)}.getOrNull()?:return complete(null)
        http.newCall(request).enqueue(object:Callback {
            override fun onFailure(call:Call,e:IOException)=complete(null)
            override fun onResponse(call:Call,response:Response){
                complete(runCatching {response.use {
                    val body=it.body?:return@use null
                    if(!it.isSuccessful || body.contentType()?.type!="image")return@use null
                    val bytes=body.byteStream().readNBytes(1_048_577)
                    if(bytes.size>1_048_576)return@use null
                    val bounds=BitmapFactory.Options().apply {inJustDecodeBounds=true}
                    BitmapFactory.decodeByteArray(bytes,0,bytes.size,bounds)
                    if(bounds.outWidth!=256 || bounds.outHeight!=256)return@use null
                    BitmapFactory.decodeByteArray(bytes,0,bytes.size)
                }}.getOrNull())
            }
        })
    }
    companion object {
        private var shared:OkHttpClient?=null
        @Synchronized fun client(context:Context):OkHttpClient = shared?:OkHttpClient.Builder()
            .cache(Cache(File(context.applicationContext.cacheDir,"street-tiles"),48L*1024*1024))
            .dispatcher(Dispatcher().apply {maxRequests=4;maxRequestsPerHost=3})
            .followRedirects(false).followSslRedirects(false).callTimeout(12,TimeUnit.SECONDS).build().also {shared=it}
    }
}

// 针对已安装的地图应用构造可打开的地点链接，并保留系统通用的地理位置入口。
internal object MapApps {
    const val AMAP="com.autonavi.minimap"
    const val BAIDU="com.baidu.BaiduMap"

    fun geo(place:MapPlace):Intent {
        val query=place.point?.let {"${it.coords}(${place.title})"}?:place.title
        return Intent(Intent.ACTION_VIEW,Uri.parse("geo:0,0?q="+Uri.encode(query)))
    }
    fun markers(place:MapPlace):List<Intent> {
        val point=place.point?:return emptyList()
        val amap=Uri.parse("androidamap://viewMap").buildUpon().appendQueryParameter("sourceApplication","栖伴")
            .appendQueryParameter("poiname",place.title).appendQueryParameter("lat",point.lat.toString())
            .appendQueryParameter("lon",point.lon.toString()).appendQueryParameter("dev","1").build()
        val baidu=Uri.parse("baidumap://map/marker").buildUpon().appendQueryParameter("location",point.coords)
            .appendQueryParameter("title",place.title).appendQueryParameter("coord_type","wgs84")
            .appendQueryParameter("src","andr.partner.companion").build()
        return listOf(Intent(Intent.ACTION_VIEW,amap).setPackage(AMAP),Intent(Intent.ACTION_VIEW,baidu).setPackage(BAIDU))
    }
    fun choices(pm:PackageManager,place:MapPlace):List<Pair<String,Intent>> {
        val options=linkedMapOf<String,Pair<String,Intent>>()
        for(intent in markers(place)+geo(place)){
            val matches=pm.queryIntentActivities(intent,PackageManager.ResolveInfoFlags.of(PackageManager.MATCH_DEFAULT_ONLY.toLong()))
            for(match in matches){
                val info=match.activityInfo?:continue
                if(!info.exported || !info.enabled)continue
                options.putIfAbsent(info.packageName,match.loadLabel(pm).toString() to Intent(intent).setPackage(info.packageName))
            }
        }
        return options.values.sortedBy {it.first}
    }
}
