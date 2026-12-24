# meta-rules-dat

面向 mihomo 与 sing-box 的 GeoIP、GeoSite、ASN 数据库及规则集自动构建仓库，每日定时更新（UTC+8 06:30）。

## 下载地址

所有发布文件均附带同名 `.sha256sum` 校验文件。

| 文件名              | GitHub Release                                                                                 | jsDelivr                                                                               | jsDelivr (CF)                                                                                |
| :------------------ | :--------------------------------------------------------------------------------------------- | :------------------------------------------------------------------------------------- | :------------------------------------------------------------------------------------------- |
| `country.mmdb`      | [下载](https://github.com/MetaCubeX/meta-rules-dat/releases/download/latest/country.mmdb)      | [下载](https://cdn.jsdelivr.net/gh/MetaCubeX/meta-rules-dat@release/country.mmdb)      | [下载](https://testingcf.jsdelivr.net/gh/MetaCubeX/meta-rules-dat@release/country.mmdb)      |
| `country-lite.mmdb` | [下载](https://github.com/MetaCubeX/meta-rules-dat/releases/download/latest/country-lite.mmdb) | [下载](https://cdn.jsdelivr.net/gh/MetaCubeX/meta-rules-dat@release/country-lite.mmdb) | [下载](https://testingcf.jsdelivr.net/gh/MetaCubeX/meta-rules-dat@release/country-lite.mmdb) |
| `geoip.dat`         | [下载](https://github.com/MetaCubeX/meta-rules-dat/releases/download/latest/geoip.dat)         | [下载](https://cdn.jsdelivr.net/gh/MetaCubeX/meta-rules-dat@release/geoip.dat)         | [下载](https://testingcf.jsdelivr.net/gh/MetaCubeX/meta-rules-dat@release/geoip.dat)         |
| `geoip.db`          | [下载](https://github.com/MetaCubeX/meta-rules-dat/releases/download/latest/geoip.db)          | [下载](https://cdn.jsdelivr.net/gh/MetaCubeX/meta-rules-dat@release/geoip.db)          | [下载](https://testingcf.jsdelivr.net/gh/MetaCubeX/meta-rules-dat@release/geoip.db)          |
| `geoip.metadb`      | [下载](https://github.com/MetaCubeX/meta-rules-dat/releases/download/latest/geoip.metadb)      | [下载](https://cdn.jsdelivr.net/gh/MetaCubeX/meta-rules-dat@release/geoip.metadb)      | [下载](https://testingcf.jsdelivr.net/gh/MetaCubeX/meta-rules-dat@release/geoip.metadb)      |
| `geoip-lite.dat`    | [下载](https://github.com/MetaCubeX/meta-rules-dat/releases/download/latest/geoip-lite.dat)    | [下载](https://cdn.jsdelivr.net/gh/MetaCubeX/meta-rules-dat@release/geoip-lite.dat)    | [下载](https://testingcf.jsdelivr.net/gh/MetaCubeX/meta-rules-dat@release/geoip-lite.dat)    |
| `geoip-lite.db`     | [下载](https://github.com/MetaCubeX/meta-rules-dat/releases/download/latest/geoip-lite.db)     | [下载](https://cdn.jsdelivr.net/gh/MetaCubeX/meta-rules-dat@release/geoip-lite.db)     | [下载](https://testingcf.jsdelivr.net/gh/MetaCubeX/meta-rules-dat@release/geoip-lite.db)     |
| `geoip-lite.metadb` | [下载](https://github.com/MetaCubeX/meta-rules-dat/releases/download/latest/geoip-lite.metadb) | [下载](https://cdn.jsdelivr.net/gh/MetaCubeX/meta-rules-dat@release/geoip-lite.metadb) | [下载](https://testingcf.jsdelivr.net/gh/MetaCubeX/meta-rules-dat@release/geoip-lite.metadb) |
| `geosite.dat`       | [下载](https://github.com/MetaCubeX/meta-rules-dat/releases/download/latest/geosite.dat)       | [下载](https://cdn.jsdelivr.net/gh/MetaCubeX/meta-rules-dat@release/geosite.dat)       | [下载](https://testingcf.jsdelivr.net/gh/MetaCubeX/meta-rules-dat@release/geosite.dat)       |
| `geosite.db`        | [下载](https://github.com/MetaCubeX/meta-rules-dat/releases/download/latest/geosite.db)        | [下载](https://cdn.jsdelivr.net/gh/MetaCubeX/meta-rules-dat@release/geosite.db)        | [下载](https://testingcf.jsdelivr.net/gh/MetaCubeX/meta-rules-dat@release/geosite.db)        |
| `geosite-lite.dat`  | [下载](https://github.com/MetaCubeX/meta-rules-dat/releases/download/latest/geosite-lite.dat)  | [下载](https://cdn.jsdelivr.net/gh/MetaCubeX/meta-rules-dat@release/geosite-lite.dat)  | [下载](https://testingcf.jsdelivr.net/gh/MetaCubeX/meta-rules-dat@release/geosite-lite.dat)  |
| `geosite-lite.db`   | [下载](https://github.com/MetaCubeX/meta-rules-dat/releases/download/latest/geosite-lite.db)   | [下载](https://cdn.jsdelivr.net/gh/MetaCubeX/meta-rules-dat@release/geosite-lite.db)   | [下载](https://testingcf.jsdelivr.net/gh/MetaCubeX/meta-rules-dat@release/geosite-lite.db)   |
| `GeoLite2-ASN.mmdb` | [下载](https://github.com/MetaCubeX/meta-rules-dat/releases/download/latest/GeoLite2-ASN.mmdb) | [下载](https://cdn.jsdelivr.net/gh/MetaCubeX/meta-rules-dat@release/GeoLite2-ASN.mmdb) | [下载](https://testingcf.jsdelivr.net/gh/MetaCubeX/meta-rules-dat@release/GeoLite2-ASN.mmdb) |
| `BundleMRS.7z`      | [下载](https://github.com/MetaCubeX/meta-rules-dat/releases/download/latest/BundleMRS.7z)      | [下载](https://cdn.jsdelivr.net/gh/MetaCubeX/meta-rules-dat@release/BundleMRS.7z)      | [下载](https://testingcf.jsdelivr.net/gh/MetaCubeX/meta-rules-dat@release/BundleMRS.7z)      |

### Rule-Set 分支

拆分后的单分类规则集（`geo/`、`geo-lite/`、`asn/`）发布在独立分支：

- mihomo（`.mrs`）：[meta 分支](https://github.com/MetaCubeX/meta-rules-dat/tree/meta)（`BundleMRS.7z` 为该分支全部 `.mrs` 文件的打包归档）
- sing-box（`.srs`）：[sing 分支](https://github.com/MetaCubeX/meta-rules-dat/tree/sing)

## 数据内容说明

### GeoIP 与 Country

- **`country.mmdb`、`geoip.dat`、`geoip.db`、`geoip.metadb`**：上游来自 [Loyalsoldier/geoip](https://github.com/Loyalsoldier/geoip)，包含各国 IP 及 `cloudflare`、`cloudfront`、`facebook`、`fastly`、`google`、`netflix`、`telegram`、`twitter` 等服务分类。
- **`country-lite.mmdb`、`geoip-lite.dat`、`geoip-lite.db`、`geoip-lite.metadb`、`GeoLite2-ASN.mmdb`**：上游来自 [xishang0128/geoip](https://github.com/xishang0128/geoip)，国家精简为 CN/JP，并包含常用服务分类及 ASN 数据。

### GeoSite 完整版（`geosite.dat` / `geosite.db`）

以 [v2fly/domain-list-community](https://github.com/v2fly/domain-list-community) 原样为基座，按 [configs/geosite.yaml](configs/geosite.yaml) 增补和定制以下分类：

- **`cn`**：合并 `v2fly:cn` 与 [felixonmars/dnsmasq-china-list](https://github.com/felixonmars/dnsmasq-china-list)（`accelerated-domains.china.conf`），排除 [patches/cn-remove.txt](patches/cn-remove.txt) 中的域名。
- **`geolocation-!cn`**：合并 `v2fly:geolocation-!cn` 与 `gfw`，排除 `@cn` 属性与 `.cn` 后缀，并补充少量自定义域名。
- **`google-cn` / `apple-cn`**：来自 `dnsmasq-china-list` 的 `google.china.conf` 与 `apple.china.conf`，按 `full:` 精确匹配编译。
- **`gfw`**：由 [cokebar/gfwlist2dnsmasq](https://github.com/cokebar/gfwlist2dnsmasq) 从 GFWList 生成。
- **`win-spy` / `win-update` / `win-extra`**：来自 [crazy-max/WindowsSpyBlocker](https://github.com/crazy-max/WindowsSpyBlocker)。
- **`biliintl` / `sharepoint`**：来自 [xishang0128/rules](https://github.com/xishang0128/rules)。
- **`httpdns`**：复用 `v2fly:category-httpdns-cn`。
- **`tracker`**：合并 `v2fly:category-pt` 与 [XIU2/TrackersListCollection](https://github.com/XIU2/TrackersListCollection)。
- **`category-ads-all`**：保持 `v2fly` 上游原样。

### GeoSite 精简版（`geosite-lite.dat` / `geosite-lite.db`）

按 [configs/geosite-lite.yaml](configs/geosite-lite.yaml) 构建，仅保留 24 个常用分类，体积小，适合路由器等低内存设备：

- 分类列表：`abema`、`apple`、`applemusic`、`bahamut`、`bilibili`、`biliintl`、`cloudflare`、`cn`、`ehentai`、`github`、`google`、`microsoft`、`netflix`、`onedrive`、`openai`、`pixiv`、`private`、`proxy`、`proxymedia`、`spotify`、`telegram`、`tiktok`、`twitter`、`youtube`。
- 来源说明：除 `biliintl` 来自 `xishang0128/rules` 外，其余服务分类与 `cn`（不含 `dnsmasq-china-list`）均取自 `v2fly/domain-list-community`（`applemusic` 映射自 `apple-music`，`proxymedia` 映射自 `category-entertainment`）；`proxy` 由 `gfwlist` 合并 `google`、`github`、`netflix` 并排除 `@cn` 与 `.cn` 构成。

## mihomo 配置示例

```yaml
rule-providers:
  cn:
    behavior: domain
    interval: 86400
    path: ./provider/rule-set/geosite-cn.mrs
    type: http
    format: mrs
    url: "https://raw.githubusercontent.com/MetaCubeX/meta-rules-dat/meta/geo/geosite/cn.mrs"
    path-in-bundle: "geo/geosite/cn.mrs"

dns:
  nameserver-policy:
    "geosite:cn,private,apple":
      - https://doh.pub/dns-query
      - https://dns.alidns.com/dns-query
    "geosite:category-ads-all": rcode://success

rules:
  - RULE-SET,cn,DIRECT
  - GEOSITE,category-ads-all,REJECT
  - GEOSITE,private,DIRECT
  - GEOSITE,youtube,PROXY
  - GEOSITE,google,PROXY
  - GEOSITE,twitter,PROXY
  - GEOSITE,pixiv,PROXY
  - GEOSITE,category-scholar-!cn,PROXY
  - GEOSITE,biliintl,PROXY
  - GEOSITE,onedrive,DIRECT
  - GEOSITE,microsoft@cn,DIRECT
  - GEOSITE,apple-cn,DIRECT
  - GEOSITE,steam@cn,DIRECT
  - GEOSITE,category-games@cn,DIRECT
  - GEOSITE,geolocation-!cn,PROXY
  - GEOSITE,cn,DIRECT

  - GEOIP,private,DIRECT,no-resolve
  - GEOIP,telegram,PROXY
  - GEOIP,JP,PROXY
  - GEOIP,CN,DIRECT
  - DST-PORT,80/8080/443/8443,PROXY
  - MATCH,DIRECT
```

## 本地构建

本仓内置配置驱动的 Go 构建器（[main.go](main.go)），直接产出标准 `geosite.dat` 与 `geosite-lite.dat`：

```bash
# 准备本地上游目录（v2fly 与 gfwlist）
git clone --depth 1 https://github.com/v2fly/domain-list-community community
git clone --depth 1 https://github.com/cokebar/gfwlist2dnsmasq gfwlist2dnsmasq
(cd gfwlist2dnsmasq && ./gfwlist2dnsmasq.sh -l -o ./temp-gfwlist.txt)

# 编译 geosite.dat 与 geosite-lite.dat
go run . -c ./configs/geosite.yaml -o ./geosite.dat
go run . -c ./configs/geosite-lite.yaml -o ./geosite-lite.dat
```

调整上游源、增删分类或排除误判域名，修改 [configs/geosite.yaml](configs/geosite.yaml)、[configs/geosite-lite.yaml](configs/geosite-lite.yaml) 或 [patches/cn-remove.txt](patches/cn-remove.txt) 即可；完整配置字段参考 [configs/example.yaml](configs/example.yaml)。

## 相关工具与上游致谢

- [MetaCubeX/geo](https://github.com/MetaCubeX/geo)（`.dat` 转 `.db` / `.metadb`）
- [MetaCubeX/meta-rules-converter](https://github.com/MetaCubeX/meta-rules-converter)（`.dat` / `ASN` 转 `.mrs` / `.srs`）
- [v2fly/domain-list-community](https://github.com/v2fly/domain-list-community)
- [felixonmars/dnsmasq-china-list](https://github.com/felixonmars/dnsmasq-china-list)
- [gfwlist/gfwlist](https://github.com/gfwlist/gfwlist) 与 [cokebar/gfwlist2dnsmasq](https://github.com/cokebar/gfwlist2dnsmasq)
- [crazy-max/WindowsSpyBlocker](https://github.com/crazy-max/WindowsSpyBlocker)
- [XIU2/TrackersListCollection](https://github.com/XIU2/TrackersListCollection)
- [Loyalsoldier/geoip](https://github.com/Loyalsoldier/geoip)
- [xishang0128/geoip](https://github.com/xishang0128/geoip) 与 [xishang0128/rules](https://github.com/xishang0128/rules)
