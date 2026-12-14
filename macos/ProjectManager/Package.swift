// swift-tools-version: 5.9
import PackageDescription

let package = Package(
    name: "ProjectManager",
    platforms: [.macOS(.v13)],
    products: [
        .executable(name: "ProjectManager", targets: ["ProjectManager"])
    ],
    targets: [
        .executableTarget(
            name: "ProjectManager",
            path: "Sources/ProjectManager"
        )
    ]
)
