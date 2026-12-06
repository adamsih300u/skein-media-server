import Foundation
import SkeinAPI

/// What a poster tile shows, worked out once here so every screen (and the
/// tvOS app later) labels items the same way. Views never read `Item` fields
/// to build a caption.
public struct Tile: Identifiable, Hashable, Sendable {
    public let id: String
    public let kind: ItemKind
    public let title: String
    public let subtitle: String?
    /// Image tag for the primary image, nil when the item has none.
    public let imageTag: String?
    /// 0 to 1 when partly watched, else nil.
    public let progress: Double?
    public let played: Bool
    /// Items with children open a list; the rest open their detail page.
    public let hasChildren: Bool

    public init(item: Item) {
        id = item.id
        kind = item.kind
        title = item.name
        subtitle = Self.subtitle(for: item)
        imageTag = item.imageTags?.additionalProperties["primary"]
        played = item.userData?.played ?? false
        progress = Self.progress(position: item.userData?.positionMs, duration: item.durationMs)
        hasChildren = Self.containers.contains(item.kind)
    }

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
        case .season, .album, .book:
            return item.childCount.map { "\($0) \($0 == 1 ? "item" : "items")" }
        default:
            return nil
        }
    }
}
