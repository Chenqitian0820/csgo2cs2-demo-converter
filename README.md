# 0.1.18 · 精简界面与新图标（Windows x64）

运行 `bin/csgo2cs2-gui.exe`。新版主界面只展示源录像、模板、输出与开始转换；地图、武器检视、结构校验和日志可展开查看。新图标已经嵌入主程序 EXE，并提供多尺寸 ICO。

新版窗口使用系统已安装的 Edge 或 Chrome 的应用窗口模式，页面及转换服务全部在本机运行，不需要联网账号或安装浏览器扩展；文件选择使用 Windows 原生文件对话框。窗口关闭后本机服务会停止；转换过程中关闭窗口可能取消转换，请等待完成或使用取消按钮。

若 Edge/Chrome 不可用，会尝试回退到 `bin/csgo2cs2-gui-legacy.exe`；也可直接运行旧版原生窗口。精简新版支持原生选择窗口和粘贴路径，拖放录像请使用旧版。核心 CLI 和引擎沿用已验证的 0.1.17，不重新修改 Demo 转换逻辑。

详见 [0.1.18 界面说明](docs/changes-0.1.18.md)。

---

# 0.1.17 · 消音器状态修正版（Windows x64）

**解压到独立文件夹，运行 `bin/csgo2cs2-gui.exe`，用原始 CS:GO Demo 和原来的 CS2 模板重新转换。**

- 修复 M4A1-S、USP-S 因沿用模板武器消音器状态而丢失消音器的问题。按源录像同步装卸状态，支持在手、背包、掉落、拾取和快照跳转。
- M4A4、P2000、MP7 不继承共用网络类的消音器状态；MP5-SD 保留独立武器模型，不伪造可拆卸消音器。
- 保留 v0.1.16 的烟雾体积重建、5 秒跳转快照、皮肤、MVP 和 HUD 修复。
- Windows CLI 与引擎版本为 0.1.17；GUI 外观与标题版本沿用 v0.1.14。实机画面与拆装动画仍需用户复验。

详见 [0.1.17 修复与测试报告](docs/changes-0.1.17.md)。

---

# 0.1.16 · 旧版模板烟雾兼容与落点体积重建（Windows x64）

**解压后运行 `bin/csgo2cs2-gui.exe`，使用原来的 CS:GO 源录像和 CS2 模板重新转换。**

- 修复 v0.1.15 把旧 CS2 模板的 varuint8 烟雾编码判为不支持、导致所有烟雾未写入的问题。
- 在原始落点生成体积 journal，并结合相邻同地图原生烟雾的遮挡体素重新投影形状。没有邻近样本时使用落点地面近似。
- 日志 `[SMOKE] donor_patch=… byte_encoding=… source_smokes=…` 及 `reconstructed=… unsupported=…` 可确认真实写入；若支持的模板正常转换，unsupported 应为 0。
- Windows CLI 与引擎已重新编译为 0.1.16；GUI 原样保留，标签仍是 v0.1.14。实机播放仍需检查，不能保证遮挡形状完全精确。

详见 [0.1.16 修改与测试报告](docs/changes-0.1.16.md)。

---

# 0.1.15 · 烟雾体积恢复修正版（Windows x64）

**完整解压到新目录，运行 `bin/csgo2cs2-gui.exe`，重新转换原始 CS:GO Demo。**

- 修复旧版普通转换没有写入体积烟雾 journal 的问题；使用现代 CS2 模板时自动近似恢复烟雾，保留原爆开位置、投掷者及持续时间。
- 保留 0.1.14 快速跳转快照；烟雾在生成的中间快照内保留累计模拟数据。
- 引擎/CLI 已重新编译至 **0.1.15**；上一版 Apple 风格 GUI 未修改，其标签仍显示 v0.1.14。转换日志中的 `[HUD] engine=0.1.15` 和 `[SMOKE]` 行确认新引擎。
- CS:GO 没有原生 CS2 体积烟雾碰撞输入，自动恢复是几何近似，不保证与原图墙体精确贴合。实际 CS2 画面需要验证。

详细报告及测试范围：[0.1.15 修改与验证](docs/changes-0.1.15.md)。

---

# 0.1.14 · 进度条定位 / 快速跳转修正版（Windows x64）

**完整解压到新目录，运行 `bin/csgo2cs2-gui.exe`，重新转换原始 CS:GO Demo。** 旧版生成的录像没有中间快照，仅更换 exe 不能修复已经转换的 .dem。

- 在录像开头、每 320 tick（5 秒）及回合切换处写入原生格式的完整实体快照（DEM_FullPacket），使播放器能够从离目标时间较近的恢复点开始，而不必逐回合处理之前的全部数据。
- 快照包含当前选手位置、回合计时和比分、武器皮肤、库存与投掷物等持续状态；不会复制原回合的击杀、MVP、枪声等一次性事件。
- 保留 0.1.13 回合结算、MVP、武器皮肤及之前的 HUD/检视修复，Apple 风格界面不变。
- GUI、CLI、转换引擎已更新至 0.1.14。转换日志中可搜索 `[SEEK]` 确认快照数量。

