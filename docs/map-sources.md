# Android 地图服务设置

0.8.2 的聊天位置卡片和全屏地图共用同一个本机选项。在 **我的 → 应用设置 → 地图来源** 或全屏地图右上角的图层按钮切换。切换保留标记坐标和当前视野，超出新图源最大级别时自动缩小。返回聊天后，历史卡片也会使用新图源。

| 手机选项 | 适合查看 | 访问方式与要求 |
| --- | --- | --- |
| [OpenStreetMap](https://operations.osmfoundation.org/policies/tiles/) | 全球街道，默认选项 | 手机直连，免密钥，按公共瓦片政策使用 |
| [OpenTopoMap](https://services.opentopomap.org/about) | 等高线、地形 | 手机直连，免密钥 |
| 天地图 · 街道 | 国内道路与中文地名 | 栖伴后端访问，需服务端密钥 |
| 天地图 · 影像 | 国内影像与中文地名 | 与街道共用密钥 |
| [OpenHikingMap](https://openmaps.fr/about-openmaps.fr.html) | 徒步路线 | 手机直连 OpenMaps.fr，免密钥 |
| [OpenTopoMap-R](https://openmaps.fr/about-openmaps.fr.html) | 地形晕渲 | 手机直连 OpenMaps.fr，免密钥 |
| [EOxCloudless](https://cloudless.eox.at/license-non-commercial) | 2025 年全球卫星合成影像，无街道注记 | 手机直连，免密钥，限非商业使用 |
| 自建地图 | 局域网或自有服务器提供的区域 | 手机直连管理员填写的 XYZ 地址 |

公共服务受网络、授权和用量限制。两种 [OpenMaps.fr 图层](https://openmaps.fr/tile-usage-policy.html)适合免费、非商业、低流量项目，服务方规定每月最多 50 万张瓦片。EOxCloudless 使用 [CC BY-NC-SA 4.0](https://creativecommons.org/licenses/by-nc-sa/4.0/)，影像有拍摄时间和分辨率限制。发布或转用前应查阅图源各自的署名与许可条件。

## 国内部署

覆盖安装同签名的 APK。需要天地图或自建地图时，在项目根目录更新 Go 服务与管理后台，保留原有配置卷和数据库。

**Bash / Zsh · Fish**

```sh
sudo docker compose up -d --build partner
```

后台入口为服务地址下的 `/admin/`。打开 **工具与通知 → 地图服务**。地图页单独保存，查看地图不要求打开“允许助手在聊天中使用工具”。保存后手机重新进入陪伴页，再选择图源。旧版后端仍可使用五个免密钥图层。

### 天地图

1. 在[国家地理信息公共服务平台开发资源](https://lbs.tianditu.gov.cn/)申请适用于服务端的密钥，确认 Web 墨卡托地图服务权限、限额和署名要求。
2. 开启天地图，填写服务端密钥 `tk`，按服务要求填写补充署名或审图号，点击“保存地图服务”。也可在 Compose 的 `.env` 设置 `PARTNER_TOOL_TIANDITU_KEY`，重建 partner 容器。环境变量优先于后台填写的密钥。
3. 在手机上选择“天地图 · 街道”或“天地图 · 影像”。每张合成图通常要访问一次底图和一次中文注记，注意核对账户额度。开关启用且密钥非空后可选择，实际访问仍需服务方验证。

手机通过已有登录连接请求 `/api/maps/tianditu/{style}/{z}/{x}/{y}`。后端限定目标为 `t0.tianditu.gov.cn` 的 HTTPS WMTS 服务，将 `vec_w + cva_w` 或 `img_w + cia_w` 组合为 PNG。服务端密钥不会下发给手机。生产网关应避免记录图块路径和上游请求参数，图块编号能暴露浏览区域。公网连接栖伴时使用 HTTPS。

### 自建地图

使用有权提供的数据和样式。自建服务需支持 Web Mercator、左上角原点、每张 256 × 256 像素的 PNG。可使用 [TileServer GL 的渲染接口](https://tileserver.readthedocs.io/en/latest/endpoints.html)。例如手机可以打开 `http://192.168.1.20:8080/styles/basic/256/2/3/1.png` 时，填写地址前缀 `http://192.168.1.20:8080/styles/basic/256`。实际地址、样式 ID、署名和最高级别取决于自己的服务。

- 地址不要带坐标模板、查询参数、凭据或私密路径。该前缀和署名会发给手机。支持 HTTPS 或局域网私有 IPv4 的 HTTP 地址，手机必须能直达该地址。
- 填写地图版权署名，设置最大缩放级别（2–19，默认 18）。修改图源地址后，手机需要重新选择以确认新地址。清空地址并保存即关闭。
- 自建服务需要单独部署。栖伴不会自动下载地图数据，也不会把公共服务的瓦片批量复制到自建服务。

### 配置文件方式

将以下字段合并到已有 `settings.tools.maps`，保留其余配置。完整示例见 [partner.example.yaml](../config/partner.example.yaml)。修改后在管理后台“配置文件”同步或重启。以下示例假设已通过环境变量配置天地图密钥，自建地址仅作占位演示。

```yaml
settings:
  tools:
    maps:
      tianditu_enabled: true
      tianditu_attribution: ""
      xyz_base_url: "https://maps.example.org/styles/basic/256"
      xyz_attribution: "替换为数据与样式的实际署名"
      xyz_max_zoom: 18
```

## 排查加载失败

- **手机可以连接栖伴但地图空白**：先确认“我的 → 隐私设置 → 地图”已开启。海外图源需要手机网络能直接访问相应服务。可从右上角手动换源，客户端不会在失败时自动发送同一区域给其他服务商。
- **国内图层显示待配置**：检查后端版本、开关和密钥，然后返回陪伴页重新读取配置。天地图需后端可访问服务商，自建地图需手机可访问图源地址。后端能访问局域网地址不代表手机也能访问。
- **只有地点名称解析失败**：地名查询使用手机系统的地理编码服务。已知坐标不依赖该服务。可通过右下角交给已安装的地图应用搜索。
