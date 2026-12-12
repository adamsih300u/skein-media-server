import SkeinAPI
import SkeinCore
import SwiftUI

/// A person's photo, bio and titles, newest first (ADR 0053, 0068).
struct PersonView: View {
    let person: PersonRef
    let account: Account
    @Environment(SessionManager.self) private var session
    @State private var detail: PersonDetail?
    @State private var tiles: [Tile] = []
    @State private var total = Int.max
    @State private var loading = false
    @State private var message: String?

    private let columns = [GridItem(.adaptive(minimum: 110, maximum: 160), spacing: 12, alignment: .top)]

    var body: some View {
        ScrollView {
            if let message { Text(message).foregroundStyle(.red).padding() }
            if let detail { PersonHeader(detail: detail, server: account.server) }
            LazyVGrid(columns: columns, spacing: 16) {
                ForEach(tiles) { tile in
                    TileCard(tile: tile, server: account.server, width: 110)
                        .onAppear { if tile.id == tiles.last?.id { Task { await loadMore() } } }
                }
            }
            .padding()
        }
        .navigationTitle(person.name)
        .navigationBarTitleDisplayMode(.inline)
        .task {
            await loadDetail()
            await loadMore()
        }
    }

    private func loadDetail() async {
        guard let service = session.service else { return }
        do {
            detail = try await service.person(id: person.id)
        } catch is CancellationError {
            // The view moved on; the next appearance loads again.
        } catch let error as SkeinError {
            message = error.message
        } catch {
            message = error.localizedDescription
        }
    }

    private func loadMore() async {
        guard !loading, tiles.count < total, let service = session.service else { return }
        loading = true
        defer { loading = false }
        do {
            let page = try await service.titles(personID: person.id, offset: tiles.count)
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
