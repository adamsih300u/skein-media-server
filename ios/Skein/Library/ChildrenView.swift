import SkeinAPI
import SkeinCore
import SwiftUI

/// What is inside a series, season, artist, album, author or book. Containers
/// show as a grid; playable items (episodes, tracks, parts) as a list.
struct ChildrenView: View {
    let tile: Tile
    let account: Account
    @Environment(SessionManager.self) private var session
    @Environment(\.playAction) private var play
    @Environment(ThemeStore.self) private var theme
    @State private var children: [Tile] = []
    @State private var loaded = false
    @State private var message: String?

    private let columns = [GridItem(.adaptive(minimum: 110, maximum: 160), spacing: 12, alignment: .top)]

    var body: some View {
        ScrollView {
            if let message { Text(message).foregroundStyle(.red).padding() }
            if children.contains(where: \.hasChildren) {
                LazyVGrid(columns: columns, spacing: 16) {
                    ForEach(children) { TileCard(tile: $0, server: account.server, width: 110) }
                }
                .padding()
            } else {
                LazyVStack(spacing: 0) {
                    ForEach(children) { child in
                        Button { play(child) } label: { row(child) }.buttonStyle(.plain)
                        Divider()
                    }
                }
                .padding(.horizontal)
            }
        }
        .navigationTitle(tile.title)
        .navigationBarTitleDisplayMode(.inline)
        .task { await load() }
    }

    private func row(_ child: Tile) -> some View {
        HStack(spacing: 12) {
            Image(systemName: child.played ? "checkmark.circle" : "play.circle")
                .foregroundStyle(child.played ? theme.colors.muted : theme.colors.accent)
            VStack(alignment: .leading, spacing: 2) {
                Text(child.title).lineLimit(2)
                if let subtitle = child.subtitle {
                    Text(subtitle).font(.caption).foregroundStyle(theme.colors.muted)
                }
            }
            Spacer()
            if let progress = child.progress {
                ProgressView(value: progress).frame(width: 40).tint(theme.colors.accent)
            }
        }
        .padding(.vertical, 12)
        .contentShape(Rectangle())
    }

    private func load() async {
        guard !loaded, let service = session.service else { return }
        do {
            children = try await service.children(parentID: tile.id).items.map(Tile.init(item:))
            loaded = true
        } catch is CancellationError {
            // The view moved on; the next appearance loads again.
        } catch let error as SkeinError {
            message = error.message
        } catch {
            message = error.localizedDescription
        }
    }
}
