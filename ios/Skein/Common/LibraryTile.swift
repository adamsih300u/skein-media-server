import SkeinCore
import SwiftUI

/// The 16:9 picture the server draws for a library or a collection, with its
/// name under it (ADR 0033).
struct LibraryTile: View {
    let name: String
    let imageTag: String
    let server: ServerAddress
    let width: CGFloat
    @Environment(ThemeStore.self) private var theme
    @Environment(\.displayScale) private var scale

    var body: some View {
        VStack(alignment: .leading, spacing: 6) {
            AsyncImage(url: ImageURL.library(server: server, tag: imageTag, maxWidth: Int(width * scale))) { phase in
                if let image = phase.image {
                    image.resizable().aspectRatio(16.0 / 9.0, contentMode: .fill)
                } else {
                    theme.colors.panel
                }
            }
            .frame(width: width, height: width * 9 / 16)
            .clipShape(RoundedRectangle(cornerRadius: 8))
            Text(name).font(.subheadline.bold()).lineLimit(1).frame(width: width, alignment: .leading)
        }
        .accessibilityElement(children: .combine)
    }
}
