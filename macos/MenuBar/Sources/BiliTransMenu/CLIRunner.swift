import Foundation

struct CLIResult {
    let status: Int32
    let output: String
}

struct CLIRunner {
    static func locate(
        environment: [String: String] = ProcessInfo.processInfo.environment,
        home: URL = FileManager.default.homeDirectoryForCurrentUser,
        isExecutable: (String) -> Bool = FileManager.default.isExecutableFile(atPath:)
    ) -> String? {
        let candidates: [String?] = [
            environment["BILI_TRANS_BIN"],
            home.appendingPathComponent(".local/bin/bili-trans").path,
            "/opt/homebrew/bin/bili-trans",
            "/usr/local/bin/bili-trans",
        ]
        return candidates.compactMap { $0 }.first { $0.hasPrefix("/") && isExecutable($0) }
    }

    func run(_ arguments: [String]) async -> CLIResult {
        await Task.detached(priority: .utility) {
            guard let executable = Self.locate() else {
                return CLIResult(status: 127, output: "找不到 bili-trans。请运行 make install 或设置 BILI_TRANS_BIN。")
            }
            let process = Process()
            let pipe = Pipe()
            process.executableURL = URL(fileURLWithPath: executable)
            process.arguments = arguments
            process.standardInput = FileHandle.nullDevice
            process.standardOutput = pipe
            process.standardError = pipe
            do {
                try process.run()
                let data = pipe.fileHandleForReading.readDataToEndOfFile()
                process.waitUntilExit()
                return CLIResult(status: process.terminationStatus, output: String(decoding: data, as: UTF8.self))
            } catch {
                return CLIResult(status: 126, output: "无法执行 bili-trans：\(error.localizedDescription)")
            }
        }.value
    }
}

struct Connections: Decodable {
    let healthURL: URL
    let baseURL: URL
    let chatURL: URL
    let defaultModel: String
    let vscode: [String: String]

    private enum CodingKeys: String, CodingKey {
        case healthURL = "health_url"
        case baseURL = "base_url"
        case chatURL = "chat_url"
        case defaultModel = "default_model"
        case vscode
    }
}
