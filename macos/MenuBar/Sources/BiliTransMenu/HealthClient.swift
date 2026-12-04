import Foundation

struct Health: Decodable {
    let status: String
    let listen: String
    let defaultModel: String?
    let activeRequests: Int?
    let maxConcurrency: Int?
    let totalRequests: UInt64?
    let failedRequests: UInt64?
    let retriedRequests: UInt64?

    private enum CodingKeys: String, CodingKey {
        case status, listen
        case defaultModel = "default_model"
        case activeRequests = "active_requests"
        case maxConcurrency = "max_concurrency"
        case totalRequests = "total_requests"
        case failedRequests = "failed_requests"
        case retriedRequests = "retried_requests"
    }

    init(from decoder: Decoder) throws {
        let values = try decoder.container(keyedBy: CodingKeys.self)
        status = try values.decode(String.self, forKey: .status)
        listen = try values.decode(String.self, forKey: .listen)
        defaultModel = try? values.decode(String.self, forKey: .defaultModel)
        activeRequests = try? values.decode(Int.self, forKey: .activeRequests)
        maxConcurrency = try? values.decode(Int.self, forKey: .maxConcurrency)
        totalRequests = try? values.decode(UInt64.self, forKey: .totalRequests)
        failedRequests = try? values.decode(UInt64.self, forKey: .failedRequests)
        retriedRequests = try? values.decode(UInt64.self, forKey: .retriedRequests)
    }
}

private final class NoRedirect: NSObject, URLSessionTaskDelegate {
    func urlSession(
        _ session: URLSession, task: URLSessionTask, willPerformHTTPRedirection response: HTTPURLResponse,
        newRequest request: URLRequest, completionHandler: @escaping (URLRequest?) -> Void
    ) {
        completionHandler(nil)
    }
}

struct HealthClient {
    static let timeout: TimeInterval = 1.5
    let fetch: (URLRequest) async throws -> (Data, URLResponse)

    init(fetch: ((URLRequest) async throws -> (Data, URLResponse))? = nil) {
        if let fetch {
            self.fetch = fetch
        } else {
            let configuration = URLSessionConfiguration.ephemeral
            configuration.timeoutIntervalForRequest = Self.timeout
            configuration.timeoutIntervalForResource = Self.timeout
            configuration.connectionProxyDictionary = [:]
            let session = URLSession(configuration: configuration, delegate: NoRedirect(), delegateQueue: nil)
            self.fetch = { try await session.data(for: $0) }
        }
    }

    func check(_ url: URL) async -> Health? {
        let request = URLRequest(url: url, cachePolicy: .reloadIgnoringLocalCacheData, timeoutInterval: Self.timeout)
        guard let (data, response) = try? await fetch(request),
              (response as? HTTPURLResponse)?.statusCode == 200,
              let health = try? JSONDecoder().decode(Health.self, from: data),
              health.status == "ok", !health.listen.isEmpty else { return nil }
        return health
    }
}
