// swift-tools-version: 5.7
import PackageDescription

let package = Package(
    name: "BiliTransMenu",
    platforms: [.macOS(.v13)],
    products: [.executable(name: "BiliTransMenu", targets: ["BiliTransMenu"])],
    targets: [
        .executableTarget(name: "BiliTransMenu"),
        .testTarget(name: "BiliTransMenuTests", dependencies: ["BiliTransMenu"]),
    ]
)
