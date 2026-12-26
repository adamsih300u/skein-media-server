import SkeinAPI
import SkeinCore
import SwiftUI

extension View {
    /// Adds the Genre button to a list of movies and shows (ADR 0093). It opens
    /// a sheet on iPhone and a popover on iPad, and stays hidden when the
    /// server offers nothing.
    func genrePanel(scope: TitleScope, filter: Binding<TitleFilter>, enabled: Bool = true) -> some View {
        modifier(GenrePanel(scope: scope, filter: filter, enabled: enabled))
    }
}

private struct GenrePanel: ViewModifier {
    let scope: TitleScope
    @Binding var filter: TitleFilter
    let enabled: Bool
    @Environment(SessionManager.self) private var session
    @State private var filters: ItemFilters?
    @State private var open = false

    func body(content: Content) -> some View {
        content
            .toolbar {
                if let filters, !filters.isEmpty {
                    ToolbarItem(placement: .topBarTrailing) {
                        Button(filter.label ?? "Genre") { open = true }
                            .accessibilityLabel(filter.label.map { "Genre: \($0)" } ?? "Genre")
                            .popover(isPresented: $open) {
                                GenreList(filters: filters, filter: $filter, open: $open)
                                    .frame(minWidth: 300, minHeight: 480)
                            }
                    }
                }
            }
            .task(id: scope) {
                guard enabled else { return }
                filters = try? await session.service?.filters(in: scope)
            }
    }
}

private struct GenreList: View {
    let filters: ItemFilters
    @Binding var filter: TitleFilter
    @Binding var open: Bool

    var body: some View {
        NavigationStack {
            ScrollViewReader { proxy in
                List {
                    row("All", count: nil, value: .all)
                    section("Genres", filters.genreEntries)
                    section("Collections", filters.collectionEntries)
                }
                .onAppear { proxy.scrollTo(filter, anchor: .center) }
            }
            .navigationTitle("Genre")
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .cancellationAction) { Button("Close") { open = false } }
            }
        }
    }

    @ViewBuilder
    private func section(_ title: String, _ entries: [FilterEntry]) -> some View {
        if !entries.isEmpty {
            Section(title) {
                ForEach(entries) { row($0.label, count: $0.count, value: $0.filter) }
            }
        }
    }

    private func row(_ label: String, count: Int?, value: TitleFilter) -> some View {
        Button {
            filter = value
            open = false
        } label: {
            HStack {
                Text(label).foregroundStyle(.primary)
                Spacer()
                if let count { Text("\(count)").foregroundStyle(.secondary) }
                if value == filter { Image(systemName: "checkmark") }
            }
        }
        .accessibilityAddTraits(value == filter ? .isSelected : [])
        .id(value)
    }
}
