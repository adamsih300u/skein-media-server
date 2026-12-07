import SkeinCore
import SwiftUI

/// The fanart, cropped to fill whatever frame it is given. Draws nothing when
/// the title has none.
struct TitleBackdrop: View {
    let page: TitlePage
    let server: ServerAddress

    var body: some View {
        if let tag = page.backdropTag,
           let url = ImageURL.make(server: server, itemID: page.tile.id, kind: "backdrop", tag: tag, maxWidth: 1280) {
            Color.clear
                .overlay {
                    AsyncImage(url: url) { phase in
                        if let image = phase.image { image.resizable().scaledToFill() }
                    }
                }
                .clipped()
                .allowsHitTesting(false)
                .accessibilityHidden(true)
        }
    }
}
