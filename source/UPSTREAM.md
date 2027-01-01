# 0.1.18 更新（仅 GUI）

新增 `compactgui/`：Go 本机窗口启动器、嵌入式精简页面、Windows 文件对话框、转换 CLI 进程绑定及 Windows 图标资源。原 WinForms 程序保留为备用。核心引擎与 CLI 仍为 0.1.17。见 [修改报告](../docs/changes-0.1.18.md)。

---

# 0.1.17 更新

新增消音器状态捕获、武器实体增量同步与快照验证；按原始物品定义区分共用网络类的 M4A1-S/M4A4、USP-S/P2000、MP5-SD/MP7。见 [修复报告](../docs/changes-0.1.17.md)。

---

# 0.1.16 更新

修复 14160/14165 等早期模板烟雾字节编码为 varuint8 时的兼容判断，保留 fixed8 支持；增加按原始落点计算的原生同地图局部遮挡体素重投影及编解码、几何与独立快照测试。见 [修复报告](../docs/changes-0.1.16.md)。

# 0.1.15 更新

新增按 CS:GO 烟雾生命周期近似生成现代 CS2 累计体积 journal 的实现，保留完整快照中的烟雾数据。新增源/成品数据比对及烟雾生命周期测试。Windows 引擎和 CLI 重新编译，GUI 保持原样。见 [修复报告](../docs/changes-0.1.15.md)。

# 0.1.14 更新

添加定期及回合边界 DEM_FullPacket 快照，缓存实体字段、动态数组及实体生命周期，调整同 tick 的 delta/full packet 布局；增加从独立中间快照恢复的回归测试。见 [修复报告](../docs/changes-0.1.14.md)。

# 0.1.13 更新

修复 Source 2 原生结算状态及 MVP 事件，纠正武器 subclass token 与 econ attribute manager 归属。见 [修复报告](../docs/changes-0.1.13.md)。后续内容为历史记录。

# 0.1.12 更新

本版本针对传入的 0.1.11 源码进一步修复，并重新编译引擎和 CLI。见 [修复报告](../docs/changes-0.1.12.md)。以下内容是历史记录。

# 上游来源与本项目修改

## 上游快照

- 仓库：<https://github.com/Wockstajit/SourceMVM>
- `main` 提交：`9bf030e9e11fd49ed867da1768ea2aae0fc599ca`（2026-12-31 抓取）
- 源目录：`FilmmakerDemoCsgoPortGo/`
- 引入方式：功能来自 PR #221（合并提交
  `741076dc7bfc1b165c11ed697ff36190d3f0ca25`）。PR 正文与合并说明都注明
  “in game not checked / Not verified in game”。
- 许可证：MIT，版权行 “Copyright (c) 2021 advancedfx.org /
  Copyright (c) 2026 Wockstajit (SOURCE:MVM)”。

`source/engine/` 复制了该目录的全部非测试 `.go` 文件和 `go.mod` / `go.sum`。
上游 `*_test.go` 未复制：上游同时导入 demoinfocs v3 与 v5 的 protobuf 生成包，
而测试二进制在 `go test` 初始化阶段会因全局 protobuf 文件/类型重名直接 panic；
上游自己的测试在当前快照里也无法运行。本项目只使用普通构建，并在链接时把
`protobuf/reflect/protoregistry.conflictPolicy` 设为 `ignore`，避开同一个初始化
冲突（见 `source/build.ps1`）。这不是理想的长期方案，升级依赖时应优先消除
双版本 protobuf 命名空间冲突。

## 本项目对引擎源码的修改

1. `main.go` 的 `parseCsgoDemo`：`curRound` 现在按录像里实际出现的
   `RoundStart` 事件递增（`roundEvents`），不再用
   `GameState().TotalRoundsPlayed()+1`。
   - 原因：在带热身/重开/`round_restart` 的旧 CS:GO 录像（例如公开夹具
     `pc419-vs-chiefs-mirage.dem`）里，`TotalRoundsPlayed()` 会从 2、3 开始或者
     在重开后回零，使上游的 `--round-start 1` / `--round-end 1` 选出 0 帧。
   - 注意：回合截取仍是**实验性**的，编号等于第 N 个 `RoundStart` 事件，
     不等同于比赛记分板上的第 N 回合；图形界面没有开放这个选项。
2. 构建方式：使用 `-trimpath -ldflags "-s -w -X
   google.golang.org/protobuf/reflect/protoregistry.conflictPolicy=ignore"`。
   这样运行时不再需要 `GOLANG_PROTOBUF_REGISTRATION_CONFLICT` 环境变量，也不会
   刷出数百行冲突警告。
