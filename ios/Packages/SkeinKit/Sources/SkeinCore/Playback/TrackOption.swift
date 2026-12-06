import Foundation
import SkeinAPI

/// One choice in the Audio or Subtitles menu, labelled the same way on every
/// Apple client. `id` is the stream index the server uses.
public struct TrackOption: Identifiable, Hashable, Sendable {
    public let id: Int
    public let label: String

    public init(id: Int, label: String) {
        self.id = id
        self.label = label
    }

    public static func audio(from plan: PlaybackPlan) -> [TrackOption] {
        (plan.audioTracks ?? []).map { TrackOption(id: $0.index, label: TrackOption.label(for: $0, showFormat: true)) }
    }

    public static func subtitles(from plan: PlaybackPlan) -> [TrackOption] {
        (plan.subtitleTracks ?? []).map { TrackOption(id: $0.index, label: TrackOption.label(for: $0, showFormat: false)) }
    }

    static func label(for stream: MediaStream, showFormat: Bool) -> String {
        let name = stream.title?.trimmingCharacters(in: .whitespaces).nilIfEmpty
            ?? languageName(stream.language)
            ?? "Track \(stream.index)"
        guard showFormat else { return name }
        let format = [stream.codec.uppercased(), layout(channels: stream.channels)].compactMap { $0 }.joined(separator: " ")
        return format.isEmpty ? name : "\(name) · \(format)"
    }

    static func languageName(_ code: String?) -> String? {
        guard let code, !code.isEmpty, code != "und" else { return nil }
        return Locale.current.localizedString(forLanguageCode: code)?.capitalized
    }

    static func layout(channels: Int?) -> String? {
        switch channels {
        case 1: return "mono"
        case 2: return "stereo"
        case 6: return "5.1"
        case 8: return "7.1"
        case .some(let count) where count > 0: return "\(count)ch"
        default: return nil
        }
    }
}

private extension String {
    var nilIfEmpty: String? { isEmpty ? nil : self }
}
