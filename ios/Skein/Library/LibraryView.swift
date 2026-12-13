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
/// Movies and TV shows in title order get the A to Z rail (`LetterJump`).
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
    @State private var letters: [LetterEntry] = []
    @Environment(\.horizontalSizeClass) private var width
    @Environment(\.verticalSizeClass) private var height

    /// iPad and landscape iPhone have room for the rail; portrait iPhone does not.
    private var showsRail: Bool {
        (width == .regular || height == .compact) && letters.count > 1
    }

    private let columns = [GridItem(.adaptive(minimum: 110, maximum: 160), spacing: 12, alignment: .top)]

    var body: some View {
        ScrollViewReader { proxy in
            ScrollView {
                if let message { Text(message).foregroundStyle(.red).padding() }
                LazyVGrid(columns: columns, spacing: 16) {
                    ForEach(tiles) { tile in
                        TileCard(tile: tile, server: account.server, width: 110)
                            .id(tile.id)
                            .onAppear { if tile.id == tiles.last?.id { Task { await loadMore() } } }
                    }
                }
                .padding()
                .padding(.trailing, showsRail ? 22 : 0)
            }
            .overlay(alignment: .trailing) {
                if showsRail {
                    LetterRailView(letters: letters) { entry in
                        Task { await jump(to: entry.offset, with: proxy) }
                    }
                }
            }
        }
        .task { await loadMore() }
        .task { await loadLetters() }
    }

    private func loadLetters() async {
        guard LetterJump.applies(to: kind, sort: sort), let service = session.service else { return }
        letters = (try? await service.letters(libraryID: library.id, kinds: [kind])) ?? []
    }

    /// Loads through the title at offset, then scrolls it to the top.
    private func jump(to offset: Int, with proxy: ScrollViewProxy) async {
        while tiles.count <= offset, tiles.count < total {
            if loading {
                try? await Task.sleep(for: .milliseconds(50))
                continue
            }
            let before = tiles.count
            await loadMore(limit: min(500, offset + 60 - tiles.count))
            if tiles.count == before { return }
        }
        guard tiles.indices.contains(offset) else { return }
        proxy.scrollTo(tiles[offset].id, anchor: .top)
    }

    private func loadMore(limit: Int = 60) async {
        guard !loading, tiles.count < total, let service = session.service else { return }
        loading = true
        defer { loading = false }
        do {
            let page = try await service.items(
                libraryID: library.id, kinds: [kind], sort: sort, offset: tiles.count, limit: limit)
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
