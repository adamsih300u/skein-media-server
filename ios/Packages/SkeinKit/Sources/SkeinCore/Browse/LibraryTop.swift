import SkeinAPI

/// The item kinds a library's top level lists. A shows library opens on
/// series, not on every episode it holds.
public enum LibraryTop {
    public static func kinds(for library: Library) -> [ItemKind] {
        switch library.kind {
        case .movies: return [.movie]
        case .shows: return [.series]
        case .music: return [.artist]
        case .audiobooks: return [.author]
        }
    }
}
