import Foundation

/// Answers "what is on screen now, and when does that next change?" so the
/// player can sleep between cues instead of polling: it asks the system for one
/// wake-up at the next edge, redraws, and asks again.
public struct CueTimeline: Equatable, Sendable {
    public let cues: [SubtitleCue]
    /// Overlapping cues are rare; looking back this far finds them all.
    private static let lookBack = 8

    public init(cues: [SubtitleCue]) {
        self.cues = cues.sorted { $0.start < $1.start }
    }

    public static let empty = CueTimeline(cues: [])

    /// The text showing at `time`, overlapping cues on separate lines.
    public func text(at time: TimeInterval) -> String? {
        let active = activeCues(at: time)
        return active.isEmpty ? nil : active.map(\.text).joined(separator: "\n")
    }

    /// The next moment the text changes after `time`, or nil when it never does.
    public func nextEdge(after time: TimeInterval) -> TimeInterval? {
        var best: TimeInterval?
        let next = firstIndex(startingAfter: time)
        if next < cues.count { best = cues[next].start }
        for cue in activeCues(at: time) {
            best = min(best ?? cue.end, cue.end)
        }
        return best
    }

    private func activeCues(at time: TimeInterval) -> [SubtitleCue] {
        let upper = firstIndex(startingAfter: time)
        let lower = max(0, upper - Self.lookBack)
        return cues[lower..<upper].filter { $0.end > time }
    }

    /// Index of the first cue that starts after `time` (binary search).
    private func firstIndex(startingAfter time: TimeInterval) -> Int {
        var low = 0
        var high = cues.count
        while low < high {
            let mid = (low + high) / 2
            if cues[mid].start <= time { low = mid + 1 } else { high = mid }
        }
        return low
    }
}
