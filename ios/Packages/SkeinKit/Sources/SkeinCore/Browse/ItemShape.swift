import SkeinAPI

/// The shape of an item's artwork as width over height. Music and audiobook
/// art is square, like a record sleeve. The web twin is lib/shape.ts.
public enum ItemShape {
    public static func aspect(for kind: ItemKind) -> Double {
        switch kind {
        case .artist, .album, .track, .author, .book, .part: return 1
        case .episode: return 16.0 / 9.0
        case .movie, .series, .season: return 2.0 / 3.0
        }
    }
}
