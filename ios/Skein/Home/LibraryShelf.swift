import SkeinAPI
import SkeinCore
import SwiftUI

/// Library tiles: the picture the server draws, with the library name under it.
struct LibraryShelf: View {
    let libraries: [Library]
    let server: ServerAddress
    @Environment(ThemeStore.self) private var theme
    @Environment(\.displayScale) private var scale

    private let width: CGFloat = 200

    var body: some View {
        if !libraries.isEmpty {
            VStack(alignment: .leading, spacing: 8) {
                Text("Libraries").font(.title3.bold()).padding(.horizontal)
                ScrollView(.horizontal, showsIndicators: false) {
                    LazyHStack(alignment: .top, spacing: 12) {
                        ForEach(libraries, id: \.id) { library in
                            NavigationLink(value: library) {
                                if theme.chooser == .chips { chip(library) } else { tile(library) }
                            }
                            .buttonStyle(.plain)
                        }
                    }
                    .padding(.horizontal)
                }
            }
        }
    }

    /// A chip is the name on the theme's panel colour; it carries no picture (ADR 0034).
    private func chip(_ library: Library) -> some View {
        Text(library.name)
            .font(.subheadline.bold())
            .foregroundStyle(theme.colors.text)
            .padding(.horizontal, 14)
            .padding(.vertical, 8)
            .background(theme.colors.panel, in: Capsule())
            .accessibilityElement(children: .combine)
    }

    private func tile(_ library: Library) -> some View {
        VStack(alignment: .leading, spacing: 6) {
            AsyncImage(url: ImageURL.library(server: server, tag: library.imageTag, maxWidth: Int(width * scale))) { phase in
                if let image = phase.image {
                    image.resizable().aspectRatio(16.0 / 9.0, contentMode: .fill)
                } else {
                    theme.colors.panel
                }
            }
            .frame(width: width, height: width * 9 / 16)
            .clipShape(RoundedRectangle(cornerRadius: 8))
            Text(library.name).font(.subheadline.bold()).lineLimit(1).frame(width: width, alignment: .leading)
        }
        .accessibilityElement(children: .combine)
    }
}
