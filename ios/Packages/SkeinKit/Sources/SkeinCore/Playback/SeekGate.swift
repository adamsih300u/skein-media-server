/// Knows whether a seek is still on its way. Until it lands the player keeps
/// reporting the old time, which must not move the scrubber back.
public struct SeekGate: Sendable {
    private var latest = 0
    public private(set) var isSeeking = false

    public init() {}

    /// Starts a seek and returns its ticket.
    public mutating func begin() -> Int {
        latest += 1
        isSeeking = true
        return latest
    }

    /// Ends a seek; one that a newer seek replaced changes nothing.
    public mutating func finish(_ ticket: Int) {
        if ticket == latest { isSeeking = false }
    }

    /// Forgets any seek, for when a new item is loaded.
    public mutating func reset() {
        latest += 1
        isSeeking = false
    }
}
