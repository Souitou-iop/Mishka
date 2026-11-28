# Changelog

本文件只记录当前仓库历史中可以由提交或现有代码核实的变更。应用版本仍以构建生成的 `BuildConfig.VERSION_NAME` 与 `BuildConfig.VERSION_CODE` 为准。

## 1.1.11 — 2026-11-28

- 内核同步上游 `Mishka` 分支：上游再次强制 rebase（`5581d693` → `5b571ffa`），fork 3 补丁按补丁序列重放、零冲突，`mihomo.version` → `v1.19.34+`
  - 带入 2026-10-21 以来 17 个 Alpha 提交：Snell v6 支持、shadowsocks listener 多用户、tfo-go 适配 go1.26.9+、HTTP CONNECT 响应附带数据排水、SOCKS 域名长度溢出修复、TUN auto-route 规则修复、easytier 数据面 stall 修复；sing-tun 0.4.29 / utls 1.9.0-alpha / mieru 3.39 / easytier 随上游升级。
- **订阅导入支持分享链接**：YAML 解析失败后经 `common/convert.ConvertsV2Ray` 兜底，接受明文或 base64 的 v2ray 分享链接订阅（vless / vmess / ss / ssr / trojan / hysteria / hysteria2 / hy2 / tuic / socks / anytls / mieru）；转换成最小配置（`PROXY` select 组，节点在前、DIRECT 兜底、`MATCH,PROXY` 规则，与国内直连开关兼容）并重写回 `config.yaml` 保证运行时子进程可读；空节点名补 `node-NN`、重名自动去重、组名撞名让位。导入页提示文案三语言同步更新。
- **空配置拦截**：零代理 + 零 proxy-provider 的配置（如 sing-box JSON 会被 YAML 吞成空 RawConfig）导入期直接拒绝，不再产出空转内核。

### 验证

- mishka_core `go test -tags "cmfa mishka with_gvisor"` 全绿（新增 8 个测试：明文 / base64 / 空名 / 组名冲突 / 非分享链接拒绝 / 落盘重写 / 空配置拦截）；mihomo `config`、`common/convert` 包同 tags 全绿。
- `:app:assembleDebug` 通过；产物 `libmihomo.so` 经 strings 验证 `--domestic-direct`、share-link fallback、空配置拦截与 `v1.19.34+` 版本注入齐全。
- 本轮无 adb 设备连接，真机导入分享链接订阅待真机侧复核。

## 1.1.10 — 2026-11-15

- **WebDAV 快照自动同步**：订阅 / override / 偏好变更 30s 防抖推送快照，回前台检查远端版本并以恢复横幅提示（不自动恢复）；本地未同步变更推送时优先，代理组选择不触发上传；代理运行时 WebDAV 请求走 mixed-port（自身流量绕过 TUN，旁路由 fake-ip DNS 下直连无解）。
- **VPN allow-bypass 默认关闭**：浏览器等应用为 WebRTC/STUN 绑定底层网络可借该开关逃逸全局 VPN 路由，改为严格 opt-in。
- **修复**：CLI `settings.set` 白名单枚举去掉反射——release R8 会内联剥掉 `StorageKeys` const val，优化包白名单为空而 debug 正常。

## 1.1.9 — 2026-10-24

