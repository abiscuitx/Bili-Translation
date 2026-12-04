import Foundation

struct LoginItemManager {
    static let label = "com.local.bili-trans.menubar"
    let home: URL
    let executablePath: String

    init(
        home: URL = FileManager.default.homeDirectoryForCurrentUser,
        executablePath: String? = Bundle.main.executablePath
    ) {
        self.home = home
        self.executablePath = executablePath
            ?? home.appendingPathComponent("Applications/BiliTrans.app/Contents/MacOS/BiliTransMenu").path
    }

    var plist: URL {
        home.appendingPathComponent("Library/LaunchAgents/\(Self.label).plist")
    }

    func isEnabled() -> Bool {
        FileManager.default.fileExists(atPath: plist.path)
    }

    func setEnabled(_ enabled: Bool) throws {
        if enabled {
            try FileManager.default.createDirectory(at: plist.deletingLastPathComponent(), withIntermediateDirectories: true)
            let properties: [String: Any] = [
                "Label": Self.label,
                "ProgramArguments": [executablePath],
                "RunAtLoad": true,
            ]
            let data = try PropertyListSerialization.data(fromPropertyList: properties, format: .xml, options: 0)
            try data.write(to: plist, options: .atomic)
        } else {
            do {
                try FileManager.default.removeItem(at: plist)
            } catch CocoaError.fileNoSuchFile {
                // It is already disabled.
            }
        }
    }
}
