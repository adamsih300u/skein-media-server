import Foundation
import OpenAPIRuntime

/// Reads the server's timestamps. They are RFC 3339 with anywhere from zero to
/// nine fraction digits, and the generated client's default accepts only zero.
struct ServerDateTranscoder: DateTranscoder {
    func encode(_ date: Date) throws -> String {
        ISO8601DateFormatter().string(from: date)
    }

    func decode(_ string: String) throws -> Date {
        guard let date = Self.date(from: string) else {
            throw DecodingError.dataCorrupted(
                .init(codingPath: [], debugDescription: "Not an RFC 3339 date: \(string)"))
        }
        return date
    }

    /// The fraction is cut out and added back by hand, so the result does not
    /// depend on how many digits a platform's formatter accepts.
    static func date(from string: String) -> Date? {
        var whole = string
        var fraction = 0.0
        if let range = string.range(of: #"\.[0-9]+"#, options: .regularExpression) {
            fraction = Double("0" + string[range]) ?? 0
            whole.removeSubrange(range)
        }
        return ISO8601DateFormatter().date(from: whole)?.addingTimeInterval(fraction)
    }
}
