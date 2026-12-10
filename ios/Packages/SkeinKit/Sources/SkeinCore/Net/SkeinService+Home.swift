import SkeinAPI

public typealias Preferences = Components.Schemas.Preferences

/// Calls behind Home rows, the poster menu and the Home and Playback settings.
extension SkeinService {
    /// The Continue watching row (ADR 0048). The server merges unfinished
    /// titles with next episodes, applies the look-back and writes each caption.
    public func continueWatching(limit: Int = 20) async throws -> [Tile] {
        try await call {
            switch try await client.continueItems(query: .init(limit: limit)) {
            case .ok(let ok):
                let page = try ok.body.json
                return page.items.map {
                    Tile(item: $0, caption: page.captions.additionalProperties[$0.id], cardTag: page.cards.additionalProperties[$0.id])
                }
            default: throw SkeinError.server("Unexpected answer.")
            }
        }
    }

    /// Sets a movie, or the show an episode belongs to, aside until it is watched again.
    public func dismissContinue(id: String) async throws {
        try await call {
            switch try await client.dismissContinue(path: .init(id: id)) {
            case .noContent: return
            default: throw SkeinError.server("The server could not remove that. Pull down to refresh Home and try again.")
            }
        }
    }

    /// Marks a title watched or unwatched for you. A show or season marks every episode.
    public func setWatched(id: String, watched: Bool) async throws -> UserData {
        try await call {
            if watched {
                switch try await client.markPlayed(path: .init(id: id)) {
                case .ok(let ok): return try ok.body.json
                default: throw SkeinError.server("The server did not save that. Try again.")
                }
            }
            switch try await client.markUnplayed(path: .init(id: id)) {
            case .ok(let ok): return try ok.body.json
            default: throw SkeinError.server("The server did not save that. Try again.")
            }
        }
    }

    public func setFavorite(id: String, favorite: Bool) async throws -> UserData {
        try await call {
            if favorite {
                switch try await client.addFavorite(path: .init(id: id)) {
                case .ok(let ok): return try ok.body.json
                default: throw SkeinError.server("The server did not save that. Try again.")
                }
            }
            switch try await client.removeFavorite(path: .init(id: id)) {
            case .ok(let ok): return try ok.body.json
            default: throw SkeinError.server("The server did not save that. Try again.")
            }
        }
    }

    public func preferences() async throws -> Preferences {
        try await call {
            switch try await client.getPreferences() {
            case .ok(let ok): return try ok.body.json
            default: throw SkeinError.server("Unexpected answer.")
            }
        }
    }

    public func savePreferences(_ preferences: Preferences) async throws -> Preferences {
        try await call {
            switch try await client.setPreferences(body: .json(preferences)) {
            case .ok(let ok): return try ok.body.json
            default: throw SkeinError.server("The server did not save that. Check the choices and try again.")
            }
        }
    }
}
