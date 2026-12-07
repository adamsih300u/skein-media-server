import SkeinAPI

/// Calls behind search and title pages.
extension SkeinService {
    /// Movies, series and episodes matching the words, best match first (the
    /// server ranks them when no sort is asked for).
    public func search(_ query: String, offset: Int = 0, limit: Int = 60) async throws -> ItemPage {
        try await call {
            switch try await client.listItems(
                query: .init(kinds: [.movie, .series, .episode], search: query, offset: offset, limit: limit)
            ) {
            case .ok(let ok): return try ok.body.json
            default: throw SkeinError.server("Unexpected answer.")
            }
        }
    }

    public func extras(movieID: String) async throws -> [Extra] {
        try await call {
            switch try await client.listItemExtras(path: .init(id: movieID)) {
            case .ok(let ok): return try ok.body.json
            default: throw SkeinError.server("Unexpected answer.")
            }
        }
    }
}
