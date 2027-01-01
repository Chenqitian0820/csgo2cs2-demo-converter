# 验证记录（2026-12-31）

本文件只记录实际执行过的检查。较早的结果汇总只表示解析器/文件级验证；**0.1.2
阶段已经在用户的 CS2 1.42.0.2 中实际加载并播放最终成品**，详见“0.1.2 实机复测
与命名根因”一节。

## 环境

- Windows 10 x64（10.0.19045），工作目录位于普通用户目录。
- 实机测试的 CS2 安装：`D:\Program Files (x86)\Steam\steamapps\common\Counter-Strike Global Offensive`；
  `game\csgo\steam.inf` 为 `ClientVersion=2000955`、`PatchVersion=1.42.0.2`、
  `VersionDate=Dec 16 2026`。2026-12-31 晚间实际启动并进行过播放测试。
- 初版检查时只扫描了常见的 Steam 目录；后来根据用户截图确认 CS2 实际装在
  `D:\Program Files (x86)\Steam\steamapps\common\Counter-Strike Global Offensive`
  （文件时间戳到 2026-12-18），所以初版自动发现没有覆盖到它。详见“0.1.1 修复”。
  `cua.getCapabilities()` 无法连接桌面服务，所以没有进行自动化的点击式 GUI 走查
  （只做了下面列出的窗口级检查）。
- Go 1.27.5 windows/amd64（可移植工具链，模块经 `goproxy.cn` 获取）。
- .NET Framework 4.x `csc.exe`（编译 WinForms GUI）。
- 验证使用的 CS2 解析器：`github.com/markus-wa/demoinfocs-golang/v5` v5.3.0。
- 转换引擎来自 SOURCE:MVM `FilmmakerDemoCsgoPortGo/`，快照提交
  `9bf030e9e11fd49ed867da1768ea2aae0fc599ca`，并应用了
  [`../source/UPSTREAM.md`](../source/UPSTREAM.md) 中列出的两处修改
  （回合计数、protobuf 冲突的链接参数）。

## 测试夹具

工具 zip 不包含这些较大的完整夹具；它们只用于本地验证。当前工作区另外保留了
`donor-dec24-dust2.dem`（见下）以及用它转出的成品 `vitality-vs-tyloo-dust2-cs2.dem`
（工作区旧名 `vitality-vs-tyloo-m2-dust2.csgo2.dem` 已改名，内容相同）。

