import AppKit

@MainActor
final class AppDelegate: NSObject, NSApplicationDelegate {
    private let runner = CLIRunner()
    private let healthClient = HealthClient()
    private let loginItem = LoginItemManager()
    private lazy var builder = MenuBuilder(target: self) { [weak self] in self?.refresh() }
    private var statusItem: NSStatusItem?
    private var timer: Timer?
    private var health: Health?
    private var connections: Connections?
    private var loginEnabled = false
    private var refreshing = false
    private var serviceBusy = false
    private var doctorBusy = false
    private var loginBusy = false
    private var serviceGeneration = 0

    func applicationDidFinishLaunching(_ notification: Notification) {
        let item = NSStatusBar.system.statusItem(withLength: NSStatusItem.squareLength)
        item.autosaveName = "BiliTrans.status"
        statusItem = item
        item.menu = builder.menu
        let image = NSImage(systemSymbolName: "character.bubble", accessibilityDescription: "BiliTrans")
            ?? NSImage(systemSymbolName: "globe", accessibilityDescription: "BiliTrans")
        image?.isTemplate = true
        item.button?.image = image
        if image == nil { item.button?.title = "译" }
        render()
        refresh()
        timer = Timer.scheduledTimer(withTimeInterval: 15, repeats: true) { [weak self] _ in
            Task { @MainActor in self?.refresh() }
        }
        timer?.tolerance = 2
    }

    private func refresh() {
        guard !refreshing else { return }
        refreshing = true
        let generation = serviceGeneration
        Task {
            let manager = loginItem
            let readLogin = Task.detached(priority: .utility) { manager.isEnabled() }
            let result = await runner.run(["snippets", "--json"])
            let settings = result.status == 0
                ? try? JSONDecoder().decode(Connections.self, from: Data(result.output.utf8)) : nil
            let currentHealth: Health?
            if let settings {
                currentHealth = await healthClient.check(settings.healthURL)
            } else {
                currentHealth = nil
            }
            let enabled = await readLogin.value
            refreshing = false
            guard generation == serviceGeneration else {
                refresh()
                return
            }
            connections = settings
            health = currentHealth
            if !loginBusy { loginEnabled = enabled }
            render()
        }
    }

    private func render() {
        statusItem?.button?.alphaValue = health == nil ? 0.45 : 1
        statusItem?.button?.toolTip = health == nil ? "BiliTrans · 代理未运行" : "BiliTrans · 代理运行中"
        builder.update(health: health, haveConnections: connections != nil, loginEnabled: loginEnabled,
                       serviceBusy: serviceBusy, doctorBusy: doctorBusy)
    }

    @objc func startService() { control("install") }
    @objc func restartService() { control("restart") }
    @objc func stopService() { control("uninstall") }
    @objc func stopAndQuit() { control("uninstall", thenQuit: true) }
    @objc func quitMenu() { NSApplication.shared.terminate(nil) }

    private func control(_ command: String, thenQuit: Bool = false) {
        guard !serviceBusy else { return }
        serviceBusy = true
        render()
        Task {
            let result = await runner.run(["service", command])
            serviceBusy = false
            if result.status == 0 {
                if thenQuit {
                    quitMenu()
                    return
                }
                if command == "uninstall" { health = nil }
            } else {
                showReport("后台服务操作失败", result.output)
            }
            serviceGeneration += 1
            render()
            refresh()
            if result.status == 0, command != "uninstall" {
                let generation = serviceGeneration
                try? await Task.sleep(nanoseconds: 2_000_000_000)
                if generation == serviceGeneration, health == nil { refresh() }
            }
        }
    }

    @objc func copyBaseURL() {
        if let connections { copy(connections.baseURL.absoluteString) }
    }

    @objc func copyChatURL() {
        if let connections { copy(connections.chatURL.absoluteString) }
    }

    @objc func copyVSCode() {
        guard let connections else { return }
        let encoder = JSONEncoder()
        encoder.outputFormatting = [.prettyPrinted, .sortedKeys, .withoutEscapingSlashes]
        if let data = try? encoder.encode(connections.vscode) {
            copy(String(decoding: data, as: UTF8.self))
        }
    }

    private func copy(_ text: String) {
        NSPasteboard.general.clearContents()
        NSPasteboard.general.setString(text, forType: .string)
    }

    @objc func runDoctor() {
        guard !doctorBusy else { return }
        doctorBusy = true
        render()
        Task {
            let result = await runner.run(["doctor"])
            doctorBusy = false
            render()
            showReport("BiliTrans 体检报告", result.output)
        }
    }

    @objc func openLogs() {
        Task {
            let destination = await Task.detached(priority: .utility) {
                let logs = FileManager.default.homeDirectoryForCurrentUser.appendingPathComponent("Library/Logs")
                let output = logs.appendingPathComponent("bili-trans.out.log")
                return FileManager.default.fileExists(atPath: output.path) ? output : logs
            }.value
            if !NSWorkspace.shared.open(destination) { showReport("无法打开日志", destination.path) }
        }
    }

    @objc func openConfig() {
        Task {
            let result = await runner.run(["config", "init"])
            let path = result.output.trimmingCharacters(in: .newlines)
            guard result.status == 0 else {
                showReport("无法打开配置", result.output)
                return
            }
            if !NSWorkspace.shared.open(URL(fileURLWithPath: path)) { showReport("无法打开配置", path) }
        }
    }

    @objc func toggleLogin() {
        guard !loginBusy else { return }
        loginBusy = true
        let enabled = !loginEnabled
        let manager = loginItem
        Task {
            let error = await Task.detached(priority: .utility) {
                do {
                    try manager.setEnabled(enabled)
                    return nil as String?
                } catch {
                    return error.localizedDescription
                }
            }.value
            loginBusy = false
            if let error { showReport("无法更新登录启动项", error) } else { loginEnabled = enabled }
            serviceGeneration += 1
            render()
        }
    }

    private func showReport(_ title: String, _ output: String) {
        let alert = NSAlert()
        alert.messageText = title
        alert.addButton(withTitle: "关闭")
        let scroll = NSScrollView(frame: NSRect(x: 0, y: 0, width: 570, height: 245))
        scroll.borderType = .bezelBorder
        scroll.hasVerticalScroller = true
        let text = NSTextView(frame: scroll.contentView.bounds)
        text.isEditable = false
        text.isSelectable = true
        text.isVerticallyResizable = true
        text.autoresizingMask = [.width]
        text.textContainer?.widthTracksTextView = true
        text.font = .monospacedSystemFont(ofSize: 12, weight: .regular)
        text.string = output
        scroll.documentView = text
        alert.accessoryView = scroll
        NSApplication.shared.activate(ignoringOtherApps: true)
        alert.runModal()
    }
}
