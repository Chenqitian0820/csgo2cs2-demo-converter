# 0.1.12 修改与验证

## 直接使用

1. 完整解压到新目录。打开 bin/csgo2cs2-gui.exe，界面与原包相同。
2. 源录像选择你原来的 vitality-vs-tyloo-m2-dust2.dem。模板优先选择与当前游戏客户端版本一致的 Dust2 CS2 录像。
3. 生成新的、文件名无额外句点的 -cs2.dem，重新用 playdemo 播放。
4. 至少检查购买、投掷两颗闪光、拾取/丢下 C4、下包、切换阵营和检视。若有剩余异常，发截图、时间轴位置和输出文件旁的 .convert.log（通常小得多）。日志有选手槽号与名字、回合事件序号、源计时、道具数量、皮肤 ID 和检视状态。

新包中的 csgo2cs2.exe 和 csgo2-engine.exe 均由修改后的源码交叉编译，版本为 0.1.12。原包中的 CLI 实际为 0.1.9，旧引擎二进制也缺少 0.1.11 源码的 synthetic-inspect 开关。GUI 原封保留，它只启动同目录的 CLI。不要混用旧引擎。

## 变更

| 问题 | 改动 |
|---|---|
| 回合时间偏差 | 使用 NET_Tick 服务器时间与 64 Hz 输出时间的对应关系转换源游戏规则的回合开始时间、热身结束和重开时间。保留暂停与冻结的源变化。缺失时间戳时才由冻结边界估计。 |
| 下包时间 | 重建 CPlantedC4，写入爆炸时间、拆弹截止时间、拆弹者和炸弹状态。写入掉包标志，并排除已下包/CT 的持有 C4。 |
| 道具及选手武器栏 | 读取源库存的原始实体句柄并核对序列号、当前实体及所属玩家。区分玩家武器库存和 CS2 的 m_iAmmo 13–17 投掷物数量，闪光弹堆叠上限 2；手雷实体弹匣改为 -1，更新持有/掉落、队伍名单、玩家颜色和装备价值。死亡时清理。 |
| 武器皮肤 | 属性缓存随网络属性变化失效；保留原始浮点/位属性，按缺失项补齐 paint/seed/wear。新增老刀具型号，优先使用本机 VPK 的模型和 legacy 标记。找不到 VPK 时使用内置元数据快照并在日志给出提示。 |
| 检视 | 从原始 GOTV 的 m_bIsLookingAtWeapon 值变化还原。实测原录像有此字段。参考 CS2 真实模板状态 1000（进入）、1001（退出）、50（待机），与开枪、挥刀、换枪、开镜及换弹状态协调。没有信号时默认不合成。 |

CLI 可选参数：
- `-synthetic-inspect off`（默认）保留源录像中能读取的检视，缺失时不生成虚构检视。
- `-synthetic-inspect knife` 在缺失源信号时允许合成刀检视。
- `-synthetic-inspect all` 在缺失源信号时允许合成刀及枪检视。
- `-synthetic-inspect none` 关闭所有检视。

内置武器模型路径和 legacy paint kit ID 是从 [GameTracking-CS2 的 items_game.txt](https://github.com/SteamDatabase/GameTracking-CS2/blob/master/game/csgo/pak01_dir/scripts/items/items_game.txt) 提取的配置数据。原文件 SHA-256 为 e37aa8aeced126831a6f26c1a2dcfa842a9a562170e14a8333879e6b3cebf6a1。该快照含 68 个模型映射和 877 个旧模型 paint kit 标记。实际转换优先读用户的当前 CS2 安装文件，无需修改游戏资源。

## 验证

工具链 Go 1.27.5 (Linux amd64), Windows amd64 交叉编译，保留原 GUI。两个 Go EXE 已核对为 Windows PE32+，引擎/CLI 内都含对应版本字符串。

| 实验 | 结果 |
|---|---|
| 修改过程中 Mirage 全片 | 163,063 帧，184 击杀，零解析错误。诊断统计 1,328 次读取源检视、0 次合成检视、12 次下包。 |
| 最终引擎 Mirage 回合事件 7–10，无 CS2 目录（使用内置模型元数据） | 22,107 帧，27 击杀，零解析错误。190 次源检视、0 次合成。 |
| 最终引擎 Mirage 源片段 → Dust2 模板协议及场景数据，回合事件 7–8（仅结构兼容性） | 11,430 帧，14 击杀，零解析错误。85 次源检视、0 次合成。地图异于源，因此此项不验证地图或画面。 |
| Go 回归测试 | 通过。验证计时转换、道具堆叠、检视切换/中断、皮肤属性补全、目标表解析。 |
| 最终 Mirage 片段直接回读 HUD 字段 | 11,687 个玩家采样，核查武器句柄序列号、重复武器、归属、炸弹阵营及道具数量。687 个双闪采样、24,336 个皮肤属性采样、1,091 个检视状态采样、145 个下包计时采样、1,381 个回合时钟采样。全部通过。采样计数是多帧累积，并非独立物品或动作次数。 |

测试夹具来自原文档中列出的 saul/demofile 和 14202 公开模板。源 pc419-vs-chiefs-mirage.dem 哈希 63c734037e03dddca939f69df68dead5e40f358affb6cf38d6000a1d8dcd7f85，Mirage 模板哈希 98a71775b07106eb0ce0f7cd452a1f72df8748943c709334cc2085b7499739df，Dust2 模板哈希 cc7e021b286c544691d4e58aeffe549cd558bbf3ce2d4e562e328c418a521025。未把任何大型录像或游戏资源加入本包。

可重跑的测试位于 source/engine/regression_test.go 与 replay_integration_test.go。在 Go 1.24+ 环境下，进入 source/engine，使用 `go test -ldflags "-X google.golang.org/protobuf/reflect/protoregistry.conflictPolicy=ignore" -v .`。可设 CSGO2_TEST_ITEMS 为实际 items_game.txt 路径，CSGO2_TEST_OUTPUT 为上述转换片段路径，以启用额外集成测试。

## 尚需实机确认

本次环境没有可运行的 Windows CS2 客户端，不能确认游戏 HUD 的绘制、每把皮肤或动画的最终表现。你提供的 HLTV 下载地址返回 Cloudflare 403，未取得目标 Dust2 源录像。模板与游戏的版本差异、地图几何变化、源录像未记录的客户端输入、贴纸/手套、特殊刀检视与换弹的个别模型效果仍可能有差异。请先用相同的源和当前游戏版本模板重转。历史截图来自原包，仅供背景参考。
