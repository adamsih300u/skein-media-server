import Foundation

/// One signed-in user on one server. Holds no secret: the session token lives
/// in the Keychain under `id` (see `TokenStore`).
public struct Account: Hashable, Codable, Identifiable, Sendable {
    public let id: String
    public let server: ServerAddress
    public let serverName: String
    public let userID: String
    public let userName: String
    public let isAdmin: Bool

    public init(server: ServerAddress, serverName: String, userID: String, userName: String, isAdmin: Bool) {
        self.id = "\(server.root.absoluteString)|\(userID)"
        self.server = server
        self.serverName = serverName
        self.userID = userID
        self.userName = userName
        self.isAdmin = isAdmin
    }
}
