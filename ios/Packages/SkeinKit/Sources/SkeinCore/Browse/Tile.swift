import Foundation
import SkeinAPI

/// What a poster tile shows, worked out once here so every screen (and the
/// tvOS app later) labels items the same way. Views never read `Item` fields
/// to build a caption.
public struct Tile: Identifiable, Hashable, Sendable {
    public let id: String
    public let kind: ItemKind
    public let title: String
    public private(set) var subtitle: String?
    /// Image tag for the primary image, nil when the item has none.
    public let imageTag: String?
    /// The server's 16:9 card picture (Continue watching). When set, it replaces the primary image.
    public private(set) var cardTag: String?
    /// 0 to 1 when partly watched, else nil.
    public let progress: Double?
    public let played: Bool
    public let favorite: Bool
    /// Items with children hold other items.
    public let hasChildren: Bool
    /// Video titles have a page; music and books go straight to list or player.
    public let opensPage: Bool
    /// Set to play from the beginning instead of the saved position.
    public var fromStart = false
    /// The watch-together room to follow (ADR 0065); set when you arrive from an invite or start one.
    public var partyID: String?
    /// True for the person who opened the room: playback starts it.
    public var isHost = false

    public init(item: Item) {
        id = item.id
        kind = item.kind
        title = item.name
        subtitle = Self.subtitle(for: item)
        imageTag = item.imageTags?.additionalProperties["primary"]
        played = item.userData?.played ?? false
        favorite = item.userData?.isFavorite ?? false
        progress = Self.progress(position: item.userData?.positionMs, duration: item.durationMs)
        hasChildren = Self.containers.contains(item.kind)
        opensPage = Self.titled.contains(item.kind)
    }

    /// A tile whose caption the server wrote, such as "S2E4 · 23 min left" on Continue watching.
    public init(item: Item, caption: String?) {
        self.init(item: item)
        if let caption, !caption.isEmpty { subtitle = caption }
    }

    /// A Continue watching tile: the server's caption and its 16:9 card picture.
    public init(item: Item, caption: String?, cardTag: String?) {
        self.init(item: item, caption: caption)
        if let cardTag, !cardTag.isEmpty { self.cardTag = cardTag }
    }

    /// A movie's bonus video: playable, with no page or saved state of its own.
    public init(extra: Extra) {
        id = extra.id
        kind = .movie
        title = extra.name
        subtitle = extra.durationMs.flatMap(TitlePage.runtime)
        imageTag = nil
        played = false
        favorite = false
        progress = nil
        hasChildren = false
        opensPage = false
        fromStart = true
    }

    static let titled: Set<ItemKind> = [.movie, .series, .season, .episode]

    static let containers: Set<ItemKind> = [.series, .season, .artist, .album, .author, .book]

    static func progress(position: Int64?, duration: Int64?) -> Double? {
        guard let position, let duration, duration > 0, position > 0 else { return nil }
        let fraction = Double(position) / Double(duration)
        return fraction >= 0.97 ? nil : min(fraction, 1)
    }

    static func subtitle(for item: Item) -> String? {
        switch item.kind {
        case .episode:
            let season = item.parentIndexNumber.map { "S\($0)" } ?? ""
            let number = item.indexNumber.map { "E\($0)" } ?? ""
            let code = season + number
            let parts = [item.seriesName, code.isEmpty ? nil : code].compactMap { $0 }
            return parts.isEmpty ? nil : parts.joined(separator: " ")
        case .movie, .series:
            return item.year.map(String.init)
        case .album, .book:
            return item.artistName ?? item.year.map(String.init)
        case .season:
            return item.childCount.map { "\($0) \($0 == 1 ? "item" : "items")" }
        default:
            return nil
        }
    }
}