**验证：** 4 回合、约 466 秒的测试输出含 97 个完整快照，从 25 个不同中间快照独立恢复并继续播放 32 tick，与从头顺序解析进行 50 次状态比较全部一致。MVP、皮肤、HUD 等回归测试通过。测试文件体积比旧版增加约 1.26 MiB（约 8.5%）。实际拖动时的客户端行为仍需在用户的当前 CS2 版本上确认。

详见 [0.1.14 修改与验证](docs/changes-0.1.14.md)。以下为历史版本说明。

---

# 0.1.13 · 回合结算 / MVP / 武器皮肤修正版（Windows x64）

**直接使用本包即可，无需重新编译。** 完整解压到新目录，运行 `bin/csgo2cs2-gui.exe`。选择原始 CS:GO 录像（HL2DEMO）和与当前 CS2 客户端版本、地图一致的模板（PBDEMS2），重新生成一个新的输出录像。旧输出不会自动修复，请勿混用 0.1.12 引擎。

### 这一版的改动

- 修复回合结算协议：写入原生 Source 2 回合开始/结束计数、胜利方、获胜原因和结算提示字段，状态实际变化才发送，防止重复结算。
- 转发原始 `round_mvp` 获奖者、原因，补充击杀型 MVP 的本回合击杀数。源记录不存在时优先使用唯一的记分板 MVP 增量，否则尝试按明确的炸弹目标事件或唯一最高击杀者估算，并在日志标识。不能确定时不乱选。允许环境变量 `CSGO2CS2_STRICT_MVP=1` 禁用无依据估算（仍保留原事件和记分板数据）。
- 修复武器名称哈希、CS2 共用武器类、物品属性管理器的实体句柄及更新标志；保留皮肤编号、图案种子、磨损及已有贴纸/StatTrak 原始属性。接收旧式整数 paint kit 编码。
- 保留 Apple 风格界面及上一版计时、投掷物、C4、检视等功能。GUI、CLI 和转换引擎均重新编译为 Windows x64，版本 0.1.13。

**验证范围：** 原始公开录像 Vitality vs FaZe (Mirage) 前 4 回合 → 原文档所列 14202 Dust2 donor（仅用于协议/字段回读，没有验证异地图的画面）。4 次结算和原记录 MVP 一一匹配；40 件独立皮肤、44,871 次 paint/seed/wear 采样与源匹配；23 种输出武器及道具的 subclass 与属性管理器句柄正确。已有 HUD 集成测试通过。尚未在 Windows CS2 客户端实机播放你那场 Vitality–TYLOO Dust2，因此仍需确认最终 HUD 和材质绘制。

发生残余异常时，请提供截图、武器及皮肤名称、回合或时间点，还有新输出旁的 `.convert.log`。不需要上传大型 Demo。

详见 [0.1.13 修改与验证](docs/changes-0.1.13.md)；[0.1.12 修复](docs/changes-0.1.12.md) 与 [Apple 界面说明](docs/apple-ui.md) 为历史记录。

---

# CS:GO → CS2 Demo 转译器

![应用图标](bin/csgo2cs2.png)

旧界面截图（历史记录）：[gui-preview.png](docs/gui-preview.png)

把旧 CS:GO 的 **HL2DEMO** 对局录像，通过“重放移植”重建为 CS2（Source 2）的
**PBDEMS2** 演示，可在当前 CS2 里用 `playdemo` 回放。

> **先读这一段。** 这不是 Valve 官方功能，也不是把旧文件做无损转码。CS2 引擎、
> 地图、实体和演示协议都已经改变；本项目基于 SOURCE:MVM 社区的 CS:GO 移植实验
> （上游 PR 明确写着 *Not verified in game*）。它用一份当前 CS2 录像作“模板”，
> 重新合成走位、视角、武器和部分事件。**没有保留**原始地图几何、物理、语音、
> 皮肤、完整特效和音效。0.1.3 起 `de_dust2` 会自动补全官方天空环境，并按 14202
> donor 的真实数值修正 AG2 人物动作字段；0.1.4 起自动关闭不适用于转换 demo 的
> CS2 TrueView（见下），第一视角随源视角转动且不再周期性隐藏人物；0.1.5 修正
> CT 队友缺失手部模型；0.1.6 修正武器类/baseline 覆漏（AWP/SSG 等不再回退成
> AK-47/刀），补上备弹、头盔护甲字段并扩大动作采样；0.1.7 把武器身体网格改回
> HD 以恢复武器皮肤，并用真实 CS2 SOS 声音事件写入脚步/HE/烟雾声；0.1.8 按
> donor 的“冰冻结束时间”修正顶部回合计时，并为持刀待机加入合成检视动作；
> 0.1.9 把合成检视扩到全部可检视武器，补上闪光弹 SOS 声，并抽样核对第 19 回合。
> **实机状态：** 2026-12-31 在 Windows 10 + CS2 `PatchVersion=1.42.0.2` 上，最终
> `de_dust2` 成品已成功载入并实际播放（见下方截图与
> [`docs/verification.md`](docs/verification.md)）。这只是这一份录像、模板和客户端
> 版本的结果，其他组合仍需实测。

![CS2 1.42.0.2 实机播放成品](docs/cs2-playback-confirmed.png)

