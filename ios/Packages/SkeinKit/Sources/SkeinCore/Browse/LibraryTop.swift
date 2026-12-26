import SkeinAPI

/// One way of listing a library's top level.
public struct LibrarySection: Hashable, Sendable {
    public let title: String
    public let kind: ItemKind
}

/// How an album or book list can be ordered.
public enum LibrarySort: String, CaseIterable, Sendable {
    case title, artist, newest, added

    public static func applies(to kind: ItemKind) -> Bool { kind == .album || kind == .book }

    public func label(for kind: ItemKind) -> String {
        switch self {
        case .title: return "Title"
        case .artist: return kind == .book ? "Author" : "Album artist"
        case .newest: return "Newest release"
        case .added: return "Recently added"
        }
    }

    public var field: Components.Schemas.SortField {
        switch self {
        case .title: return .name
        case .artist: return .artist
        case .newest: return .year
        case .added: return .dateAdded
        }
    }

    public var descending: Bool { self == .newest || self == .added }
}

/// The lists a library's top level offers, the first one shown on opening.
/// A shows library opens on series, not on every episode it holds.
public enum LibraryTop {
    public static func sections(for library: Library) -> [LibrarySection] {
        switch library.kind {
        case .movies: return [.init(title: "Movies", kind: .movie)]
        // Flat list: folder browsing is web only for now.
        case .videos: return [.init(title: "Videos", kind: .movie)]
        case .shows: return [.init(title: "Shows", kind: .series)]
        case .music: return [.init(title: "Albums", kind: .album), .init(title: "Artists", kind: .artist)]
        // Holds collections, not titles: CollectionsView lists it.
        case .collections: return []
        case .audiobooks: return [.init(title: "Books", kind: .book), .init(title: "Authors", kind: .author)]
        }
    }
}
