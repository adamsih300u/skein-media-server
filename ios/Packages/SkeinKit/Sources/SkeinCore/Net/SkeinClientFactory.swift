import Foundation
#if canImport(FoundationNetworking)
import FoundationNetworking  // URLSession lives here on Linux (CI checks only)
#endif
import OpenAPIRuntime
import OpenAPIURLSession
import SkeinAPI

/// Builds the generated `Client` for one server. All calls go through
/// `URLSession` with App Transport Security and the system trust store
/// (no custom certificate handling), and carry no cookies.
public enum SkeinClientFactory {
    public static func makeClient(
        server: ServerAddress,
        token: @escaping @Sendable () -> String?,
        onUnauthorized: @escaping @Sendable () -> Void = {},
        transport: (any ClientTransport)? = nil
    ) -> Client {
        Client(
            serverURL: server.apiBase,
            configuration: .init(dateTranscoder: ServerDateTranscoder()),
            transport: transport ?? URLSessionTransport(configuration: .init(session: makeSession())),
            // First is outermost: errors are thrown only after auth has seen the status.
            middlewares: [ErrorMiddleware(), AuthMiddleware(token: token, onUnauthorized: onUnauthorized)]
        )
    }

    static func makeSession() -> URLSession {
        let config = URLSessionConfiguration.ephemeral
        config.httpCookieStorage = nil
        config.httpShouldSetCookies = false
        config.timeoutIntervalForRequest = 20
        return URLSession(configuration: config)
    }
}
