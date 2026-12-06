import Foundation

/// Decides when the player tells the server where you are. Reports are spaced
/// out while playing, always sent on pause, seek and close, and never repeated
/// for the same spot, so the radio and the server both stay quiet.
public struct ProgressReporter: Sendable {
    public var interval: TimeInterval
    private var lastPositionMs: Int64?
    private var lastSentAt: TimeInterval?

    public init(interval: TimeInterval = 15) {
        self.interval = interval
    }

    /// True when `positionMs` should be sent now. `force` is for pause, seek
    /// and close, which skip the spacing but still skip repeats.
    public mutating func shouldReport(positionMs: Int64, now: TimeInterval, force: Bool = false) -> Bool {
        guard positionMs > 0, positionMs != lastPositionMs else { return false }
        if !force, let lastSentAt, now - lastSentAt < interval { return false }
        lastPositionMs = positionMs
        lastSentAt = now
        return true
    }

    /// A new item starts from scratch.
    public mutating func reset() {
        lastPositionMs = nil
        lastSentAt = nil
    }
}
