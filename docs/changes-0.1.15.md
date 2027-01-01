# 0.1.15：体积烟雾恢复修正版

## 故障原因

v0.1.14 的普通 GUI/CLI 转换只会写烟雾弹的爆开标志、爆开 tick 和坐标。原生 CS2 客户端还需要 `m_VoxelFrameData`、`m_nVoxelFrameDataSize` 和 `m_nVoxelUpdate` 重建烟雾。旧引擎只有在手动传入完全覆盖所有相同位置的原生烟雾录像时才会写这些字段，常规使用因此会遗漏烟雾体积。

检查了原项目文档列出的真实 14202 Dust2 donor，读取 70 个烟雾实例：原生体积数据采用容量 3072 字节的累计 journal，每 7 tick 写入下一条记录；样本完整实例有 202 条记录。协议参考：[cs2parser smoke notes](https://github.com/osztenkurden/cs2parser/blob/master/docs/smokes.md)。

## 修改

- 对现代 CS2 donor，普通转换默认生成包含种子、局部地面遮挡掩码、持续帧和消散标志的烟雾模拟 journal。
- 爆开点、开始 tick、投掷者与阵营来自原始录像；匹配原录像的烟雾消散事件，缺失事件时使用 18 秒后备时长，并在回合切换时清理。不重复创建已消散的源 projectile。
- 投掷物实体离开旧录像的活跃列表后，保留已经爆开的烟雾实体及完整 journal；定期 DEM_FullPacket 快照保留烟雾当前历史和位置。
- 可选 CLI 参数 `-native-smoke-demo <原生CS2录像>`：优先使用同地图、同爆开位置的原生烟雾数据；不匹配的爆开位置使用近似恢复，不因未覆盖而中断整场转换。
- 对燃烧区域补充清理逻辑：源火焰数量减少时清掉多余的燃烧标记，避免旧火焰留在快照中。
- 日志 `[SMOKE] native=… reconstructed=… unsupported=… expired=…` 记录原生匹配、近似生成、不支持和清理数量；若 donor 没有可支持的现代烟雾字段会提示更换模板。

## 测试与限制

- 真实 Dust2 donor：`003861403681194770589_0927041913.dem.bz2`，来源和哈希见历史 `verification.md`。
- CS:GO 源：saul/demofile 公开测试录像 `pc419-vs-chiefs-mirage.dem`（SHA256 `63c734037e03dddca939f69df68dead5e40f358affb6cf38d6000a1d8dcd7f85`）。源 Mirage 与模板 Dust2 的组合仅用来验证协议与字段，不用于验证地图画面。
- 源 RoundStart 事件第 6–12 窗口转换后，解析 33,116 帧，零解析错误；24 枚烟雾、3,792 次 journal 更新全部通过结构回读，23 枚在录像窗口内消散/清理（剩余实例跨出截取窗口）。
- 逐个对比 24 枚源烟雾的爆开坐标、服务器起始 tick、SteamID 投掷者、存续时间；全部匹配。
- 110 个完整快照；从 23 个独立快照恢复比较 46 次，含烟雾有效数据的 23 次比较，全部一致。HUD 及常规单元测试通过；需要本机 items_game 及专用完整皮肤夹具的两项历史集成测试未重新执行。
- 用户提供的 2022 BLAST 秋季复活赛 TYLOO–Vitality Dust2 下载连接仍返回 HTTP 403 验证页，未使用该目标 demo 测试。
- CS:GO 无 CS2 原生体积烟雾的完整墙体/地形模拟输入。自动恢复为近似的三维云；不能保证准确复现墙体、门、台阶、子弹穿烟孔洞或 HE 扰动，也未在 Windows CS2 客户端进行画面验证。需要真实客户端测试截图对应的第 19 回合，不能把协议回读成功等同于已确认视觉修复。
- 重新编译 Windows x64 CLI 和引擎，保留上一版 Apple 风格 GUI 的原始 EXE（其界面标签仍为 v0.1.14）。实际转换版本以新 CLI 的 0.1.15 和转换日志 `[HUD] engine=0.1.15` 为准。

## 使用与反馈

完整解压后运行 `bin/csgo2cs2-gui.exe`，使用原始 CS:GO Demo 与最近的同地图原生 CS2 模板重新转换。不要只播放旧转换成品。重点测试第 19 回合剩余 1:41、DANK1NG 中门视角；先从回合开始连续播放，再拖进度条到该位置。若仍未显示，提供生成录像旁的 .convert.log 中 [SMOKE]、[SEEK]、[HUD] 行及客户端截图，不必上传整场 demo。
