/// How a title page arranges itself in the space it has, in points.
public struct TitleLayout: Equatable, Sendable {
    /// Poster beside everything, fanart dimmed behind the page.
    public let isWide: Bool
    public let width: Double

    public init(width: Double, height: Double) {
        self.width = width
        isWide = width > height && width >= 560
    }

    /// Synopsis lines shown before "More".
    public var synopsisLines: Int { isWide ? 3 : 4 }

    /// How far down the stacked page the poster and title begin, so they
    /// overlap the fanart's faded lower edge.
    public var headerTop: Double { width * 9 / 16 * 0.6 }

    /// Poster width for artwork of the given width-to-height ratio.
    public func posterWidth(aspect: Double) -> Double {
        if aspect > 1 { return isWide ? 220 : 160 }
        if isWide { return aspect == 1 ? 170 : 150 }
        return 110
    }
}
