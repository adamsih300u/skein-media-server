import SkeinCore
import SwiftUI

/// The icon row under the scrub bar: Audio, Subtitles and Stats.
/// Audio and Subtitles each show only when there is a choice.
struct PlayerOptionsRow: View {
    let model: PlayerModel

    var body: some View {
        HStack(spacing: 28) {
            audioMenu
            subtitleMenu
            Button { model.showsStats.toggle() } label: {
                Image(systemName: model.showsStats ? "chart.bar.fill" : "chart.bar")
            }
            .accessibilityLabel(model.showsStats ? "Hide stats" : "Show stats")
        }
        .font(.title3)
        .foregroundStyle(.white)
    }

    @ViewBuilder private var audioMenu: some View {
        if model.audioTracks.count > 1 || model.languageFilter != nil {
            Menu {
                if model.audioTracks.count > 1 {
                    Picker("Audio", selection: Binding(
                        get: { model.audioIndex },
                        set: { if let index = $0 { model.selectAudio(index) } })
                    ) {
                        ForEach(model.audioTracks) { Text($0.label).tag(Int?.some($0.id)) }
                    }
                }
                if let filtered = model.languageFilter {
                    Toggle("Language filter", isOn: Binding(
                        get: { filtered },
                        set: { model.selectLanguageFilter($0) }))
                }
            } label: { Image(systemName: "speaker.wave.2") }
            .accessibilityLabel("Audio")
        }
    }

    @ViewBuilder private var subtitleMenu: some View {
        if !model.subtitleTracks.isEmpty {
            Menu {
                Picker("Subtitles", selection: Binding(
                    get: { model.subtitleIndex },
                    set: { model.selectSubtitle($0) })
                ) {
                    Text("Off").tag(Int?.none)
                    ForEach(model.subtitleTracks) { Text($0.label).tag(Int?.some($0.id)) }
                }
            } label: { Image(systemName: "captions.bubble") }
            .accessibilityLabel("Subtitles")
        }
    }
}

/// "Next episode" over the picture once the position is inside the credits.
struct NextEpisodeButton: View {
    let model: PlayerModel
    let play: (Tile) -> Void

    var body: some View {
        if let next = model.nextEpisodeOffer {
            Button { play(next) } label: {
                VStack(alignment: .leading, spacing: 2) {
                    Text("Next episode" + (next.subtitle.map { " · " + $0 } ?? ""))
                        .font(.caption).opacity(0.8)
                    Text(next.title).font(.subheadline.weight(.semibold)).lineLimit(1)
                }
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
