import SkeinCore
import SwiftUI

/// Poster, title, play buttons and synopsis. Wide screens set them side by
/// side; tall ones lay the poster over the foot of the fanart.
struct TitleHeader: View {
    let page: TitlePage
    let server: ServerAddress
    let layout: TitleLayout
    var invite: String?

    var body: some View {
        if layout.isWide { wide } else { stacked }
    }

    private var wide: some View {
        HStack(alignment: .top, spacing: 16) {
            poster
            VStack(alignment: .leading, spacing: 10) {
                TitleFacts(page: page)
                if page.isPlayable { TitleButtons(page: page, invite: invite) }
                synopsis
            }
            .frame(maxWidth: .infinity, alignment: .leading)
        }
        .padding([.horizontal, .top])
    }

    private var stacked: some View {
        VStack(alignment: .leading, spacing: 12) {
            ZStack(alignment: .top) {
                if page.backdropTag != nil { fadedBackdrop }
                HStack(alignment: .bottom, spacing: 12) {
                    poster
                    TitleFacts(page: page).frame(maxWidth: .infinity, alignment: .leading)
                }
                .padding(.horizontal)
                .padding(.top, page.backdropTag == nil ? 0 : layout.headerTop)
            }
            if page.isPlayable { TitleButtons(page: page, invite: invite).padding(.horizontal) }
            synopsis.padding(.horizontal)
        }
    }

    private var fadedBackdrop: some View {
        TitleBackdrop(page: page, server: server)
            .aspectRatio(16.0 / 9.0, contentMode: .fit)
            .mask {
                LinearGradient(stops: [.init(color: .black, location: 0.45), .init(color: .clear, location: 1)],
                               startPoint: .top, endPoint: .bottom)
            }
    }

    private var poster: some View {
        PosterView(tile: page.tile, server: server,
                   width: layout.posterWidth(aspect: ItemShape.aspect(for: page.tile.kind)))
    }

    @ViewBuilder private var synopsis: some View {
        if let metadata = page.metadata { SynopsisView(metadata: metadata, lines: layout.synopsisLines) }
    }
}
