import SkeinCore
import SwiftUI

/// Theme, library chooser and Home layout. The server stores them for the
/// person, so every app they sign in to shows the same look (ADR 0034).
struct AppearanceSection: View {
    @Environment(SessionManager.self) private var session
    @Environment(ThemeStore.self) private var theme
    @State private var draft: UserAppearance?
    @State private var message: String?
    @State private var saving = false

    var body: some View {
        Group {
            Section("Appearance") {
                if draft != nil {
                    Picker("Theme", selection: themeBinding) {
                        Text("Server default").tag("")
                        ForEach(theme.themes, id: \.id) { Text($0.name).tag($0.id) }
                    }
                    Picker("Library chooser", selection: chooserBinding) {
                        Text("Tiles").tag(LibraryChooser.tiles)
                        Text("Chips").tag(LibraryChooser.chips)
                    }
                } else {
                    ProgressView()
                }
            }
            if let count = draft?.libraries.count, count > 0 {
                Section("Libraries on Home") {
                    Toggle("Recently added row (all libraries)", isOn: Binding(
                        get: { draft?.recentlyAddedAll ?? false },
                        set: { draft?.recentlyAddedAll = $0 }))
                    ForEach(0..<count, id: \.self) { index in row(index, last: count - 1) }
                    if let message { Text(message).foregroundStyle(.red) }
                    Button("Save") { Task { await save() } }.disabled(saving)
                }
            }
        }
        .task(id: theme.look?.libraries.count) { draft = theme.look }
    }

    private var themeBinding: Binding<String> {
        Binding(get: { draft?.theme ?? "" }, set: { draft?.theme = $0 })
    }

    private var chooserBinding: Binding<LibraryChooser> {
        Binding(get: { draft?.libraryChooser ?? .tiles }, set: { draft?.libraryChooser = $0 })
    }

    private func row(_ index: Int, last: Int) -> some View {
        VStack(alignment: .leading, spacing: 6) {
            Text(draft?.libraries[index].name ?? "").font(.headline)
            Toggle("Show", isOn: Binding(
                get: { !(draft?.libraries[index].hidden ?? false) },
                set: { draft?.libraries[index].hidden = !$0 }))
            if draft?.libraries[index].noHomeRow != true {
                Toggle("Recently added row", isOn: Binding(
                    get: { draft?.libraries[index].homeRow ?? false },
                    set: { draft?.libraries[index].homeRow = $0 }))
            }
            HStack {
                Button("Up") { draft?.libraries.swapAt(index, index - 1) }.disabled(index == 0)
                Button("Down") { draft?.libraries.swapAt(index, index + 1) }.disabled(index == last)
            }
            .buttonStyle(.borderless)
        }
    }

    private func save() async {
        guard let draft else { return }
        saving = true
        message = nil
        do {
            try await theme.save(draft, using: session.service)
        } catch let error as SkeinError {
            message = error.message
        } catch {
            message = error.localizedDescription
        }
        saving = false
    }
}
