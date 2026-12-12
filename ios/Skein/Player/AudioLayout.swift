import SkeinCore
import SwiftUI

/// Music and audiobooks: artwork and controls, side by side when wide. No
/// video layer exists, and the screen can dim and lock while sound continues.
struct AudioLayout: View {
    let model: PlayerModel
    let landscape: Bool
    let close: () -> Void
    @Environment(SessionManager.self) private var session

    var body: some View {
        VStack(spacing: 16) {
            PlayerTopBar(model: model, close: close)
            if landscape {
                HStack(spacing: 32) {
                    artwork
                    controls
                }
            } else {
                artwork
                controls
            }
            StatsPanel(model: model)
            Spacer(minLength: 0)
        }
        .padding()
    }

    private var artwork: some View {
        Group {
            if case .signedIn(let account) = session.state {
                PosterView(tile: model.tile, server: account.server, width: landscape ? 220 : 300)
            }
        }
    }

    private var controls: some View {
        VStack(spacing: 20) {
            VStack(spacing: 4) {
                Text(model.tile.title).font(.title3.bold()).multilineTextAlignment(.center)
                if let subtitle = model.tile.subtitle { Text(subtitle).foregroundStyle(.secondary) }
            }
            ScrubberBar(model: model)
            TransportRow(model: model)
            PlayerOptionsRow(model: model)
        }
    }
}