3. **AG2 姿态字段（0.1.3）**：`ag2_replay.go` 的 `ag2MotionBank` 增加
   `animAlgorithm`、`poseVersion`。`extractDonorAG2Bank` 从 donor 存活 pawn 的
   `CBodyComponent.m_nAnimationAlgorithm` 与
   `CBodyComponent.m_nSerializePoseRecipeVersionAG2` 读取实际值（并写入缓存，
   `ag2CacheVersion=2`）；spawn 不再写死 `m_nAnimationAlgorithm=4` 与
   `m_nSerializePoseRecipeVersionAG2=2`，而是使用捕获值，缺失时用 14202 donor
   实测值 `2` / `65539` 兜底。上游原值会让实机人物停在默认/T 式姿态。
4. `main.go` 增加 `CSGO2CS2_DEBUG` 环境变量诊断输出（donor 天空盒 worldname、
   AG2 字段与 clip 统计）；未设置时无行为变化。
5. `probe.go` 的 Steam 自动发现由 CLI 封装修复（见下），引擎里的 donor 自动
   发现逻辑没有改。
6. **TrueView 兼容（0.1.4）**：`main.go` 写 `DEM_FileHeader` 时把
   `PatchVersion` 设为 donor 值减 1（如 14202 → 14201）。本移植不含 usercmd 流，
   CS2 在 `cl_demo_predict=1` 且版本相等时启用 TrueView，导致第一视角不跟随
   `m_angEyeAngles`、远端 pawn 周期性消失；版本不同则 CS2 自动走旧回放。
   实测日志：`Demo is version 14201, client is version 14202. TrueView is
   DISABLED as per cl_demo_predict=1`。这是对 demo 头元数据的刻意处理，不是
  转换 schema 版本错误。
7. **CT 手部模型（0.1.5）**：`main.go` 的 `setPawnTeam` 把 CT 的
   `CBodyComponent.m_MeshGroupMask` 从 9 改成 5（T 保持 1）。14202 donor 的
   `ctm_sas` 默认手套分组是 5；9 是带自定义手套时的“隐藏默认手套”分组，
   而本移植没有 econ 手套物品，会令 CT 整只手不可见。旧 14165 donor 里 5/9
   和 1/2 会随是否戴手套而混合出现，不能照搬。
8. **baseline 全量收集（0.1.6）**：`schema.go` 的 `loadDonorSchema` 去掉了
   “拿到第一个 FullPacket 就 break”，并对后续 `DEM_FullPacket` 和
   `DEM_StringTables` 的 `instancebaseline` 做并集。`instancebaseline` 是随
   新类逐步添加的；原来只取首包时，donor 中实际用过的 `CWeaponSSG08` 等
   也没有 baseline，武器映射便回退成 AK-47/刀。实测武器 baseline 类 15→44。
9. **武器外观与 `-cs2-dir`（0.1.6）**：`main.go` 只有拿到 `-cs2-dir` 才调用
   `loadWeaponAppearance`；未读时合成 baseline 循环的 `modelPath` 对绝大多数
   武器为空，跳过合成。CLI 0.1.6 在显式 `-d` 时也会自动探测并传入
   `-cs2-dir`，并在转换输出中打印 `CS2 目录`。
10. **备弹/头盔（0.1.6）**：`main.go` 读 `weapon.AmmoReserve()` 并写
    `m_pReserveAmmo` 的第 0 个数组元素（路径 [字段索引, 0]）；
    `playerSnap.helmet` 现在写入 `m_pItemServices.m_bHasHelmet`。
11. **脚步声（0.1.6）**：新增 `events3.Footstep` → `player_footstep`
    事件转发（`userid` 为 slot）。输出中测得 16,566 个 Footstep 事件
    （0.1.5 为 0）。
12. **AG2 动作库（0.1.6）**：`ag2_replay.go` 的扫描上限 22000 且曾在
    6000 tick 停在 22 clips；现在扫 30000 tick，得到 38 clips / 1345 帧
    （rifle 的 walk/run_fwd/run_side/run_back/crouch_idle/crouch_move/air）。
    `CC4` 单独归 `c4` 类（原与 knife 共用导致下包动画污染普通下蹲），
    `CWeaponTaser` 归 pistol；丢弃 <8 帧的过渡碎片；同武器类别的状态切换
   按归一化比例延续 phase；AG2 cache 版本 4。