![CS2 1.42.0.2 实机天空与持烟 POV](docs/cs2-sky-confirmed.png)

![修复 TrueView 后：镜头随视角转向、人物持续显示](docs/cs2-trueview-fix-sheet.jpg)

![0.1.5：CT 队友手套与手部模型已恢复](docs/cs2-hands-fixed.png)

![0.1.6：SSG 08 狙击镜遮罩与正确的 10/90 弹药](docs/cs2-ssg-scope-fixed.png)

![0.1.7：武器皮肤恢复（Glock-18 | 黑色魅影）](docs/cs2-skin-fixed.png)

![0.1.8：刀的检视动作与顶部回合倒计时](docs/cs2-knife-inspect-sheet.jpg)

![0.1.9：第 19 回合 38:02 的 SSG 08、1:04 计时与 6/90 弹药](docs/cs2-round19-ssg-timer.png)

### 0.1.11 源码修复说明（需在 Windows 上运行 `source\build.ps1` 重新编译）

- **上方玩家信息栏 & 跨回合状态修复**：为 `CCSPlayerController` 补齐 `m_iPawnArmor`、`m_bPawnHasHelmet`、`m_bPawnHasDefuser` 并修复 `m_iMVPs` 漏更；改用 `lastSentPlayer` 跟踪最后有效帧（彻底修复 `!ps.valid` 帧把 `prevFrame` 清零导致的 delta 漏发），在回合切换或玩家复活时强制重发完整 HUD 状态。
- **第一人称护甲与物品栏修复**：在 `syncWeapon` / 切枪收起 / `syncDroppedWeapons` 中完整维护 `m_iState`（`0` 地上 / `1` 背包持有 / `2` 手持激活）；放宽源录像 `pl.Inventory` 与 `ActiveWeapon` 的 `m_hOwnerEntity` 延迟过滤；每帧对既不被持有也不在地上的失效武器实体发送 `cmd=3` 删除并清理 `weapons` 映射，防止旧回合残留实体污染物品栏。
- **跨回合武器皮肤与检视修复**：`readWeaponItem` 仅在皮肤 ID 与动态属性都已同步时才写入缓存，避免提前锁死无皮肤状态；`weaponState` 纳入 `def`（`m_iItemDefinitionIndex`）变化检测（如不同刀型）；回合切换/冻结期自动重置检视状态并将自然结束窗口延至 8 s，避免长检视被截断。

### 0.1.10 源码修复说明（需在 Windows 上运行 `source\build.ps1` 重新编译）

- **回合时间显示修复**：修正 `serverTick0 == 0` 兜底顺序错位；改为逐帧读取源 `CCSGameRulesProxy` 的 `m_bWarmupPeriod`、`m_fWarmupPeriodEnd`、`m_bFreezePeriod`、`m_iRoundTime`、`m_fRoundStartTime` 与 `m_totalRoundsPlayed`，并在变化时写入 delta，同时修正纯冻结片段与中途切入回合的 `m_fRoundStartTime` 计算。
- **武器皮肤显示修复**：在 `weaponmesh.go` 解析 `items_game.txt` 的 `paint_kits.*.use_legacy_model`（缓存版本升级至 v2），旧模 CS:GO 皮肤自动选用 `m_MeshGroupMask=2`（Legacy），原厂与 CS2 新模皮肤选用 `1`（HD）；修复 `readWeaponItem` 过早缓存未初始化武器；兼容 `m_iRawValue32` 整数/浮点编码并补全仅含 `m_nFallbackPaintKit` 的动态属性（6/7/8）与 `m_iItemIDHigh`。
- **检视动作修复**：新增 `-synthetic-inspect`（`all` / `knife` / `off`）参数；修复 `cs2InvalidHandle` 漏检；禁止在冻结期、热身、换弹（`m_bInReload`）、空中或切枪当帧触发检视；移除了移动（`speed >= 20`）强制打断回写 `50` 导致的抽搐跳帧，延长检视窗口至 5.0–5.5 s 并错开各玩家冷却。

## 交付内容

| 路径 | 说明 |
|---|---|
| [`bin/csgo2cs2-gui.exe`](bin/csgo2cs2-gui.exe) | Windows 图形界面（推荐） |
| [`bin/csgo2cs2.exe`](bin/csgo2cs2.exe) | 命令行前端，支持自动查找模板、校验、统一日志 |
| [`bin/csgo2-engine.exe`](bin/csgo2-engine.exe) | 实际转换引擎（由 SOURCE:MVM 的 Go 实现构建） |
| [`docs/verification.md`](docs/verification.md) | 实际做过的测试、结果、哈希和未验证项 |
| [`source/`](source/) | 引擎、CLI、GUI 的完整源码与构建脚本 |
| [`THIRD_PARTY_NOTICES.md`](THIRD_PARTY_NOTICES.md) | 上游与第三方许可证说明 |

## 三个必须满足的前提

1. **源录像必须是 CS:GO 的未压缩 HL2DEMO `.dem`**（协议 3 或 4）。CS2 录像不能
   当输入；压缩包、`.dem.bz2` / `.zip` 需要先解压。
