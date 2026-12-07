import SkeinAPI
import SkeinCore
import SwiftUI

/// A library's top level, with a switch when it can be listed more than one way.
struct LibraryView: View {
    let library: Library
    let account: Account
    @State private var chosen: LibrarySection?
    @AppStorage("librarySort") private var sort = LibrarySort.title

    var body: some View {
        let sections = LibraryTop.sections(for: library)
        let current = chosen ?? sections[0]
        VStack(spacing: 0) {
            if sections.count > 1 {
                Picker("Show", selection: Binding(get: { current }, set: { chosen = $0 })) {
                    ForEach(sections, id: \.self) { Text($0.title).tag($0) }
                }
                .pickerStyle(.segmented)
                .padding([.horizontal, .top])
            }
            // A new identity per section starts its list afresh.
            let order = LibrarySort.applies(to: current.kind) ? sort : .title
            LibraryGrid(library: library, kind: current.kind, sort: order, account: account)
                .id("\(current.title) \(order.rawValue)")
        }
        .navigationTitle(library.name)
        .navigationBarTitleDisplayMode(.inline)
        .toolbar {
            if LibrarySort.applies(to: current.kind) {
                Menu {
                    Picker("Sort by", selection: $sort) {
                        ForEach(LibrarySort.allCases, id: \.self) { Text($0.label(for: current.kind)).tag($0) }
                    }
                } label: {
                    Label("Sort", systemImage: "arrow.up.arrow.down")
                }
            }
        }
    }
}

/// One list of a library, loaded a page at a time as the user scrolls.
private struct LibraryGrid: View {
    let library: Library
    let kind: ItemKind
    let sort: LibrarySort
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
        .task { await loadMore() }
    }

    private func loadMore() async {
        guard !loading, tiles.count < total, let service = session.service else { return }
        loading = true
        defer { loading = false }
        do {
            let page = try await service.items(
                libraryID: library.id, kinds: [kind], sort: sort, offset: tiles.count)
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
