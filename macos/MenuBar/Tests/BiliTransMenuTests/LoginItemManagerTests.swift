import Foundation
import XCTest
@testable import BiliTransMenu

final class LoginItemManagerTests: XCTestCase {
    func testValidPlistAndIdempotentLifecycle() throws {
        let home = FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString)
        defer { try? FileManager.default.removeItem(at: home) }
        let executable = "/Applications/Space & Test/BiliTrans.app/Contents/MacOS/BiliTransMenu"
        let manager = LoginItemManager(home: home, executablePath: executable)
        XCTAssertFalse(manager.isEnabled())
        try manager.setEnabled(true)
        try manager.setEnabled(true)
        XCTAssertTrue(manager.isEnabled())
        let data = try Data(contentsOf: manager.plist)
        let object = try PropertyListSerialization.propertyList(from: data, format: nil)
        let properties = try XCTUnwrap(object as? [String: Any])
        XCTAssertEqual(properties["ProgramArguments"] as? [String], [executable])
        XCTAssertEqual(properties["Label"] as? String, LoginItemManager.label)
        XCTAssertEqual(properties["RunAtLoad"] as? Bool, true)
        let lint = Process()
        lint.executableURL = URL(fileURLWithPath: "/usr/bin/plutil")
        lint.arguments = ["-lint", manager.plist.path]
        try lint.run()
        lint.waitUntilExit()
        XCTAssertEqual(lint.terminationStatus, 0)
        try manager.setEnabled(false)
        try manager.setEnabled(false)
        XCTAssertFalse(manager.isEnabled())
    }

    func testFallbackUsesProvidedHome() {
        let manager = LoginItemManager(home: URL(fileURLWithPath: "/example"), executablePath: nil)
        XCTAssertEqual(manager.executablePath, "/example/Applications/BiliTrans.app/Contents/MacOS/BiliTransMenu")
    }
}
