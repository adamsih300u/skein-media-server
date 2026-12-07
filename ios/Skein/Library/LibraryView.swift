import SkeinAPI
import SkeinCore
import SwiftUI

/// A library's top level, loaded a page at a time as the user scrolls.
struct LibraryView: View {
    let library: Library
    let account: Account
    @Environment(SessionManager.self) private var session
    @State private var tiles: [Tile] = []
    @State private var total = Int.max
    @State private var loading = false
    @State private var message: String?

    private let columns = [GridItem(.adaptive(minimum: 110, maximum: 160), spacing: 12, alignment: .top)]

    var body: some View {
        ScrollView {
            if let message { Text(message).foregroundStyle(.red).padding() }
            LazyVGrid(columns: columns, spacing: 16) {
                ForEach(tiles) { tile in
                    TileCard(tile: tile, server: account.server, width: 110)
                        .onAppear { if tile.id == tiles.last?.id { Task { await loadMore() } } }
                }
            }
            .padding()
        }
        .navigationTitle(library.name)
        .navigationBarTitleDisplayMode(.inline)
        .task { await loadMore() }
    }

    private func loadMore() async {
        guard !loading, tiles.count < total, let service = session.service else { return }
        loading = true
        defer { loading = false }
        do {
            let page = try await service.items(
                libraryID: library.id, kinds: LibraryTop.kinds(for: library), offset: tiles.count)
            total = page.total
            tiles += page.items.map(Tile.init(item:))
        } catch is CancellationError {
            // The view moved on; the next appearance loads again.
        } catch let error as SkeinError {
            message = error.message
        } catch {
            message = error.localizedDescription
        }
    }
}
