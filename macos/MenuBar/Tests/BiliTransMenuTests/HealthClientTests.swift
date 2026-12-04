import Foundation
import XCTest
@testable import BiliTransMenu

final class HealthClientTests: XCTestCase {
    private let url = URL(string: "http://127.0.0.1:18080/health")!

    func testDecodesHealth() async throws {
        let client = HealthClient { request in
            XCTAssertEqual(request.timeoutInterval, 1.5)
            XCTAssertEqual(request.url, self.url)
            return self.response("""
                {"status":"ok","version":"0.1.0","listen":"127.0.0.1:18080",
                "default_model":"Index-Translate-35B-A3B","active_requests":1,"max_concurrency":3,
                "total_requests":42,"failed_requests":2,"retried_requests":4,"uptime_sec":60}
                """)
        }
        let response = await client.check(url)
        let health = try XCTUnwrap(response)
        XCTAssertEqual(health.listen, "127.0.0.1:18080")
        XCTAssertEqual(health.defaultModel, "Index-Translate-35B-A3B")
        XCTAssertEqual(health.activeRequests, 1)
        XCTAssertEqual(health.maxConcurrency, 3)
        XCTAssertEqual(health.totalRequests, 42)
        XCTAssertEqual(health.failedRequests, 2)
        XCTAssertEqual(health.retriedRequests, 4)
    }

    func testMissingAndMalformedOptionalFields() async throws {
        let client = HealthClient { _ in
            self.response(#"{"status":"ok","listen":"127.0.0.1:18080","total_requests":"unknown"}"#)
        }
        let response = await client.check(url)
        let health = try XCTUnwrap(response)
        XCTAssertNil(health.defaultModel)
        XCTAssertNil(health.totalRequests)
    }

    func testDisconnectedOrUnexpectedResponse() async {
        let disconnected = await HealthClient { _ in throw URLError(.notConnectedToInternet) }.check(url)
        XCTAssertNil(disconnected)
        let unavailable = await HealthClient { _ in self.response("{}", status: 503) }.check(url)
        XCTAssertNil(unavailable)
        let invalid = await HealthClient { _ in self.response(#"{"status":"ok"}"#) }.check(url)
        XCTAssertNil(invalid)
    }

    private func response(_ json: String, status: Int = 200) -> (Data, URLResponse) {
        (Data(json.utf8), HTTPURLResponse(url: url, statusCode: status, httpVersion: nil, headerFields: nil)!)
    }
}
