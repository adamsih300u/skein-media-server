import Foundation

/// Knows whether a seek is still on its way. Until it lands the player keeps
/// reporting the old time, which must not move the scrubber back.
/// A seek that never lands stops counting after `timeout`, so the scrubber
/// cannot freeze.
public struct SeekGate: Sendable {
    public static let timeout: TimeInterval = 5

    private var latest = 0
    private var startedAt: Date?

    public init() {}

    /// True while the newest seek is on its way and has not timed out.
    public func isSeeking(at now: Date = Date()) -> Bool {
        guard let startedAt else { return false }
        return now.timeIntervalSince(startedAt) < Self.timeout
    }

    /// Starts a seek and returns its ticket.
    public mutating func begin(at now: Date = Date()) -> Int {
        latest += 1
        startedAt = now
        return latest
    }

    /// Ends a seek; one that a newer seek replaced changes nothing.
    public mutating func finish(_ ticket: Int) {
        if ticket == latest { startedAt = nil }
    }

    /// Forgets any seek, for when a new item is loaded.
    public mutating func reset() {
        latest += 1
        startedAt = nil
    }
}
