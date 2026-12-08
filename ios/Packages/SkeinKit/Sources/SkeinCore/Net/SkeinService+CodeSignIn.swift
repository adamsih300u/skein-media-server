import SkeinAPI

public typealias CodeRequest = Components.Schemas.CodeRequest

/// Approving the code a TV is showing (ADR 0019).
extension SkeinService {
    /// Which device is waiting on this code.
    public func codeRequest(_ code: String) async throws -> CodeRequest {
        try await waiting {
            switch try await client.getCodeRequest(path: .init(code: code)) {
            case .ok(let ok): return try ok.body.json
            default: throw SkeinError.server("Unexpected answer.")
            }
        }
    }

    /// Signs that device in as the current user.
    public func approveCode(_ code: String) async throws {
        try await waiting { _ = try await client.approveCodeSignIn(path: .init(code: code)) }
    }

    /// Says what "not found" means here: the code, not a library item.
    private func waiting<T>(_ work: () async throws -> T) async throws -> T {
        do {
            return try await call(work)
        } catch SkeinError.notFound {
            throw SkeinError.server("No device is waiting with that code. Get a new one on the TV.")
        }
    }
}