- `merge origin/main`（30 个上游提交）+ 内核跟进上游 `Mishka` 分支
  - **VPN 启动对齐 CMFA 架构**：`MihomoRunner` 新增 `--vpn-gateway` / `--vpn-http-fd` / `--vpn-platform-socket` / `--vpn-ready-file`；VpnService fd 经 `VpnPlatformBridge`（abstract socket）与内核交互，TUN 网关迁到 `172.19.0.1/30`（`RuntimeOverrideBuilder.VPN_GATEWAY`），系统 HTTP 代理改由父进程预绑定 listener fd 传入，不受订阅端口与 LAN ACL 影响；启动就绪以 ready file + `TunListenerReady()` 双重判定，实例间经 `VpnRuntimeHandoff` 交接。
  - **内核侧三个 Android 修复**：fd 模式 sing-tun 持有的是 `F_DUPFD_CLOEXEC` 副本，listener 重载不再关闭原始 fd（`5581d693`）；fd 模式净化清空 `Interface` / `RoutingMark` / TLS controller 并剔除订阅自带的 tun/tproxy/redir 入站；`AppendSystemDNS` 跨隧道模式生效并去重（`5f0805aa`）；DNS 解析优先尝试 IP 字面量，IPv6 nameserver 不再被路由进 IPv4 解析（`65180d8f`）。
  - **ROOT DNS 独立控制面**：新增 `--root-dns` 透明 DNS（UDP/TCP 53 + 策略路由，`RootDnsApplier`），取代旧的 `dns.listen=0.0.0.0:1053` 重定向；ROOT TUN 的 IPv6 DNS 劫持随 IPv6 开关注入 `[::]:53`。真机（OnePlus PHK110 / KernelSU）实测：mihomo 自建 TUN + auto-route + Mips 栈，`Transparent DNS listening on UDP and TCP port 53`，11 条 mishka iptables 链，TUN 源流量命中 `GeoSite(cn) -> DIRECT`，重启沙箱重建后恢复正常。
  - **代理页与订阅**：分组测速改用内核原生 group delay 端点（大幅提速）；分组卡片展开动效与长列表滚动优化；分组图标显示开关；provider userinfo 提取与 cache.db 落盘；系统代理端口与排除项按订阅解析；图标加载失败在代理就绪后自动恢复。
  - **外部自动化**：四个受 `external_control_allowed` 开关保护的导出 intent（启/停/切换/重启）；过渡态直接忽略，`applyExternalAction` 同样经过备份恢复维护窗口门禁。
  - **构建**：`buildSrc` 迁移为 `build-logic` 复合构建（`mishka.build-logic` 预编译插件）；Gradle 9.8.2；kotlinx-serialization 1.12.0；CI go test 加 `-tags mishka`（上游新单测断言 mishka 白名单行为，无该 tag 必失败）；内核单测里 VPN listener 测试改绑 `127.0.0.1`（任取的 127.x 在 macOS 上不可绑，Linux 全 127/8 可绑，ACL 语义不变）。本 fork 维持 arm64-v8a 单架构与 `KEYSTORE_*` 签名体系。
  - **移除**：`ServiceStartStateMachine`（被上游 command channel + generation 设计取代）及其单测。

### 验证

- `:app:compileDebugKotlin`、`:app:testDebugUnitTest`、`:app:assembleDebug`、`:app:assembleRelease` 本地通过；mishka_core `go test -tags mishka ./...` 通过。
- 内核在上游 `origin/Mishka`（`5581d693`）上保留全部 fork 补丁重放，无冲突。
- 真机（OnePlus PHK110 / Android 16 / KernelSU，以 `.tailscale` 变体并存安装、不覆盖正式包）：
  - VPN 模式：TUN 网关 `172.19.0.1/30`，真实应用流量经 fd 进入内核（源地址 `172.19.0.1` 的 weixin / ntp 连接），`GeoSite(cn) -> DIRECT` 命中；代理重启后流量恢复。
  - ROOT TUN 模式：自建 TUN + auto-route + `--root-dns` 透明 DNS + iptables 链生效；ROOT 重启（pid 8019 → 9918）沙箱重建正常；VPN ↔ ROOT 双向切换正常。
  - 全程配置为本地全 DIRECT 测试订阅，无外部流量经过测试设备。

## 1.1.8 — 2026-10-22

