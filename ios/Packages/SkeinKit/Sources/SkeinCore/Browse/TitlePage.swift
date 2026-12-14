import SkeinAPI

/// What a title page shows, worked out from the server's detail answer so the
/// views only lay it out.
public struct TitlePage: Sendable {
    public let tile: Tile
    /// Year or episode code, running time, content rating and score.
    public let facts: [String]
    public let metadata: ItemMetadata?
    /// Where playback would resume, 0 when not started.
    public let resumeSeconds: Double
    /// What is left to watch if started now; 0 for anything not playable.
    public let secondsLeft: Double
    public let backdropTag: String?
    /// Every file of a movie or episode that has more than one; empty otherwise.
    public let files: [FileRow]

    public var isPlayable: Bool { tile.kind == .movie || tile.kind == .episode }

    public init(detail: ItemDetail) {
        let item = detail.value1
        let meta = detail.value2.metadata
        tile = Tile(item: item)
        metadata = meta
        files = (detail.value2.versions ?? []).map(FileRow.init(version:))
        resumeSeconds = Double(item.userData?.positionMs ?? 0) / 1000
        let watchable = item.kind == .movie || item.kind == .episode
        secondsLeft = watchable ? max(Double(item.durationMs ?? 0) / 1000 - resumeSeconds, 0) : 0
        backdropTag = item.imageTags?.additionalProperties["backdrop"]
        let when = item.kind == .episode ? Tile.subtitle(for: item) : item.year.map(String.init)
        facts = [
            when,
            item.durationMs.flatMap(Self.runtime),
            meta?.contentRating,
            meta?.rating.flatMap(Self.score),
            detail.value2.languageFilter == .notFiltered ? "Not filtered" : nil,
        ].compactMap { $0 }.filter { !$0.isEmpty }
    }

    static func runtime(_ milliseconds: Int64) -> String? {
        let minutes = Int((Double(milliseconds) / 60_000).rounded())
        guard minutes > 0 else { return nil }
        return minutes < 60 ? "\(minutes)m" : "\(minutes / 60)h \(minutes % 60)m"
    }

    static func score<Number: BinaryFloatingPoint>(_ value: Number) -> String? {
        let tenths = Int((Double(value) * 10).rounded())
        return tenths > 0 ? "★ \(tenths / 10).\(tenths % 10)" : nil
    }
}
