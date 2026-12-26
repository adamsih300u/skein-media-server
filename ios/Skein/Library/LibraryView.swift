import SkeinAPI
import SkeinCore
import SwiftUI

/// A library's top level, with a switch when it can be listed more than one way.
struct LibraryView: View {
    let library: Library
    let account: Account
    @State private var chosen: LibrarySection?
    @State private var filter = TitleFilter.all
    @AppStorage("librarySort") private var sort = LibrarySort.title

    var body: some View {
        // MainView opens CollectionsView for the one library with no sections.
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
            TitleGrid(scope: .library(library.id), kinds: [current.kind], sort: order, filter: filter, account: account)
                .id("\(current.title) \(order.rawValue) \(filter)")
        }
        .navigationTitle(library.name)
        .navigationBarTitleDisplayMode(.inline)
        .genrePanel(scope: .library(library.id), filter: $filter, enabled: TitleFilter.applies(to: sections[0].kind))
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
