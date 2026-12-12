import SkeinAPI

/// Calls behind the person page (ADR 0053, 0068).
extension SkeinService {
    /// One person: photo tag, bio, bio source and credited roles.
    public func person(id: String) async throws -> PersonDetail {
        try await call {
            switch try await client.getPerson(path: .init(id: id)) {
            case .ok(let ok): return try ok.body.json
            default: throw SkeinError.server("Unexpected answer.")
            }
        }
    }

    /// A page of the movies and shows the person is credited in, newest first.
    public func titles(personID: String, offset: Int, limit: Int = 60) async throws -> ItemPage {
        try await call {
            switch try await client.listItems(
                query: .init(
                    kinds: [.movie, .series], sort: .year, desc: true, personId: personID,
                    offset: offset, limit: limit)
            ) {
            case .ok(let ok): return try ok.body.json
            default: throw SkeinError.server("Unexpected answer.")
            }
        }
    }
}
