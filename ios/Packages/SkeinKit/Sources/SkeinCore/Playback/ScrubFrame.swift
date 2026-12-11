import Foundation

/// Where one scrub preview frame sits: the sheet and the pixel offset inside it.
public struct FramePlace: Equatable, Sendable {
    public let sheet: Int
    public let x: Int
    public let y: Int
    public let width: Int
    public let height: Int
}

/// Which frame to show at a position. The web app's copy of the rule is
/// trickplay.ts; their tests use the same cases.
public enum ScrubFrame {
    /// The frame at `seconds`, or nil when the sheets do not reach it.
    public static func place(layout t: Trickplay, seconds: Double) -> FramePlace? {
        guard t.frames > 0, t.intervalMs > 0, t.columns > 0, t.rows > 0 else { return nil }
        let wanted = Int(seconds * 1000) / t.intervalMs
        let n = min(max(wanted, 0), t.frames - 1)
        let perSheet = t.columns * t.rows
        let sheet = n / perSheet
        guard sheet < t.sheets else { return nil }
        let inSheet = n % perSheet
        return FramePlace(
            sheet: sheet, x: (inSheet % t.columns) * t.width, y: (inSheet / t.columns) * t.height,
            width: t.width, height: t.height)
    }
}
