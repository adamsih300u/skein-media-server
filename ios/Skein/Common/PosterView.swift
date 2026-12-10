import SkeinAPI
import SkeinCore
import SwiftUI

/// A tile's artwork at the right shape and the right pixel size. The image URL
/// carries the image tag, so the system cache keeps it until the art changes.
struct PosterView: View {
    let tile: Tile
    let server: ServerAddress
    let width: CGFloat
    /// Draws every kind in a 16:9 frame, so a row of mixed art keeps one height.
    var landscape = false
    @Environment(\.displayScale) private var scale
    @Environment(ThemeStore.self) private var theme

    var body: some View {
        ZStack(alignment: .bottom) {
            theme.colors.panel
            if let url {
                AsyncImage(url: url) { phase in
                    if let image = phase.image {
                        // Square tiles show a tall book jacket whole.
                        image.resizable()
                            .aspectRatio(contentMode: aspect == 1 ? .fit : .fill)
                            .frame(width: width, height: width / aspect, alignment: .top)
                    }
                }
            } else {
                Image(systemName: symbol).font(.largeTitle).foregroundStyle(theme.colors.muted)
            }
            if let progress = tile.progress {
                ProgressView(value: progress)
                    .progressViewStyle(.linear)
                    .tint(theme.colors.accent)
                    .padding(6)
            }
        }
        .frame(width: width, height: width / aspect)
        .clipShape(RoundedRectangle(cornerRadius: 8))
        .accessibilityHidden(true)
    }

    private var url: URL? {
        if let card = tile.cardTag {
            return ImageURL.card(server: server, tag: card, maxWidth: Int(width * scale))
        }
        guard let tag = tile.imageTag else { return nil }
        return ImageURL.make(server: server, itemID: tile.id, tag: tag, maxWidth: Int(width * scale))
    }

    private var aspect: CGFloat { landscape || tile.cardTag != nil ? 16.0 / 9.0 : CGFloat(ItemShape.aspect(for: tile.kind)) }

    private var symbol: String {
        switch tile.kind {
        case .artist, .album, .track: return "music.note"
        case .author, .book, .part: return "book.closed"
        default: return "film"
        }
    }
}
