import Foundation
import SkeinAPI

/// One line of the playback statistics panel.
public struct StatRow: Equatable, Sendable {
    public let label: String
    public let value: String

    public init(_ label: String, _ value: String) {
        self.label = label
        self.value = value
    }
}

/// What the player itself can report right now. Unknown numbers stay nil.
public struct LivePlayback: Equatable, Sendable {
    public var displayWidth = 0
    public var displayHeight = 0
    public var bufferSeconds: Double = 0
    public var position: Double = 0
    public var duration: Double = 0
    public var droppedFrames: Int?
    public var networkBitsPerSecond: Double?

    public init() {}
}

/// The same rows as the web client's overlay: what the server did, then what
/// the player is doing. The delivery and reason wording comes from the server.
public enum PlaybackStats {
    public static func rows(plan: PlaybackPlan, live: LivePlayback) -> [StatRow] {
        var rows = [StatRow("Delivery", plan.summary), StatRow("Container", plan.container)]
        if let video = plan.videoStream { rows.append(StatRow("Source video", describe(video: video))) }
        if let audio = plan.audioTracks?.first(where: { $0.index == plan.audioIndex }) {
            rows.append(StatRow("Source audio", describe(audio: audio)))
        }
        if !plan.reasons.isEmpty {
            rows.append(StatRow("Because", plan.reasons.map(\.text).joined(separator: "; ")))
        }
        if live.displayWidth > 0 {
            rows.append(StatRow("Display", "\(live.displayWidth)x\(live.displayHeight)"))
        }
        rows.append(StatRow("Buffer", seconds(live.bufferSeconds)))
        let total = live.duration > 0 ? " of \(seconds(live.duration))" : ""
        rows.append(StatRow("Position", seconds(live.position) + total))
        if let dropped = live.droppedFrames { rows.append(StatRow("Frames", "\(dropped) dropped")) }
        if let bits = live.networkBitsPerSecond, bits > 0 {
            rows.append(StatRow("Network", "\(megabits(bits)) (estimated)"))
        }
        return rows
    }

    private static func describe(video: MediaStream) -> String {
        var text = "\(video.codec) \(video.width.map(String.init) ?? "?")x\(video.height.map(String.init) ?? "?")"
        if let rate = video.frameRate, rate > 0 {
            let rounded = (Double(rate) * 100).rounded() / 100
            text += " @ \(rounded == rounded.rounded() ? String(Int(rounded)) : String(rounded)) fps"
        }
        if let depth = video.bitDepth, depth > 0 { text += ", \(depth)-bit" }
        if let bits = video.bitRate, bits > 0 { text += ", \(megabits(Double(bits)))" }
        return text
    }

    private static func describe(audio: MediaStream) -> String {
        var text = audio.codec
        if let channels = audio.channels, channels > 0 { text += " \(channels)ch" }
        if let language = audio.language, !language.isEmpty { text += ", \(language)" }
        return text
    }

    private static func seconds(_ value: Double) -> String { String(format: "%.1f s", value) }

    private static func megabits(_ bits: Double) -> String { String(format: "%.1f Mbit/s", bits / 1e6) }
}
