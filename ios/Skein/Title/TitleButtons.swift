import SkeinCore
import SwiftUI

/// Play or resume, and start over.
struct TitleButtons: View {
    let page: TitlePage
    @Environment(\.playAction) private var play
    @Environment(ThemeStore.self) private var theme

    var body: some View {
        HStack {
            Button {
                play(page.tile)
            } label: {
                Label(page.resumeSeconds > 0 ? "Resume from \(clockText(page.resumeSeconds))" : "Play",
                      systemImage: "play.fill")
            }
            .buttonStyle(.borderedProminent)
            if page.resumeSeconds > 0 {
                Button("Start over") {
                    var tile = page.tile
                    tile.fromStart = true
                    play(tile)
                }
                .buttonStyle(.bordered)
            }
        }
        .tint(theme.colors.accent)
    }
}
