import Foundation

/// When "Skip intro" shows and where it jumps. The web app's copy of the rule
/// is markers.ts; their tests use the same cases.
public enum IntroSkip {
    /// The end of the intro in seconds when `position` is inside it; nil elsewhere.
    public static func target(intro: MarkerSpan?, position: Double) -> Double? {
        guard let intro else { return nil }
        let ms = position * 1000
        guard ms >= Double(intro.startMs), ms < Double(intro.endMs) else { return nil }
        return Double(intro.endMs) / 1000
    }
}
