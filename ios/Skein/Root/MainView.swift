import SkeinAPI
import SkeinCore
import SwiftUI

/// The signed-in app: browse in a navigation stack, play in a full-screen cover.
struct MainView: View {
    let account: Account
    @State private var playing: Tile?

    var body: some View {
        NavigationStack {
            HomeView(account: account)
                .navigationDestination(for: Tile.self) { ChildrenView(tile: $0, account: account) }
                .navigationDestination(for: Library.self) { LibraryView(library: $0, account: account) }
        }
        .environment(\.playAction, PlayAction { playing = $0 })
        .fullScreenCover(item: $playing) { PlayerScreen(tile: $0) }
    }
}
