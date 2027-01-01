# 0.1.14：进度条定位与快进修复

## 原因与修复

原版转换流只有第 1 tick 的完整快照。原生 14202 Dust2 donor 则包含周期性 DEM_FullPacket（样本约每 60 秒一次），排列在相同 demo tick 的普通 DEM_Packet 之后，并包含 NET_Tick 和非 delta PacketEntities。缺少可独立恢复的中间实体状态会让定位操作不得不重新处理很长的 delta 链。

- 新增 `source/engine/seek.go`：对已写入的网络字段按实体、序列号、field path 累积当前值；删除的实体及缩短的动态数组元素不进入之后的快照；重建同一实体索引时清除旧生命周期数据。
- 在第 1 tick、每 320 tick（64 tick/s 下为 5 秒）以及回合转换处写入可独立解码的完整实体状态。在快照点也写出同 tick 的普通 delta，即使没有更新字段，让后续 delta 正确指向该 tick。
- 首个快照含既有 string table；随后静态 string table 不重复。
- 快照仅写入 tick 与全量实体状态，不复制击杀、枪声、MVP、开局 spawn group 消息等一次性内容。
- 更新 GUI、CLI 和转换引擎的版本号，保留已有 UI、MVP、皮肤、HUD 等功能。

## 验证

测试：Vitality vs FaZe (Mirage) 原始公开录像前 4 回合，使用原项目所列原生 Dust2 14202 demo 模板进行协议级验证。异地图组合不用于验证画面；没有实际 CS2 客户端测试环境，也未取得用户的 Vitality–TYLOO Dust2 原文件。

- 共 29,821 tick（约 466 秒），97 个完整快照，最大间距 320 tick。
- 引擎 `-verify` 顺序解析成功：29,934 CS2 帧，24 次击杀，零解析错误。
- 新增 `TestSeekStateLifecycle`（创建、更新、删除、重建和动态数组缩短）。
- 新增 `TestIndependentSeekRoundTrip`：检查所有快照封包、位置、非 delta 属性及间距；抽取 25 个中间恢复点，独立组合原始 signon、该快照以及之后的 32 tick 普通包，不包含任何更早的 gameplay delta。恢复瞬间与后续状态分别同线性解析比较，共 50 次全部一致。
- 测试覆盖选手状态、比分与回合计数、计时字段、武器与道具、皮肤属性、位置和动作字段。
- 原 MVP、皮肤、计时、库存、检视、目标外观和 HUD 回归全部通过。4 个 MVP 与原记录匹配；40 件独立涂装物品、45,016 次皮肤采样匹配，23 种输出武器/道具 subclass。
- 旧文件 15,459,628 字节，新文件 16,775,448 字节，增加 1,315,820 字节（约 8.5%）。解析器针对部分投掷物模型输出已知未知模型提示，但无解析错误；不作为客户端渲染验证。

日志：
```
[SEEK] keyframes=97 interval_ticks=320 interval_seconds=5.0 keyframe_bytes=1390557
VERIFY PASSED! Parsed 29934 CS2 frames, 24 kills, zero errors!
full keyframes=97, max interval=320 ticks; independent seek starts=25, matching state comparisons=50
PASS
```

## 如何确认

解压新版程序后重新转原始 CS:GO demo，不要直接测试之前生成的旧 demo。使用与你当前 CS2 版本、地图相符的 donor。打开 CS2 demo 播放界面，将进度条向前和向后拖动，跨越多个回合，检查目标时间、人物、物品栏和比分是否正确。新文件大小会有所增加。如果客户端仍需逐回合推进，请记录目标回合/时间点并提供输出旁的 `.convert.log`（特别是 `[SEEK]` 行）和 CS2 版本，以便进一步排查客户端的跳转逻辑。
