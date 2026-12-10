import Foundation
import Observation

/// Owns sign-in state for the whole app: which server, which user, the token
/// (in the Keychain), and a `SkeinService` bound to the active account.
@MainActor
@Observable
public final class SessionManager {
    public private(set) var state: SessionState = .restoring
    public private(set) var accounts: [Account] = []
    /// The service for the active account, or an anonymous one while signing in.
    public private(set) var service: SkeinService?

    private let accountStore: AccountStore
    private let tokens: TokenStore
    private let deviceID: String
    private let deviceName: String

    public init(accountStore: AccountStore = AccountStore(), tokens: TokenStore, deviceName: String) {
        self.accountStore = accountStore
        self.tokens = tokens
        self.deviceName = deviceName
        self.deviceID = Self.installID()
        self.accounts = accountStore.accounts
    }

    // MARK: launch

    /// Opens the saved account if its token still works. Offline is not a
    /// reason to sign out: the user stays signed in and calls fail on their own.
    public func restore() async {
        accounts = accountStore.accounts
        guard let account = accountStore.active, tokens.token(for: account.id) != nil else {
            state = accounts.isEmpty ? .needsServer : .needsSignIn(server: accounts[0].server, serverName: accounts[0].serverName)
            return
        }
        open(account)
        do {
            _ = try await service?.me()
        } catch SkeinError.unauthorized {
            expire(account)
        } catch {
            // Offline or server down: keep the session.
        }
    }

    // MARK: connect and sign in

    /// Checks that the address is a Skein server, then asks for credentials.
    public func connect(address input: String) async throws {
        let address = try ServerAddress(userInput: input)
        let anonymous = SkeinService.make(server: address, token: { nil })
        let info: SystemInfo
        do {
            info = try await anonymous.systemInfo()
        } catch SkeinError.notASkeinServer {
            throw SkeinError.notASkeinServer
        } catch let error as SkeinError {
            if case .network = error { throw error }
            throw SkeinError.notASkeinServer
        } catch {
            // The body did not decode as Skein's system info.
            throw SkeinError.notASkeinServer
        }
        service = anonymous
        state = .needsSignIn(server: address, serverName: info.name)
    }

    public func signIn(username: String, password: String) async throws {
        guard case .needsSignIn(let server, let serverName) = state, let service else { return }
        let session = try await service.login(
            username: username, password: password, deviceID: deviceID, deviceName: deviceName)
        let account = Account(
            server: server, serverName: serverName,
            userID: session.user.id, userName: session.user.name, isAdmin: session.user.isAdmin)
        try tokens.setToken(session.token, for: account.id)
        accountStore.activate(account)
        accounts = accountStore.accounts
        open(account)
    }

    // MARK: playback

    /// Asks the server how to play an item on this device and returns the URL
    /// and headers for the player. The server converts only what this device
    /// cannot play.
    public func playbackSource(
        itemID: String, audioIndex: Int? = nil, languageFilter: Bool? = nil, maxHeight: Int? = nil
    ) async throws -> PlaybackSource {
        guard case .signedIn(let account) = state, let service,
              let token = tokens.token(for: account.id) else { throw SkeinError.unauthorized }
        var capabilities = DeviceCapabilities.current
        capabilities.maxHeight = maxHeight
        let plan = try await service.planPlayback(
            id: itemID, capabilities: capabilities, audioIndex: audioIndex, languageFilter: languageFilter)
        return try PlaybackSource.make(plan: plan, server: account.server, token: token)
    }

    /// Tells the server whether you keep captions on, so every title starts the same way.
    public func setCaptionsOn(_ on: Bool) async {
        try? await service?.setCaptionsOn(on)
    }

    /// Loads subtitle tracks for one item with the signed-in user's token.
    public func subtitleLoader(itemID: String) -> SubtitleLoader? {
        guard case .signedIn(let account) = state, let token = tokens.token(for: account.id) else { return nil }
        return SubtitleLoader(server: account.server, token: token, itemID: itemID)
    }

    // MARK: switching and leaving

    public func switchTo(_ account: Account) {
        if tokens.token(for: account.id) != nil {
            accountStore.setActive(account)
            open(account)
        } else {
            service = SkeinService.make(server: account.server, token: { nil })
            state = .needsSignIn(server: account.server, serverName: account.serverName)
        }
    }

    /// Sign in as someone else on the current server.
    public func addUser() {
        guard case .signedIn(let account) = state else { return }
        service = SkeinService.make(server: account.server, token: { nil })
        state = .needsSignIn(server: account.server, serverName: account.serverName)
    }

    public func useAnotherServer() {
        service = nil
        state = .needsServer
    }

    /// Ends the session on the server (best effort) and forgets it here.
    public func signOut() async {
        guard case .signedIn(let account) = state else { return }
        try? await service?.logout()
        tokens.removeToken(for: account.id)
        accountStore.remove(account)
        accounts = accountStore.accounts
        service = nil
        if let next = accounts.first, tokens.token(for: next.id) != nil {
            accountStore.setActive(next)
            open(next)
        } else {
            state = .needsServer
        }
    }

    // MARK: internals

    private func open(_ account: Account) {
        let id = account.id
        let tokens = tokens
        service = SkeinService.make(
            server: account.server,
            token: { tokens.token(for: id) },
            onUnauthorized: { [weak self] in
                let manager = self
                Task { @MainActor in manager?.expireIfActive(id) }
            }
        )
        state = .signedIn(account)
    }

    private func expireIfActive(_ id: String) {
        if case .signedIn(let account) = state, account.id == id { expire(account) }
    }

    /// The server no longer accepts the token: drop it and ask for the password.
    private func expire(_ account: Account) {
        tokens.removeToken(for: account.id)
        service = SkeinService.make(server: account.server, token: { nil })
        state = .needsSignIn(server: account.server, serverName: account.serverName)
    }

    /// A random id for this install, so signing in again on the same phone
    /// replaces its old session instead of piling up new ones.
    private static func installID() -> String {
        let key = "skein.installID"
        if let id = UserDefaults.standard.string(forKey: key) { return id }
        let id = UUID().uuidString
        UserDefaults.standard.set(id, forKey: key)
        return id
    }
}
