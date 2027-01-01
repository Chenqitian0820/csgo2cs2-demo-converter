# 0.1.16 · 旧版模板烟雾编码兼容 / 按落点重建体积

## 用户日志定位

用户实际使用旧模板 `spirit-vs-falcons-m3-dust2.dem`（原项目记录其 patchVersion=14165）。v0.1.15 日志明确为：

    [SMOKE] warning: donor does not have a supported modern smoke journal schema
    [SMOKE] native=0 reconstructed=0 unsupported=132 expired=132

用户确认烟雾主要在拖动进度条后消失。原生烟雾数据没有被写入任何快照，而不是上版已经写入的模型形状不好。v0.1.15 错将较新的固定 8 位编码作为必要条件；较早的 CS2 模板对 `CNetworkUtlVectorBase<uint8>` 使用默认 unsigned varint 编码。两种编码所携带的烟雾 journal 字节内容相同。demoinfocs v5 的 `field_decoder.go` 也明确记录了 2026-11-11 起的 fixed8 变化。

## 改动

- 同时支持较旧的无 encoder 声明（varuint8）及较新的 fixed8，按实际模板 SendTables 编码，而不是按版本猜测。老模板含高位字节（如 128 和 255）的编码测试通过。
- 日志记录真实 donor patch、实际 byte_encoding、源烟雾数量以及生成数量。未知编码或缺关键字段时，如源有烟雾会中止转换并说明原因，避免再次默默生成无烟录像。
- 根据 CS:GO 原始烟雾爆开坐标居中生成 32×32×32 的 CS2 体素 journal，单元间距为 20 游戏单位。新数据仍包含原始开始 tick、投掷者、消散事件和完整跳转快照。
- 普通转换自动从同地图 CS2 模板采集原生烟雾起始帧的拒绝体素（碰撞/遮挡数据）。选择距离不超过 128 单位且高差不超过 40 单位的样本，将其网格基于世界坐标重新投影到原始落点的网格，计算连通的空闲种子区域；同样保留源烟雾自身的爆开位置，而非挪到模板烟雾的位置。没有邻近样本时退回落点中心的地面近似模型。
- 继续支持手动 `-native-smoke-demo` 精确匹配原生录像的已有烟雾轨迹。模板分析仅在同地图、源有烟雾时执行，读取同地图完整模板可能增加转换耗时。如果自动采样读取不完整，保留已读取的可用样本并回退到落点模型。
- 保留前版快照、MVP、皮肤和 Apple 风格 GUI。引擎与 CLI 已编译为 0.1.16；GUI 原始 EXE 不变，界面标签仍为 0.1.14。

## 验证

旧版原生 Dust2 样本：Deadem Explorer 公开的 [Natus Vincere vs Vitality IEM Atlanta 2026 Dust2](https://deadem.com/demos/cs2/2026-05-15-natus-vincere-vs-vitality-m1-dust2.dem)，仅取文件前约 60 MB 作测试，patchVersion=14160，实测 `m_VoxelFrameData` encoder 为空，native journal 容量 3072，原生序号及种子布局有效。未取得用户确切的 14165 donor 或源 Demo。

较新原生模板：原项目文档中的 14202 Dust2 完整 donor，fixed8。

- 真实旧模板 14160：源 pc419 Mirage 第 6–12 回合事件窗口转换；生成 24 枚烟雾、3,792 次 journal 更新，unsupported=0；33,118 帧完整解析、0 解析错误。24 枚源烟雾的位置、起始 tick、SteamID 投掷者及存续时间逐一匹配。
- 新模板 14202 完整 donor 同一源窗口也成功写入 24 枚、3,792 次 smoke journal 更新、unsupported=0；33,116 帧、0 错误。两种模板各有 110 个完整快照；分别从 23 个独立跳转点比较 46 次，其中各有 23 次包含活动烟雾，全部匹配。
- 真实原生碰撞样本测试：旧版 20 个原生烟雾样本、14202 70 个原生烟雾样本；将爆开原点偏移半个体素后，90 个落点均生成有效的重投影体积 journal，并检查未在拒绝体素内布置烟雾种子。
- 单元测试对两种字节编码与遮挡体素世界坐标重投影进行验证。

## 用法

解压新版本，打开 `bin/csgo2cs2-gui.exe`；继续使用原来的源 CS:GO Demo 和旧 CS2 模板。重新转换，然后测试第 19 回合中门 DANK1NG 视角，分别连续播放和拖动跳转。如果使用的是用户日志所述 14165 模板，预期日志包含：

    [SMOKE] donor_patch=14165 byte_encoding=varuint8 source_smokes=132
    [SMOKE] geometry_samples=...
    [SMOKE] native=0 reconstructed=132 local_geometry=... unsupported=0 expired=132

这些为用户机器预期值，并非本环境实际执行该比赛的日志。

原生碰撞采样只能近似推断附近几何，不是从整张 Dust2 的精确碰撞 mesh 求解。更远的位置使用地面近似；无法准确还原 CS2 中的子弹/HE 扰动或原始 CS:GO 粒子形状。本环境没有 CS2 客户端，回读正确不能保证客户端渲染和跳转效果，需要用户进行实机确认。若仍无烟，请反馈新版 [SMOKE] 三行（尤其 reconstructed / unsupported）和 CS2 中跳转前后的画面。
