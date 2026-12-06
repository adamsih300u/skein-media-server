import Foundation

/// Where session tokens live. Tokens are secrets, so the real implementation
/// is the Keychain; tests use the in-memory one.
public protocol TokenStore: Sendable {
    func token(for accountID: String) -> String?
    func setToken(_ token: String, for accountID: String) throws
    func removeToken(for accountID: String)
}

public final class InMemoryTokenStore: TokenStore, @unchecked Sendable {
    private let lock = NSLock()
    private var tokens: [String: String] = [:]

    public init() {}

    public func token(for accountID: String) -> String? {
        lock.lock(); defer { lock.unlock() }
        return tokens[accountID]
    }

    public func setToken(_ token: String, for accountID: String) throws {
        lock.lock(); defer { lock.unlock() }
        tokens[accountID] = token
    }

    public func removeToken(for accountID: String) {
        lock.lock(); defer { lock.unlock() }
        tokens[accountID] = nil
    }
}