13. **武器皮肤网格（0.1.7）**：`weaponmesh.go` 的 `recordedWeaponMesh` 对
    CS:GO 时代枪械定义从 `1<<1`（legacy body）改为 `1`（HD body）。CS2 在
    HD body 上画皮肤；0.1.6 的 blanket legacy mask 使所有枪皮肤呈未上色
    底板。对照实机：Glock-18 | 黑色魅影 mask2 无色、mask1 正常。14202 donor
    真实 pawn 的 Glock/USP 也是 mask1，P250 为 mask2（逐 skin 可能有差异；
    `use_legacy_model` 表尚未读取）。
14. **SOS 声音事件（0.1.7）**：`main.go` 的 `tickFrame` 新增
    `footsteps []footstepSound`，源 `events3.Footstep` 记录 slot 与脚部
    位置；输出时发 `CMsgSosStartSoundEvent`（net msg
    `EBaseGameEvents_GE_SosStartSoundEvent` 208）。使用 14202 donor 的
    SOS 模板：脚步 hash 4163677892、HE 962330345、烟雾 1665511289；
    packed params 30 字节模板的 x/y/z 在 7/11/15 偏移替换。HE/烟雾在
    `tf.detonations` 循环里追加。实测输出 16,745 条 SOS（16566/47/132）。
    0.1.6 的 `player_footstep` 游戏事件保留，但它不驱动 CS2 原生脚步声。
15. **回合时钟（0.1.8）**：`main.go` 按 `roundNum` 分组后处理 `frames`，取
    每回合首个 `freeze=false` 帧的服务器时间（`serverTick0+frame`）/64 作为
    该回合 `m_fRoundStartTime`；只在回合切换时写入，不再在 freeze 结束重置。
    这与 14202 donor 的字段规律一致（整回合固定、初始指向冰冻结束）。同时
    移除上一版在 RoundStart 用 `+FreezeTime()` 估算起点、冻结结束又重写的
    做法。
16. **刀的检视（0.1.8）**：源 GOTV 无 `inspect_weapon`（POV-only），
    `main.go` 输出循环对静止、存活、非拆包、非挥刀的 `CKnife` 玩家合成
    `m_iWeaponGameplayAnimState=1000`（INSPECT）/ 3 s 后 `50`（IDLE），
    时间戳 tick/64；切刀 2 s 后首触发，之后约 10 s 可再次触发。使用
    CS2 `WeaponGameplayAnimState` 枚举值（INSPECT 1000、IDLE 50）。
17. **全武器合成检视 + 闪光弹声（0.1.9）**：检视从 CKnife 扩到全部可检视
    武器（排除 C4、Taser、Grenade、CFlashbang）；开火/挥刀/移动/开镜会取消，
    刚开火 2 s 内不触发。输出回读 16 个武器类出现状态 1000。闪光弹爆炸
    SOS hash `1058408389`，packed 模板位置偏移同前，加到
    `CFlashbangProjectile` detonation 分支；总 SOS 16,930 条（含 185 闪光弹）。

除此之外没有改动转换算法、字段映射、实体重建或验证逻辑。转换器的全部
行为与局限也属于上游；原样使用上游代码并不能直接运行，需要上述链接参数。

## 本项目的封装（不是上游代码）

- `source/cli/`：新的中文命令行前端。负责读取 HL2DEMO 头拿地图名、自动发现
   CS2 模板录像、验证基本文件头、以临时文件安全写入、调用引擎、过滤校验日志、
  统一返回码。0.1.2 修正 `playdemo` 文件名陷阱的默认输出后缀与提示；0.1.3
  为 `de_dust2` 自动附带从 14202 donor 天空实体重建并核对了材质哈希的
  `source/map-scenes/de_dust2.json`（`-scene-file` 可手动覆盖），并在输出文件
  同目录写临时配置（避免 `%TEMP%` 权限问题）。自动发现的 Steam 根目录补上各盘
  的 `Program Files (x86)\Steam`、`Program Files\Steam`。0.1.6 在显式指定
  `-d` 时也会自动探测并传 `-cs2-dir`（否则引擎不会加载武器外观/给未出现的
  武器建合成 baseline）。
- `source/gui/`：新的 Windows WinForms 图形界面和图标脚本。
- `source/build.ps1`、根目录文档、`bin/` 中的前端和包装脚本。

封装层按 MIT 许可证发布，详见根目录 `LICENSE`。
