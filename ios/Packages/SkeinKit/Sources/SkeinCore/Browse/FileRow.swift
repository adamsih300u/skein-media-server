import Foundation
import SkeinAPI

/// One file of a title that has more than one, worked out from the server's
/// `versions` list so the view only lays it out. Same wording as the web list.
public struct FileRow: Sendable, Identifiable {
    public let id: String
    /// The server's label, such as "1080p hevc".
    public let name: String
    /// Container, size and the "main file" mark, joined with a dot.
    public let facts: String
    /// Set for admins only.
    public let path: String?

    public init(version: ItemVersion) {
        id = "\(version.id)"
        name = version.name
        facts = [
            version.container?.uppercased(),
            version.sizeBytes.flatMap(Self.size),
            version.lead ? "main file" : nil,
        ].compactMap { $0 }.filter { !$0.isEmpty }.joined(separator: " · ")
        path = version.path
    }

    static func size(_ bytes: Int64) -> String? {
        guard bytes > 0 else { return nil }
        let units = ["B", "KB", "MB", "GB", "TB"]
        var value = Double(bytes)
        var unit = 0
        while value >= 1024, unit < units.count - 1 {
            value /= 1024
            unit += 1
        }
        let number = String(format: unit > 1 ? "%.1f" : "%.0f", value)
        return "\(number) \(units[unit])"
    }
}
