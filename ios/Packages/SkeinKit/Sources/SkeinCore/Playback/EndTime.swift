import Foundation

/// "Ends at" times on this device's clock, honoring its 12 or 24 hour setting.
/// The web app's copy of the rule is endsAt.ts; their tests use the same cases.
public enum EndTime {
    /// The clock time that is `remainingSeconds` from `now`; nil when there is nothing to say.
    public static func label(
        remainingSeconds: Double, now: Date = Date(),
        locale: Locale = .autoupdatingCurrent, timeZone: TimeZone = .autoupdatingCurrent
    ) -> String? {
        guard remainingSeconds.isFinite, remainingSeconds > 0 else { return nil }
        return timeOfDay(now.addingTimeInterval(remainingSeconds), locale: locale, timeZone: timeZone)
    }

    public static func timeOfDay(
        _ date: Date, locale: Locale = .autoupdatingCurrent, timeZone: TimeZone = .autoupdatingCurrent
    ) -> String {
        let formatter = DateFormatter()
        formatter.locale = locale
        formatter.timeZone = timeZone
        formatter.dateStyle = .none
        formatter.timeStyle = .short
        return formatter.string(from: date)
    }
}