- `build: bump mihomo kernel to Alpha 3f27ef39`
  - 内核 rebase 到上游 Alpha `3f27ef39`（2026-10-21），跨 27 个上游提交；8 个 fork 补丁全部保留。
  - 带入 `crypto/tls` 的 CVE-2026-97031 修复、TUN `dns-mode` 选项、sudoku 传输层重构、mieru 升级，以及 dialer-proxy 环路检测由 O(n²) 收敛。
  - 另 cherry-pick 上游 `bba95fb1`（Android 系统 DNS resolver 并发同步），这是本轮唯一触及 mishka 补丁路径的上游改动。
  - **上游默认 TUN 栈由 `gvisor` 改为 `mips`**：Mishka 从不显式设置 `tun.stack`，因此 VPN 模式的数据面实现随之切换。arm64 Android 13 模拟器实测 fd 路径流量正常——活跃连接源地址为 TUN 网段 `198.18.0.1`，Mips 与 System 两种栈下均如此，内核日志无 `network unreachable` 与 TUN 初始化错误。若真机遇到特定应用流量异常，可先在首页把 TUN Stack 切回 gVisor 做对照。
  - `mishka_core` 依赖随内核对齐（sing-tun 0.4.24→0.4.28、`metacubex/tls` 0.1.8→0.1.9、utls 1.8.7→1.8.8、mipstack 与 sing-wireguard 同步）。
  - 注：上游 `YuKongA/mihomo` 的 `Mishka` 分支做过强制 rebase，但漏掉了 `--domestic-direct`、tailscale status API、tailscale NoState 重登录三个补丁，因此本版未跟随该分支，而是在 Alpha 上自行 rebase。

### 验证

- `:app:compileDebugKotlin`、`:app:testDebugUnitTest`、`:app:assembleDebug` 本地通过。
- 内核 `go test -tags mishka ./config/` 与 `mishka_core` 的 `go test ./...` 通过；`TestPath` 的失败在纯净上游 Alpha 上同样复现，属 macOS 路径语义环境差异。
- arm64-v8a / Android 13 模拟器端到端：内核启动、GeoIP 提取（111224 条 cn 记录）、`--domestic-direct` 规则注入、fake-ip 解析、VPN fd 流量均正常。

## 1.1.7 — 2026-10-18

- `widget: remove home-screen widgets`
  - 移除全部三款桌面小组件（流量统计 / 代理控制 / 代理概览）及其 Application 级刷新管道、本地累计流量存储（`TrafficStatisticsStore`）与设置页「重置流量统计」入口：源码、测试、布局、drawable、info xml、colors、Manifest receiver 与四语言字符串一并删除。
  - 累计流量计数器只为小组件存在，随之移除；订阅页与主页的流量口径不受影响。
- `proxy: add domestic direct routing for rule mode`
  - 规则模式下自动把内置直连规则（GEOSITE private/cn/geolocation-cn、GEOIP private/CN → DIRECT，GEOSITE category-ads-all → REJECT）前插到订阅规则之前，订阅缺国内分流规则时国内流量不再经代理；前插是因为订阅规则以 MATCH 结尾，追加不生效。
  - 注入由内核新 flag `--domestic-direct` 执行（mihomo submodule 前进到 `fdc88306`）：JSON override 的 `rules` 是整体替换语义，走那条路会丢掉订阅自带规则。规则表为静态，不依赖 Parse 阶段的 geodata 探测。
  - 仅 rule 模式生效；global / direct 本身就是用户的退出机制。设置 → 网络新增「国内流量直连」开关（默认开），可彻底关闭注入。Wi-Fi 策略的 runtime mode 优先于持久 mode 参与判定。
  - 真机验证：7 条规则加载，40 个国内域名命中 39（仅 doh.pub 未中），境外 0 误判。
- `docs: add postmortem for tailscale duplicate node key incident`
  - 复盘 v1.1.0 时期备份把 `imported/{uuid}/tailscale/` 节点身份打进归档、三台设备恢复同一快照后共享节点身份（Duplicate node key）的完整根因链。

### 验证

- `:app:compileDebugKotlin`、`:app:testDebugUnitTest`、`:app:assembleDebug` 本地通过。
- 内核侧 `go test -tags mishka ./config/` 5 项单测通过；Android arm64 交叉编译通过。
- 真机（Android 16 / HyperOS）完成分流命中与 CDN A/B 实测：Apple、Steam、微软国内 CDN 均已被 `GEOSITE,cn` + `GEOIP,CN` 覆盖，无需外部规则库。

