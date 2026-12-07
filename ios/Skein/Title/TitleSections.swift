import SkeinCore
import SwiftUI

/// Tagline, plot, genres and studio.
struct SynopsisView: View {
    let metadata: ItemMetadata
    @Environment(ThemeStore.self) private var theme

    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            if let tagline = metadata.tagline, !tagline.isEmpty {
                Text(tagline).italic().foregroundStyle(theme.colors.muted)
            }
            if let overview = metadata.overview, !overview.isEmpty { Text(overview) }
            let labels = metadata.genres + [metadata.studio].compactMap { $0 }
            if !labels.isEmpty {
                Text(labels.joined(separator: "  ·  ")).font(.caption).foregroundStyle(theme.colors.muted)
            }
        }
        .padding(.horizontal)
    }
}

/// A movie's trailers and other bonus videos, by kind.
struct ExtrasSection: View {
    let groups: [ExtraGroup]
    @Environment(\.playAction) private var play
    @Environment(ThemeStore.self) private var theme

    var body: some View {
        ForEach(groups) { group in
            VStack(alignment: .leading, spacing: 0) {
                Text(group.heading).font(.title3.bold())
                ForEach(group.tiles) { tile in
                    Button { play(tile) } label: {
                        HStack(spacing: 12) {
                            Image(systemName: "play.circle").foregroundStyle(theme.colors.accent)
                            Text(tile.title).lineLimit(2)
                            Spacer()
                            if let length = tile.subtitle {
                                Text(length).font(.caption).foregroundStyle(theme.colors.muted)
                            }
                        }
                        .padding(.vertical, 10)
                        .contentShape(Rectangle())
                    }
                    .buttonStyle(.plain)
                }
            }
            .padding(.horizontal)
        }
    }
}

/// Credited cast, name and role.
struct CastSection: View {
    let cast: [Person]
    @Environment(ThemeStore.self) private var theme

    private let columns = [GridItem(.adaptive(minimum: 140), spacing: 12, alignment: .topLeading)]

    var body: some View {
        if !cast.isEmpty {
            VStack(alignment: .leading, spacing: 8) {
                Text("Cast").font(.title3.bold())
                LazyVGrid(columns: columns, alignment: .leading, spacing: 10) {
                    ForEach(Array(cast.enumerated()), id: \.offset) { _, person in
                        VStack(alignment: .leading, spacing: 1) {
                            Text(person.name).font(.subheadline.weight(.semibold))
                            if let role = person.role {
                                Text(role).font(.caption).foregroundStyle(theme.colors.muted)
                            }
                        }
                    }
                }
            }
            .padding(.horizontal)
        }
    }
}
