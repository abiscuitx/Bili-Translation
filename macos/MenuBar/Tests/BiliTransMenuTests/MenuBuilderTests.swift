import AppKit
import XCTest
@testable import BiliTransMenu

final class MenuBuilderTests: XCTestCase {
    @MainActor
    func testOfflineAndOnlineMenuStates() throws {
        _ = NSApplication.shared
        let delegate = AppDelegate()
        var refreshed = false
        let builder = MenuBuilder(target: delegate) { refreshed = true }

        builder.update(health: nil, haveConnections: false, loginEnabled: false, serviceBusy: false, doctorBusy: false)
        XCTAssertEqual(builder.menu.items.first?.title, "○ 代理未运行")
        XCTAssertTrue(builder.menu.items[1].isHidden)
        XCTAssertTrue(builder.menu.items[2].isHidden)
        XCTAssertEqual(builder.menu.item(withTitle: "启动后台服务")?.isHidden, false)
        XCTAssertEqual(builder.menu.item(withTitle: "停止后台服务")?.isHidden, true)
        XCTAssertEqual(builder.menu.item(withTitle: "复制 OpenAI Base URL")?.isEnabled, false)
        XCTAssertEqual(builder.menu.item(withTitle: "开机启动菜单栏图标")?.state, .off)

        let health = try JSONDecoder().decode(Health.self, from: Data(
            #"{"status":"ok","listen":"127.0.0.1:18081","default_model":"custom","active_requests":2,"max_concurrency":3,"total_requests":4,"retried_requests":1,"failed_requests":0}"#.utf8
        ))
        builder.update(health: health, haveConnections: true, loginEnabled: true, serviceBusy: false, doctorBusy: false)
        XCTAssertEqual(builder.menu.items.first?.title, "● 运行中 · 127.0.0.1:18081")
        XCTAssertEqual(builder.menu.items[1].title, "模型：custom · 并发 2/3")
        XCTAssertEqual(builder.menu.items[2].title, "累计请求：4 · 重试：1 · 失败：0")
        for item in builder.menu.items.prefix(3) {
            let label = try XCTUnwrap(item.view?.subviews.first as? NSTextField)
            XCTAssertEqual(label.stringValue, item.title)
            XCTAssertEqual(label.textColor, NSColor.labelColor)
            XCTAssertTrue(label.isEnabled)
            XCTAssertFalse(label.isEditable)
            XCTAssertFalse(item.isEnabled)
            XCTAssertFalse(item.isHidden)
            XCTAssertNil(item.action)
        }
        XCTAssertEqual(builder.menu.item(withTitle: "启动后台服务")?.isHidden, true)
        XCTAssertEqual(builder.menu.item(withTitle: "停止后台服务")?.isHidden, false)
        XCTAssertEqual(builder.menu.item(withTitle: "复制 OpenAI Base URL")?.isEnabled, true)
        XCTAssertEqual(builder.menu.item(withTitle: "开机启动菜单栏图标")?.state, .on)
        builder.menuWillOpen(builder.menu)
        XCTAssertTrue(refreshed)
    }
}
