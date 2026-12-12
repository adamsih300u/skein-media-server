import Foundation

/// When "Next episode" shows. The web app's copy of the rule is `inCredits`
/// in markers.ts; their tests use the same cases.
public enum NextEpisodeCue {
    /// True once `position` reaches the start of the credits, and stays true after.
    public static func shows(credits: MarkerSpan?, position: Double) -> Bool {
        guard let credits else { return false }
        return position * 1000 >= Double(credits.startMs)
    }
}
