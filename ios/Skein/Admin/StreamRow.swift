import SkeinCore
import SwiftUI

/// One thing being played: what, who, how far, and how it is delivered.
struct StreamRow: View {
    let stream: ActiveStream
    let server: ServerAddress

    var body: some View {
        HStack(alignment: .top, spacing: 12) {
            art
            VStack(alignment: .leading, spacing: 3) {
                Text(stream.title).font(.headline)
                if !stream.subtitle.isEmpty { Text(stream.subtitle).font(.subheadline) }
                Text(who).font(.caption).foregroundStyle(.secondary)
                if stream.durationMs > 0 {
                    ProgressView(value: min(Double(stream.positionMs) / Double(stream.durationMs), 1))
                }
                Text(state).font(.caption).foregroundStyle(.secondary)
                Text(delivery).font(.caption.weight(.semibold))
                if let reasons = stream.delivery?.reasons, !reasons.isEmpty {
                    Text("Because: " + reasons.joined(separator: "; ")).font(.caption2).foregroundStyle(.secondary)
                }
            }
        }
        .accessibilityElement(children: .combine)
    }

    private var art: some View {
        AsyncImage(url: stream.artItemId.flatMap { ImageURL.make(server: server, itemID: $0, tag: "now", maxWidth: 180) }) {
            $0.resizable().aspectRatio(contentMode: .fit)
        } placeholder: {
            Image(systemName: "play.rectangle").foregroundStyle(.secondary)
        }
        .frame(width: 56, height: 84)
        .accessibilityHidden(true)
    }

    private var who: String {
        [stream.userName, stream.deviceName, stream.client, stream.away ? "away from home" : "at home"]
            .filter { !$0.isEmpty }.joined(separator: " · ")
    }

    private var state: String {
        let word = stream.paused ? "Paused" : "Playing"
        guard stream.durationMs > 0 else { return word + " · Live" }
        return "\(word) · \(clockText(Double(stream.positionMs) / 1000)) / \(clockText(Double(stream.durationMs) / 1000))"
    }

    private var delivery: String {
        guard let delivery = stream.delivery else { return "Delivery not known" }
        return delivery.placement.map { "\(delivery.label) · \($0)" } ?? delivery.label
    }
}