## 1.1.6 — 2026-10-04

- `backup: make WebDAV snapshot claiming conflict-safe`
  - 新版快照使用确定性版本文件名与 `If-None-Match` 条件创建，避免多个客户端同时上传时生成同一版本。
  - 保留旧版随机快照文件名的读取兼容性；强制上传在冲突后自动推进到下一个版本。
- `backup: report partial restore state`
  - 恢复结果明确返回 Tailscale auth key 是否包含、是否写入 Keystore，以及是否需要重新认证。
  - GUI 显示重新认证提示，CLI 恢复响应暴露对应字段。
- `docs: highlight fork-specific Tailscale and ADB CLI features`
  - README 明确说明本 fork 的 Tailscale Tailnet 出站和受保护 ADB CLI 控制面。
  - 同步 WebDAV 版本快照与 Tailscale 备份恢复说明。

### 验证

- `git diff --check`、资源 XML 检查与 acceptance Shell 语法检查通过。
- Gradle 测试受当前执行环境无法连接 Gradle 分发地址影响，未能在本地完成。

## 1.1.5 — 2026-10-03

- `widget: rebuild into stats, control and overview variants`
  - 原单一 3×2 小组件拆为三款：2×2 流量统计（累计与实时速率）、2×2 代理控制（规则／全局／直连竖排切换、状态与开关）、4×2 代理概览（数据＋模式＋开关，按桌面分配的空间在 compact / roomy 两套布局间自适应）。
  - 累计流量口径为「自上次手动重置以来」：停止保留、重启累加，与订阅套餐额度无关。内核计数是进程内值，新增 `TrafficStatisticsStore` 以内核累计增量差分并持久化到独立 prefs 文件——该文件不进备份，不会把计数基线随订阅搬到其他设备；重置入口在设置页，带确认弹窗。
  - 三款小组件跟随 App 主题（自动／浅色／深色／纯黑）；模式切换统一经 `ProxyServiceController.switchProxyMode` → `restartWhenReady` 生效，开关在 VPN 未授权时经 `VpnPermissionActivity` 走授权流程。
  - 小组件刷新由 Application 级 `MishkaWidgetObserver` 统一驱动（bridge 状态、累计流量、节点选择、主题配置），取代原 MainActivity 内的流量推送管道。

- `backup: make restore transactional and gate proxy starts`
  - 备份恢复期间建立进程级维护窗口，阻止代理启动、重启和 ROOT attach 与文件／数据库换入交叉执行。
  - 恢复临界区不可取消，失败时按已完成的 rename 步骤回滚；补充 profile UUID 与归档路径校验，避免恢复后文件树与数据库不一致。

- `subscription: validate transforms before profile commit`
  - 诊断和订阅导入／更新共用 native transform 校验链路；在 override、age key 或选择排序输入发生变化时拒绝提交过期结果。
  - 修复 YAML merge key `<<` 在 override 展开中的处理，并覆盖无 transform、加密配置和变换失败场景的测试。

- `build: harden CI signing and test gates`
  - Build 和 Release workflow 增加 native 与 JVM 单测、固定 Actions SHA，并只在受信任的 main push 且签名材料齐全时注入 keystore；构建后清理临时签名文件。

### 验证

- `:app:compileDebugKotlin`、`:app:testDebugUnitTest`（83 项）通过。
- native `go test ./...`（Go 1.25.0 工具链）通过。
- `:app:assembleDebug` 通过（Go 1.25.0 工具链）；GitHub Release workflow 还会验证签名 APK。

### 验证边界

- 本次没有在真机上重新执行完整备份恢复、订阅变换和 CI 签名链路；这些路径由新增单测、构建验证和 release workflow 覆盖。

## 1.1.4 — 2026-10-02