| 角色 | 文件 | 大小 | SHA-256 | 来源 |
|---|---|---:|---|---|
| CS:GO 源（128 tick 旧录像） | `pc419-vs-chiefs-mirage.dem` | 159,927,097 | `63c734037e03dddca939f69df68dead5e40f358affb6cf38d6000a1d8dcd7f85` | [`saul/demofile`](https://github.com/saul/demofile) 的 `test-demos.zip` |
| CS:GO 源（长录像） | `testgamedeouf.dem` | 109,752,463 | `0d312f5db2491359530e4d6149314c6e2b8e69f7b8f0ee2fc2f72a48e347e12d` | 同上 |
| 当前 CS2 模板（donor） | `donor-dec20-mirage.dem` | 137,708,552 | `98a71775b07106eb0ce0f7cd452a1f72df8748943c709334cc2085b7499739df` | [`SomeVincentZyuMaths` 的 2026-12-20～24 公开发布](https://github.com/SomeVincentZyuMaths/cs2-return-to-inferno-7-demos-7-matches-2026-12-20-to-24/releases/tag/demos-2026-12-20-to-24) 中 `003860635859153846298_1024425111.dem.bz2` |
| 用户环境的 CS:GO 源 | `vitality-vs-tyloo-m2-dust2.dem` | 335,650,405 | `5f4615866851875d193edaa212e246e450b8b774c4528a7ee27b9b672014cd7e` | 用户的 `csgo legacy\csgo` 录像（公开赛 Dust2） |
| 2026-12-24 CS2 模板（donor） | `donor-dec24-dust2.dem` | 153,014,059 | `cc7e021b286c544691d4e58aeffe549cd558bbf3ce2d4e562e328c418a521025` | 同一 2026-12-20～24 发布中的 `003861403681194770589_0927041913.dem.bz2` |

当前模板的压缩包 SHA-256（与发布页一致）：
`816b34b552750c4691a3c857beac56233f53ba675fb89b6bb70ccae0a6e5b4ba`。解压后
是 `PBDEMS2\0`，头部 `patchVersion=14202`、`buildNum=10955`、`mapName=de_mirage`。
发布 README 写明录制/回放使用 14202 客户端。

2026-12-24 的 `de_dust2` 模板（工作区随附的 `donor-dec24-dust2.dem`）来自同一个
发布：压缩包 `003861403681194770589_0927041913.dem.bz2` 大小 100,460,732 B，
SHA-256 `515898a73c06f8af7ae17e44aa2238095f90e1edbcf9aa89f5ab47b76a7099d3`；
解压后是 `PBDEMS2\0`，`patchVersion=14202`、`buildNum=10955`、`mapName=de_dust2`。
用户机器原有的 `game\csgo\spirit-vs-falcons-m3-dust2.dem`（589,311,777 B）也是
`PBDEMS2`，但头部是较旧的 `patchVersion=14165`、`buildNum=10772`、`de_dust2`。

另外还用 2026-07 的 `valve-de_mirage-472514809.dem`（84 MB，
`patchVersion=14169`，SHA-256
`2e0a4f9aa257af9d8e2c934dcbd6cb6a8c48483c264904ecc27218dd7d360506`）做过对照
转换，也能通过同样的 v5 结构校验。这不能说明跨版本兼容，只说明该快照对这两个
模板版本都能生成可解析的输出。

## 结果汇总

| # | 配置 | 转换引擎结果 | 输出大小 | v5 重新解析结果 |
|---|---|---|---:|---|
| 1 | `pc419` 全片 → 14202 `de_mirage` donor | `ok=true`，163,046 快照 tick，2547.6 s | 80,326,704 B (80.33 MB) | **PASSED**：163,063 帧、184 击杀、0 错误 |
| 2 | `testgamedeouf` 全片 → 14202 `de_mirage` donor，目标地图沿用 `de_inferno` | `ok=true`，174,385 快照 tick，2724.8 s | 46,032,435 B (46.03 MB) | **PASSED**：174,402 帧、177 击杀、0 错误 |
| 3 | `pc419` 实验性 RoundStart #1 → 14202 donor | `ok=true`，1,646 快照 tick，25.7 s | 849,708 B (0.85 MB) | **PASSED**：1,663 帧、1 击杀、0 错误 |
| 4 | 用户 `vitality-vs-tyloo`（`de_dust2`）全片 → 0.1.1 自动找到的机器内 14165 `de_dust2` donor | `ok=true`，209,540 快照 tick，3274.1 s | 95,367,487 B (95.37 MB) | **PASSED**：209,559 帧、162 击杀、0 错误 |
| 5 | 同一用户录像全片 → 14202 `de_dust2` donor（工作区成品） | `ok=true`，209,540 快照 tick，3274.1 s | 87,342,755 B (87.34 MB) | **PASSED**：209,557 帧、162 击杀、0 错误 |

说明：

- “快照 tick”是引擎 JSON 的 `ticks`（64 Hz 时间轴的帧数）；v5 的 FrameDone 计数
  会比它略多（包括 signon 等帧），所以两个数字不相等是预期的。
- 第 1、2 项的完整引擎日志没有随包分发；按文末复现命令可重新生成。第 2 项的
  目标地图是源录像的 `de_inferno`，模板地图是 `de_mirage`。结构校验不检查
  “地图资源是否对齐/好看”，
  这项仅证明当前 donor 的 schema 能完整合成并重读全片。
- 每项转换均使用 `--verify`；本机实测耗时（墙钟）分别约 18.7 秒、20.1 秒、0.6 秒，
  包含解析旧录像、合成和 v5 校验。硬件/负载不同，耗时仅作参考。
- 第 3 项是历史结构测试的 RoundStart 片段（849,708 B，SHA-256
  `89bd10564f19772243e832cd5aa11f172ba37c70b8d15903e2cb99842d2e48e8`；
  `mapName=de_mirage`、`patchVersion=14202`）。它在 0.1.3 的天空/姿态修复前生成，
  已不再随 0.1.3 发布，避免误当作当前效果样本。
- 第 4、5 项的墙钟耗时约 59.5 秒和 34.9 秒（0.1.1 CLI，包含检验）。第 4 项
  是在修复路径扫描后，GUI 用户的典型流程：不传 `-d`，CLI 从 D 盘安装目录自动
  找到 `spirit-vs-falcons-m3-dust2.dem`，全片转出并通过检验。第 5 项是用工作区
  随附的 14202 dust2 donor 重转的成品，PBDEMS2 头部
  `mapName=de_dust2`、`patchVersion=14202`、`buildNum=10955`、`serverStartTick=4806`。
- 输出 `.dem` 彼此不是逐字节确定的：同一输入重复转换可能因 Go map 迭代等产生
  不同哈希，但大小/帧数/校验结果相同。

全片输出哈希（用于本次记录核实）：

- 第 1 项：`452960cf56478d3e2fd41f04e4f4806a746bc99c20524b7073e84071988dd073`
- 第 2 项：`4a4f94dd587f51064c9f5cc5c39af2d4ce59d1c2a51561cb874f226fe8b988ba`
- 第 3 项：`89bd10564f19772243e832cd5aa11f172ba37c70b8d15903e2cb99842d2e48e8`
- 第 5 项（工作区成品）：`c0e95ef9b75ffd1519daeedbd6461531cfb0655db3ce94d1be6765adcfac1374`

## 0.1.1 修复：自动发现漏掉非根目录 Steam

- 现象：用户截图显示，`D:\Program Files (x86)\Steam\steamapps\common\csgo legacy\csgo\vitality-vs-tyloo-m2-dust2.dem`
  选作源录像、donor 栏留空时，GUI 报“没有找到 CS2 模板录像”。
- 根因：`source/cli/main.go` 的 `steamRoots()` 只添加了每个盘符的
  `Steam`、`SteamLibrary`、`Games\Steam` 等路径，漏了
  `X:\Program Files (x86)\Steam` 和 `X:\Program Files\Steam`。该机器的 CS2
  实际就在前者，且 `game\csgo\spirit-vs-falcons-m3-dust2.dem` 是一份可用的
  本地 `PBDEMS2` 模板。
- 修复：为 C–Z 每个盘符增加这两个 Steam 根目录；`csgo2cs2.exe` 版本升到 0.1.1。
  引擎与 GUI 二进制没有行为改动，没有改转换算法。
- 复测：不传 `--cs2-dir`，`find-donor --input <用户源>` 成功返回该机器内
  `game\csgo\spirit-vs-falcons-m3-dust2.dem`；不传 `-d` 的完整转换成功（上表
  第 4 项）。另用工作区 2026-12-24 的 14202 `de_dust2` donor 重转同一源，得到
  上表第 5 项的成品。

## 0.1.2 实机复测与命名根因（2026-12-31 晚）

**根因不是成品损坏，而是 `playdemo` 的文件名解析。**

- 用户机器 `game\csgo\` 里同时有原始 CS:GO 源录像
  `vitality-vs-tyloo-m2-dust2.dem`（`HL2DEMO`）和转换后的
  `vitality-vs-tyloo-m2-dust2.csgo2.dem`（`PBDEMS2`）。此前回复让用户输入
  `playdemo vitality-vs-tyloo-m2-dust2.csgo2`；CS2 会取**最后一个点之前**的名字
  再补 `.dem`，实际请求的是 `vitality-vs-tyloo-m2-dust2.dem`，于是报：
  `ReadDemoHeader: ... has invalid demo header ID 'HL2DEMO', expecting 'PBDEMS2'`。
  用 netconsole 重复该命令，得到逐字一致的报错（`Requesting playback of
  'vitality-vs-tyloo-m2-dust2.dem'`）。
- 另一个实测：`playdemo "D:\...\vitality-vs-tyloo-m2-dust2.csgo2.dem"`（带空格
  的绝对路径）被截成 `D.dem`，报 `demo file 'D.dem' doesn't exist`。
- **可用命令**（2026-12-31 在本机 CS2 1.42.0.2 实测）：把成品以只含一个点、
  不含空格的名称放进 `game\csgo\`，例如
  `vitality-vs-tyloo-dust2-cs2.dem`，然后执行
  `playdemo vitality-vs-tyloo-dust2-cs2`。

实机启动方式（为程序化发送控制台命令）：`steam.exe -applaunch 730 -insecure
-netconport 54545 -console -condebug -novid`，然后向 `127.0.0.1:54545` 发送命令。
`playdemo vitality-vs-tyloo-dust2-cs2` 的 CS2 日志与观察：

- `Requesting playback of 'vitality-vs-tyloo-dust2-cs2.dem'`；
  `demo file version 'valve_demo_2'`；`CL: CCreateGameClientJob creating client
  connection to 'vitality-vs-tyloo-dust2-cs2.dem'`；`Host activate: Playing Demo
  (vitality-vs-tyloo-dust2-cs2.dem)`；进入 `[1: de_dust2 | main lump | mapload]`；
  `CL: CNetworkGameClient::OnSwitchLoopModeFinished( game : success )`。
- 截图 [`cs2-playback-confirmed.png`](cs2-playback-confirmed.png) 显示 `de_dust2`
  的出生点、选手模型、第一人称格洛克/USP、武器 HUD、比分 0:0、时间轴 00:26；
  另一张实机截图显示时间轴 00:10、POV 为 dupreeh，之后自动切换到 DANK1NG。
- 进程在连续观察期间保持响应（约 1 分钟后仍在播放，WorkingSet 约 4.1–4.2 GB）；
  控制台里没有 `HL2DEMO`/`PBDEMS2`/解析失败错误。
- 画面仍不完整：部分视角天空是黑色；底部 HUD 回合数一直显示 0；回放中曾出现
  自动跳时间轴到 demo tick 8866、123984；播放 32 分钟后可看到刀和选手，但控制
  时间轴的文本仍为“回合: 0”。这些是“重放移植”的视觉/状态近似，不影响已证实的
  可加载、可进入地图并可播放。
- 0.1.2 代码改动：GUI 默认输出名从 `<原名>.csgo2.dem` 改为 `<原名>-cs2.dem`；
  CLI 版本升到 0.1.2，成功时打印安全的 `playdemo` 用法并警告多余点号/空格；
  测试片段曾改名为 `pc419-mirage-round1-test.dem`（该旧效果样本已在 0.1.3
  停止随包分发）；README 更正了播放说明。

## 0.1.3 实机修复：天空与 AG2 人物姿态

用户反馈“人物不自然、天空颜色不对”。这两项都是 0.1.2 输出的真实缺陷，已在
2026-12-31 晚用 CS2 1.42.0.2 复现、修复并在游戏内验证。

### 天空：黑天空是因为从未加载天空盒

- 原转换器只有在给出 `-map-scene-file`（或 `-map-sky`）时才把天空材质、
  `CEnvSky`、`CSkyCamera` 和天空盒 spawn group 写进输出；我们的 CLI 0.1.0–0.1.2
  没有传，所以世界只有主 spawn group，天空渲染为纯黑。
- 用 demoinfocs v5 读取 14202 `de_dust2` donor 的运行中实体：有 3 个 `CEnvSky`
  （`m_hSkyMaterial` 均为 `10717300823282212679`，tint 白，brightness 1）、
  1 个 `CSkyCamera`（`origin=[-8,-308,202]`、`scale=16`、fog disabled）；另外用
  引擎调试输出读到 donor 天空盒 world group 的 worldname 为
  `maps/prefabs/de_dust2/de_dust2_skybox`。
- 从 CS2 的 VPK 资源列表里找到并计算 `resourceID`：
  `materials/skybox/sky_de_dust2.vmat` 的哈希正好等于 `10717300823282212679`。
  把这份天空/相机/skybox 配置做成 `de_dust2-scene.json` 交给上游的
  `-map-scene-file` 后，输出增加了 `CEnvSky`/`CSkyCamera` 实体和第二个 spawn
  group。实机日志出现：
  `[SpawnGroup] CL: [2: maps/prefabs/de_dust2/de_dust2_skybox | main lump | mapload]:
  AsyncLoadSpawnGroup -- spawn group already loaded`；截图
  [`cs2-sky-confirmed.png`](cs2-sky-confirmed.png) 显示正常蓝天、云和户外光照，
  不再黑屏。
- 0.1.3 的 CLI 内置这份 `de_dust2` 配置：目标地图为 `de_dust2` 且未给
  `-scene-file` 时自动写入临时 JSON 并传 `-map-scene-file`。最初把它写到
  `%TEMP%` 遇到 `Access is denied`，已改为写到**输出文件同目录**并自动清理。
  `-scene-file <json>` 可手动覆盖；其他地图暂时仍不会自动补天空。

### 人物姿态：AG2 字段和真实 donor 不一致

- 对一个真实运行中的 14202 donor 玩家 pawn 读取字段：
  `CBodyComponent.m_nAnimationAlgorithm = 2`、
  `CBodyComponent.m_nSerializePoseRecipeVersionAG2 = 65539 (0x10003)`。
  原转换器在 main.go 写死 `m_nAnimationAlgorithm=4`、在 ag2_replay.go 写死
  `m_nSerializePoseRecipeVersionAG2=2`。所以即使 AG2 clip 库成功提取（实测
  donor 有 60 slots / 22 clips / 847 frames），客户端也没有按多出来的姿态
  动态数据正确求值，人物显示为默认/T 式姿态。
- 0.1.3 把两个字段改为**从 donor 的存活 pawn 实际捕获**（`ag2MotionBank` 新增
  `animAlgorithm`、`poseVersion`，缓存版本升为 2），捕获不到时用 14202 实测值
  2 / 65539 兜底。用修正后的输出实机检查：CT 模型会自然持 USP/格洛克瞄准，
  不再是双臂外张的默认姿态；时间轴 05:40 在 B 洞的 T 模型跑动也正常。截图
  [`cs2-playback-confirmed.png`](cs2-playback-confirmed.png)（重拍）、
  [`cs2-sky-confirmed.png`](cs2-sky-confirmed.png)。
- 追加探针对 `final-full-v3.dem` 读到的字段恢复为
  `m_nAnimationAlgorithm=2`、`m_nSerializePoseRecipeVersionAG2=65539`、graph id
  不变（`9785864542908430973`），64 个 topology 属性仍可读。

### 0.1.3 最终成品与实机记录

- 用 0.1.3 CLI（不传 `-scene-file`，验证自动天空）重新全片转换用户源录像：
  输出 `vitality-vs-tyloo-dust2-cs2.dem`，87,365,120 B，SHA-256
  `43eb7b4537053addd22fecd6f865fd0a3b7b814161f58e25cc09dcad8f39cb8c`；
  v5 重新解析 **209,557 帧、162 击杀、0 错误**。输出头部仍为
  `PBDEMS2`、`mapName=de_dust2`、`patchVersion=14202`、`buildNum=10955`。
- 实机测试里，`playdemo vitality-vs-tyloo-dust2-cs2-v3`（文件在
  `game\csgo`）在 1.42.0.2 加载成功；截图显示打全武器的 CT 自然瞄准、
  T 方持手枪的 POV、5:40 隧道里跑动的 T，以及带蓝天的地图和持烟 POV。
  测试期间 cs2.exe 持续响应，无致命错误。测试后已正常 `quit`。
- 仍未消除的移植缺陷：底部 HUD “回合” 仍固定为 0；相机自动跳时间轴
  （demo tick 8866 / 123984 等）；有掉落武器悬浮在地面（T 出生点可见）。
  没有完整看完全部 54 分钟、声音、全部武器/投掷物、其他地图。

## 0.1.4 实机修复：TrueView 把第一视角锁住并造成闪屏

用户又反馈：第一视角人物视线一直朝同一方向；播放中一直闪屏。经 CS2 1.42.0.2
实机检查，这是 CS2 的 TrueView 回放与“没有 usercmd 的合成 demo”不兼容造成的。

- 复现 1（镜头）：`cl_demo_predict` 默认是 1，日志显示 TrueView active。用
  demoinfocs 读输出，DANK1NG 的 `m_angEyeAngles` yaw 在 tick 5000 是 -14.47°、
  tick 8000 是 -26.57°。但在 CS2 内暂停并用 `demo_goto 5000` / `demo_goto 8000`
  截屏，两个 tick 的画面和镜头方向完全相同，`cl_showpos` 的 `ang` 为
  `0.00 0.00 0.00`。
- 复现 2（闪屏）：以约 0.45 秒间隔连续截 6 秒（00:02–00:12），队友模型在帧
  1–3 可见、帧 4 全部消失、5–8 又出现、9–10 又消失、11–12 又出现；HUD 和
  主视角武器仍在。日志里反复出现
  `TrueView found no newly executed command for slot 0 ... last executed command 0`。
- 根因：转换器从不生成 `DEM_Usercmd` / 客户端 usercmd 流，TrueView 重放预测
  没有输入可重放，导致镜头角度不被驱动，并在预测状态间来回跳变使人物瞬隐。
- 验证性修复（不改画面数据）：在控制台把 `cl_demo_predict 0`（默认 1）后重载
  同一个 v0.1.3 文件。日志不再有 TrueView；`demo_goto 5000` 与 `8000` 的镜头
  方向明显不同；从 tick 5000 恢复播放后连续 8 帧截图里所有队友一直可见；
  tick 7450 起的连续 8 帧也能看到镜头随源 yaw 转向且人物没有闪烁。
- 永久修复：v0.1.4 引擎在写 `DEM_FileHeader` 时把 `patchVersion` 写成 donor 值
  减 1（14202 → 14201）。CS2 在 `cl_demo_predict=1` 下看到 demo 版本与客户端
  14202 不一致，自动选择旧回放模式。实机日志逐字为：
  `Demo is version 14201, client is version 14202.  TrueView is DISABLED as per
  cl_demo_predict=1`；右上角显示 `实况回放：禁用 - 旧回放`。用户无需再手动
  输入 `cl_demo_predict 0`。头部版本只影响该回放模式，实测 1.42.0.2 正常加载
  demo、加载地图、显示 HUD；v5 仍通过 209,557 帧/162 击杀/0 错误校验。
- 0.1.4 最终成品：`vitality-vs-tyloo-dust2-cs2.dem`，87,349,896 B，SHA-256
  `fda37a34b463ee113072a1542c979d1a0c875cfcd4e763a56259da79544e616f`；
  PBDEMS2 头部 `patchVersion=14201`（donor 14202 减 1）、`de_dust2`。
- 实机证据：重载最终文件（`cl_demo_predict` 为默认 1）后，右上角显示
  “实况回放: 禁用 - 旧回放”，镜头 yaw 从 tick 5000 到 8000 明显转动；
  连续帧图 [`cs2-trueview-fix-sheet.jpg`](cs2-trueview-fix-sheet.jpg) 中
  tick 7450 起 8 帧内镜头连续转向，队友持续可见，没有早期“全部消失”的帧。
  该图是 2560×1440 连续截图缩小到 640×360 的 4×2 拼图，1–8 为时间顺序。
- 仍未验证：v0.1.3 中观察到的自动跳时间轴、悬浮掉落武器是否也随 TrueView
  关闭而消失（短时 TrueView-off 检查未见），完整 54 分钟观看、声音、全部
  武器和投掷物仍没测；HUD 回合数仍显示 0（由上游 “m_totalRoundsPlayed” 缺失，
  与 TrueView 无关）。原录像开头约 100 秒是源 CS:GO 的热身，DANK1NG 本人也
  基本站桩不动；这是源录像内容，不是镜头卡死。

## 0.1.5 实机修复：CT 队友没有手部模型

用户反馈第一视角下看其他玩家没有手。放大 0.1.4 截图可确认：CT 队友的前臂在
袖口处直接结束，手枪悬空，没有手套/手；T 队友的手套是正常的（见
`cs2-t-hands-fixed.png` 里 Spinx 持刀的手）。

- 根因是 CT pawn 的 `CBodyComponent.m_MeshGroupMask` 用了 **9**。在这份 14202
  donor 里，所有 CT `ctm_sas` 的默认手套网格组是 **5**；mask 9 对应带自定义
  手套时“隐藏默认手套”的分组（需配合 econ 手套物品）。而本转换器不生成
  `m_EconGloves`/econ 手套数据，于是 CS2 把默认手套藏掉后也没有替代手套，
  整只手消失。T 的 mask 1 是正确的（14202 donor 全部 T 为 1），所以 T 手正常。
- mask 证据（demoinfocs v5 读 `CCSPlayerPawn`）：
  - 14202 donor（`donor-dec24-dust2.dem`）：5 个 CT 全为 `mask=5`、`model=
    16117112829760262417` (`agents/models/ctm_sas/ctm_sas.vmdl`)；5 个 T 全为
    `mask=1`、`model=14379379687539722497` (`tm_phoenix`)。
  - 14165 的旧 donor 里 CT 同时存在 5 和 9、T 同时存在 1 和 2（不同手套
    状态）；之前把 CT 固定成 9 就是问题来源。
  - v0.1.4 输出：T `mask=1`、CT `mask=9`；v0.1.5 修成 CT `mask=5`。
- 修复：`source/engine/main.go` 的 `setPawnTeam` 把 CT 的 `m_MeshGroupMask`
  从 9 改成 5（T 保持 1；14140/14141 的 legacy 分支不动）。重新构建并全片转换；
  验证仍为 209,557 帧、162 击杀、0 错误。
- 实机（CS2 1.42.0.2，`cl_demo_predict` 为默认 1）：v0.1.5 成品加载后，右上角
  仍显示 `实况回放：禁用 - 旧回放`（0.1.4 的 TrueView 修复有效）；用
  `spec_player DANK1NG` 回 CT 起始点，01:18 截图中三个 CT 队友均可见深色战术
  手套握住武器，`cs2-hands-fixed.png` 是同一帧的局部放大图。T 方用 Spinx POV
  确认队友的深色手套也在（`cs2-t-hands-fixed.png`）；0.1.4 的连续帧
  `cs2-trueview-fix-sheet.jpg` 也已用 0.1.5 重拍（镜头仍连续转向、人物不闪没）。
  `cs2-playback-confirmed.png` 同样换成了 0.1.5 的 CT 持枪图。
- 0.1.5 最终成品：`vitality-vs-tyloo-dust2-cs2.dem`，87,901,917 B，SHA-256
  `7ca3902e34a48059d8ac6bd1f6f5bf9f66efcce30cd9076ebe57caa7b23742f2`；
  头部 `patchVersion=14201`（donor 14202 减 1）、`de_dust2`。
- 仍未验证：完整 54 分钟、声音、全部武器/投掷物、HUD 回合数（仍为 0）、
  其他地图。转换器只能显示各队默认手套外观，不会恢复源录像中玩家自己的手套
  皮肤/印花，因为合成 pawn 没有 econ 手套物品数据。

## 0.1.6：武器/弹匣/护甲/脚步与动作库

用户反馈了多项画面、声音与道具问题。本轮找到并修复了其中几条根因，也明确了
哪些仍是上游移植的缺口。

### 武器错配、错误枪声、无瞄准镜、物品栏异常：两个根因

1. **显式指定 `-d` 时 CLI 没有把 CS2 安装目录传给引擎。** 引擎只有在拿到
   `-cs2-dir` 时才读 `game\csgo` 的武器外观表 `appearance.models`，并给 donor
   没出现过的武器建合成 baseline；未读数时只有 15 个硬编码/真实武器类可用。
   CLI 的自动发现原先只在省略 `-d` 时运行，所以我们的发布命令和 GUI 的
   显式 donor 转换都没有传，导致 `CWeaponAWP`、`CWeaponSSG08`、`CWeaponM4A1`
   等缺失，`csgoEquipToCs2Class` 静默回退：**AWP→CAK47、SSG 08→CKnife**，
   其他步枪也会落到 AK-47/手枪类。
   - 武器类错 → 第一人称武器模型错、HUD 物品栏图标/弹匣类型错；
   - `FireBullets.weapon_id` 用的是同一个回退后的 definition → 枪声也错
     （所以出现 SSG 08 显示成刀、声音像沙鹰）；
   - 狙击枪没有正确的 sniper subclass → 只有 FOV 放大，没有瞄准镜遮罩。
   - 修复：CLI 0.1.6 无论是否传 `-d` 都自动探测 CS2 目录（`CSGO2_CS2_DIR`、
     Steam 根目录/库目录），并传递 `-cs2-dir`；转换时打印 `CS2 目录: ...`。
2. **donor baseline 只读第一个 FullPacket。** `loadDonorSchema` 原来在拿到首个
   FullPacket 后立刻 break；`instancebaseline` 是在新实体类出现时才逐步加入的，
   所以连 donor 自己用过的 `CWeaponSSG08`（实测活跃 4612 tick）等也没有
   baseline。现在会遍历整个 donor，并合并所有 FullPacket / StringTables 的
   `instancebaseline` 条目。带 `-cs2-dir` 后武器 baseline 类从 15 个变为 44 个
   （含 CWeaponAWP、CWeaponSSG08、CWeaponM4A1Silencer、CWeaponGalilAR、
   CWeaponFamas、Negev、所有手枪/投掷物/装备等）。

- 实测（demoinfocs v5 读 `final-v6.dem`）：
  - tick 143700：DANK1NG 活跃武器 `CWeaponSSG08`，`SSG 08`，弹匣/备弹 10/90；
  - tick 35700：ZywOo 活跃武器 `CWeaponAWP`，`AWP`，弹匣/备弹 8/30。
- 实机（CS2 1.42.0.2，`cl_demo_predict=1`）：用 `demo_goto 143700`（时间轴
  37:25）在 DANK1NG 的 POV 中看到 **SSG 08 的完整狙击镜遮罩**（准星/黑圈），
  右下弹药为 `10 90`；截图 `cs2-ssg-scope-fixed.png`。瞄准镜遮罩随正确的
  狙击枪类一起恢复（开镜 FOV 之前就有）。AWP 由上面的类探针和同一机制确认。
- **弹匣/备弹**：`m_iClip1` 本来已有 +1 编码；真正漏的是备弹。`readWeaponSnap`
  新增 `weaponReserve = weapon.AmmoReserve()`，在 `syncWeapon` 写
  `m_pReserveAmmo.0000`（按类的数组字段路径 [字段索引, 0]）。v5 回读：
  USP-S 12/24、Glock-18 20/120、AWP 8/30、SSG 08 10/90；实机 00:04 的
  Glock 显示 20/120（`cs2-ammo-fixed.png`）。
- **护甲/头盔**：`playerSnap.helmet` 原来抓到了但从未写入；现在写
  `m_pItemServices.m_bHasHelmet`（初始和变化时）。回读输出玩家有
  `helmet=true`、`armor=100/88` 等；实机底部 HUD 恢复显示护甲盾牌 100
  （`cs2-armor-hud-fixed.png`）。CS2 顶部队员条本身不画护甲数字，这一条
  只能修好数据/底部 HUD，不能改变 CS2 顶栏布局。

### 脚步声

上游没有注册 `events3.Footstep`，输出里一个 `player_footstep` 都没有。0.1.6
新增把源 `Footstep` 转成 CS2 `player_footstep` 事件（userid 为对应 slot）。
用 demoinfocs v5 统计 `final-v6.dem`：**16,566 个 Footstep 事件（0.1.5 为 0）**；
另有 47 个 HeExplode、132 个 SmokeStart。脚步声事件已实际写进 demo；是否能
听到由客户端音效决定，我无法通过截图验证听感。**手雷/烟雾弹的爆开声和
投掷物轨迹本轮没有可靠修复**；烟雾/手雷 projectile 与 TEExplosion 仍沿用
上游实现，需继续排查。

### 动作库（走路抽搐、下蹲像下包、跳跃等）

- `extractDonorAG2Bank` 原来在 6000 tick 就停（约 94 秒），只采到 22 个 clip
  （847 帧）：没有 `rifle/walk`、`rifle/run_fwd`、`rifle/run_side`、
  `rifle/run_back`、`rifle/crouch_*`、`rifle/air`。步枪移动会回退到
  `pistol/run_*`。现在扫描 30000 tick，得到 **38 clips / 1345 帧**，覆盖
  rifle/pistol/knife/grenade/c4 的 idle/walk/run_fwd/run_side/run_back/
  crouch_idle/crouch_move/air（部分稀有状态仍回退）。
- `CC4` 以前被归到 `knife` 类，贴着 C4 的“下包/持包”动作于是被当成
  `knife/crouch_idle` 给其他刀类使用。现在 `CC4` 单独归为 `c4` 类，
  `CWeaponTaser` 归 `pistol`，下包动画不再污染普通下蹲；同时丢弃 1–7 帧的
  过渡碎片（如 `c4/crouch_move frames=2`），避免循环抖动。
- 状态切换时不再一律把 phase 归零：同一武器类别内按归一化相位延续
  （walk↔run↔idle/air），减少阈值来回跨时“一抽一抽”。AG2 cache 版本
  升到 4，首次转换会重建缓存。
- 这些修改对“下蹲=下包动作”、步枪走路抖动、跳跃时的 air 姿态有直接针对性；
  本轮只检查了 clip 覆盖与代表性截图，**没有逐帧看完整场**。视角平滑插值
  沿用上游 `source_motion.go` 的实现，本轮没有改；跳跃悬空/落地生硬也
  没有从根上解决。

### 0.1.6 最终成品

- `vitality-vs-tyloo-dust2-cs2.dem`，97,915,296 B，SHA-256
  `778cd81d8a9f08b9e34fc5445e9c6abe8992474c83f2df6a1580d10f436d0201`；
  头部 `patchVersion=14201`（14202 donor 减 1）、`de_dust2`。
- 全片转换 35.7 s（含全新 AG2 扫描）；验证：209,557 帧、162 击杀、0 错误。
- 实机加载正常，右上角仍为“实况回放: 禁用 - 旧回放”；37:25 截图见
  `cs2-ssg-scope-fixed.png`。
- 本轮仍未解决/未验证：烟雾/手雷爆开声和投掷物轨迹；顶栏护甲数字（CS2
  顶栏本身不显示）；视角转动平滑度；跳跃与地面接触；全部 31 回合完整观看；
  其他地图/模板。物品栏图标大部分随武器类修复，但未逐项核对所有道具。

## 0.1.7：武器皮肤恢复 + 真正的脚步声/爆炸声消息

用户实机反馈：0.1.6 仍然没有脚步声，而且武器皮肤也没有了。

### 皮肤消失：武器身体网格被全部强制成 legacy

- 0.1.6 之前 `recordedWeaponMesh` 对所有 CS:GO 时代的枪械定义都返回
  `1<<1`（legacy body），认为要保留旧几何。CS2 的实时武器皮肤画在 **HD
  body（bit 0）** 上。14202 donor 中真实玩家的 `m_MeshGroupMask` 也说明
  这一点：Glock-18、USP-S 是 1，P250 是 2（随皮肤不同的 preferred mesh）。
- 对照验证：只把 `recordedWeaponMesh` 的返回值从 2 改为 1、其余不变，重转
  后实机 POV 的 Glock-18 | 黑色魅影 从“裸底板色”变为完整的粉蓝涂装
  （截图 `cs2-skin-fixed.png`，POV dupreeh）；0.1.6 的 mask 2 则为未上
  色状态。0.1.7 采用 HD body（mask 1）；刀/投掷物仍是全 1 不变。
- 注意：CS2 有少数 finish 需要 legacy mesh（`use_legacy_model`）。本轮没有
  从游戏商品数据逐皮肤读取该标记，因此这些 legacy-only 皮肤在 0.1.7 里
  可能仍不对；但通用皮肤已从“全部消失”恢复为可见。CS:GO 时代皮肤
  黑色魅影在 mask 1 下实测正常。

### 脚步声仍然没有：需要的是 SOS 声音事件，不是 player_footstep 游戏事件

- 0.1.6 只转发了 legacy `player_footstep` 游戏事件；CS2 的真实原生脚步
  声音走 **`CMsgSosStartSoundEvent`（`GE_SosStartSoundEvent`，net msg
  208）**。游戏事件几乎只在跳跃/落地时触发，不能驱动跑步脚步声。
- 用 demoinfocs v5 自定义 net-message 处理统计 14202 donor：共 19,649 条
  SOS 声音、215 个 hash。按“source entity 是玩家 pawn 且玩家速度 >60”
  聚合后，最高频的 hash 集合稳定来自脚步（例如 4163677892，2,676 次，
  全部来自移动中的 pawn，平均速度约 225 u/s）。这些 hash 的 packed params
  是 30 字节模板，x/y/z 三个 float 在偏移 7/11/15；donor 例子验证位置与
  玩家坐标一致（z 略低）。
- 0.1.7 在每条源 `Footstep` 发生处发一条 SOS：hash 4163677892，模板来自
  donor，把 x/y/z 换成该源玩家脚部位置，`SourceEntityIndex` 设为我们
  的 pawn 实体索引（101+slot），并赋递增 guid/seed。
- 同样从 donor 的 `HeExplode`/`SmokeStart` 同 tick 声音中识别出：
  - HE 爆炸 hash **962330345**（39 个 HeExplode 事件全部匹配，该 hash 全 donor 共 46 次）；
  - 烟雾弹爆开 hash **1665511289**（70 个 SmokeStart 与 70 次完全一一对应）。
  0.1.7 在每个 HE/烟雾 detonation 发对应的 SOS，并把 packed params 的
  x/y/z 换成 detonation.position；`SourceEntityIndex` 尝试取我们的已创建
  projectile 实体索引。
- 输出中实测（v5 自定义 handler 计数）：**16,745 条 SOS** =
  16,566 脚步 + 132 烟雾 + 47 HE；没有其他 hash。结构校验仍通过
  （209,557 帧 / 162 击杀 / 0 错误）；CS2 加载 v0.1.7 无相关报错。
- **听感未验证**：这里无法录音/听音频；SOS 的消息类型、hash 与位置字段
  来自真实 donor 对照，但最终是否听得见需要你在实机确认。0.1.6 的
  `player_footstep` 事件仍保留（约占 16,566 条，用于跳/落地等旧逻辑）。

### 0.1.7 最终成品与旁注

- `vitality-vs-tyloo-dust2-cs2.dem`，98,186,709 B，SHA-256
  `03116f7d43232d7912ddef237ff9af610246d9c6e403df33463831542ec56d54`；
  头部 `patchVersion=14201`、`de_dust2`；验证通过。
- 本轮回归测试中意外发现：用 `--round-start 1 --round-end 1` 生成的 1.6 s
  短片段缺少头像数据，CS2 会报
  `sv_reliableavatardata: fatal error -- Cannot read required default image
  file 'avatars/default.png'` 并退回主菜单。正式全片包含头像表，不受影响；
  **请勿用回合截取片段做游戏验证**，这个问题留待后续修复。
- 仍未解决（同 0.1.6）：手雷/烟雾以外的爆开声（闪光弹等）、投掷物轨迹；
  顶栏护甲数字；视角平滑；跳跃落地；完整 54 分钟观看。少量 legacy-only
  皮肤可能仍需逐皮肤 mesh 选择。

## 0.1.8：回合时钟对齐 + 刀的检视动作

用户反馈：没有刀的检视动作；最顶端回合时间显示错误。

### 最顶端回合时间

- donor 的真实字段规律（`CCSGameRulesProxy.m_pGameRules.*`）：
  `m_fRoundStartTime` 在整回合内**保持不变**，并且等于**冰冻期结束**的
  服务器时间；冰冻期刚开始时它甚至是在未来的时间。`m_iRoundTime` 为
  回合时长（115 s，从冰冻结束起算）。实测 donor 在 freeze=true 时
  `m_fRoundStartTime=207.33`，之后进入 freeze=false 仍为 207.33。
- 0.1.7 在同一回合里先把 `m_fRoundStartTime` 写成 RoundStart 的当前时间，
  又在 `RoundFreezetimeEnd` 时重写成当前时间；本录像的开局热身/冻结极长
  （RoundStart 在源 7.0/8.6/9.6 s，首个真实 `RoundFreezetimeEnd` 在 191.4 s），
  顶部计时因此在开局长时间显示 0:00，之后起点也跟着冻结边界漂移。
- 0.1.8 在解析完成后做一次按 `roundNum` 分组的后处理：每回合从捕获到的
  `freeze` 标记找到**第一个 freeze=false 的输出帧**，把它的服务器时间
  （`serverTick0+frame` 的 1/64 s）作为该回合的 `m_fRoundStartTime`；
  在回合切换时一次写入，之后不再因 freeze 变化重置。这样与 donor 的
  “起点 = 冰冻结束、整回合固定”一致。
- 回读 `final-v8.dem`：tick 5000/9000/11000 冻结期间 start 均为 259.484；
  tick 12000–14000 解冻后仍为 259.484；tick 16000 下一回合冻结 start
  332.078，解冻后不变。和 donor 的字段规律相同。
- 实机：00:08 顶部显示 `2:56`，00:19 显示 `2:45`，连续帧里 `2:34` →
  `2:33` → `2:32` → `2:31` → `2:30` → `2:29` 正常递减；解冻后按
  `m_iRoundTime=115` 继续倒计时。截图见 `cs2-knife-inspect-sheet.jpg` 顶部。

### 刀的检视动作

- CS:GO 的 `inspect_weapon` 是 **POV 专用**事件（demoinfocs 文档；我们的
  源录像来自 HLTV/GOTV），GOTV 源流里没有客户端 `+lookatweapon` 输入，无法
  知道原玩家真实检视时刻。因此这里只能做**合成检视**，不是还原原动作。
- 0.1.8 在输出循环中：当前武器是 `CKnife`、玩家存活、不在拆包、未挥刀且
  速度 <20 u/s 时，切到刀后 2 s 起触发一次检视，之后每隔约 10 s 可再次触发；
  通过 `m_iWeaponGameplayAnimState` 写入
  `WPN_ANIMSTATE_INSPECT (1000)`（CS2 WeaponGameplayAnimState 枚举）并写
  `m_flWeaponGameplayAnimStateTimestamp=tick/64`；3 s 后写回
  `WPN_ANIMSTATE_IDLE (50)`，避免状态常驻。
- 实机：`spec_player Freeman`（手上为刀）连续 8 帧（约 0.3 s 间隔）中，刀从
  竖直→倾斜→斜向→水平旋转，确认检视动画生效（`cs2-knife-inspect-sheet.jpg`）。
  该图同时可见顶部计时递减。检视是合成动作；原录像中玩家检视的具体时机不可
  恢复。

### 0.1.8 最终成品

- `vitality-vs-tyloo-dust2-cs2.dem`，98,185,705 B，SHA-256
  `374c831bae4a8d9ea655a3c7bf8f287fff5ba98d55f01dbb0c4c86d45d42d9ec`；
  头部 `patchVersion=14201`、`de_dust2`；验证 209,557 帧 / 162 击杀 / 0 错误。
- 仍遗留：legacy-only 皮肤、闪光弹等其他爆炸声、投掷物轨迹、视角平滑、
  跳跃落地、完整 54 分钟观看；`--round-start` 短片段的头像缺失问题尚未修。
- 若顶部计时仍觉得不对，请告知具体时间轴位置（例如 03:21 应显示多少），
  可能是源录像热身阶段本身的计时语义差异。

## 0.1.9：全武器检视、闪光弹 SOS 声与第 19 回合专项检查

用户反馈：部分武器检视仍存在问题，并在修复基础上着重优化第 19 回合。

### 全武器检视

- 0.1.8 只给 `CKnife` 做了合成检视；0.1.9 扩展到所有可检视武器：刀、手枪、
  步枪、SMG、霰弹枪、机枪、狙击枪。排除：C4、CPlantedC4、Taser、所有
  `*Grenade` 以及 **CFlashbang**（第一版通用化时 Flashbang 也被写入了 1000，
  回读发现后已排除；最终 v9verify 中 CFlashbang 的 inspect 计数为 0）。
- 条件：存活、静止（速度 <20）、未开镜、未拆包、没有当前帧开火/挥刀、
  距上次开火 >2 s、切到该武器 >2 s；进入检视后写
  `m_iWeaponGameplayAnimState=1000`，枪 3 s、狙击 4 s 后写回 50（IDLE）；
  之后 10 s 冷却；移动/开镜会立即写回 IDLE，开火/挥刀时让攻击状态优先并
  取消检视。
- 输出回读（v5）：状态 1000 在以下 16 个类出现：
  CAK47、CDEagle、CKnife、CWeaponAWP、CWeaponFamas、CWeaponFiveSeven、
  CWeaponGalilAR、CWeaponGlock、CWeaponHKP2000、CWeaponM4A1、
  CWeaponM4A1Silencer、CWeaponMP9、CWeaponP250、CWeaponSSG08、
  CWeaponTec9、CWeaponUSPSilencer（+ 其它实际出场武器）。
- 第 19 回合窗口内读到大量 `inspect start`：CKnife、CDEagle、
  CWeaponM4A1Silencer、CAK47、CWeaponGlock、**CWeaponSSG08（tick 146073）** 等。
  刀检视已有 0.1.8 的实机连续帧；枪械检视本轮用状态输出验证，未逐把武器
  实机录屏确认动画观感。

### 闪光弹爆炸声

- 由 donor 的 `FlashExplode` 同 tick SOS 对照：**hash 1058408389**（65 个
  FlashExplode 对应 65 条，无歧义）。0.1.9 在 `tf.detonations` 的
  `CFlashbangProjectile` 分支追加 SOS 声音事件（模板位置字段同样在
  偏移 7/11/15 替换）。
- `final-v9.dem` 回读：SOS 共 **16,930** 条 = 16,566 脚步 + 185 闪光弹
  + 132 烟雾 + 47 HE；与前版相比多出的 185 条即闪光弹。

### 第 19 回合专项（tick 142750–149562，约 37:10–38:56）

- 回合窗口由 `m_bFreezePeriod` 和 `m_totalRoundsPlayed` 回读：这一回合的
  冻结结束于 tick 142750（37:10），`m_fRoundStartTime=2305.5625`；第 19
  回合记分板此前为 10:8；下一回合从 tick 149562 开始。
- 击杀（verify log）：143763 DANK1NG→ZywOo SSG 08 HS；144199 SLOWLY→dupreeh
  Desert Eagle HS；145071 DANK1NG→apEX SSG 08 HS；146886 Spinx→SLOWLY
  M4A1 HS。为这四项确认了武器类：tick 143700 DANK1NG 活跃武器
  `CWeaponSSG08`、弹匣/备弹 10/90；tick 148506 Spinx 为
  `CWeaponM4A1Silencer`、20/78。
- 实机 38:02（跳转到 tick 146073）：顶部显示比分 10:8、回合计时 **1:04**
  （由冻结结束 37:10 计数 115 s 推得约 1:03–1:04），DANK1NG 手持 SSG 08、
  弹药 6/90、无镜；截图 `cs2-round19-ssg-timer.png`。此前同一回合 37:25
  的截图显示 SSG 开镜遮罩与 10/90。该回合的 SSG 检视开始 tick 146073
  亦由 `v9verify` 读到（CWeaponSSG08）。
- 回合 19 的皮肤（HD 网格）、SSG 瞄准镜、备弹、脚步/爆炸 SOS、检视条件
  均已按本轮新逻辑覆盖；没有单独改变该回合的地图光影/几何。

### 0.1.9 最终成品

- `vitality-vs-tyloo-dust2-cs2.dem`，98,232,859 B，SHA-256
  `0e44483e01c6a71f23b99da299b0ee423b92e009a8a88465b1294bd70c3ce2df`；
  头部 `patchVersion=14201`、`de_dust2`；验证 209,557 帧 / 162 击杀 / 0 错误。
- 仍遗留：视角平滑、跳跃落地、投掷物轨迹、legacy-only 皮肤逐项网格、
  完整 54 分钟观看；枪械检视未逐把实机观察；检视仍是合成动作。

## 具体做过的检查

1. **构建**：`source/build.ps1` 编译通过；产物为 `bin/csgo2-engine.exe`、
   `bin/csgo2cs2.exe`、`bin/csgo2cs2-gui.exe` 和图标。最终二进制 SHA-256：
   - `csgo2-engine.exe`: `d58beeb315d04e9c7e3ef76cb29d03ddd6f78646af1969ccc624e3a86ddfac46`
   - `csgo2cs2.exe`: `512b9819b77602a631c97c98044fc5e7feba56f5ee611923dd28c1f91902a708`
   - `csgo2cs2-gui.exe`: `4e87c5d794ae98b3bcfa13442865f2ba313875fa2398494e4213763434169a67`
2. **CLI 参数与错误处理**：`csgo2cs2.exe --help`、`version` 返回 0；把 CS2 donor
   错误地当作 `-i` 输入时会返回非 0 并给出中文原因。`convert` 缺少必需参数时
   返回 1；完全不带参数时返回 2 并显示用法。
3. **CLI 自动模板发现**：初版在 `.research` 夹具目录中，`find-donor --input`
   找到 14202 donor；`convert` 不传 `-d`、只传 `--cs2-dir` 时选择了它并完成
   第 3 项。0.1.1 修复后，不传 `--cs2-dir` 也能从 D 盘
   `Program Files (x86)\Steam` 找到机器内的 14165 donor，并完成第 4 项的全片
   自动转换。
4. **GUI 启动**：用 `Start-Process` 启动最终的 `csgo2cs2-gui.exe`，进程保持运行、
   `MainWindowHandle` 非零，窗口标题为 `CS:GO → CS2 Demo 转译器`；随后
   `CloseMainWindow()` 正常退出（退出码 0）。没有自动点击 UI 控件。
5. **上游自带测试**：上游 `go test ./...` 在本快照会因 demoinfocs v3 与 v5 的
   protobuf 全局注册重名而在 `init` 阶段 panic；因此没有把上游测试当作通过项。
   交付的引擎已用 `-ldflags` 将冲突策略设为 `ignore`（仅链接时，不改模块源码），
   测试文件未随源码复制。详见 `source/UPSTREAM.md`。
6. **源录像头读取**：CLI 与 GUI 均用 HL2DEMO 头的固定偏移读取地图名；两个夹具
   的偏移结果分别为 `de_mirage`、`de_inferno`，与 v3 探针一致。
7. **0.1.2 文件名提示**：用 `.diag/test-bad.csgo2.dem` 实测，CLI 会警告文件名含
   多余点并给出安全改名；用 `test-good-cs2.dem` 时会打印正确的
   `playdemo test-good-cs2`。两者转换本身都成功，说明成品数据与文件名无关。

## 已验证与剩余边界

- **已在实机确认**：工作区成品（14202 `de_dust2` 模板，头部
  `patchVersion=14202 / buildNum=10955`）在 CS2 1.42.0.2 中按正确文件名加载、
  进入 `de_dust2` 并实际播放；截图和日志见上。它不再只是“解析器通过”。
- **仍未确认**：完整 54 分钟不中断看完、声音、拖动时间轴/跳转到任意 tick 的
  稳定性、长期稳定性、所有回合/武器/投掷物、其他模板/地图/客户端版本；第 4 项
  的旧 14165 模板输出仍只做了结构校验。
- 不同 CPU 架构、Windows 11、其他 DPI/缩放、非简体中文系统下的 GUI 外观；没有
  实际鼠标点击测试 GUI 的选择文件、取消、覆盖确认等交互。
- 所有皮肤/武器、所有投掷物/爆炸/血迹、HUD、长期稳定性、反作弊/线上服务器、
  联机/录制再回放。
- 真实比赛中的每个回合和每张地图；第 2 项的目标地图与模板地图不同，结果只做了
  解析验证，不证明画面/碰撞正确。
- 0.1.3 已修复蓝天和默认姿态两项（见上）；仍存在的重放缺陷：底部 HUD 回合数
  显示 0、自动跳时间轴、掉落武器悬浮、曾观察到 32 分钟附近视角穿进角色模型。
  这些是重放移植的近似与缺失，不是文件名问题。

## 后续可做的验证

1. 用 0.1.3 重新转换别的 CS:GO 录像（配 14202 或更新 donor）并把结果放到
   `game\csgo\` 用简单文件名试播；如果游戏判定版本不兼容，用当前 CS2 自己录制/
   下载的新 `.dem` 作模板重新转换。
2. 在游戏控制台看是否报 `PBDEMS2`、实体/基线、schema 或类 ID 相关错误；记录
   客户端版本号、`patchVersion`（若可见）和完整控制台错误。
3. 依次试验：只有玩家/静态视角能否加载 → 第一回合片段 → 整场。
   每一步都保留对应的 `.convert.log`，这是排查上游字段映射问题最有用的材料。

## 复现命令

```powershell
# 当前 14202 模板的全片转换（先在当前目录放好夹具和模板）
.\bin\csgo2cs2.exe convert `
  -i .\pc419-vs-chiefs-mirage.dem `
  -d .\donor-dec20-mirage.dem `
  -o .\pc419-full-dec20.csgo2.dem --force
```

完整转换会保留结构校验日志；当前模板和夹具需按上表取得。

0.1.2 重新生成最终成品的命令（不传 donor，自动发现 D 盘 Steam 里的模板）：

```powershell
# 0.1.1/0.1.2：不传 -d 时的用户场景（自动发现 D 盘 CS2 安装里的 donor）
.\bin\csgo2cs2.exe convert `
  -i "D:\Program Files (x86)\Steam\steamapps\common\csgo legacy\csgo\vitality-vs-tyloo-m2-dust2.dem" `
  -o .\vitality-vs-tyloo-dust2-cs2.dem --force
```

测试引用：

- `saul/demofile`：<https://github.com/saul/demofile>（`demos/download.sh`）
- `SomeVincentZyuMaths` 2026-12 发布：
  <https://github.com/SomeVincentZyuMaths/cs2-return-to-inferno-7-demos-7-matches-2026-12-20-to-24/releases/tag/demos-2026-12-20-to-24>
- `awpy-fixtures`：<https://github.com/pnxenopoulos/awpy-fixtures/releases>
- SOURCE:MVM PR #221：<https://github.com/Wockstajit/SourceMVM/pull/221>
