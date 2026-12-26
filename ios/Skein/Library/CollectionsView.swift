import SkeinAPI
import SkeinCore
import SwiftUI

/// The Collections library: one tile per collection (ADR 0094).
struct CollectionsView: View {
    let library: Library
    let account: Account
    @Environment(SessionManager.self) private var session
    @State private var collections: [TitleCollection] = []
    @State private var message: String?

    private let columns = [GridItem(.adaptive(minimum: 160), spacing: 16, alignment: .top)]

    var body: some View {
        ScrollView {
            if let message { Text(message).foregroundStyle(.red).padding() }
            LazyVGrid(columns: columns, spacing: 16) {
                ForEach(collections, id: \.id) { collection in
                    NavigationLink(value: collection) {
                        LibraryTile(name: collection.name, imageTag: collection.imageTag, server: account.server, width: 160)
                    }
                    .buttonStyle(.plain)
                }
            }
            .padding()
        }
        .navigationTitle(library.name)
        .navigationBarTitleDisplayMode(.inline)
        .task { await load() }
        .refreshable { await load() }
    }

    private func load() async {
        guard let service = session.service else { return }
        do {
            collections = try await service.collections()
            message = nil
        } catch is CancellationError {
            // The view moved on; the next appearance loads again.
        } catch let error as SkeinError {
            message = error.message
        } catch {
            message = error.localizedDescription
        }
    }
}

/// One collection: its movies and shows in title order, with the Genre button.
struct CollectionView: View {
    let collection: TitleCollection
    let account: Account
    @State private var filter = TitleFilter.all

    var body: some View {
        TitleGrid(scope: .collection(collection.id), kinds: [.movie, .series], sort: .title, filter: filter, account: account)
            .id(filter)
            .navigationTitle(collection.name)
            .navigationBarTitleDisplayMode(.inline)
            .genrePanel(scope: .collection(collection.id), filter: $filter)
    }
}
