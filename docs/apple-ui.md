# 0.1.12 Apple 风格界面更新

## 使用

解压完整压缩包，双击 `bin/csgo2cs2-gui.exe`（Windows x64，建议 .NET Framework 4.8）。

1. 在「录像文件」选择或拖入 CS:GO 源录像，程序自动读取地图并建议输出文件名。
2. 选择当前 CS2 同地图的模板录像，或点击「自动查找」；模板也可留空由 CLI 自动决定。
3. 在「转换设置」选择地图、检视模式和是否进行结构校验。默认保留原有检视信号，不额外合成。
4. 点击「开始转译」，查看日志。可以取消转换、复制日志和打开输出位置。
5. 使用 CS2 控制台 `playdemo` 检验结果。结构校验不代替实机测试。

## 设计来源与实现

选用 GitHub 项目 [naplesblue/apple-design-skill](https://github.com/naplesblue/apple-design-skill)
作为设计参考，在现有 WinForms 程序中自行实现新的布局和控件风格。没有嵌入网页，没有依赖额外的 UI 运行库。

- 开放式浅灰与白色工作区，避免多层卡片。
- 采用 #1d1d1f 主文字、#6e6e73 辅助文字、#f5f5f7 背景，以及 #0071e3 主按钮和焦点色。
- 较大的主标题、细分隔线、圆角按钮/输入框、清晰的功能分区。
- 使用 Windows 可用的 Microsoft YaHei UI 字体与原生文件对话框、原生窗口装饰，不仿造 macOS 系统窗口或宣称实现真正的 Liquid Glass 模糊效果。
- 窗口可以调整尺寸，日志随窗口伸缩；DPI 缩放已配置。实际高 DPI 样式仍需实机确认。

## 参数与流程

| 界面选项 | 调用原有 CLI 参数 |
| --- | --- |
| 仅原始检视（默认） | `-synthetic-inspect off` |
| 补全刀具检视 | `-synthetic-inspect knife` |
| 补全所有武器检视 | `-synthetic-inspect all` |
| 关闭所有检视 | `-synthetic-inspect none` |
| 勾选结构校验 | `--verify` |
| 不勾选结构校验 | `--no-verify` |

模板查找在后台线程运行（20 秒超时），避免冻结主窗口。新增源录像及模板录像的覆盖保护。转换仍使用原来的 CLI 与转换引擎，转换过程中使用活动进度条（没有虚构百分比）。

## 验证与限制

- 用 Roslyn C# 编译器（C# 5 语法）和 .NET Framework 4.8 参考程序集成功编译出 Windows x64 GUI EXE。
- CLI 与转换引擎从 0.1.12 修正版原样保留，SHA-256 逐一比对相同。
- 本次没有修改引擎算法，也没有对原先的 CS2 实机验证范围作出新的结论。
- 本工作环境没有可用的 Windows 桌面；尝试使用 Linux Mono/Xvfb 启动进行预览时，显示服务器连接失败。因此尚未获得新版 GUI 的真实截图，也未验证 Windows 下的控件渲染、交互及高 DPI 表现。请在 Windows 10/11 上检查启动、文件选择、转换、取消、日志和窗口缩放。
- 旧版 `docs/gui-preview.png` 是历史截图，不代表本次界面。
