import SkeinAPI
import SkeinCore
import SwiftUI

/// A tile's artwork at the right shape and the right pixel size. The image URL
/// carries the image tag, so the system cache keeps it until the art changes.
struct PosterView: View {
    let tile: Tile
    let server: ServerAddress
    let width: CGFloat
    @Environment(\.displayScale) private var scale
    @Environment(ThemeStore.self) private var theme

    var body: some View {
        ZStack(alignment: .bottom) {
            theme.colors.panel
            if let url {
                AsyncImage(url: url) { phase in
                    if let image = phase.image { image.resizable().scaledToFill() }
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
        guard let tag = tile.imageTag else { return nil }
        return ImageURL.make(server: server, itemID: tile.id, tag: tag, maxWidth: Int(width * scale))
    }

    /// Width over height: covers are tall, album art is square, episodes are wide.
    private var aspect: CGFloat {
        switch tile.kind {
        case .artist, .album, .track, .part: return 1
        case .episode: return 16.0 / 9.0
        default: return 2.0 / 3.0
        }
    }

    private var symbol: String {
        switch tile.kind {
        case .artist, .album, .track: return "music.note"
        case .author, .book, .part: return "book.closed"
        default: return "film"
        }
    }
}
