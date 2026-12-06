import Foundation

/// The saved accounts and which one is active. Plain data only; tokens are in
/// the `TokenStore`. Several accounts can be saved so a household can switch
/// user without typing a password, as the web client does.
public final class AccountStore: @unchecked Sendable {
    private let defaults: UserDefaults
    private let lock = NSLock()
    private let accountsKey = "skein.accounts"
    private let activeKey = "skein.activeAccount"

    public init(defaults: UserDefaults = .standard) {
        self.defaults = defaults
    }

    public var accounts: [Account] {
        lock.lock(); defer { lock.unlock() }
        return load()
    }

    public var active: Account? {
        lock.lock(); defer { lock.unlock() }
        let id = defaults.string(forKey: activeKey)
        return load().first { $0.id == id }
    }

    /// Saves (or replaces) an account and makes it the active one.
    public func activate(_ account: Account) {
        lock.lock(); defer { lock.unlock() }
        var all = load().filter { $0.id != account.id }
        all.append(account)
        save(all)
        defaults.set(account.id, forKey: activeKey)
    }

    public func setActive(_ account: Account?) {
        lock.lock(); defer { lock.unlock() }
        defaults.set(account?.id, forKey: activeKey)
    }

    public func remove(_ account: Account) {
        lock.lock(); defer { lock.unlock() }
        save(load().filter { $0.id != account.id })
        if defaults.string(forKey: activeKey) == account.id { defaults.removeObject(forKey: activeKey) }
    }

    private func load() -> [Account] {
        guard let data = defaults.data(forKey: accountsKey) else { return [] }
        return (try? JSONDecoder().decode([Account].self, from: data)) ?? []
    }

    private func save(_ accounts: [Account]) {
        if let data = try? JSONEncoder().encode(accounts) { defaults.set(data, forKey: accountsKey) }
    }
}
