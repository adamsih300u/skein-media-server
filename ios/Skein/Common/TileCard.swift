import SkeinCore
import SwiftUI

/// One poster with its caption. A video title opens its page and a container
/// its contents; anything else starts playing.
struct TileCard: View {
    let tile: Tile
    let server: ServerAddress
    var width: CGFloat = 130
    /// Rows such as Continue skip the page and resume at once.
    var playsDirectly = false
    /// Continue watching adds Remove to the long-press menu.
    var canDismiss = false
    /// Draws the art 16:9 so a mixed row keeps one height.
    var landscape = false
    @Environment(\.playAction) private var play
    @Environment(ThemeStore.self) private var theme

    var body: some View {
        Group {
            if tile.hasChildren || (tile.opensPage && !playsDirectly) {
                NavigationLink(value: tile) { card }.buttonStyle(.plain)
            } else {
                Button { play(tile) } label: { card }.buttonStyle(.plain)
            }
        }
        .tileMenu(tile, canDismiss: canDismiss)
    }

    private var card: some View {
        VStack(alignment: .leading, spacing: 4) {
            PosterView(tile: tile, server: server, width: width, landscape: landscape)
            Text(tile.title).font(.caption.weight(.semibold)).lineLimit(1)
            if let subtitle = tile.subtitle {
                Text(subtitle).font(.caption2).foregroundStyle(theme.colors.muted).lineLimit(1)
            }
        }
        .frame(width: width, alignment: .leading)
        .accessibilityElement(children: .combine)
    }
}

/// A scrolling row under a heading.
struct TileRow: View {
    let title: String
    let tiles: [Tile]
    let server: ServerAddress
    var playsDirectly = false
    var canDismiss = false
    var landscape = false

    var body: some View {
        if !tiles.isEmpty {
            VStack(alignment: .leading, spacing: 8) {
                Text(title).font(.title3.bold()).padding(.horizontal)
                ScrollView(.horizontal, showsIndicators: false) {
                    LazyHStack(alignment: .top, spacing: 12) {
                        ForEach(tiles) { TileCard(tile: $0, server: server, playsDirectly: playsDirectly, canDismiss: canDismiss, landscape: landscape) }
                    }
                    .padding(.horizontal)
                }
            }
        }
    }
}
