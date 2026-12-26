import SkeinAPI
import SkeinCore
import SwiftUI

/// The signed-in app: browse in a navigation stack, play in a full-screen cover.
struct MainView: View {
    let account: Account
    @State private var playing: Tile?
    @State private var finished = 0

    var body: some View {
        NavigationStack {
            HomeView(account: account)
                .navigationDestination(for: Tile.self) { tile in
                    if tile.opensPage {
                        TitleView(tile: tile, account: account)
                    } else {
                        ChildrenView(tile: tile, account: account)
                    }
                }
                .navigationDestination(for: PersonRef.self) { PersonView(person: $0, account: account) }
                .navigationDestination(for: Library.self) { library in
                    if library.kind == .collections {
                        CollectionsView(library: library, account: account)
                    } else {
                        LibraryView(library: library, account: account)
                    }
                }
                .navigationDestination(for: TitleCollection.self) { CollectionView(collection: $0, account: account) }
        }
        .environment(\.playAction, PlayAction { playing = $0 })
        .environment(\.playbackCount, finished)
        .fullScreenCover(item: $playing, onDismiss: { finished += 1 }) { PlayerScreen(tile: $0) }
    }
}
