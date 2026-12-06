#if canImport(Security)
import Foundation
import Security

public struct KeychainError: Error, Equatable, Sendable {
    public let status: OSStatus
}

/// Session tokens in the Keychain. They are readable after the first unlock
/// (so background audio can keep refreshing progress) and never leave this
/// device: no iCloud sync, not included in backups to a new phone.
public struct KeychainTokenStore: TokenStore {
    private let service: String

    public init(service: String = "tv.skein.iosplayer.session") {
        self.service = service
    }

    public func token(for accountID: String) -> String? {
        var query = base(accountID)
        query[kSecReturnData as String] = true
        query[kSecMatchLimit as String] = kSecMatchLimitOne
        var out: CFTypeRef?
        guard SecItemCopyMatching(query as CFDictionary, &out) == errSecSuccess,
              let data = out as? Data else { return nil }
        return String(data: data, encoding: .utf8)
    }

    public func setToken(_ token: String, for accountID: String) throws {
        let data = Data(token.utf8)
        let update = [kSecValueData as String: data]
        var status = SecItemUpdate(base(accountID) as CFDictionary, update as CFDictionary)
        if status == errSecItemNotFound {
            var add = base(accountID)
            add[kSecValueData as String] = data
            add[kSecAttrAccessible as String] = kSecAttrAccessibleAfterFirstUnlockThisDeviceOnly
            status = SecItemAdd(add as CFDictionary, nil)
        }
        guard status == errSecSuccess else { throw KeychainError(status: status) }
    }

    public func removeToken(for accountID: String) {
        SecItemDelete(base(accountID) as CFDictionary)
    }

    private func base(_ accountID: String) -> [String: Any] {
        [
            kSecClass as String: kSecClassGenericPassword,
            kSecAttrService as String: service,
            kSecAttrAccount as String: accountID,
            kSecAttrSynchronizable as String: false,
        ]
    }
}
#endif
