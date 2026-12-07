import SkeinAPI

public typealias ActiveStream = Components.Schemas.ActiveStream

/// Telling the server what this phone is playing, and the admin's list.
extension SkeinService {
    /// `id` is the movie, episode, track or book part being played.
    public func reportNowPlaying(id: String, positionMs: Int64, durationMs: Int64, paused: Bool) async throws {
        try await call {
            let body = Components.Schemas.NowPlayingReport(
                kind: .item, id: id, positionMs: max(positionMs, 0), durationMs: max(durationMs, 0),
                paused: paused, client: "Skein for iPhone")
            _ = try await client.reportNowPlaying(body: .json(body))
        }
    }

    public func stopNowPlaying(id: String) async throws {
        try await call { _ = try await client.stopNowPlaying(query: .init(id: id)) }
    }

    /// Everything being played on the server (admins).
    public func nowPlaying() async throws -> [ActiveStream] {
        try await call {
            switch try await client.listNowPlaying() {
            case .ok(let ok): return try ok.body.json
            case .forbidden: throw SkeinError.server("Only admins can see this.")
            default: throw SkeinError.server("Unexpected answer.")
            }
        }
    }
}
