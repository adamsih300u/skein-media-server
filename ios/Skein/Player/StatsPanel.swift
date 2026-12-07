import SkeinCore
import SwiftUI

/// Playback statistics, refreshed once a second while shown.
struct StatsPanel: View {
    let model: PlayerModel

    var body: some View {
        if model.showsStats, let plan = model.plan {
            TimelineView(.periodic(from: .now, by: 1)) { _ in
                Grid(alignment: .topLeading, horizontalSpacing: 12, verticalSpacing: 2) {
                    ForEach(PlaybackStats.rows(plan: plan, live: model.livePlayback()), id: \.label) { row in
                        GridRow {
                            Text(row.label).foregroundStyle(.white.opacity(0.6))
                            Text(row.value).fixedSize(horizontal: false, vertical: true)
                        }
                    }
                }
            }
            .font(.caption2.monospaced())
            .foregroundStyle(.white)
            .padding(10)
            .background(.black.opacity(0.72), in: RoundedRectangle(cornerRadius: 8))
            .allowsHitTesting(false)
            .accessibilityLabel("Playback statistics")
        }
    }
}
