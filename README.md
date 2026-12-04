<p align="center">
  <img src="Bili-Translation.png" width="104" height="104" alt="BiliTrans 应用图标">
</p>

<h1 align="center">BiliTrans</h1>

<p align="center">
  <a href="#三步快速上手">快速上手</a> ·
  <a href="#客户端配置">客户端配置</a> ·
  <a href="#项目与上游来源">上游来源</a>
</p>

在 macOS 上运行的本地 B 站翻译代理，提供 OpenAI 兼容 API 和原生菜单栏。默认仅监听 `127.0.0.1:18080`，通过 HTTPS 将翻译请求发送给 B 站 Index-Translate。Go 和 Swift 两端均使用系统工具链和标准库，无第三方依赖。

![BiliTrans 菜单栏示意，展示服务状态、复制连接配置和 Doctor](docs/images/menubar-preview.png)

## 项目与上游来源

BiliTrans 独立维护 macOS 本地代理、CLI 和菜单栏。翻译模型和默认上游 API 由哔哩哔哩 Index-Translate 项目提供。 [BiliTrans 项目仓库](https://github.com/abiscuitx/Bili-Translation)

- 模型介绍、在线体验与权重下载见 [Index-Translate 官方「开始使用」](https://index-translate.bilibili.com/site/home.html#%E5%BC%80%E5%A7%8B%E4%BD%BF%E7%94%A8)
- 模型发布、推理指南和 API 示例见 [Index-Translate 官方 GitHub 仓库](https://github.com/bilibili/Index-Translate)

## 三步快速上手

需要 macOS 13 或更新版本、Go 1.22+ 和支持 macOS 13 的 SwiftPM（Xcode 或其命令行工具）。Apple Silicon 和 Intel 均可本机编译。

1. 构建并安装 CLI 和菜单栏。

   ```sh
   make install-app
   ```

2. 启动后台服务并体检。首次安装可先执行 `export PATH="$HOME/.local/bin:$PATH"`，并将该行加入 `~/.zshrc`。

   ```sh
   bili-trans service install && bili-trans doctor
   ```

3. 打开菜单栏 App。

   ```sh
   open ~/Applications/BiliTrans.app
   ```

图标变暗时代理离线，可从菜单启动服务。菜单可复制客户端配置、运行 Doctor、打开日志和配置文件。勾选“开机启动菜单栏图标”后，下次登录会启动菜单栏 App。后台 Go 服务由独立的 LaunchAgent 管理。

## 客户端配置

### 沉浸式翻译

在扩展设置的翻译服务中选择 **OpenAI**，使用自定义 API Key，在更多设置中填写自定义 API 地址。模型选择自定义并输入下表的 ID。

| 设置 | 值 |
| --- | --- |
| API 地址 | `http://127.0.0.1:18080/v1/chat/completions` |
| API Key | `index` |
| 模型 | `Index-Translate-35B-A3B` |

保存后打开一个外文网页，使用沉浸式翻译扩展启动翻译。菜单栏“复制沉浸式翻译 API 地址”提供完整请求地址。 [沉浸式翻译 OpenAI 配置文档](https://immersivetranslate.com/en/docs/services/openai/)

### VS Code Markdown Translation Preview

安装 `yhay81.markdown-translation-preview`，把以下字段合并到 VS Code 用户的 `settings.json`。

```json
{
  "markdownTranslation.provider": "openai",
  "markdownTranslation.openai.baseUrl": "http://127.0.0.1:18080/v1",
  "markdownTranslation.openai.model": "Index-Translate-35B-A3B",
  "markdownTranslation.targetLanguage": "Simplified Chinese"
}
```

打开 `.md` 文件，点击编辑器右上角地球图标 **Open Translation Preview to the Side**。预览工具栏可切换 **Source**（原文）、**Side by side**（双语）和 **Translation**（译文）。当前插件支持本机免 Key。如果首次弹出 **Set API Key**，填 `index`。 [Markdown Translation Preview 文档](https://github.com/yhay81/markdown-translation-preview)

### 其他 OpenAI 兼容客户端

使用 Base URL `http://127.0.0.1:18080/v1`，模型 `Index-Translate-35B-A3B`。客户端要求填写 API Key 时使用 `index`。只接受完整 URL 的客户端使用 `/v1/chat/completions` 地址。

| 接口 | 用途 |
| --- | --- |
| `GET /health` | 运行状态、并发和请求计数 |
| `GET /v1/models` | 四个内置模型 |
| `POST /v1/chat/completions` | 普通 JSON 或 `stream: true` SSE |

```sh
curl -fsS http://127.0.0.1:18080/health
curl -fsSN http://127.0.0.1:18080/v1/chat/completions \
  -H 'Content-Type: application/json' \
  -d '{"messages":[{"role":"user","content":"Translate to Chinese: Hello"}],"stream":true}'
```

## 配置与维护

`bili-trans config init` 创建默认配置，已有文件保持原样。`bili-trans config path` 输出配置路径 `~/.config/bili-trans/config.json`。配置文件可只写需要覆盖的字段。下面是完整默认值。

```json
{
  "listen": "127.0.0.1:18080",
  "upstream_base_url": "https://index-translate.bilibili.com/v1",
  "default_model": "Index-Translate-35B-A3B",
  "max_concurrency": 3,
  "force_zero_temp": true,
  "timeout_sec": 120
}
```

- 修改配置后执行 `bili-trans service restart`。`bili-trans snippets` 和菜单栏从配置文件生成地址与模型。前台运行可用 `bili-trans serve --port 18081 --concurrency 2` 临时覆盖配置，菜单栏仍按配置文件定位后台服务。
- 请求正文上限为 4 MiB，非流式响应上限为 8 MiB。并发范围为 1–5。代理最多额外尝试两次，等待 800 ms 和 1600 ms。SSE 输出开始后，客户端会直接收到传输中断。
- 接口启用了跨域支持，且本机访问无需认证。建议保持环回监听。翻译正文及客户端提供的非空令牌会发送给配置的上游，服务日志不记录这些内容。
- `bili-trans service status` 检查 plist、已加载任务和运行状态。`bili-trans service logs` 分别显示标准输出和错误日志的最近 50 行，文件位于 `~/Library/Logs/bili-trans.out.log` 与 `~/Library/Logs/bili-trans.err.log`。
- Doctor 报告本地健康、LaunchAgent、上游翻译及耗时。端口被占用时，用 `lsof -nP -iTCP:18080 -sTCP:LISTEN` 检查。B 站返回错误时，先用默认模型运行 Doctor。如果健康检查通过但 LaunchAgent 未在运行，请检查当前是否使用前台 `serve`。
- 卸载后台用 `bili-trans service uninstall`。卸载菜单栏用 `make uninstall-app`。如果用 `APP_DIR=/Applications` 安装菜单栏，卸载时也传入相同的 `APP_DIR`。CLI 如需删除，可移除 `~/.local/bin/bili-trans`。

## 构建与验证

### macOS 27 与 Dimble

在项目根目录运行 `./scripts/run-menubar.sh`。脚本构建并安装 `/Applications/BiliTrans.app`，注册 Bundle，再从该路径启动菜单栏。后台代理继续运行。

在 Dimble 的「菜单栏」设置中，右键 **BiliTrans**，选「移到可见」，再点「应用」。收起隐藏图标后，确认顶部菜单栏仍显示 BiliTrans。

如果你在旧副本启用了登录启动，请在新副本里先取消，再重新勾选，以更新登录路径。

### 常规构建

```sh
go vet ./...
make test
make build
make build-app
plutil -lint dist/BiliTrans.app/Contents/Info.plist
codesign -v dist/BiliTrans.app
```

两项构建产物分别为 `dist/bili-trans` 与 `dist/BiliTrans.app`。Go 以 `CGO_ENABLED=0` 构建，运行时仅需 macOS 的系统库。菜单栏 Bundle 使用 Ad-hoc 签名。执行 `make clean` 可删除本项目的构建产物和 SwiftPM 缓存。

## 协作入口

Agent 从 [AGENTS.md](AGENTS.md) 开始。分支、预检和交付约定见 [开发流程](docs/development-workflow.md)。
