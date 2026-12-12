import SkeinAPI
import SkeinCore
import SwiftUI

struct HomeView: View {
    let account: Account
    @Environment(SessionManager.self) private var session
    @Environment(ThemeStore.self) private var theme
    @State private var libraries: [Library] = []
    @State private var resume: [Tile] = []
    @State private var latest: [Tile] = []
    @State private var recommended: [Tile] = []
    @State private var libraryRows: [LibraryRow] = []
    @State private var message: String?
    @State private var query = ""
    @Environment(\.playbackCount) private var playbackCount

    var body: some View {
        Group {
            if query.trimmingCharacters(in: .whitespaces).isEmpty {
                shelves
            } else {
                SearchResults(query: query, account: account)
            }
        }
        .navigationTitle("Skein")
        .toolbar { ToolbarItem(placement: .topBarTrailing) { AccountMenu(account: account) } }
        .searchable(text: $query, prompt: "Movies and shows")
    }

    private var shelves: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 24) {
                if let message { Text(message).foregroundStyle(.red).padding(.horizontal) }
                LibraryShelf(libraries: libraries, server: account.server)
                TileRow(
                    title: "Continue watching", tiles: resume, server: account.server,
                    playsDirectly: true, canDismiss: true, landscape: true)
                TileRow(title: "Recommended to you", tiles: recommended, server: account.server)
                if theme.look?.recentlyAddedAll == true {
                    TileRow(title: "Recently added", tiles: latest, server: account.server)
                }
                ForEach(libraryRows) { row in
                    TileRow(title: row.title, tiles: row.tiles, server: account.server)
                }
            }
            .padding(.vertical)
        }
        // SwiftUI cancels the refresh task when state changes under it.
        .refreshable { await Task { await load() }.value }
        .environment(\.tileChanged, TileChanged { Task { await load() } })
        .task(id: playbackCount) { await load() }
    }

    private func load() async {
        guard let service = session.service else { return }
        message = nil
        do {
            async let libs = service.libraries()
            async let resumed = service.continueWatching()
            async let added = service.latest()
            let (l, r, a) = try await (libs, resumed, added)
            libraries = l
            resume = r
            latest = a.items.map(Tile.init(item:))
            var rows: [LibraryRow] = []
            for library in l where library.homeRow {
                let page = try await service.latest(libraryID: library.id)
                rows.append(LibraryRow(
                    id: library.id, title: "Recently added in \(library.name)",
                    tiles: page.items.map(Tile.init(item:))))
            }
            libraryRows = rows
            // Recommendations are optional: Home still loads without them.
            recommended = (try? await service.recommendations()) ?? []
        } catch is CancellationError {
            // The view moved on; the next appearance loads again.
        } catch let error as SkeinError {
            message = error.message
        } catch {
            message = error.localizedDescription
        }
    }
}

/// A library's own Recently added row.
private struct LibraryRow: Identifiable {
    let id: String
    let title: String
    let tiles: [Tile]
}
