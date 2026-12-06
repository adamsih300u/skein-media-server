import Foundation

/// A colour from the server's palette (CSS syntax), as plain numbers so the
/// shared package needs no UI framework. The app turns it into a `Color`.
public struct RGBA: Equatable, Sendable {
    public var red: Double
    public var green: Double
    public var blue: Double
    public var alpha: Double

    public init(red: Double, green: Double, blue: Double, alpha: Double = 1) {
        self.red = red
        self.green = green
        self.blue = blue
        self.alpha = alpha
    }

    /// Reads `#rgb`, `#rrggbb`, `#rrggbbaa`, `rgb(r, g, b)` and `rgba(r, g, b, a)`.
    /// Returns nil for anything else so the caller can fall back.
    public init?(css: String) {
        let text = css.trimmingCharacters(in: .whitespaces).lowercased()
        if text.hasPrefix("#") {
            self.init(hex: String(text.dropFirst()))
        } else if text.hasPrefix("rgb") {
            self.init(function: text)
        } else {
            return nil
        }
    }

    private init?(hex: String) {
        var digits = hex
        if digits.count == 3 || digits.count == 4 { digits = digits.map { "\($0)\($0)" }.joined() }
        guard digits.count == 6 || digits.count == 8, let value = UInt64(digits, radix: 16) else { return nil }
        let hasAlpha = digits.count == 8
        let rgb = hasAlpha ? value >> 8 : value
        self.init(
            red: Double((rgb >> 16) & 0xFF) / 255,
            green: Double((rgb >> 8) & 0xFF) / 255,
            blue: Double(rgb & 0xFF) / 255,
            alpha: hasAlpha ? Double(value & 0xFF) / 255 : 1
        )
    }

    private init?(function text: String) {
        guard let open = text.firstIndex(of: "("), let close = text.lastIndex(of: ")"), open < close else { return nil }
        let parts = text[text.index(after: open)..<close]
            .split(whereSeparator: { $0 == "," || $0 == " " || $0 == "/" })
            .map(String.init)
        guard parts.count == 3 || parts.count == 4 else { return nil }
        let rgb = parts.prefix(3).compactMap { Double($0.replacingOccurrences(of: "%", with: "")) }
        guard rgb.count == 3 else { return nil }
        let alpha = parts.count == 4 ? Double(parts[3]) ?? 1 : 1
        let scale = parts[0].hasSuffix("%") ? 100.0 : 255.0
        self.init(red: rgb[0] / scale, green: rgb[1] / scale, blue: rgb[2] / scale, alpha: alpha)
    }
}
