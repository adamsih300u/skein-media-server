import SkeinCore
import SwiftUI

/// Backdrop, poster, title, facts and the play buttons.
struct TitleHeader: View {
    let page: TitlePage
    let server: ServerAddress
    @Environment(\.playAction) private var play
    @Environment(ThemeStore.self) private var theme

    var body: some View {
        VStack(alignment: .leading, spacing: 12) {
            backdrop
            HStack(alignment: .top, spacing: 12) {
                PosterView(tile: page.tile, server: server, width: page.tile.kind == .episode ? 160 : 110)
                VStack(alignment: .leading, spacing: 6) {
                    Text(page.tile.title).font(.title2.bold())
                    Text(page.facts.joined(separator: "  ·  "))
                        .font(.subheadline).foregroundStyle(theme.colors.muted)
                    if page.secondsLeft > 0 { endsLine }
                }
            }
            .padding(.horizontal)
            if page.isPlayable { buttons.padding(.horizontal) }
        }
    }

    /// Moves on with the clock while the page stays open.
    private var endsLine: some View {
        TimelineView(.periodic(from: .now, by: 10)) { context in
            if let ends = EndTime.label(remainingSeconds: page.secondsLeft, now: max(context.date, .now)) {
                Text("Ends at \(ends)").font(.subheadline).foregroundStyle(theme.colors.muted)
            }
        }
    }

    private var buttons: some View {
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

    @ViewBuilder private var backdrop: some View {
        if let tag = page.backdropTag,
           let url = ImageURL.make(server: server, itemID: page.tile.id, kind: "backdrop", tag: tag, maxWidth: 1280) {
            Color.clear
                .aspectRatio(16.0 / 9.0, contentMode: .fit)
                .overlay {
                    AsyncImage(url: url) { phase in
                        if let image = phase.image { image.resizable().scaledToFill() }
                    }
                }
                .clipped()
                .accessibilityHidden(true)
        }
    }
}
