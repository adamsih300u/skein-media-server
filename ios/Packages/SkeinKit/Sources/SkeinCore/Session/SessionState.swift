import Foundation

/// Where the user is in the connect, sign-in and browse flow. The root view
/// switches on this and nothing else.
public enum SessionState: Equatable, Sendable {
    /// Reading saved accounts and checking the token.
    case restoring
    /// No server yet: show the address screen.
    case needsServer
    /// The server is known; ask for a name and password.
    case needsSignIn(server: ServerAddress, serverName: String)
    case signedIn(Account)
}