2. **准备一份较新的 CS2 `.dem` 当模板（donor）**。模板只提供当前版本 CS2 的实体
   字段结构、序列化器、实例基线和动画等资源，不会被修改。必须来自当前/较新的
   CS2 版本；如果 CS2 提示 demo 与游戏版本不兼容，请换一份用当前版本 CS2 录制的
   模板。
   - 最简单：启动 CS2，看完/下载一场比赛，在 CS2 的 `game\csgo\replays` 等回放
     目录中找到新生成的 `.dem`；或使用赛事平台/HLTV 下载的近期 CS2 `.dem`。
   - 模板最好是**和目标地图相同**的录像。程序会自动扫描常见 Steam 库、
     `game\csgo\replays`、`%APPDATA%\HLAE\source_mvm\demos\cs2` 等位置；
     也可以在界面中手动选择。
   - 工具 zip 不包含 CS2 模板录像；本次工作区另附一份当前
     `donor-dec24-dust2.dem`（2026-12-24 录制、`de_dust2`、`patchVersion=14202`）
     及来源说明 `donor-dec24-dust2.SOURCE.txt`。
3. **输出会被当作“同地图重放移植”**。`目标地图` 默认取源 HL2DEMO 头里的地图名。
   如果 CS2 没有这张图，或者你想把它放到另一张 CS2 地图上，请在界面里修改
   （如 `de_mirage`、`de_inferno`、`de_nuke`）；此时最好选用该地图的 CS2 模板，
   否则地图资源/对齐不保证。也可以写创意工坊附加 ID，但需要自己准备相应地图。

## 快速使用（图形界面）

1. 保持 `bin` 目录完整，双击 [`bin/csgo2cs2-gui.exe`](bin/csgo2cs2-gui.exe)。
2. `CS:GO 源录像`：点“选择…”，或拖入 `.dem`。程序会自动读取地图名并填好输出路径。
3. `CS2 模板录像`：点“选择…”选一份近期的 CS2 `.dem`；或点“自动查找”。
   留空直接开始也可以，CLI 会自动在常见目录里寻找。
4. 确认 `目标地图`；留空无效。默认与源录像相同。
5. 武器检视默认选“仅原始检视（推荐）”，建议保持勾选“转换后进行结构校验”。点击“开始转译”。
6. 完成后查看日志。引擎完整日志在输出文件旁的 `*.convert.log`。
7. 把输出 `.dem` 直接复制到 CS2 安装目录的 `game\csgo\`（本机实测路径：
   `D:\Program Files (x86)\Steam\steamapps\common\Counter-Strike Global Offensive\game\csgo\`）。
   在 CS2 控制台执行 `playdemo 文件名去掉.dem`，例如
   `vitality-vs-tyloo-dust2-cs2.dem` 对应 `playdemo vitality-vs-tyloo-dust2-cs2`。

> **`playdemo` 的命名陷阱（这次排障的根因）：** CS2 会取参数里**最后一个点**之前
> 的名字再补 `.dem`。所以 `playdemo foo.csgo2` 实际加载的是 `foo.dem`，不是
> `foo.csgo2.dem`；如果你目录里同时有原始 CS:GO `foo.dem`，就会得到
> `invalid demo header ID 'HL2DEMO', expecting 'PBDEMS2'`，看起来像成品坏了。
> 文件名不要有多余的点或空格：用 `foo-cs2.dem` + `playdemo foo-cs2`。
> 实测带空格的绝对路径也会被截断成 `D.dem`。0.1.2 起 GUI 默认输出名是
> `<原名>-cs2.dem`，CLI 成功时也会打印安全的 `playdemo` 命令。

GUI 使用 .NET Framework（建议 4.8，Windows 10/11 通常自带）。程序未签名，首次运行
Windows SmartScreen 可能提示；源码在 `source/` 中可自行审阅和重新编译。

## 命令行用法

在 `bin` 目录运行（或在任意位置写完整路径）：

```powershell
# 基本转换：模板可省略，省略时自动查找
.\csgo2cs2.exe convert -i "D:\demos\old_csgo.dem" `
    -d "D:\demos\new_cs2.dem" -o "D:\demos\converted.dem"

# 指定 CS2 安装根目录让程序自己找模板
.\csgo2cs2.exe convert -i "D:\demos\old_csgo.dem" -o "D:\demos\converted.dem" `
    --cs2-dir "C:\Program Files (x86)\Steam\steamapps\common\Counter-Strike Global Offensive"

# 只找模板
.\csgo2cs2.exe find-donor

