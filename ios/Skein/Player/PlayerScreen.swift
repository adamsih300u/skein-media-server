import SkeinCore
import SwiftUI

/// Creates the playback session when the player opens and closes it when it goes.
struct PlayerScreen: View {
    @State private var current: Tile
    @Environment(SessionManager.self) private var session
    @State private var model: PlayerModel?

    init(tile: Tile) { _current = State(initialValue: tile) }

    var body: some View {
        Group {
            if let model {
                PlayerContent(model: model) { next in
                    var episode = next
                    episode.fromStart = true
                    current = episode
                }
            } else {
                Color.black.ignoresSafeArea()
            }
        }
        // A new tile closes the old session and opens the next one.
        .task(id: current.id) {
            model?.close()
            let created = PlayerModel(tile: current, session: session)
            model = created
            await created.start()
        }
        .onDisappear { model?.close() }
    }
}

/// Portrait stacks the picture over the controls. Landscape fills the screen
/// with the picture and floats the controls over it, hiding them while playing.
struct PlayerContent: View {
    let model: PlayerModel
    let playNext: (Tile) -> Void
    @Environment(\.dismiss) private var dismiss
    @Environment(\.scenePhase) private var scenePhase
    @State private var controlsVisible = true
    @State private var hideTimer: Task<Void, Never>?

    var body: some View {
        GeometryReader { geo in
            let landscape = geo.size.width > geo.size.height
            ZStack {
                Color.black.ignoresSafeArea()
                if model.isAudioOnly {
                    AudioLayout(model: model, landscape: landscape, close: dismiss.callAsFunction)
                } else if landscape {
                    fullScreenVideo
                } else {
                    portraitVideo
                }
                status
            }
            .statusBarHidden(landscape && !model.isAudioOnly)
        }
        .preferredColorScheme(.dark)
    }

    private var video: some View {
        ZStack {
            VideoSurface(player: model.player, active: scenePhase == .active)
            SubtitleOverlay(text: model.cueText ?? model.subtitleNotice, look: model.captionLook)
            PartyBanner(party: model.party)
            SkipIntroButton(model: model)
            NextEpisodeButton(model: model, play: playNext)
        }
    }

    private var portraitVideo: some View {
        VStack(spacing: 16) {
            PlayerTopBar(model: model, close: dismiss.callAsFunction).padding(.horizontal)
            Spacer(minLength: 0)
            video.aspectRatio(16.0 / 9.0, contentMode: .fit)
            Spacer(minLength: 0)
            VStack(spacing: 20) {
                ScrubberBar(model: model)
                TransportRow(model: model)
                PlayerOptionsRow(model: model)
                StatsPanel(model: model)
            }
            .padding(.horizontal)
            .padding(.bottom)
        }
    }

    private var fullScreenVideo: some View {
        ZStack {
            video.ignoresSafeArea()
            Color.clear.contentShape(Rectangle()).onTapGesture { toggleControls() }
            StatsPanel(model: model)
                .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .topLeading)
                .padding(.top, 52)
                .padding(.leading)
            if controlsVisible {
                VStack {
                    PlayerTopBar(model: model, close: dismiss.callAsFunction)
                    Spacer()
                    TransportRow(model: model, size: 40)
                    Spacer()
                    ScrubberBar(model: model) { scrubbing in
                        if scrubbing { hideTimer?.cancel() } else { show() }
                    }
                    PlayerOptionsRow(model: model).padding(.top, 8)
                }
                .padding()
                .background(
                    LinearGradient(colors: [.black.opacity(0.6), .clear, .black.opacity(0.6)],
                                   startPoint: .top, endPoint: .bottom).ignoresSafeArea())
                .transition(.opacity)
            }
        }
        .onChange(of: model.isPlaying) { _, playing in
            if playing { scheduleHide() } else { show() }
        }
    }

    @ViewBuilder private var status: some View {
        switch model.phase {
        case .loading:
            ProgressView().controlSize(.large).tint(.white)
        case .failed(let message):
            VStack(spacing: 12) {
                Text(message).multilineTextAlignment(.center)
                Button("Close", action: dismiss.callAsFunction).buttonStyle(.borderedProminent)
            }
            .padding(24)
            .background(.black.opacity(0.8), in: RoundedRectangle(cornerRadius: 12))
            .foregroundStyle(.white)
        case .ready:
            EmptyView()
        }
    }

    private func toggleControls() {
        if controlsVisible { withAnimation { controlsVisible = false } } else { show() }
    }

    private func show() {
        hideTimer?.cancel()
        withAnimation { controlsVisible = true }
        if model.isPlaying { scheduleHide() }
    }

    private func scheduleHide() {
        hideTimer?.cancel()
        hideTimer = Task {
            try? await Task.sleep(for: .seconds(4))
            if !Task.isCancelled { withAnimation { controlsVisible = false } }
        }
    }
}

/// "Skip intro" while the position is inside the intro the server found.
struct SkipIntroButton: View {
    let model: PlayerModel

    var body: some View {
        if let target = model.skipIntroTarget {
            Button { model.seek(to: target) } label: {
                Text("Skip intro")
                    .font(.subheadline.weight(.semibold))
                    .padding(.horizontal, 14)
                    .padding(.vertical, 8)
                    .background(.black.opacity(0.7), in: RoundedRectangle(cornerRadius: 6))
                    .overlay(RoundedRectangle(cornerRadius: 6).stroke(.white.opacity(0.5)))
                    .foregroundStyle(.white)
            }
            .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .bottomTrailing)
            .padding(16)
        }
    }
}