- 更新 mihomo 至 `1870e569`，修复 Tailscale 持久化状态恢复后停留在 `NoState`、忽略已配置 auth key 的问题。
  - 原问题会使节点长期离线或停留在 `Starting`，经过 Tailscale 出站的 Tailnet 访问持续超时。
  - 内核启动后仅在 backend 明确为 `NoState` 且已配置 auth key 时重新触发登录；保留原状态文件、machine key 与节点注册，避免通过删除状态目录恢复而产生重复设备。

### 验证

- PHK110 Android 真机使用独立测试包内的原生内核、恢复后的订阅与应用生成的 Tailscale transform 完成登录和出站验证。
- 将测试 profile 的 `WantRunning` 设为 false，并仅对该次测试进程禁用 netmap 缓存读取，实际触发 `NoState` 后约 4.24 秒恢复为 `Running`。
- 自愈前后 machine key、已注册 NodeID 与 Tailnet IP 保持不变；健康状态正常重启不误触发重新登录。
- 自愈前后各三次真实请求均经 Tailscale 出站收到服务端 HTTP 301 响应，未自动跟随重定向。

### 验证边界

- 本次验证在应用私有独立沙箱中关闭 TUN 进行，未覆盖 Android VPN 接管、界面完整操作或远端 WebDAV 备份恢复。

## 1.1.3 — 2026-10-01

- `backup: exclude Tailscale node identity from backup and restore` (`c16e42c`)
  - mihomo Tailscale 出站的 state-dir 默认解析到工作目录 `tailscale/`（tsnet 节点密钥），此前随 `imported/` 目录树进备份：恢复到其他设备等于多台机器共用同一节点身份，Tailscale 控制台报「Duplicate node key」，且全部显示为源设备名。
  - 导出与恢复双向按目录段过滤 `tailscale/`；恢复是整树替换，本机旧身份随之清除，恢复后需重新认证一次。
- `build: publish the changelog section as release notes` (`905ea7f`)
  - release 页面正文改为提取 CHANGELOG.md 对应版本段落，段落缺失时退回 generate-notes。

## 1.1.2 — 2026-10-01

- `backup: keep per-device Tailscale hostname out of backups` (`597856b`)
  - Tailscale 主机名是每台设备自己的身份，加入备份黑名单：导出不携带，恢复不覆盖目标设备已设的名字。
  - 恢复后主机名留空时，Tailscale 侧回落到 Android 设备名。

## 1.1.1 — 2026-10-01

- `backup: include Tailscale auth key in backup and restore` (`5b0ef0f`)
  - 备份快照新增 `tailscaleAuthKey` 专用字段，auth key 明文随备份携带（Keystore 密钥硬件绑定，密文跨设备不可解，敏感级同三表中的 ageSecretKey）。
  - 恢复经 `putSecret` 回写 SecretStore，无需手动重新粘贴；目标机 Keystore 不可用时跳过本项并记日志。
  - 旧版本恢复新备份会忽略该字段，新版本恢复旧备份按未设置处理，`BACKUP_VERSION` 保持不变。

## 1.1.0 — 2026-10-01

- `settings: Add Tailscale Tailnet outbound and device status` (`311e687`)
  - 增加 Tailscale 出站配置与 Tailnet 设备状态页面。
  - 通过生成的 JavaScript transform 注入 `Mishka Tailscale` 出站和 Tailnet 网段规则。
  - 增加 mihomo `/tailscale/status` API 对接，展示当前设备、在线设备与最近活动时间。
- `subscription: Add YAML and JavaScript overrides` (`42c924d`)
  - 增加订阅级 YAML / JavaScript override 的创建、编辑、远程更新、选择与排序。
  - 将 override 选择写入备份数据，并在 mihomo 启动时通过 transform 应用。
  - 增加每个订阅的 age secret key 透传、密钥生成与运行时解密路径。
- `subscription: stream backups instead of holding the whole archive in memory` (`a5b7615`)
  - 备份与恢复改为流式处理，避免把完整压缩包和解压内容同时放入内存。
