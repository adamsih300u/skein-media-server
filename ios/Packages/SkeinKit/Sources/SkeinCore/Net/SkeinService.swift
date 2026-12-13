import Foundation
import OpenAPIRuntime
import SkeinAPI

/// The calls the app makes, each returning a generated type or throwing a
/// `SkeinError`. It wraps the generated `APIProtocol`, so tests can hand it a
/// fake client. Add a method here when a new screen needs a new endpoint
/// (after adding the endpoint to api/openapi/skein.yaml).
public struct SkeinService: Sendable {
    let client: any APIProtocol

    public init(client: any APIProtocol) {
        self.client = client
    }

    public static func make(
        server: ServerAddress,
        token: @escaping @Sendable () -> String?,
        onUnauthorized: @escaping @Sendable () -> Void = {}
    ) -> SkeinService {
        SkeinService(client: SkeinClientFactory.makeClient(server: server, token: token, onUnauthorized: onUnauthorized))
    }

    // MARK: server and session

    public func systemInfo() async throws -> SystemInfo {
        try await call {
            switch try await client.getSystemInfo() {
            case .ok(let ok): return try ok.body.json
            default: throw SkeinError.notASkeinServer
            }
        }
    }

    public func appearance() async throws -> Appearance {
        try await call {
            switch try await client.getAppearance() {
            case .ok(let ok): return try ok.body.json
            default: throw SkeinError.server("Unexpected answer.")
            }
        }
    }

    /// The signed-in person's theme, library chooser and Home layout (ADR 0034).
    public func userAppearance() async throws -> UserAppearance {
        try await call {
            switch try await client.getUserAppearance() {
            case .ok(let ok): return try ok.body.json
            default: throw SkeinError.server("Unexpected answer.")
            }
        }
    }

    public func setUserAppearance(_ look: UserAppearance) async throws -> UserAppearance {
        try await call {
            switch try await client.setUserAppearance(body: .json(look)) {
            case .ok(let ok): return try ok.body.json
            default: throw SkeinError.server("The server did not accept that. Check the choices and save again.")
            }
        }
    }

    /// Keeps captions on or off for every title (ADR 0041).
    public func setCaptionsOn(_ on: Bool) async throws {
        try await call {
            switch try await client.setCaptionsPreference(body: .json(.init(on: on))) {
            case .noContent: return
            default: throw SkeinError.server("The server did not save that. Try the captions menu again.")
            }
        }
    }

    public func login(username: String, password: String, deviceID: String, deviceName: String) async throws -> Session {
        try await call {
            let body = Components.Schemas.Credentials(
                username: username, password: password, deviceId: deviceID, deviceName: deviceName)
            switch try await client.login(body: .json(body)) {
            case .ok(let ok): return try ok.body.json
            default: throw SkeinError.server("Unexpected answer.")
            }
        }
    }

    public func logout() async throws {
        try await call { _ = try await client.logout() }
    }

    public func me() async throws -> User {
        try await call {
            switch try await client.getMe() {
            case .ok(let ok): return try ok.body.json
            default: throw SkeinError.server("Unexpected answer.")
            }
        }
    }

    // MARK: browsing

    public func libraries() async throws -> [Library] {
        try await call {
            switch try await client.listLibraries() {
            case .ok(let ok): return try ok.body.json
            default: throw SkeinError.server("Unexpected answer.")
            }
        }
    }

    public func resume(limit: Int = 20) async throws -> ItemPage {
        try await call {
            switch try await client.resumeItems(query: .init(limit: limit)) {
            case .ok(let ok): return try ok.body.json
            default: throw SkeinError.server("Unexpected answer.")
            }
        }
    }

    public func latest(libraryID: String? = nil, limit: Int = 20) async throws -> ItemPage {
        try await call {
            switch try await client.latestItems(query: .init(libraryId: libraryID, limit: limit)) {
            case .ok(let ok): return try ok.body.json
            default: throw SkeinError.server("Unexpected answer.")
            }
        }
    }

