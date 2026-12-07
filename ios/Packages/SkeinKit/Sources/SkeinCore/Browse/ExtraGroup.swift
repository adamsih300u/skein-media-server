import SkeinAPI

/// Extras of one kind under the heading the server gives them, in its order.
public struct ExtraGroup: Identifiable, Sendable {
    public let heading: String
    public let tiles: [Tile]
    public var id: String { heading }

    public static func group(_ extras: [Extra]) -> [ExtraGroup] {
        var order: [String] = []
        var tiles: [String: [Tile]] = [:]
        for extra in extras {
            if tiles[extra.heading] == nil { order.append(extra.heading) }
            tiles[extra.heading, default: []].append(Tile(extra: extra))
        }
        return order.map { ExtraGroup(heading: $0, tiles: tiles[$0] ?? []) }
    }
}
