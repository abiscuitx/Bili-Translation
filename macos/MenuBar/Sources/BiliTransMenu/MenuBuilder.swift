import AppKit

@MainActor
final class MenuBuilder: NSObject, NSMenuDelegate {
    let menu = NSMenu()
    private let summary = StatusRow(weight: .semibold)
    private let model = StatusRow()
    private let counts = StatusRow()
    private let start: NSMenuItem
    private let restart: NSMenuItem
    private let stop: NSMenuItem
    private let login: NSMenuItem
    private let stopAndQuit: NSMenuItem
    private let doctor: NSMenuItem
    private let copies: [NSMenuItem]
    private let refresh: () -> Void

    init(target: AppDelegate, refresh: @escaping () -> Void) {
        func item(_ title: String, _ action: Selector) -> NSMenuItem {
            let item = NSMenuItem(title: title, action: action, keyEquivalent: "")
            item.target = target
            return item
        }
        self.refresh = refresh
        start = item("启动后台服务", #selector(AppDelegate.startService))
        restart = item("重启后台服务", #selector(AppDelegate.restartService))
        stop = item("停止后台服务", #selector(AppDelegate.stopService))
        login = item("开机启动菜单栏图标", #selector(AppDelegate.toggleLogin))
        stopAndQuit = item("停止服务并退出", #selector(AppDelegate.stopAndQuit))
        doctor = item("运行全链路体检 (Doctor)", #selector(AppDelegate.runDoctor))
        copies = [
            item("复制 OpenAI Base URL", #selector(AppDelegate.copyBaseURL)),
            item("复制沉浸式翻译 API 地址", #selector(AppDelegate.copyChatURL)),
            item("复制 VS Code 插件配置 (JSON)", #selector(AppDelegate.copyVSCode)),
        ]
        super.init()
        menu.autoenablesItems = false
        menu.delegate = self

        for row in [summary, model, counts] {
            menu.addItem(row.item)
        }
        addGroup([start, restart, stop])
        addGroup(copies)
        addGroup([
            doctor,
            item("查看运行日志", #selector(AppDelegate.openLogs)),
            item("打开配置文件", #selector(AppDelegate.openConfig)),
        ])
        addGroup([login, item("仅退出菜单栏", #selector(AppDelegate.quitMenu)), stopAndQuit])
    }

    func menuWillOpen(_ menu: NSMenu) { refresh() }

    func update(health: Health?, haveConnections: Bool, loginEnabled: Bool, serviceBusy: Bool, doctorBusy: Bool) {
        if let health {
            summary.update("● 运行中 · \(health.listen)")
            model.update("模型：\(health.defaultModel ?? "–") · 并发 \(text(health.activeRequests))/\(text(health.maxConcurrency))")
            counts.update("累计请求：\(text(health.totalRequests)) · 重试：\(text(health.retriedRequests)) · 失败：\(text(health.failedRequests))")
        } else {
            summary.update("○ 代理未运行")
        }
        model.item.isHidden = health == nil
        counts.item.isHidden = health == nil
        start.isHidden = health != nil
        restart.isHidden = health == nil
        stop.isHidden = health == nil
        for item in [start, restart, stop, stopAndQuit] {
            item.isEnabled = !serviceBusy
        }
        for item in copies {
            item.isEnabled = haveConnections
        }
        login.state = loginEnabled ? .on : .off
        doctor.isEnabled = !doctorBusy
    }

    private func addGroup(_ items: [NSMenuItem]) {
        menu.addItem(.separator())
        items.forEach(menu.addItem)
    }

    private func text<T>(_ value: T?) -> String {
        value.map { String(describing: $0) } ?? "–"
    }
}

@MainActor
private final class StatusRow {
    let item = NSMenuItem()
    private let container = NSView()
    private let label = NSTextField(labelWithString: "")

    init(weight: NSFont.Weight = .regular) {
        label.font = .systemFont(ofSize: NSFont.systemFontSize(for: .regular), weight: weight)
        label.textColor = .labelColor
        label.autoresizingMask = [.width]
        container.addSubview(label)
        item.view = container
        item.isEnabled = false
    }

    func update(_ title: String) {
        item.title = title
        label.stringValue = title
        let size = label.fittingSize
        let insets = NSEdgeInsets(top: 3, left: 26, bottom: 3, right: 16)
        container.setFrameSize(NSSize(
            width: ceil(size.width) + insets.left + insets.right,
            height: ceil(size.height) + insets.top + insets.bottom
        ))
        label.frame = NSRect(x: insets.left, y: insets.bottom, width: ceil(size.width), height: ceil(size.height))
    }
}
