import SkeinAPI

/// The titles a list starts from: one library or one collection.
public enum TitleScope: Hashable, Sendable {
    case library(String)
    case collection(String)

    public var libraryID: String? {
        if case .library(let id) = self { return id }
        return nil
    }
}

/// What the Genre panel narrows a list to (ADR 0093). One choice at a time.
public enum TitleFilter: Hashable, Sendable {
    case all
    case genre(String)
    case collection(id: String, name: String)

    /// The name to show for the choice, nil for All.
    public var label: String? {
        switch self {
        case .all: return nil
        case .genre(let name): return name
        case .collection(_, let name): return name
        }
    }

    public var genre: String? {
        if case .genre(let name) = self { return name }
        return nil
    }

    /// The collection to ask the server for: the list's own, or the chosen one.
    public func collectionID(in scope: TitleScope) -> String? {
        if case .collection(let id) = scope { return id }
        if case .collection(let id, _) = self { return id }
        return nil
    }

    /// Only lists of movies and shows have genres.
    public static func applies(to kind: ItemKind) -> Bool { kind == .movie || kind == .series }
}

/// One line of the Genre panel.
public struct FilterEntry: Identifiable, Hashable, Sendable {
    public let label: String
    public let count: Int
    public let filter: TitleFilter
    public var id: TitleFilter { filter }
}

extension ItemFilters {
    public var genreEntries: [FilterEntry] {
        genres.map { FilterEntry(label: $0.name, count: $0.count, filter: .genre($0.name)) }
    }

    public var collectionEntries: [FilterEntry] {
        collections.map { FilterEntry(label: $0.name, count: $0.count, filter: .collection(id: $0.id, name: $0.name)) }
    }

    /// Nothing to offer: hide the panel.
    public var isEmpty: Bool { genres.isEmpty && collections.isEmpty }
}
