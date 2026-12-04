import AppKit

@MainActor
final class MenuBuilder: NSObject, NSMenuDelegate {
    let menu = NSMenu()
    private let summary = NSMenuItem()
    private let model = NSMenuItem()
    private let counts = NSMenuItem()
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
            row.isEnabled = false
            menu.addItem(row)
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
            summary.title = "● 运行中 · \(health.listen)"
            model.title = "模型：\(health.defaultModel ?? "–") · 并发 \(text(health.activeRequests))/\(text(health.maxConcurrency))"
            counts.title = "累计请求：\(text(health.totalRequests)) · 重试：\(text(health.retriedRequests)) · 失败：\(text(health.failedRequests))"
        } else {
            summary.title = "○ 代理未运行"
        }
        model.isHidden = health == nil
        counts.isHidden = health == nil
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
