# 菜单栏交互与结果契约

界面入口是 macOS 状态项。自动化验证由 [SwiftPM 的 XCTest](../macos/MenuBar/Tests/BiliTransMenuTests/) 提供。控件与外观见 [设计契约](../DESIGN.md)。

## 状态与结果

| 场景 | 用户看到与可以执行的操作 |
| --- | --- |
| 未取得健康响应 | 菜单显示「代理未运行」，隐藏模型和统计，提供启动。启动后的首轮探测沿用此状态。 |
| 健康响应正常 | 显示监听地址、模型、并发和请求统计，提供重启与停止。缺失的可选统计显示「–」。 |
| 缺少连接配置 | 复制项禁用。有连接配置时可复制，服务是否在线由健康响应单独决定。 |
| 后台服务操作进行中 | 启动、重启、停止和停止并退出不可重复触发。CLI 失败时显示报告，结束后恢复可用操作并刷新状态。 |
| Doctor 进行中 | 暂时禁用 Doctor。完成后显示可滚动报告，关闭后可再次运行。 |
| 登录启动与退出 | 勾选反映菜单栏登录启动状态。仅退出菜单栏时后台继续运行。选择停止服务并退出时，停止成功后退出。 |

## 焦点与可访问性

用系统键盘操作打开菜单，检查可用项目可达、禁用项目可辨，并用 Esc 关闭。检查报告可用键盘关闭，再次打开菜单时仍能正常操作。用 VoiceOver 核对状态项、菜单项、勾选与禁用状态，以及报告标题能否被读出。

在浅色和深色外观下检查菜单文字、键盘高亮及在线与离线图标。检查较长配置地址和报告内容的可读性，记录 macOS 版本、外观、输入方式和结果。

## 验证覆盖

| 入口 | 覆盖 |
| --- | --- |
| [MenuBuilderTests](../macos/MenuBar/Tests/BiliTransMenuTests/MenuBuilderTests.swift) | 在线与离线菜单、复制项、登录勾选和打开菜单时触发刷新。 |
| [HealthClientTests](../macos/MenuBar/Tests/BiliTransMenuTests/HealthClientTests.swift) | 健康响应与可选字段解析，断开连接及异常响应。 |
| [CLIRunnerTests](../macos/MenuBar/Tests/BiliTransMenuTests/CLIRunnerTests.swift) 和 [LoginItemManagerTests](../macos/MenuBar/Tests/BiliTransMenuTests/LoginItemManagerTests.swift) | CLI 路径查找及回退、登录启动项 plist 和重复设置。 |
| 手动验收 | 键盘、VoiceOver、外观、报告关闭、忙态防重复、剪贴板实际内容及退出结果。 |

运行 [本地测试](../README.md#常规构建)，再按 [`$ux-audit`](../.agents/skills/ux-audit/SKILL.md)记录与改动有关的手动结果。
