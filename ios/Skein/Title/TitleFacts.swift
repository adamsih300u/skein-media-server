import SkeinCore
import SwiftUI

/// Title, the line of facts, and when it would end.
struct TitleFacts: View {
    let page: TitlePage
    @Environment(ThemeStore.self) private var theme

    var body: some View {
        VStack(alignment: .leading, spacing: 6) {
            Text(page.tile.title).font(.title2.bold())
            Text(page.facts.joined(separator: "  ·  "))
                .font(.subheadline).foregroundStyle(theme.colors.muted)
            if page.secondsLeft > 0 { endsLine }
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
}
