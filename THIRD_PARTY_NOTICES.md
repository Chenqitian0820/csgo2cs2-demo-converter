# 第三方组件与来源说明

本项目的转换核心来自 **SOURCE:MVM**（作者 Wockstajit / advancedfx.org）的
`FilmmakerDemoCsgoPortGo/`，按 MIT 许可证使用；原许可证全文见
[`licenses/SOURCE-MVM-LICENSE.txt`](licenses/SOURCE-MVM-LICENSE.txt)。

- 上游仓库：<https://github.com/Wockstajit/SourceMVM>
- 来源目录：`FilmmakerDemoCsgoPortGo/`（PR #221，合并提交 `741076dc7bfc1b165c11ed697ff36190d3f0ca25`）
- 本快照：`main` 提交 `9bf030e9e11fd49ed867da1768ea2aae0fc599ca`，抓取日期 2026-12-31
- 本项目对上游的修改见 [`source/UPSTREAM.md`](source/UPSTREAM.md)

引擎二进制还静态链接了下列 Go 模块（主要直接依赖）：

| 模块 | 用途 | 许可证 |
|---|---|---|
| `github.com/markus-wa/demoinfocs-golang/v3` v3.3.0 | 解析 CS:GO HL2DEMO | MIT（`licenses/demoinfocs-golang-v3-LICENSE.md`） |
| `github.com/markus-wa/demoinfocs-golang/v5` v5.3.0 | 读取 CS2 schema / 基线，并做结构校验 | MIT（`licenses/demoinfocs-golang-v5-LICENSE.md`） |
| `google.golang.org/protobuf` v1.36.11 | Protobuf 编码 | BSD-3-Clause（`licenses/google-protobuf-LICENSE.txt`） |
| `github.com/golang/snappy` v1.0.0 | PBDEMS2 帧的 Snappy 解压 | BSD-3-Clause（`licenses/golang-snappy-LICENSE.txt`） |
| `github.com/golang/geo` | demoinfocs 间接依赖 | Apache-2.0（`licenses/golang-geo-LICENSE.txt`） |
| `golang.org/x/exp` | demoinfocs 间接依赖 | BSD-3-Clause（`licenses/golang-x-exp-LICENSE.txt`） |

其余间接依赖及版本见
[`source/engine/go.mod`](source/engine/go.mod) 和
[`source/engine/go.sum`](source/engine/go.sum)，其许可证可在各模块源码仓库中查看。

`csgo2cs2.exe`、图形界面和文档是本项目新写的封装，不是 Valve 或 SourceMVM
的官方发行物。测试所用的 CS:GO / CS2 录像属于各自的原始作者，仅用于本地验证；
本交付不包含完整比赛录像或 CS2 模板录像，只附带一个很小的派生测试片段。
