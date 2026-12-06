import Foundation

/// Why a typed server address was refused.
public enum ServerAddressError: Error, Equatable, Sendable {
    case empty
    case malformed
    /// Plain HTTP is only accepted for machines on the local network.
    case cleartextNotAllowed
}

/// A Skein server's root URL, normalised from whatever the user typed.
///
/// Security rule: HTTPS is required, except for hosts that are plainly on the
/// local network (localhost, `.local`, single-label names and private IP
/// ranges). That matches the App Transport Security exception in project.yml,
/// so the app never sends a token over the open internet in the clear.
public struct ServerAddress: Hashable, Codable, Sendable {
    public let root: URL

    public init(root: URL) {
        self.root = root
    }

    /// Parses user input such as `skein.example.com`, `192.168.1.5:8096` or
    /// `https://host/web`. A bare host gets `https://`, except on the local
    /// network where `http://` is assumed.
    public init(userInput: String) throws {
        var text = userInput.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !text.isEmpty else { throw ServerAddressError.empty }
        if !text.contains("://") {
            let host = Self.hostPart(of: text)
            text = (Self.isLocalHost(host) ? "http://" : "https://") + text
        }
        guard var parts = URLComponents(string: text),
              let scheme = parts.scheme?.lowercased(), scheme == "http" || scheme == "https",
              let host = parts.host, !host.isEmpty
        else { throw ServerAddressError.malformed }

        parts.scheme = scheme
        parts.host = host.lowercased()
        parts.query = nil
        parts.fragment = nil
        parts.user = nil
        parts.password = nil
        parts.path = Self.cleanedPath(parts.path)

        if scheme == "http" && !Self.isLocalHost(host) { throw ServerAddressError.cleartextNotAllowed }
        guard let url = parts.url else { throw ServerAddressError.malformed }
        self.root = url
    }

    /// Base URL for the generated client; the spec's paths hang off `/api/v1`.
    public var apiBase: URL { root.appendingPathComponent("api/v1") }

    public var isCleartext: Bool { root.scheme == "http" }

    public var displayName: String {
        let host = root.host ?? root.absoluteString
        if let port = root.port { return "\(host):\(port)" }
        return host
    }

    /// Resolves a path the server hands out ("relative to the server root").
    public func resolve(_ relativePath: String) -> URL? {
        var path = relativePath
        if path.hasPrefix("/") { path.removeFirst() }
        guard !path.contains("://") else { return nil }
        return URL(string: path, relativeTo: rootWithSlash)?.absoluteURL
    }

    private var rootWithSlash: URL {
        root.absoluteString.hasSuffix("/") ? root : URL(string: root.absoluteString + "/") ?? root
    }

    // MARK: helpers

    private static func cleanedPath(_ path: String) -> String {
        var p = path
        while p.hasSuffix("/") { p.removeLast() }
        for suffix in ["/web", "/api/v1", "/api"] where p.lowercased().hasSuffix(suffix) {
            p.removeLast(suffix.count)
            break
        }
        while p.hasSuffix("/") { p.removeLast() }
        return p
    }

    private static func hostPart(of text: String) -> String {
        var host = text
        if let slash = host.firstIndex(of: "/") { host = String(host[..<slash]) }
        if host.hasPrefix("["), let close = host.firstIndex(of: "]") {
            return String(host[host.index(after: host.startIndex)..<close])
        }
        if let colon = host.lastIndex(of: ":"), host.filter({ $0 == ":" }).count == 1 {
            host = String(host[..<colon])
        }
        return host
    }

    /// True for hosts that never leave the local network.
    public static func isLocalHost(_ rawHost: String) -> Bool {
        let host = rawHost.lowercased()
        if host == "localhost" || host.hasSuffix(".local") || host.hasSuffix(".lan") { return true }
        if host == "::1" || host.hasPrefix("fe80:") { return true }
        let octets = host.split(separator: ".", omittingEmptySubsequences: false).compactMap { Int($0) }
        if octets.count == 4, octets.allSatisfy({ (0...255).contains($0) }) {
            switch (octets[0], octets[1]) {
            case (10, _), (127, _), (192, 168), (169, 254): return true
            case (172, 16...31): return true
            default: return false
            }
        }
        // A single-label name ("nas", "devbox") only resolves on a local network.
        return !host.contains(".") && !host.contains(":")
    }
}
