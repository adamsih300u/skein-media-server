import SkeinCore
import SwiftUI

/// Runs after a menu action changes what a screen lists, so the screen reloads.
struct TileChanged {
    let run: () -> Void
    func callAsFunction() { run() }
}

private struct TileChangedKey: EnvironmentKey {
    static let defaultValue = TileChanged {}
}

extension EnvironmentValues {
    var tileChanged: TileChanged {
        get { self[TileChangedKey.self] }
        set { self[TileChangedKey.self] = newValue }
    }
}

/// The long-press menu on a poster. The same entries as the web right-click
/// menu: Watched, Unwatched, Favorite and, on Continue watching, Remove.
/// The server does the work, so a show or season marks every episode.
private struct TileMenu: ViewModifier {
    let tile: Tile
    let canDismiss: Bool
    @Environment(SessionManager.self) private var session
    @Environment(\.tileChanged) private var changed
    @State private var favorite: Bool?
    @State private var failure: String?

    private var isFavorite: Bool { favorite ?? tile.favorite }

    func body(content: Content) -> some View {
        if tile.fromStart {
            content
        } else {
            content
                .contextMenu { entries }
                .alert("Something went wrong", isPresented: failed) {
                    Button("OK") { failure = nil }
                } message: {
                    Text(failure ?? "")
                }
        }
    }

    @ViewBuilder private var entries: some View {
        // Both entries are always listed: unwatched also clears the resume point of a half-watched title.
        Button {
            run { service in
                _ = try await service.setWatched(id: tile.id, watched: true)
            }
        } label: {
            Label("Mark watched", systemImage: "eye")
        }
        Button {
            run { service in
                _ = try await service.setWatched(id: tile.id, watched: false)
            }
        } label: {
            Label("Mark unwatched", systemImage: "eye.slash")
        }
        Button {
            run { service in
                let data = try await service.setFavorite(id: tile.id, favorite: !isFavorite)
                favorite = data.isFavorite
            }
        } label: {
            Label(isFavorite ? "Remove from favorites" : "Add to favorites", systemImage: isFavorite ? "heart.slash" : "heart")
        }
        if canDismiss {
            Button(role: .destructive) {
                run { service in try await service.dismissContinue(id: tile.id) }
            } label: {
                Label("Remove from Continue watching", systemImage: "xmark.circle")
            }
        }
    }

    private var failed: Binding<Bool> {
        Binding(get: { failure != nil }, set: { if !$0 { failure = nil } })
    }

    private func run(_ work: @escaping @MainActor (SkeinService) async throws -> Void) {
        guard let service = session.service else { return }
        Task { @MainActor in
            do {
                try await work(service)
                changed()
            } catch let error as SkeinError {
                failure = error.message
            } catch {
                failure = error.localizedDescription
            }
        }
    }
}

extension View {
    /// Adds the poster menu. `canDismiss` adds Remove from Continue watching.
    func tileMenu(_ tile: Tile, canDismiss: Bool = false) -> some View {
        modifier(TileMenu(tile: tile, canDismiss: canDismiss))
    }
}