- `backup: replay the restored tables in one transaction under profileLock` (`76c2575`)
  - 恢复数据库表时使用 profile lock 与单事务重放，减少文件与数据库状态不一致窗口。
- `backup: stage restore files before touching the live ones` (`28c6beb`)
  - 恢复先写入 staging，再通过 rename 换入正式目录，失败时保留回滚路径。
- `fix(backup): follow WebDAV redirects manually and use trailing-slash collection URL` (`42086f4`)
  - WebDAV 请求手动跟随同主机重定向，并保持方法、请求体与凭据安全边界。
- `feat(backup): add WebDAV and local file backup & restore` (`5b4eed3`)
  - 增加本地文件与 WebDAV 备份/恢复入口及固定归档格式。
- `perf: generate and ship a baseline profile` (`eab16cb`)
  - 增加 Baseline Profile 采集路径与 release 产物目录。
- `build: always refetch the geo data when the task is asked to run` (`adb014c`)
  - `downloadGeoFiles` 被显式调用时不依赖旧的 up-to-date 判断，以应对上游 latest 资源原地更新。
- `build: make the geo download fail loudly instead of quietly` (`2aea94f`)
  - GeoIP 下载增加 HTTP 状态、体积与临时文件校验，避免错误响应被当作有效资源打包。

- `cli: expose the Mishka control surface over ADB`
  - 增加受 `DUMP` 权限和调用 UID 校验保护的 ContentProvider/Activity CLI bridge。
  - 覆盖代理、订阅、override、设置、启动项、Wi-Fi、备份、运行时与诊断命令。
  - CLI 复用 GUI 的 controller、repository、profile processor 与 runtime pipeline。
- `backup: use immutable WebDAV snapshots`
  - 新版备份写入 `Mishka/snapshots/`，不再覆盖原版的 `Mishka/mishka-backup.zip`。
  - 支持快照版本查询、最高版本恢复、保留最近历史，以及显式导出原版兼容备份。
  - 本地同步版本不会进入备份内容；远端存在更新快照时普通上传会停止并要求先恢复。
- `diagnostics: add configuration preview and validation`
  - 增加配置预览、订阅 transform、Tailscale 与运行时 override 诊断。
- `service: harden foreground start and runtime state transitions`
  - 统一启动校验、VPN 授权、启动幂等、错误状态与 ROOT attach/restart 路径。
- `ui: add shortcuts, widget and diagnostics entry points`
  - 增加快捷方式、桌面小组件、诊断入口与相关本地化。
- `build: sign CI artifacts with the pinned debug keystore` (`5d02a25`)
  - build.yml 从 secrets 解码 keystore 注入 buildTypes 签名机制，debug/release 产物签名统一，CI 产物可直接覆盖安装到现役设备。
- `docs: add app icon PNG as README header` (`6f34e6a`)
  - README 头部展示应用图标 PNG（按 adaptive icon 矢量坐标重绘导出）。
- `build: add tag-triggered signed release workflow` (`8f93769`)
  - 推送 `v*` tag 触发 release.yml：解码 keystore 签名、apksigner 验签后自动发布 GitHub Release。
- `ui: bump miuix to 0.9.4` (`90beb68`)
- `build: bump some deps` (`94573b0`)
- `chore: bump mihomo to v1.19.31+` (`4e619c0`)

### 验证边界

- JVM 单元测试、Debug Kotlin 编译和 Tailscale 构建通过。
- CLI + Tailscale 版曾在一加真机验证运行时控制面、代理启动/停止/重启、runtime REST/WS 与快照逻辑。
- 本次新版 WebDAV 真实 Android 上传未验收：目标服务器证书链在 Android 端返回 `CertPathValidatorException`；未绕过 TLS 校验，也未声称远端上传成功。

## 说明

- 本 changelog 不把 ROOT TPROXY、age 加密订阅或其他当前代码能力伪装成某个无法核实的单一“新增提交”；README 的功能说明以当前树中的实现为准。
- 当前工作区存在的实验分支、未合入改动和未验证的真实设备行为不应写入本文件。
