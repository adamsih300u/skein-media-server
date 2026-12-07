import SkeinAPI

/// One way of listing a library's top level.
public struct LibrarySection: Hashable, Sendable {
    public let title: String
    public let kind: ItemKind
}

/// The lists a library's top level offers, the first one shown on opening.
/// A shows library opens on series, not on every episode it holds.
public enum LibraryTop {
    public static func sections(for library: Library) -> [LibrarySection] {
        switch library.kind {
        case .movies: return [.init(title: "Movies", kind: .movie)]
        case .shows: return [.init(title: "Shows", kind: .series)]
        case .music: return [.init(title: "Albums", kind: .album), .init(title: "Artists", kind: .artist)]
        case .audiobooks: return [.init(title: "Books", kind: .book), .init(title: "Authors", kind: .author)]
        }
    }
}
