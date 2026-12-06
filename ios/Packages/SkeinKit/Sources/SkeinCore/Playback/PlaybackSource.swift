import Foundation

/// What the player needs to open an item: a URL and the headers to send with
/// every request for it (playlist, segments, byte ranges). The token travels
/// in a header, never in the URL, so it stays out of logs and caches.
public struct PlaybackSource: Sendable {
    public let url: URL
    public let headers: [String: String]
    public let plan: PlaybackPlan

    public var isHLS: Bool { plan.mode != .direct }
    /// Where to start, in seconds. The server says where you left off.
    public var resumeSeconds: Double { Double(plan.resumeMs ?? 0) / 1000 }

    public init(url: URL, headers: [String: String], plan: PlaybackPlan) {
        self.url = url
        self.headers = headers
        self.plan = plan
    }

    /// Picks the stream or HLS URL the plan names. Throws if the plan has none
    /// or points off the server.
    public static func make(plan: PlaybackPlan, server: ServerAddress, token: String) throws -> PlaybackSource {
        let path = plan.mode == .direct ? plan.streamUrl : plan.hlsUrl
        guard let path, let url = server.resolve(path) else {
            throw SkeinError.server("The server did not say where to play this from.")
        }
        return PlaybackSource(url: url, headers: ["Authorization": "Bearer \(token)"], plan: plan)
    }
}
