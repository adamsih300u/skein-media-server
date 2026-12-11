import Foundation

/// What this app tells the server about itself on every call (ADR 0062).
public enum ClientInfo {
    /// The app's own SemVer from its Info.plist. A test run has none and reads `dev`.
    public static var version: String {
        (Bundle.main.object(forInfoDictionaryKey: "CFBundleShortVersionString") as? String) ?? "dev"
    }

    /// The `X-Skein-Client` value, such as `ios/1.0.1`.
    public static var header: String { "ios/\(version)" }
}