# 另一张地图 + 创意工坊附加
.\csgo2cs2.exe convert -i old.dem -d cs2.dem -o out.dem -map de_mirage -addon 1234567890
```

常用选项：

| 选项 | 说明 |
|---|---|
| `-i, -input <file>` | CS:GO 源录像（必填） |
| `-o, -output <file>` | 输出 CS2 录像（必填） |
| `-d, -donor <file>` | CS2 模板录像；留空则自动查找 |
| `-map <name>` | 目标地图；默认是源录像头中的地图名 |
| `-addon <id>` | 可选：目标地图的 CS2 创意工坊附加 ID |
| `-cs2-dir <dir>` | CS2 安装根目录，辅助自动查找模板 |
| `-scene-file <json>` | 手动提供地图天空/环境配置；目标地图为 `de_dust2` 时自动内置，无需填写 |
| `-verify` / `-no-verify` | 转换后结构校验；默认开启 |
| `-force` | 允许覆盖已有输出（GUI 会在覆盖前询问） |
| `-log <file>` | 引擎日志位置；默认 `<输出>.convert.log` |
| `-round-start` / `-round-end` | **实验性**截取，见下 |

没有 `-verify` 时不会调用 demoinfocs v5 重新解析输出，速度会快一点。无论是否
校验，CLI 都会再次检查输出文件存在、非空且以 `PBDEMS2\0` 开头。

### 实验性回合计

`--round-start` / `--round-end` 不是比赛记分板上的回合号，而是录像中第 N 个
`RoundStart` 事件。带热身、`!restart`、重开或加时的旧录像会出现 1 秒片段、
跳号等问题，所以图形界面没有开放这个选项。正式转换请留空，导出完整录像后用
CS2 的 demo 控制条跳转。

## 模板（donor）为什么必须存在

CS2 的 PBDEMS2 录像里的实体更新是按**当前版本的字段路径、序列化索引和类 ID**
编码的，还依赖 `instancebaseline` 里的默认状态。CS:GO 用的是完全不同的 Source 1
sendtable/网络消息。转换器要：

1. 解析旧 HL2DEMO 中玩家、武器、弹道、击杀、投掷物等事件；
2. 从一份同代 CS2 录像中读出字段 schema、类表、默认基线、动画片段；
3. 用 CS2 的 protobuf 容器和位流重新合成实体更新、字符串表、事件、快照。

模板并不包含在转换结果的内容里；它提供的是“当前 CS2 版本的写法”。所以 CS2
更新后，旧模板可能生成解析器“能读”、但游戏不接受的演示文件。**更新模板是
用户侧的必要维护动作。**

## 输出包含 / 不包含什么

大致而言，转换器会重建或近似：

- 玩家位置、朝向、视角、生命值、队伍、金钱、武器/库存、部分动作状态；
- 武器开火、击杀事件、投掷物、爆炸、烟雾/燃烧区域、部分血迹和弹痕；
- 简单的回合事件、队伍分数和有限的 HUD 状态；
- 基于模板的当前 CS2 地图环境（局部/天空以源录像的地图和可用的附加配置为准）。

不会忠实保留：

- CS:GO 旧地图的几何/碰撞/材质与 CS2 新地图之间的差异；换地图时位置不会自动
  对齐到新地图（除了原地图与 CS2 同名地图的“近似重放”）；
- 语音、完整音频、观战/回放镜头、皮肤饰品、贴纸、喷漆、布娃娃、细粒度动画、
  所有粒子/光照/后处理；
- demo 的完整性/防篡改标记、竞技证据链或任何官方认可属性。

它也不适用于：把 CS2 demo 转回 CS:GO、转换非 CS 的 Source demo、或让 CS2
直接播放未转换的旧 demo。

## 实际验证了什么

详细记录、输入/输出哈希、日志摘要见 [`docs/verification.md`](docs/verification.md)。
概括：

- 引擎在 Windows 上编译成功；终端的 CLI 完成了参数解析、自动模板发现、真实
  转换和失败返回码测试。
- 两个公开 CS:GO 夹具，以一份 **2026-12-20 录制、`patchVersion=14202` 的
  CS2 `de_mirage` 模板**完成转换。`pc419-vs-chiefs-mirage.dem`（地图
  `de_mirage`）转换了**全片**：163,046 个 64 Hz 快照、约 80.3 MB；用
  demoinfocs-golang v5.3.0 重新解析 163,063 帧、184 次击杀，0 错误。
- 另一个 47 分钟夹具 `testgamedeouf.dem`（`de_inferno`，模板地图
  `de_mirage`）也完整转换成功：约 46.0 MB；v5 解析器重读 174,402 帧、
  177 次击杀，0 错误。它验证的是 schema 能重建/重读全片，不证明跨地图画面正确。
- **0.1.1 修复了自动查找 Steam 路径的遗漏**：补上各盘符的
  `Program Files (x86)\Steam`、`Program Files\Steam`。在用户实际安装中，修复后
  不传 `-d` 也能自动找到 `D:\Program Files (x86)\Steam\steamapps\common\Counter-Strike Global Offensive\game\csgo\spirit-vs-falcons-m3-dust2.dem`。
  用该机已有的 `vitality-vs-tyloo-m2-dust2.dem`（`de_dust2`）完成全片转换：
  209,540 个快照 tick、约 95.37 MB；v5 重新解析 209,559 帧、162 次击杀、0 错误
  （该机内 donor 为 `patchVersion=14165` 旧模板）。
- 再用一份 **2026-12-24 录制、`patchVersion=14202` 的 CS2 `de_dust2` 模板**
  转换同一用户录像的全片：约 87.34 MB；v5 重新解析 209,557 帧、162 次击杀、
  0 错误。这个成品和工作区另附的当前模板见 [`docs/verification.md`](docs/verification.md)。
- GUI 在 Windows 10 上实际启动，主窗口正常创建和关闭。
- **0.1.2：已在真实 CS2 1.42.0.2 里加载并播放**（2026-12-31，Windows 10，
  `ClientVersion=2000955`）。通过 `-netconport 54545 -insecure` 发出的
  `playdemo vitality-vs-tyloo-dust2-cs2` 让 CS2 进入 `de_dust2` 回放：加载
  `valve_demo_2`、生成 `de_dust2` 物理、出现地图、选手模型、第一人称武器和 HUD，
  时间轴由 00:10 前进到 00:26，并自动切换了视角；进程保持响应。截图见
  [`docs/cs2-playback-confirmed.png`](docs/cs2-playback-confirmed.png)。
- 我们**复现了之前的失败**：`playdemo vitality-vs-tyloo-m2-dust2.csgo2` 被 CS2
  解析成 `vitality-vs-tyloo-m2-dust2.dem`（磁盘上的原始 CS:GO 源录像），报
  `invalid demo header ID 'HL2DEMO', expecting 'PBDEMS2'`；把同一份成品改名为
  只含一个点的 `vitality-vs-tyloo-dust2-cs2.dem` 后用
  `playdemo vitality-vs-tyloo-dust2-cs2` 即可。带空格的绝对路径会被截成 `D.dem`。
- **尚未验证**：完整 54 分钟不中断看完、声音、所有回合与武器/投掷物、其他
  录像/模板/地图、长期稳定性、反作弊或线上服务器环境。已看到的视觉缺陷包括
  底部 HUD 回合数显示为 0；早期自动跳时间轴/掉落武器悬浮可能来自 TrueView，
  TrueView 关闭后的短时检查未见，但完整长片仍未确认。
- **0.1.3 修复了用户反馈的两项画面问题**（均在 CS2 1.42.0.2 实机截图验证）：
  1. **天空**：之前没传 `-map-scene-file`，天空盒 spawn group 没加载。CLI 现在为
     `de_dust2` 自动附带从 14202 donor 天空实体重建并核对了材质哈希的 scene JSON
     （`maps/prefabs/de_dust2/de_dust2_skybox`、`materials/skybox/sky_de_dust2.vmat`、
     相机 `[-8,-308,202]`/scale 16）。实机日志确认 `de_dust2_skybox` 已加载，
     截图恢复为正常蓝天。
  2. **人物不自然（默认/T-pose）**：14202 donor 的实际 pawn 字段是
     `m_nAnimationAlgorithm=2`、`m_nSerializePoseRecipeVersionAG2=65539`，而原
     转换器写死为 4 和 2，客户端没有正确求值姿态。引擎现在从 donor 捕获这两个
     字段并写入输出（失败时用上述 1.42 值兜底）。截图里 CT 已自然持枪瞄准，
     5 分钟后在隧道中跑动也正常。
- **0.1.4 修复第一视角固定/闪屏**：真实 CS2 里启用 TrueView 时，没有 usercmd 的
  合成 demo 镜头不跟随 `m_angEyeAngles`，且远端人物会周期性消失。v0.1.4 在
  输出 `DEM_FileHeader` 把 `patchVersion` 写成 donor 值减 1（14202 → 14201），
  CS2 `cl_demo_predict=1` 会自动判断版本不匹配并关闭 TrueView
  （日志：`Demo is version 14201, client is version 14202. TrueView is DISABLED as per cl_demo_predict=1`），
  走旧回放路径。实测镜头随源 yaw 转动，从 tick 7450 开始的连续 8 帧中队友持续
  可见，不再闪没。若播放 0.1.3 或更早生成的旧成品，先在控制台执行
  `cl_demo_predict 0` 再 `playdemo`；0.1.4 成品不需要这一步。
- **0.1.5 修复 CT 队友没有手部模型**：0.1.4 的 CT pawn 用了
  `CBodyComponent.m_MeshGroupMask=9`（“隐藏默认手套”的网格组），但转换输出并没有
  econ 手套物品，因此 CT 的手被藏掉后没有替代。14202 donor 里 `ctm_sas` 的默认
  手套网格组实际是 **5**（T 的 `tm_phoenix` 是 1）。0.1.5 把 CT 改为 5 后实机
  确认 CT 与 T 队友都恢复带手套的手部模型；截图 `docs/cs2-hands-fixed.png`
  （CT 特写）与 `docs/cs2-t-hands-fixed.png`（T）。转换器只还原默认手套外观，
  不含源玩家各自的手套皮肤数据。
- **0.1.6 修复武器错配/错误枪声/无瞄准镜/备弹/护甲/脚步**（详见
  [`docs/verification.md`](docs/verification.md) 的 0.1.6 节）：
  - 显式 `-d` 时 CLI 没传 `-cs2-dir`，引擎没读武器外观表；同时 donor baseline
    只取首个 FullPacket。结果 AWP→AK-47、SSG 08→刀，`FireBullets.weapon_id`
    也错，狙击枪没有瞄准镜遮罩。现在 CLI 自动探测 CS2 目录并传入，baseline
    合并整份 donor（武器类 15→44）。
  - 实机确认：37:25 的 DANK1NG 为 SSG 08 + 完整狙击镜，弹药 10/90；
    ZywOo 在 tick 35700 的活跃武器为 CWeaponAWP（8/30）。
  - 写入 `weapon.AmmoReserve()` 到 `m_pReserveAmmo`、`m_bHasHelmet` 到
    ItemServices；实机备弹 20/120 与底部护甲盾 100 可见。
  - 新增 `player_footstep` 事件（0.1.5 为 0 个，0.1.6 共 16,566 个）。
  - AG2 扫描从 6000 扩到 30000 tick（22→38 clips），C4/下包从 knife 类拆出、
    过滤碎片 clip、同武器状态切换延续相位。
- **0.1.7 恢复武器皮肤并真正写入声音事件**：
  - 0.1.6 把所有枪械的 `m_MeshGroupMask` 强制成 legacy body（2），CS2 的
    武器皮肤画在 HD body（1）上，导致肤色消失。改为 1 后实机 Glock-18 |
    黑色魅影 正常显示（`docs/cs2-skin-fixed.png`）；少数 legacy-only 皮肤
    仍可能需要逐皮肤选择。
  - 脚步声并不是由 `player_footstep` 游戏事件驱动的。0.1.7 改为发送真实
    CS2 **SOS 声音事件**（`CMsgSosStartSoundEvent` / net msg 208）：
    16,566 条脚步声（hash 4163677892）、132 条烟雾爆开（1665511289）、
    47 条 HE 爆炸（962330345），共 16,745 条；hash 与 packed 模板均从
    14202 donor 的同类事件对照得到。**听感需你实机确认**。
- **0.1.8 修正顶部回合时间与刀的检视**：
  - donor 的 `m_fRoundStartTime` 在整回合固定，等于**冰冻结束**的服务器
    时间。旧版在 RoundStart 和 RoundFreezetimeEnd 两次重置，开局长热身/冻结
    时顶部长期 `0:00`。0.1.8 改为按回合取 freeze=false 首帧时间并在回合切换
    时写一次；实机顶部 `2:56`→`2:45`、连续帧 `2:34`→`2:29` 正常递减。
  - CS:GO 的 `inspect_weapon` 是 POV 专用，GOTV 源录像没有检视输入，无法
    还原原始时刻。0.1.8 给静止持刀玩家（切刀 2 s 后、约每 10 s）合成
    `WPN_ANIMSTATE_INSPECT (1000)`，3 s 后回 IDLE；实机连续帧可见刀旋转。
    这是合成动作，不是源玩家真实检视记录。截图
    `docs/cs2-knife-inspect-sheet.jpg`。
- **0.1.9 全武器检视 + 闪光弹声 + 第 19 回合检查**：
  - 合成检视扩到刀/手枪/步枪/SMG/霰弹/机枪/狙击；排除 C4、Taser、手雷和
    CFlashbang。移动、开镜、开火/挥刀会取消检视。回读 16 个武器类出现
    INSPECT(1000) 状态，包含 SSG 08（第 19 回合 tick 146073）、AWP、Deagle、
    M4A1-S、AK、USP、Glock 等；刀检视有实机连续帧，枪械检视以状态验证为主。
  - 新增闪光弹爆炸 SOS 声（hash 1058408389，185 条）；总 SOS 16,930 条。
  - 第 19 回合（tick 142750–149562）：4 个击杀为 DANK1NG 的 SSG 08×2、
    SLOWLY 的 Desert Eagle、Spinx 的 M4A1；武器类/备弹/瞄准镜/回合计时
    （38:02 显示 1:04、比分 10:8、SSG 弹药 6/90）已核对，见图。

因此请把项目当作**可运行的实验性转换器 + 可继续开发的源码**，不是已经证明
“拖进去就能在 CS2 正常看完一整场”的成品。若你愿意实测，最有用的是：用同一
模板转换一个短片段，在 CS2 中 `playdemo`，把控制台报错和 `docs/verification.md`
里的结果对照反馈。

## 重新构建

需求：Windows 10/11 x64、Go 1.24+（本次用 1.27.5 编译）、.NET Framework 4.x
（`csc.exe`）、PowerShell 5+。修改图标才需要 Python + Pillow。

```powershell
# 若系统 PowerShell 禁止本地脚本：
powershell -NoProfile -ExecutionPolicy Bypass -File .\source\build.ps1
```

构建脚本做三件事：用 `-ldflags` 设置 protobuf 重名冲突策略后编译引擎；编译
`source/cli`；用系统 `csc.exe` 编译 WinForms GUI。若 `proxy.golang.org` 不通，
先设置 `GOPROXY`（例如 `https://goproxy.cn,direct`）。具体命令见
[`source/build.ps1`](source/build.ps1) 和 [`source/UPSTREAM.md`](source/UPSTREAM.md)。