    /// One page of a library's top level (see `LibraryTop`), by name.
    public func items(
        libraryID: String, kinds: [ItemKind], sort: LibrarySort = .title, offset: Int, limit: Int = 60
    ) async throws -> ItemPage {
        try await call {
            switch try await client.listItems(
                query: .init(
                    libraryId: libraryID, kinds: kinds, sort: sort.field, desc: sort.descending,
                    offset: offset, limit: limit)
            ) {
            case .ok(let ok): return try ok.body.json
            default: throw SkeinError.server("Unexpected answer.")
            }
        }
    }

    /// Where each first letter starts in the list `items` gives in title order.
    public func letters(libraryID: String, kinds: [ItemKind]) async throws -> [LetterEntry] {
        try await call {
            switch try await client.itemLetters(query: .init(libraryId: libraryID, kinds: kinds)) {
            case .ok(let ok): return try ok.body.json.letters
            default: throw SkeinError.server("The letter index did not load. Scroll the list instead.")
            }
        }
    }

    /// What is inside a series, season, artist, album, author or book, in order.
    public func children(parentID: String, offset: Int = 0, limit: Int = 200) async throws -> ItemPage {
        try await call {
            switch try await client.listItems(
                query: .init(parentId: parentID, sort: .index, offset: offset, limit: limit)
            ) {
            case .ok(let ok): return try ok.body.json
            default: throw SkeinError.server("Unexpected answer.")
            }
        }
    }

    public func item(id: String) async throws -> ItemDetail {
        try await call {
            switch try await client.getItem(path: .init(id: id)) {
            case .ok(let ok): return try ok.body.json
            default: throw SkeinError.server("Unexpected answer.")
            }
        }
    }

    /// Where the intro and the credits of a movie or episode are; a span is nil when none was found.
    public func markers(id: String) async throws -> Markers {
        try await call {
            switch try await client.getMarkers(path: .init(id: id)) {
            case .ok(let ok): return try ok.body.json
            default: throw SkeinError.server("Unexpected answer.")
            }
        }
    }

    /// The episode that plays after this one; nil after the last one.
    public func followingEpisode(id: String) async throws -> Item? {
        try await call {
            switch try await client.followingEpisode(path: .init(id: id)) {
            case .ok(let ok): return try ok.body.json.items.first
            default: throw SkeinError.server("Unexpected answer.")
            }
        }
    }

    /// The layout of a title's scrub preview sheets; nil when it has none yet.
    public func trickplay(id: String) async throws -> Trickplay? {
        try await call {
            switch try await client.getTrickplay(path: .init(id: id)) {
            case .ok(let ok): return try ok.body.json
            default: return nil
            }
        }
    }

    /// One preview sheet as JPEG data.
    public func trickplaySheet(id: String, sheet: Int) async throws -> Data {
        try await call {
            switch try await client.getTrickplaySheet(path: .init(id: id, sheet: sheet)) {
            case .ok(let ok): return try await Data(collecting: ok.body.jpeg, upTo: 16 * 1024 * 1024)
            default: throw SkeinError.server("The preview is not ready.")
            }
        }
    }

    // MARK: playback

    /// `languageFilter` turns the filter on or off for this playback; nil follows the account setting.
    public func planPlayback(
        id: String, capabilities: DeviceCapabilities, audioIndex: Int? = nil, languageFilter: Bool? = nil
    ) async throws -> PlaybackPlan {
        try await call {
            let body = Components.Schemas.PlaybackRequest(
                capabilities: capabilities.request(), audioIndex: audioIndex, languageFilter: languageFilter)
            switch try await client.planPlayback(path: .init(id: id), body: .json(body)) {
            case .ok(let ok): return try ok.body.json
            default: throw SkeinError.server("Unexpected answer.")
            }
        }
    }

    public func reportProgress(id: String, positionMs: Int64) async throws {
        try await call {
            let body = Components.Schemas.ProgressReport(positionMs: positionMs)
            _ = try await client.reportProgress(path: .init(id: id), body: .json(body))
        }
    }

    // MARK: plumbing

    /// Generated clients wrap anything a middleware throws in `ClientError`;
    /// unwrap it so callers see one error type. Cancellation stays a
    /// `CancellationError`, which views ignore.
    func call<T>(_ work: () async throws -> T) async throws -> T {
        do {
            return try await work()
        } catch {
            let cause = (error as? ClientError)?.underlyingError ?? error
            if SkeinError.isCancellation(cause) { throw CancellationError() }
            throw SkeinError.from(cause)
        }
    }
}
