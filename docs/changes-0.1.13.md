# 0.1.13 · MVP / 回合结算 / 皮肤修复

## 使用
完整解压到新文件夹，运行 bin/csgo2cs2-gui.exe，重新选择原始 CS:GO 文件和相同地图、相近当前 CS2 版本的模板。旧输出不会被自动修改。三份 EXE 的版本均为 0.1.13（GUI AssemblyVersion 0.1.13.0）。

## 可确认的根因
1. 0.1.12 只写了旧式 round_end 事件，未更新 CS2 原生规则的 m_nRoundStartCount、m_nRoundEndCount、m_iRoundWinStatus、m_eRoundWinReason、m_iRoundEndWinnerTeam、m_eRoundEndReason、m_sRoundEndMessage 等字段。真实 14202 Dust2 demo 在结算时改变这些字段，下一回合开始清除当前胜负状态、保留上次结算详情。新增 round_hud.go 和规则字段的差分发送；在现代协议上不再重复发送已由规则产生的旧式 round_start/round_end。避免在计时变化时重复更新 m_eRoundWinReason 造成重复结算。
2. 0.1.12 没有采集 round_mvp。现读源事件的 userid、reason、原有统计，通过转换后的控制器槽位还原，保持同 tick 中原生结算在先、MVP 在后。击杀型 MVP 使用实际本回合敌方击杀计数填 value。原记录没有 award 时尝试唯一 MVP 记分板增量，再按明确炸弹结果或唯一获胜方最高击杀估算；不确定时留空。所有来源都写进 [MVP] 日志，且不修改原记分板 MVP 总数来冒充真实统计。若要禁止估算：在 PowerShell 中执行 `$env:CSGO2CS2_STRICT_MVP='1'` 后从同一窗口运行 GUI。缺少原纪录和唯一记分板增量时会省略 MVP。默认不触发 MVP 音乐（只修复画面）。
3. 武器的 m_nSubclassID 以前错误地 hash 字符串化的数字 ID（例如 "7"）。实际 CS2 是对武器物品定义名称（例如 weapon_ak47）以 MurmurHash2 / 0x31415926 计算 token。weapon_names.go 的名称来自 GameTracking-CS2 items_game.txt 的 items 名称配置。32 种真实 donor 物品 token 逐个独立核对一致。
4. CS2 模板中 USP-S/P2000、M4A1-S/M4A4、MP5-SD/MP7 各使用共用网络类。现优先使用对应真实网络类，保留独立定义编号和模型（61/32、60/16、23/33）。
5. 新武器的经济属性管理器 m_hOuter 必须引用自身有效实体，而不是 donor baseline 中另一把武器的句柄。现按 index 和 serial 重建句柄，同时设置原生 provider 类型及 reapply parity；皮肤属性变化时递增 parity，跨拾取、换枪、丢枪共享同一身份。保留原始 float/bit 属性；旧整数型 paint kit 规范化为原生浮点编码。

## 回归验证
- 工具链：Go 1.24.12，Windows amd64 交叉编译 CLI / engine；Roslyn 4.11 + .NET Framework 4.8 参考程序集编译 Windows x64 GUI，仅升级显示版本，保留 Apple 样式。
- 源夹具：saul/demofile 的 test-demos.zip 中 vitality-vs-faze-m1-mirage.dem，SHA-256 529474faa281cad7860fa25312d28ca9a779e699ccbee05a607c458bb1950412。转换前 4 个 RoundStart 事件窗口。
- 模板：README 所列 2026-12-24 14202 Dust2 demo，SHA-256 cc7e021b286c544691d4e58aeffe549cd558bbf3ce2d4e562e328c418a521025。它与源地图不同，测试只验证协议结构、字段及事件，不代表地图对齐或渲染效果。
- 成品回读共 29,821 个 64 Hz ticks，MVP 4 个原始记录（NiKo、rain、Kjaerbye、rain），胜利方事件 4 次且完全匹配，无重复结算。
- 40 件独立有皮肤物品，44,871 次采样的 paint kit / seed / wear 原始值一致。23 种输出装备的 subclass token 与 m_hOuter 自身句柄验证通过。
- 此前 HUD 集成测试通过：14,896 个玩家采样、11,496 个非零道具采样、1,511 个双闪采样、37,831 个皮肤采样、1,230 个检视状态、493 个下包计时、1,864 个时钟采样。
- 单元测试覆盖计时、MVP 同 tick 顺序、缺失记录的严格/估算模式、原生 token、整数 paint kit、检视、道具与旧皮肤属性补全。

源码测试：进入 source/engine 后运行
`go test -ldflags "-X google.golang.org/protobuf/reflect/protoregistry.conflictPolicy=ignore" -v .`
可设置 CSGO2_TEST_SOURCE 和 CSGO2_TEST_OUTPUT 启用四回合源-输出数据对照。源为上述完整录像，输出为该源前四回合转换结果。测试录像不包含在程序包内。

## 尚需实际游戏确认
本环境没有 Windows CS2 客户端，不能声称实际绘制与截图完全一致。未取得 Vitality–TYLOO Dust2 目标录像。源未记录的 MVP/客户端效果、CS2 当前材质、游戏版本差异、贴纸新版位置规则和特殊物品仍可能有差异。若少数皮肤仍异常，请记录武器、皮肤名称、回合、选手及新程序的 .convert.log。不要上传大型 Demo。
