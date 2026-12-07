import SkeinAPI
import SkeinCore
import SwiftUI

/// What is inside an artist, album, author or book.
struct ChildrenView: View {
    let tile: Tile
    let account: Account

    var body: some View {
        ScrollView {
            ChildList(parentID: tile.id, account: account)
        }
        .navigationTitle(tile.title)
        .navigationBarTitleDisplayMode(.inline)
    }
}
