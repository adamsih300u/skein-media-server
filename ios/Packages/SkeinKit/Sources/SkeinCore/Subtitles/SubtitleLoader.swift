import Foundation
#if canImport(FoundationNetworking)
import FoundationNetworking
#endif

/// Fetches one text subtitle track (WebVTT) for an item and parses it. The
/// token goes in a header like every other call. The endpoint returns plain
/// text, so this is a small direct request rather than a generated call.
public struct SubtitleLoader: Sendable {
    let server: ServerAddress
    let token: String
    let itemID: String

    public init(server: ServerAddress, token: String, itemID: String) {
        self.server = server
        self.token = token
        self.itemID = itemID
    }

    public func load(streamIndex: Int) async throws -> CueTimeline {
        var request = URLRequest(url: server.apiBase.appendingPathComponent("items/\(itemID)/subtitles/\(streamIndex)"))
        request.setValue("Bearer \(token)", forHTTPHeaderField: "Authorization")
        request.timeoutInterval = 60
        let (data, response) = try await Self.fetch(request)
        guard let http = response as? HTTPURLResponse, http.statusCode == 200,
              let text = String(data: data, encoding: .utf8) else {
            throw SkeinError.server("The subtitles could not be loaded.")
        }
        return CueTimeline(cues: WebVTT.parse(text))
    }

    /// Callback form, because Linux Foundation (used for CI tests) has no async `data(for:)`.
    private static func fetch(_ request: URLRequest) async throws -> (Data, URLResponse) {
        try await withCheckedThrowingContinuation { continuation in
            URLSession.shared.dataTask(with: request) { data, response, error in
                if let error {
                    continuation.resume(throwing: error)
                } else if let data, let response {
                    continuation.resume(returning: (data, response))
                } else {
                    continuation.resume(throwing: SkeinError.server("The subtitles could not be loaded."))
                }
            }.resume()
        }
    }
}
