# 开发工作流

从 [根指令](../AGENTS.md) 找到本次工作涉及的契约。可直接使用 [提示词手册](prompt-playbook.md)。

## 单主题分支

1. 检查 `git status --short --branch`。发现无关改动时先保留现场，与用户确认工作位置。
2. 从最新干净的 `main` 开单主题分支。接入远程后，先核对默认分支和最新提交。较大需求先按 [规格流程](specs/README.md)确认范围和验收。
3. 同主题放在同一分支，逐项实现和验证。获得提交授权后，每项做一个可独立验证的提交。
4. 在新会话运行 [`$cross-review`](../.agents/skills/cross-review/SKILL.md)。修复确认的问题并重跑相关验证。
5. 运行 [`$ship-closeout`](../.agents/skills/ship-closeout/SKILL.md)。整批共用一个 PR。

## 本地验证与提交

- 按 [常规构建](../README.md#常规构建)运行本地预检。该命令序列覆盖 Go 静态检查、Go 与 Swift 测试、两个构建产物及菜单栏 Bundle 校验。记录实际执行、结果和缺口。
- 用户可见变更写进 [Unreleased](../CHANGELOG.md#unreleased) 的对应类别。
- 获准本地提交后，只暂存本项。核对 `git status`、`git diff --cached --check`，并确认 `git ls-files -- _local/` 无输出。用 Conventional Commit 标题写一个本地原子提交，如 `fix: preserve draft on retry`。

## 远程交付

默认分支为 `main`。仓库内暂无 CI 工作流。接入 CI 后，确认必过检查名、审阅规则和合并方式。

接入后保护 `main`，通过 PR 合并。门禁缺失时停在合并前。

默认停在本地审阅。获准后按 [交付步骤](../.agents/skills/ship-closeout/SKILL.md#按授权交付)逐项执行。部署或上传按独立授权处理。

## 私有资料与密钥

- `_local/` 整体忽略，存放私有参考、临时分析和未获准公开的资产。参考材料按权限使用，跟踪文档只写获准公开的信息。
- Agent 禁止读取、打印、复制或提交本地密钥。环境文件用 `.env` 或 `.env.*`，独立密钥放进 `_local/` 或用 `.local.key`、`.local.pem` 后缀。日志、截图、测试样例和 PR 描述也不得包含真实凭据或私有数据。
- `.env.example` 可由 Git 跟踪，只放变量名和安全示例值。测试与示例使用合成数据。
