import SkeinCore
import SwiftUI

/// Play or resume, start over, and watch together. An invite adds Join room.
struct TitleButtons: View {
    let page: TitlePage
    /// The room you were invited to, when you opened this page from an invite.
    var invite: String?
    @Environment(\.playAction) private var play
    @Environment(ThemeStore.self) private var theme
    @State private var notice: String?

    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            HStack {
                if let invite {
                    Button { join(invite) } label: { Label("Join room", systemImage: "person.2.fill") }
                        .buttonStyle(.borderedProminent)
                }
                if invite == nil {
                    playButton.buttonStyle(.borderedProminent)
                } else {
                    playButton.buttonStyle(.bordered)
                }
                if page.resumeSeconds > 0 {
                    Button("Start over") {
                        var tile = page.tile
                        tile.fromStart = true
                        play(tile)
                    }
                    .buttonStyle(.bordered)
                }
            }
            if canWatchTogether && invite == nil { PartyMenu(tile: page.tile, notice: $notice) }
            if let notice { Text(notice).font(.footnote).foregroundStyle(theme.colors.muted) }
        }
        .tint(theme.colors.accent)
    }

    private var playButton: some View {
        Button {
            play(page.tile)
        } label: {
            Label(page.resumeSeconds > 0 ? "Resume from \(clockText(page.resumeSeconds))" : "Play",
                  systemImage: "play.fill")
        }
    }

    private var canWatchTogether: Bool { page.tile.kind == .movie || page.tile.kind == .episode }

    private func join(_ room: String) {
        var tile = page.tile
        tile.fromStart = true
        tile.partyID = room
        play(tile)
    }
}
