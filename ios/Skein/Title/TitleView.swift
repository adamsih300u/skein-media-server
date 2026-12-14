import SkeinAPI
import SkeinCore
import SwiftUI

/// The page for a movie, series, season or episode.
struct TitleView: View {
    let tile: Tile
    let account: Account
    @Environment(SessionManager.self) private var session
    @Environment(\.playbackCount) private var playbackCount
    @State private var page: TitlePage?
    @State private var extras: [ExtraGroup] = []
    @State private var message: String?

    var body: some View {
        GeometryReader { space in
            let layout = TitleLayout(width: space.size.width, height: space.size.height)
            ScrollView { content(layout) }
                .background {
                    if layout.isWide, let page {
                        TitleBackdrop(page: page, server: account.server).opacity(0.22).ignoresSafeArea()
                    }
                }
        }
        .navigationTitle(tile.title)
        .navigationBarTitleDisplayMode(.inline)
        .task(id: playbackCount) { await load() }
    }

    private func content(_ layout: TitleLayout) -> some View {
        VStack(alignment: .leading, spacing: 20) {
            if let message { Text(message).foregroundStyle(.red).padding(.horizontal) }
            if let page {
                TitleHeader(page: page, server: account.server, layout: layout, invite: tile.partyID)
                if tile.hasChildren { ChildList(parentID: tile.id, account: account) }
                ExtrasSection(groups: extras)
                if let cast = page.metadata?.cast { CastSection(cast: cast) }
                FilesSection(files: page.files)
            } else if message == nil {
                ProgressView().frame(maxWidth: .infinity)
            }
        }
        .padding(.bottom)
    }

    private func load() async {
        guard let service = session.service else { return }
        do {
            page = TitlePage(detail: try await service.item(id: tile.id))
            message = nil
            if tile.kind == .movie {
                extras = ExtraGroup.group(try await service.extras(movieID: tile.id))
            }
        } catch is CancellationError {
            // The view moved on; the next appearance loads again.
        } catch let error as SkeinError {
            message = error.message
        } catch {
            message = error.localizedDescription
        }
    }
}
