import Foundation

/// One line of subtitle text and when it shows, in seconds.
public struct SubtitleCue: Equatable, Sendable {
    public let start: TimeInterval
    public let end: TimeInterval
    public let text: String

    public init(start: TimeInterval, end: TimeInterval, text: String) {
        self.start = start
        self.end = end
        self.text = text
    }
}

/// Reads the WebVTT the server serves for a text subtitle track. Styling and
/// positioning are dropped on purpose: the player draws every track the same
/// way, in the user's own size and colour.
public enum WebVTT {
    public static func parse(_ source: String) -> [SubtitleCue] {
        let lines = source
            .replacingOccurrences(of: "\r\n", with: "\n")
            .replacingOccurrences(of: "\r", with: "\n")
            .components(separatedBy: "\n")
        var cues: [SubtitleCue] = []
        var index = 0
        while index < lines.count {
            guard let arrow = lines[index].range(of: "-->") else {
                index += 1
                continue
            }
            let startText = lines[index][..<arrow.lowerBound].trimmingCharacters(in: .whitespaces)
            let rest = lines[index][arrow.upperBound...].trimmingCharacters(in: .whitespaces)
            let endText = rest.split(separator: " ").first.map(String.init) ?? ""
            index += 1
            var body: [String] = []
            while index < lines.count, !lines[index].trimmingCharacters(in: .whitespaces).isEmpty {
                body.append(lines[index])
                index += 1
            }
            guard let start = timestamp(startText), let end = timestamp(endText), end > start else { continue }
            let text = clean(body.joined(separator: "\n"))
            if !text.isEmpty { cues.append(SubtitleCue(start: start, end: end, text: text)) }
        }
        return cues.sorted { $0.start < $1.start }
    }

    /// `hh:mm:ss.mmm` or `mm:ss.mmm` (a comma is accepted for the fraction).
    static func timestamp(_ text: String) -> TimeInterval? {
        let parts = text.split(separator: ":").map(String.init)
        guard parts.count == 2 || parts.count == 3,
              let seconds = Double(parts[parts.count - 1].replacingOccurrences(of: ",", with: ".")),
              let minutes = Double(parts[parts.count - 2]) else { return nil }
        let hours = parts.count == 3 ? Double(parts[0]) : 0
        guard let hours else { return nil }
        return hours * 3600 + minutes * 60 + seconds
    }

    /// Removes cue tags such as `<i>` and `<c.yellow>`, and decodes the few
    /// entities WebVTT allows.
    static func clean(_ text: String) -> String {
        text.replacingOccurrences(of: "<[^>]+>", with: "", options: .regularExpression)
            .replacingOccurrences(of: "&lt;", with: "<")
            .replacingOccurrences(of: "&gt;", with: ">")
            .replacingOccurrences(of: "&nbsp;", with: " ")
            .replacingOccurrences(of: "&amp;", with: "&")
            .trimmingCharacters(in: .whitespacesAndNewlines)
    }
}
