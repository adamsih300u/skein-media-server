import SkeinAPI

/// Rules for the A to Z rail beside a library list (GET /items/letters).
public enum LetterJump {
    /// Movies and TV shows in title order get the rail.
    public static func applies(to kind: ItemKind, sort: LibrarySort) -> Bool {
        sort == .title && (kind == .movie || kind == .series)
    }

    /// The letter under a finger at `y` on a rail `height` tall, each letter an equal share.
    public static func entry(at y: Double, height: Double, in letters: [LetterEntry]) -> LetterEntry? {
        guard !letters.isEmpty, height > 0 else { return nil }
        let index = Int((y / height) * Double(letters.count))
        return letters[min(max(index, 0), letters.count - 1)]
    }
}
