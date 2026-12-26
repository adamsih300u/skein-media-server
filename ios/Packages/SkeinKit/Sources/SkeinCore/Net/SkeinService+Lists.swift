import SkeinAPI

/// Lists of titles: a library's top level or a collection, narrowed or not.
extension SkeinService {
    /// One page of a list. `kinds` empty lets the server choose.
    public func items(
        in scope: TitleScope, kinds: [ItemKind], sort: LibrarySort = .title, filter: TitleFilter = .all,
        offset: Int, limit: Int = 60
    ) async throws -> ItemPage {
        try await call {
            switch try await client.listItems(
                query: .init(
                    libraryId: scope.libraryID, collectionId: filter.collectionID(in: scope), genre: filter.genre,
                    kinds: kinds.isEmpty ? nil : kinds, sort: sort.field, desc: sort.descending,
                    offset: offset, limit: limit)
            ) {
            case .ok(let ok): return try ok.body.json
            default: throw SkeinError.server("Unexpected answer.")
            }
        }
    }

    /// Where each first letter starts in the list `items` gives in title order.
    public func letters(in scope: TitleScope, kinds: [ItemKind], filter: TitleFilter = .all) async throws -> [LetterEntry] {
        try await call {
            switch try await client.itemLetters(
                query: .init(
                    libraryId: scope.libraryID, collectionId: filter.collectionID(in: scope), genre: filter.genre,
                    kinds: kinds.isEmpty ? nil : kinds)
            ) {
            case .ok(let ok): return try ok.body.json.letters
            default: throw SkeinError.server("The letter index did not load. Scroll the list instead.")
            }
        }
    }

    /// The genres and collections that can narrow a list.
    public func filters(in scope: TitleScope) async throws -> ItemFilters {
        try await call {
            switch try await client.listFilters(
                query: .init(libraryId: scope.libraryID, collectionId: TitleFilter.all.collectionID(in: scope))
            ) {
            case .ok(let ok): return try ok.body.json
            default: throw SkeinError.server("The genres did not load. Open the list again.")
            }
        }
    }

    /// Collections with titles this account can see.
    public func collections() async throws -> [TitleCollection] {
        try await call {
            switch try await client.listCollections() {
            case .ok(let ok): return try ok.body.json
            default: throw SkeinError.server("The collections did not load. Pull down to try again.")
            }
        }
    }
}
