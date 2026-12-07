import SkeinCore
import SwiftUI

/// The time of day and when this will finish, shown with the video controls.
/// It keeps ticking while paused, so the end time slides later.
struct PlayerClock: View {
    let secondsLeft: Double

    var body: some View {
        TimelineView(.periodic(from: .now, by: 5)) { context in
            Text(line(at: max(context.date, .now)))
        }
        .fixedSize()
    }

    private func line(at now: Date) -> String {
        let time = EndTime.timeOfDay(now)
        guard let ends = EndTime.label(remainingSeconds: secondsLeft, now: now) else { return time }
        return "\(time)  ·  Ends at \(ends)"
    }
}
