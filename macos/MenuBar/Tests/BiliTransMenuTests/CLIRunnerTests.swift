import Foundation
import XCTest
@testable import BiliTransMenu

final class CLIRunnerTests: XCTestCase {
    func testPathPriorityAndFallback() {
        let home = URL(fileURLWithPath: "/Users/Test User")
        let paths = [
            "/custom/bili-trans", "/Users/Test User/.local/bin/bili-trans",
            "/opt/homebrew/bin/bili-trans", "/usr/local/bin/bili-trans",
        ]
        for index in paths.indices {
            let available = Set(paths[index...])
            let resolved = CLIRunner.locate(environment: ["BILI_TRANS_BIN": paths[0]], home: home) {
                available.contains($0)
            }
            XCTAssertEqual(resolved, paths[index])
        }
        XCTAssertNil(CLIRunner.locate(environment: ["BILI_TRANS_BIN": "relative"], home: home) { $0 == "relative" })
        XCTAssertNil(CLIRunner.locate(environment: [:], home: home) { _ in false })
    }
}
