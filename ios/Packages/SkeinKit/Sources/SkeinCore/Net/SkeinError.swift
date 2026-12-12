import Foundation
#if canImport(FoundationNetworking)
import FoundationNetworking  // URLError lives here on Linux
#endif

/// Every failure the UI needs to tell apart. Endpoint helpers map the
/// generated client's response cases onto these, so views never switch over
/// generated `Output` enums.
public enum SkeinError: Error, Equatable, Sendable {
    /// The token is missing, expired or was revoked: sign in again.
    case unauthorized
    /// Wrong user name or password (or a bad setup code).
    case invalidCredentials(String)
    case forbidden(String)
    case notFound
    /// Too many failed sign-ins; try again after this many seconds.
    case rateLimited(retryAfter: Int?)
    /// The user's viewing budget is used up (HTTP 403 on playback).
    case budgetExhausted(nextAt: Date?)
    case server(String)
    case notASkeinServer
    case network(String)

    public var message: String {
        switch self {
        case .unauthorized: return "Your session has ended. Please sign in again."
        case .invalidCredentials(let text): return text.isEmpty ? "The user name or password is wrong." : text
        case .forbidden(let text): return text.isEmpty ? "You don't have access to that." : text
        case .notFound: return "That item isn't available."
        case .rateLimited(let secs):
            return secs.map { "Too many attempts. Try again in \($0) seconds." } ?? "Too many attempts. Try again later."
        case .budgetExhausted: return "Your viewing limit for now has been reached."
        case .server(let text): return text
        case .notASkeinServer: return "That address is not a Skein server. Check the address and choose Connect."
        case .network(let text): return text
        }
    }

    /// A call the app itself gave up on (the view went away or reloaded).
    /// Nothing went wrong, so nothing should be shown.
    public static func isCancellation(_ error: Error) -> Bool {
        error is CancellationError || (error as? URLError)?.code == .cancelled
    }

    /// Wraps a transport failure (offline, TLS, timeout) in a readable error.
    public static func from(_ error: Error) -> SkeinError {
        if let known = error as? SkeinError { return known }
        if error is DecodingError { return .server("The server sent something this app couldn't read.") }
        let ns = error as NSError
        if ns.domain == NSURLErrorDomain {
            switch ns.code {
            case NSURLErrorNotConnectedToInternet: return .network("You're offline.")
            case NSURLErrorTimedOut: return .network("The server took too long to answer.")
            case NSURLErrorCannotFindHost, NSURLErrorCannotConnectToHost:
                return .network("Can't reach the server. Check the address and that you're on the right network.")
            case NSURLErrorServerCertificateUntrusted, NSURLErrorServerCertificateHasBadDate,
                 NSURLErrorServerCertificateHasUnknownRoot, NSURLErrorSecureConnectionFailed:
                return .network("The server's certificate isn't trusted, so the app won't connect.")
            default: break
            }
        }
        return .network(error.localizedDescription)
    }
}
