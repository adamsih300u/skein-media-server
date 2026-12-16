import SkeinCore
import SwiftUI

func clockText(_ seconds: Double) -> String {
    let total = Int(max(seconds, 0).rounded())
    let (h, m, s) = (total / 3600, total % 3600 / 60, total % 60)
    return h > 0 ? String(format: "%d:%02d:%02d", h, m, s) : String(format: "%d:%02d", m, s)
}

/// Back 15, play or pause, forward 30.
struct TransportRow: View {
    let model: PlayerModel
    var size: CGFloat = 44

    var body: some View {
        HStack(spacing: size) {
            Button { model.skip(by: -15) } label: { Image(systemName: "gobackward.15") }
                .accessibilityLabel("Back 15 seconds")
            Button { model.togglePlay() } label: {
                Image(systemName: model.isPlaying ? "pause.circle.fill" : "play.circle.fill")
                    .font(.system(size: size * 1.5))
            }
            .accessibilityLabel(model.isPlaying ? "Pause" : "Play")
            Button { model.skip(by: 30) } label: { Image(systemName: "goforward.30") }
                .accessibilityLabel("Forward 30 seconds")
        }
        .font(.system(size: size * 0.7))
        .foregroundStyle(.white)
    }
}

struct ScrubberBar: View {
    let model: PlayerModel
    /// Told when a drag starts and ends, so the controls can stay up for it.
    var onScrubbing: (Bool) -> Void = { _ in }
    @State private var dragging: Double?
    @State private var editing = false
    @State private var frameTick = 0

    /// Seeks to the dragged position once. Called when the drag ends, when a
    /// tap moves the thumb without a drag, and when the bar goes away.
    private func commit() {
        guard let target = dragging else { return }
        dragging = nil
        model.seek(to: target)
    }

    var body: some View {
        let shown = dragging ?? model.position
        VStack(spacing: 2) {
            if !model.isAudioOnly { preview(at: shown) }
            Slider(
                value: Binding(get: { shown }, set: { value in
                    dragging = value
                    if !editing { commit() }
                }),
                in: 0...max(model.duration, 1)
            ) { isEditing in
                editing = isEditing
                onScrubbing(isEditing)
                if !isEditing { commit() }
            }
            .onDisappear { commit() }
            HStack {
                Text(clockText(shown))
                Spacer()
                if !model.isAudioOnly {
                    PlayerClock(secondsLeft: model.duration - shown)
                    Spacer()
                }
                Text("-" + clockText(model.duration - shown))
            }
            .font(.caption.monospacedDigit())
            .foregroundStyle(.white.opacity(0.8))
        }
    }
}

extension ScrubberBar {
    /// The frame for the dragged position, centred over the thumb. It shows
    /// only during a drag; the row keeps its height so nothing moves.
    @ViewBuilder
    fileprivate func preview(at seconds: Double) -> some View {
        let _ = frameTick
        let image = dragging == nil ? nil : model.scrubFrames?.frame(at: seconds) { frameTick += 1 }
        GeometryReader { geo in
            if let image {
                let width: CGFloat = 160
                let x = geo.size.width * seconds / max(model.duration, 1)
                Image(uiImage: image)
                    .resizable().aspectRatio(contentMode: .fit)
                    .frame(width: width)
                    .overlay(RoundedRectangle(cornerRadius: 4).stroke(.white, lineWidth: 2))
                    .position(x: min(max(x, width / 2), geo.size.width - width / 2), y: geo.size.height / 2)
            }
        }
        .frame(height: 96)
    }
}

struct SubtitleOverlay: View {
    let text: String?
    let look: CaptionLook
    private static let baseSize: CGFloat = 16

    var body: some View {
        if let text {
            GeometryReader { geo in
                Text(text)
                    .font(.system(size: Self.baseSize * look.scale, weight: .semibold))
                    .multilineTextAlignment(.center)
                    .foregroundStyle(look.isYellow ? Color(red: 1, green: 0.88, blue: 0.3) : .white)
                    .shadow(color: .black, radius: look.backing == .outline ? 3 : 0)
                    .padding(.horizontal, 10)
                    .padding(.vertical, 4)
                    .background(
                        look.backing == .box ? Color.black.opacity(CaptionLook.boxOpacity) : .clear,
                        in: RoundedRectangle(cornerRadius: 6))
                    .padding(.bottom, geo.size.height * look.bottomShare)
                    .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .bottom)
            }
            .allowsHitTesting(false)
        }
    }
}

struct PlayerTopBar: View {
    let model: PlayerModel
    let close: () -> Void

    var body: some View {
        HStack(spacing: 14) {
            Button(action: close) { Image(systemName: "chevron.down") }
                .accessibilityLabel("Close player")
            Text(model.tile.title).font(.headline).lineLimit(1)
            Spacer()
        }
        .font(.title3)
        .foregroundStyle(.white)
    }
}