## 已知限制 / 排错

- **“没有找到 CS2 模板录像”**：用界面上的“选择模板…”手动指定一份近期的 CS2
  `.dem`。你可以在 CS2 安装目录的 `game\csgo\` 或 `game\csgo\replays\` 下找
  `.dem`；不要指定 CS:GO 录像或本工具生成的输出。0.1.1 起自动查找也会检查
  `D:\Program Files (x86)\Steam` 这类非根目录的 Steam；该修复针对的实例是
  机器里已有 `game\csgo\spirit-vs-falcons-m3-dust2.dem`，而旧版自动查找没扫到。
- **`invalid demo header ID 'HL2DEMO', expecting 'PBDEMS2'`**：十有八九是
  `playdemo` 的命名/路径解析加载到了原始 CS:GO 文件，而不是本工具的
  `PBDEMS2` 输出。把成品放到 `game\csgo\` 并改成没有多余点和空格的名字
  （如 `vitality-vs-tyloo-dust2-cs2.dem`），再执行
  `playdemo vitality-vs-tyloo-dust2-cs2`；不要输入 `.csgo2` 或含空格的绝对路径。
- **`demo file 'D.dem' doesn't exist` / 只读取到 `D.dem`**：这是实测过的
  `playdemo` 带空格绝对路径截断问题。使用放入 `game\csgo\` 的简单文件名。
- **第一视角一直朝同一方向 / 人物每隔一会儿集体消失**：这是旧成品在
  `cl_demo_predict=1` 下启用 TrueView 的已知问题。0.1.4 成品已自动关闭 TrueView；
  播放旧成品时可手动执行 `cl_demo_predict 0` 再 `playdemo`。不要设置
  `cl_demo_predict 2`（会强制开启 TrueView，问题会回来）。
- **第一人称下看其他玩家没有手**：0.1.4 及更早的 CT mesh group 选错
  （`m_MeshGroupMask=9`，隐藏默认手套）；0.1.5 已改为 5，实机确认 CT/T 手部
  模型都存在。请使用 v0.1.5 重新转换生成的成品。
- **“CS2 demo produced 0 playable frames”**：先在 GUI 中取消任何回合范围（GUI
  本来就不提供）；若仍失败，可能是录像太新/太旧、地图名异常或热身结构特殊。
  换一个 CS:GO 录像确认是否与夹具类似。
- **CS2 提示 demo 与游戏版本不兼容**：通常说明模板对应旧 CS2 版本。换一份当前
  CS2 录制的近期的 `.dem` 当模板，重新转换。转换结果本身不保证跨版本。
- **能通过结构校验，但游戏内崩溃/黑屏/只有部分内容**：这是上游“重放移植”
  尚未验证的实机风险，不是结构校验能排除的；请保留报错日志和 `.convert.log`。
- **地图对不上/人物飘浮**：模板地图与目标地图不一致，或目标 CS2 地图改版导致
  坐标不再对应。请用同地图且版本接近的模板；本封装没有开放上游的高级对齐
  参数。
- **旧版 128 tick 或特殊服务器 demo**：上游转换器对节奏做了 64 Hz 重建；个别
  武器/道具/事件可能缺失。回合截取尤其不可靠，请完整转换。
- **其他地图天空仍为黑**：0.1.3 只内置了 `de_dust2` 的 scene JSON。其他官方地图
  可用 `-scene-file` 传入同类 JSON（字段示例见 `docs/verification.md`）；本工具
  暂不会自动从其他地图提取。AG2 字段修正对使用 14202 donor 的转换生效。
- **仍存在的 0.1.6 缺口**：烟雾/手雷的爆开声和投掷物轨迹未可靠修复；CS2 顶部
  队员条不显示护甲数字（底部数值/图标已恢复）；视角平滑插值未改；跳跃和
  地面接触、全部动作细节仍未逐帧验证；完整 54 分钟未看。脚步声事件已写入，
  但实际是客户端音效，未用录音验证听感。
- **0.1.7 后续缺口**：闪光弹等其他道具爆炸声、投掷物轨迹仍没有；视角平滑、
  跳跃落地未改；legacy-only 武器皮肤未逐项选择网格；脚步声/爆炸声已按
  donor 的 SOS 声音 hash 写入输出，但是否听得见未录音验证。另：用
  `--round-start/-round-end` 截取的短片段缺少头像表，CS2 会报
  `sv_reliableavatardata` 并退出；请用完整转换验证。
- **0.1.8 后续缺口**：同上；刀的检视是合成的，并非源录像的精确检视时刻。
  顶部计时若仍觉得不对，请给出时间轴位置与期望值，可能是源热身阶段的计时
  语义差异。
- **0.1.9 后续缺口**：枪械检视动画还是合成调度，未逐把实机录屏；其他旧缺口
  同上（投掷物轨迹、视角平滑、跳跃落地、legacy-only 皮肤等）。

## 上游与致敬

- SOURCE:MVM（MIT）——`FilmmakerDemoCsgoPortGo/` 与其 PR #221：
  <https://github.com/Wockstajit/SourceMVM/pull/221>
- demoinfocs-golang v3 / v5：<https://github.com/markus-wa/demoinfocs-golang>
- CS:GO 测试夹具来源：<https://github.com/saul/demofile>
- CS2 公开模板夹具（仅本地验证使用）：
  <https://github.com/pnxenopoulos/awpy-fixtures/releases>
- Dec 2026 `de_dust2` / `de_mirage` 模板来源：
  <https://github.com/SomeVincentZyuMaths/cs2-return-to-inferno-7-demos-7-matches-2026-12-20-to-24/releases/tag/demos-2026-12-20-to-24>

完整许可证见 [`licenses/`](licenses/) 与 [`THIRD_PARTY_NOTICES.md`](THIRD_PARTY_NOTICES.md)。
