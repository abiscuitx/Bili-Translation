---
name: cross-review
description: 在新会话只读审阅当前分支相对 main 的全部提交及相关工作树变化。
---

# 独立审阅

在新会话确认仓库、分支和范围，从代码与契约独立取证。保持分支、暂存区和工作树原样，选用只读命令。

1. 阅读 [根指令](../../../AGENTS.md)、[规格](../../../docs/specs/README.md)、[不变量](../../../docs/invariants/README.md)及相关目录指令。
2. 用 `git status --short --branch` 查现场，记录 `main` 和 `HEAD` 的提交。用 `git log --oneline main..HEAD` 逐项清点提交，再读 `git diff main...HEAD` 查看整批差异。
3. 查 `git diff --cached`、`git diff` 和 `git ls-files --others --exclude-standard`，按范围审阅本地变化。遵守[私有资料规则](../../../docs/development-workflow.md#私有资料与密钥)。
4. 沿正常入口追到受影响的调用方和状态。核对触发条件、用户影响、契约以及已有验证，排除已有防护覆盖的情况。

## 输出

- **Must fix（阻断项）**列出必须修复的行为、契约或交付问题。
- **Nit（可选建议）**列出有具体收益的改进。
- 每项给出 `文件:行号`、入口与复现步骤或命令、预期与实际结果、影响。没有确认的问题时写明结论和覆盖缺口。
