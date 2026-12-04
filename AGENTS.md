# BiliTrans 协作指令

先读本页，再按改动范围选下面的入口。跨 Go 和 Swift 的改动同时核对 API 与菜单栏契约。

| 场景 | 入口 |
| --- | --- |
| 安装、运行与本地预检 | [README](README.md#构建与验证) |
| 产品范围与系统行为 | [产品原则](PRODUCT.md)、[规格](docs/specs/README.md)、[不变量](docs/invariants/README.md) |
| macOS 菜单栏 | [设计契约](DESIGN.md)、[审美约定](.impeccable.md)、[UX 契约](docs/ux-contract.md) |
| 分支、提交与交付 | [开发流程](docs/development-workflow.md)、[提示词手册](docs/prompt-playbook.md) |

| 代码区域 | 目录 |
| --- | --- |
| Go CLI 与 Doctor | [cmd/bili-trans](cmd/bili-trans/) |
| Go 代理、配置与 LaunchAgent | [internal](internal/) |
| Swift/AppKit 菜单栏与 XCTest | [MenuBar](macos/MenuBar/) |

- 改动前检查 Git 状态，按开发流程保护 `main` 和已有改动。较大需求先确认规格。
- 遵守[私有资料与密钥规则](docs/development-workflow.md#私有资料与密钥)。
- 报告实际验证和缺口。用户可见变更写入 [Unreleased](CHANGELOG.md#unreleased)。默认停在本地审阅。
- 中英文文档、注释、PR、提交和总结用短段落和主动语态。写清谁触发、接下来发生什么；参数多时用表。规则在主文档写一次，其余位置链接。

## Skills

支持 Skills 的 Agent 可按名称调用，也可以直接读对应文件。

| 调用 | 用途 |
| --- | --- |
| [`$build-feature`](.agents/skills/build-feature/SKILL.md) | 实现并验证一项需求 |
| [`$cross-review`](.agents/skills/cross-review/SKILL.md) | 在新会话只读审阅整批变更 |
| [`$ship-closeout`](.agents/skills/ship-closeout/SKILL.md) | 核对交付，按用户授权执行 |
| [`$ux-audit`](.agents/skills/ux-audit/SKILL.md) | 验收菜单栏交互与无障碍 |
