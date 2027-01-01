# v0.1.18 GUI 精简版

## 设计与功能

- 首屏仅保留三项录像文件、单一主操作、状态和折叠日志。
- 高级设置折叠但保留目的地图、原始/补全/关闭检视、结构校验；自动查找、现有文件覆盖确认、取消、打开输出目录、复制日志均保留。
- 深蓝圆角底、单一转换箭头的原创图标，包含 16–256 px 七种 ICO 显示尺寸，已经链接到主 GUI EXE 的 Windows PE 资源中。
- 采用 Windows 上已经安装的 Edge/Chrome 应用窗口模式（无地址栏的独立窗口），源码嵌入 EXE；服务仅绑定随机端口的 127.0.0.1，随机会话路径及同源请求检查，不对外开放。浏览器采用临时独立配置，不使用既有账号和历史。程序不需要外部网站。Windows 原生 Win32 文件选择窗口，支持粘贴路径。
- 原 WinForms 备用窗口原样保留为 csgo2cs2-gui-legacy.exe。新版不支持直接拖放本地文件（浏览器不能读取本地完整文件路径），使用原生文件选择、粘贴路径或备用窗口。
- CLI/引擎完全沿用 v0.1.17，不引入烟雾、皮肤、消音器、MVP 或快照转换的新改动。

## 测试与限制

- 成功交叉编译 Windows x64 GUI；验证 PE32+ GUI 子系统及 RT_ICON（七个图标尺寸）、RT_GROUP_ICON 与 DPI manifest。
- Go 测试覆盖原始 demo 识别、输出推导、CLI 参数、目标文件覆盖保护、源/模板保护、回环 HTTP 路由的 host/令牌/来源检查、查找任务、转换任务输出及取消。进程生命周期测试使用小型本地测试 CLI，未重新执行完整比赛转换。
- JavaScript 语法检查通过。界面图是按实际页面布局与图标绘制的静态设计预览（compact-ui-main.png、compact-ui-advanced.png），并非 Windows 或浏览器实机截图；当前环境没有可运行的 Windows/Chromium 客户端。
- Windows 原生文件对话框、浏览器独立窗口启动、实际 CS2 播放仍需要用户在 Windows 上复验。

## 构建

PowerShell 运行 source/build.ps1 更新 CLI 和引擎，再构建 compactgui 的 Windows GUI。可选 .NET Framework C# 编译器只用于备用 WinForms 窗口。

如果修改图标：从仓库根目录依次运行 `python source/gui/make_icon.py`（依赖 Pillow）、`python source/compactgui/make_resources.py`，然后重新构建。默认提供已生成的 Windows x64 PE 资源对象与界面图标，不必安装 Python。
