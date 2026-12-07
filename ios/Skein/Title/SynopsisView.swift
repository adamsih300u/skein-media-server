import SkeinCore
import SwiftUI

/// Tagline, plot, genres and studio. A long plot is folded behind "More".
struct SynopsisView: View {
    let metadata: ItemMetadata
    let lines: Int
    @Environment(ThemeStore.self) private var theme
    @State private var expanded = false
    @State private var truncated = false

    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            if let tagline = metadata.tagline, !tagline.isEmpty {
                Text(tagline).italic().foregroundStyle(theme.colors.muted)
            }
            if let overview = metadata.overview, !overview.isEmpty { plot(overview) }
            let labels = metadata.genres + [metadata.studio].compactMap { $0 }
            if !labels.isEmpty {
                Text(labels.joined(separator: "  ·  ")).font(.caption).foregroundStyle(theme.colors.muted)
            }
        }
    }

    @ViewBuilder private func plot(_ overview: String) -> some View {
        Text(overview)
            .lineLimit(expanded ? nil : lines)
            .background {
                // The whole text fits in the folded height only if nothing was cut.
                if !expanded {
                    ViewThatFits(in: .vertical) {
                        Text(overview).hidden().onAppear { truncated = false }
                        Color.clear.onAppear { truncated = true }
                    }
                }
            }
        if truncated {
            Button(expanded ? "Less" : "More") { expanded.toggle() }
                .font(.subheadline.weight(.semibold))
                .tint(theme.colors.accent)
        }
    }
}
