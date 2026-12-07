import SkeinAPI
import SkeinCore
import SwiftUI

/// Posters matching the search words, a page at a time.
struct SearchResults: View {
    let query: String
    let account: Account
    @Environment(SessionManager.self) private var session
    @State private var tiles: [Tile] = []
    @State private var total = 0
    @State private var answered: String?
    @State private var message: String?

    private let columns = [GridItem(.adaptive(minimum: 110, maximum: 160), spacing: 12, alignment: .top)]

    var body: some View {
        ScrollView {
            if let message { Text(message).foregroundStyle(.red).padding() }
            if tiles.isEmpty, answered == query { Text("Nothing found.").padding() }
            LazyVGrid(columns: columns, spacing: 16) {
                ForEach(tiles) { tile in
                    TileCard(tile: tile, server: account.server, width: 110)
                        .onAppear { if tile.id == tiles.last?.id { Task { await loadMore() } } }
                }
            }
            .padding()
        }
        .task(id: query) {
            // Wait for a pause in typing; the next letter cancels this task.
            guard answered != query, (try? await Task.sleep(for: .milliseconds(300))) != nil else { return }
            await load(offset: 0)
        }
    }

    private func loadMore() async {
        if answered == query, tiles.count < total { await load(offset: tiles.count) }
    }

    private func load(offset: Int) async {
        guard let service = session.service else { return }
        let words = query
        do {
            let page = try await service.search(words, offset: offset)
            guard words == query, offset == 0 || offset == tiles.count else { return }
            let found = page.items.map(Tile.init(item:))
            tiles = offset == 0 ? found : tiles + found
            total = page.total
            answered = words
            message = nil
        } catch is CancellationError {
            // Superseded by newer words.
        } catch let error as SkeinError {
            message = error.message
        } catch {
            message = error.localizedDescription
        }
    }
}
