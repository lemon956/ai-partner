import { Obj, str, num, cleanBase } from './Wire'

export class Point {
  lat: number
  lon: number
  constructor(lat: number, lon: number) {
    if (!Number.isFinite(lat) || !Number.isFinite(lon) || Math.abs(lat)>90 || Math.abs(lon)>180) throw new Error('地图坐标无效')
    this.lat=lat
    this.lon=lon
  }
  label(): string { return this.lat.toFixed(6)+','+this.lon.toFixed(6) }
  // 将经纬度投影到地图平面，瓦片定位、拖动和地点标记需采用相同的坐标约定。
  x(): number { return (this.lon+180)/360 }
  y(): number {
    const rad=Math.max(-85.05112878,Math.min(85.05112878,this.lat))*Math.PI/180
    return (1-Math.asinh(Math.tan(rad))/Math.PI)/2
  }
}
export const sources=['OpenStreetMap','OpenTopoMap','天地图 · 街道','天地图 · 影像','OpenHikingMap','OpenTopoMap-R','EOxCloudless','自建地图']
export const credits=['© OpenStreetMap contributors','© OpenStreetMap, SRTM · OpenTopoMap CC BY-SA','© 天地图','© 天地图',
  '© OpenStreetMap · OpenHikingMap · OpenMaps.fr','© OpenStreetMap · OpenTopoMap-R · OpenMaps.fr','EOX 2025 · CC BY-NC-SA 4.0','']
const urls=['https://tile.openstreetmap.org','https://a.tile.opentopomap.org','/maps/tianditu/street','/maps/tianditu/satellite',
  'https://tile.openmaps.fr/openhikingmap','https://tile.openmaps.fr/opentopomap','https://tiles.maps.eox.at/wmts/1.0.0/s2cloudless-2025_3857/default/g','']
export function mapCredit(index: number, maps: Obj): string {
  if (index===7) return str(maps,'xyz_attribution')
  if (index===2 || index===3) return str(maps,'tianditu_attribution') || credits[index]
  return credits[index]
}
export function mapBase(index: number,maps: Obj): string {
  if (index===7) {
    try {
      const target=str(maps,'xyz_base_url')
      if (!mapCredit(index,maps) || !/^https:\/\/|^http:\/\/(10\.|192\.168\.|172\.(1[6-9]|2\d|3[01])\.)\d+(\.\d+){1,2}[:/]/.test(target+'/')) return ''
      cleanBase(target)
      return target.replace(/\/+$/,'')
    } catch (_) { return '' }
  }
  if ((index===2 || index===3) && !maps.tianditu) return ''
  return urls[index] || ''
}
export function maxZoom(index: number,maps: Obj): number {
  return index===7?Math.min(19,Math.max(2,num(maps,'xyz_max_zoom',18))):[19,17,18,18,17,17,15][index]
}
export class Tile {
  path: string
  left: number
  top: number
  constructor(url: string,left: number,top: number) { this.path=url; this.left=left; this.top=top }
}
// 按当前中心和视口选择需要加载的瓦片，缩放层级决定每张图对应的地理范围。
export function tiles(source:number, maps:Obj,z:number,x:number,y:number,w:number,h:number): Tile[] {
  const root=mapBase(source,maps)
  if (!root) return []
  const n=Math.pow(2,z), l=x*n-w/512, t=y*n-h/512
  const result:Tile[]=[]
  for (let i=Math.floor(l);i<l+w/256;i++) {
    for (let j=Math.max(0,Math.floor(t));j<Math.min(n,t+h/256);j++) {
      const col=((i%n)+n)%n
      const suffix=source===6?j+'/'+col+'.jpg':col+'/'+j+(root.startsWith('/')?'':'.png')
      result.push(new Tile(root+'/'+z+'/'+suffix,Math.round((i-l)*256),Math.round((j-t)*256)))
    }
  }
  return result
}
