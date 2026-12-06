// swift-tools-version:5.10
// SkeinKit: everything the iOS app (and later the tvOS app) shares that is not UI.
//   SkeinAPI   the typed client, generated at build time from api/openapi/skein.yaml
//   SkeinCore  server address rules, accounts, token storage, auth, playback planning
import PackageDescription

let package = Package(
    name: "SkeinKit",
    platforms: [.iOS(.v17), .tvOS(.v17), .macOS(.v14)],
    products: [
        .library(name: "SkeinAPI", targets: ["SkeinAPI"]),
        .library(name: "SkeinCore", targets: ["SkeinCore"]),
    ],
    dependencies: [
        .package(url: "https://github.com/apple/swift-openapi-generator", from: "1.3.0"),
        .package(url: "https://github.com/apple/swift-openapi-runtime", from: "1.5.0"),
        .package(url: "https://github.com/apple/swift-openapi-urlsession", from: "1.0.2"),
        .package(url: "https://github.com/apple/swift-http-types", from: "1.3.0"),
    ],
    targets: [
        // openapi.yaml in this target is a build-time copy of the shared spec
        // (scripts/sync-spec.sh); it is not committed.
        .target(
            name: "SkeinAPI",
            dependencies: [.product(name: "OpenAPIRuntime", package: "swift-openapi-runtime")],
            plugins: [.plugin(name: "OpenAPIGenerator", package: "swift-openapi-generator")]
        ),
        .target(
            name: "SkeinCore",
            dependencies: [
                "SkeinAPI",
                .product(name: "OpenAPIRuntime", package: "swift-openapi-runtime"),
                .product(name: "OpenAPIURLSession", package: "swift-openapi-urlsession"),
                .product(name: "HTTPTypes", package: "swift-http-types"),
            ]
        ),
        .testTarget(name: "SkeinCoreTests", dependencies: ["SkeinCore"]),
    ]
)
